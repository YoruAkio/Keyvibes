package audio

import (
	"bytes"
	"fmt"
	"math/rand"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/ebitengine/oto/v3"
	"keyvibes/src/go/soundpack"
)

// Engine manages audio decoding, pre-sliced sample caching, and low-latency playback.
type Engine struct {
	mu           sync.RWMutex
	otoCtx       *oto.Context
	ready        bool
	volume       float64
	muted        bool
	pack         *soundpack.Soundpack
	cachedSlices map[string][][]byte

	// Dedicated mouse audio settings
	mouseVolume       float64
	mouseMuted        bool
	mousePack         *soundpack.Soundpack
	mouseCachedSlices map[string][][]byte
}

var (
	globalEngine *Engine
	engineOnce   sync.Once
)

// GetEngine returns the singleton audio engine.
func GetEngine() *Engine {
	engineOnce.Do(func() {
		globalEngine = &Engine{
			volume:            1.0,
			mouseVolume:       1.0,
			cachedSlices:      make(map[string][][]byte),
			mouseCachedSlices: make(map[string][][]byte),
		}
		globalEngine.initOto()
	})
	return globalEngine
}

// defaultBufferSize returns a low-latency audio buffer duration tuned per os.
func defaultBufferSize() time.Duration {
	if runtime.GOOS == "darwin" {
		return 25 * time.Millisecond
	}
	return 15 * time.Millisecond
}

func (e *Engine) initOto() {
	op := &oto.NewContextOptions{
		SampleRate:      TargetSampleRate,
		ChannelCount:    TargetChannels,
		Format:          oto.FormatSignedInt16LE,
		BufferSize:      defaultBufferSize(),
		ApplicationName: "Keyvibes",
	}

	ctx, readyChan, err := oto.NewContext(op)
	if err != nil {
		return
	}
	e.otoCtx = ctx

	go func() {
		<-readyChan
		e.mu.Lock()
		e.ready = true
		e.mu.Unlock()
	}()
}

// LoadPack decodes and caches all audio segments for keyboard.
func (e *Engine) LoadPack(pack *soundpack.Soundpack) error {
	if pack == nil {
		return fmt.Errorf("nil soundpack")
	}

	slices := e.buildSlices(pack)

	e.mu.Lock()
	e.pack = pack
	e.cachedSlices = slices
	e.mu.Unlock()

	return nil
}

// LoadMousePack decodes and caches audio segments for mouse clicks.
func (e *Engine) LoadMousePack(pack *soundpack.Soundpack) error {
	if pack == nil {
		return fmt.Errorf("nil soundpack")
	}

	slices := e.buildSlices(pack)

	e.mu.Lock()
	e.mousePack = pack
	e.mouseCachedSlices = slices
	e.mu.Unlock()

	return nil
}

func (e *Engine) buildSlices(pack *soundpack.Soundpack) map[string][][]byte {
	fileCache := make(map[string]*DecodedSound)
	neededFiles := make(map[string]bool)

	for _, segs := range pack.Keys {
		for _, s := range segs {
			if s.AudioFile != "" {
				neededFiles[s.AudioFile] = true
			}
		}
	}

	for relPath := range neededFiles {
		fullPath := filepath.Join(pack.BasePath, relPath)
		snd, err := DecodeFile(fullPath)
		if err != nil {
			fullPath = filepath.Join(pack.BasePath, filepath.Base(relPath))
			snd, err = DecodeFile(fullPath)
		}
		if err == nil {
			fileCache[relPath] = snd
		}
	}

	newSlices := make(map[string][][]byte)
	for key, segs := range pack.Keys {
		var list [][]byte
		for _, s := range segs {
			snd := fileCache[s.AudioFile]
			if snd == nil {
				continue
			}
			sliced := SlicePCM(snd.PCM, s.StartMs, s.DurationMs)
			if len(sliced) > 0 {
				list = append(list, sliced)
			}
		}
		if len(list) > 0 {
			newSlices[key] = list
		}
	}
	return newSlices
}

// PlayKey triggers the sound associated with a keyboard event with bidirectional key resolution.
func (e *Engine) PlayKey(keyName string) {
	e.mu.RLock()
	if e.muted || !e.ready || e.otoCtx == nil {
		e.mu.RUnlock()
		return
	}

	// 1. Direct key name lookup
	slices := e.cachedSlices[keyName]

	// 2. Lookup by numeric code (e.g. "keya" -> "65")
	if len(slices) == 0 {
		slices = e.cachedSlices[soundpack.KeyToCode(keyName)]
	}

	// 3. Lookup by W3C code name (e.g. "65" -> "keya")
	if len(slices) == 0 {
		slices = e.cachedSlices[soundpack.CodeToKey(keyName)]
	}

	// 4. Space / default key fallbacks
	if len(slices) == 0 {
		slices = e.cachedSlices["32"]
	}
	if len(slices) == 0 {
		slices = e.cachedSlices["space"]
	}
	if len(slices) == 0 {
		slices = e.cachedSlices["default"]
	}

	// 5. Any available sound slice fallback (Mechvibes-DX behavior)
	if len(slices) == 0 {
		for _, anySlice := range e.cachedSlices {
			if len(anySlice) > 0 {
				slices = anySlice
				break
			}
		}
	}

	if len(slices) == 0 {
		e.mu.RUnlock()
		return
	}

	vol := e.volume
	e.mu.RUnlock()
	if vol <= 0 {
		return
	}

	idx := 0
	if len(slices) > 1 {
		idx = rand.Intn(len(slices))
	}
	rawPCM := slices[idx]
	player := e.otoCtx.NewPlayer(bytes.NewReader(rawPCM))
	player.SetVolume(vol)
	player.Play()

	go func() {
		for player.IsPlaying() {
			time.Sleep(10 * time.Millisecond)
		}
		player.Close()
	}()
}

// PlayMouse triggers mouse click sounds.
func (e *Engine) PlayMouse(btn string) {
	e.mu.RLock()
	if e.muted || e.mouseMuted || !e.ready || e.otoCtx == nil {
		e.mu.RUnlock()
		return
	}

	slices := e.mouseCachedSlices[btn]
	if len(slices) == 0 {
		slices = e.mouseCachedSlices["mouse_left"]
	}
	if len(slices) == 0 {
		slices = e.cachedSlices["32"]
	}
	if len(slices) == 0 {
		slices = e.cachedSlices["space"]
	}
	if len(slices) == 0 {
		for _, anySlice := range e.cachedSlices {
			if len(anySlice) > 0 {
				slices = anySlice
				break
			}
		}
	}
	if len(slices) == 0 {
		e.mu.RUnlock()
		return
	}

	vol := e.mouseVolume
	e.mu.RUnlock()
	if vol <= 0 {
		return
	}

	idx := 0
	if len(slices) > 1 {
		idx = rand.Intn(len(slices))
	}
	rawPCM := slices[idx]
	player := e.otoCtx.NewPlayer(bytes.NewReader(rawPCM))
	player.SetVolume(vol)
	player.Play()

	go func() {
		for player.IsPlaying() {
			time.Sleep(10 * time.Millisecond)
		}
		player.Close()
	}()
}

// SetVolume updates master keyboard volume.
func (e *Engine) SetVolume(v float64) {
	e.mu.Lock()
	if v < 0 {
		v = 0
	}
	e.volume = v
	e.mu.Unlock()
}

// SetMouseVolume updates mouse click volume.
func (e *Engine) SetMouseVolume(v float64) {
	e.mu.Lock()
	if v < 0 {
		v = 0
	}
	e.mouseVolume = v
	e.mu.Unlock()
}

// SetMuted toggles master mute.
func (e *Engine) SetMuted(m bool) {
	e.mu.Lock()
	e.muted = m
	e.mu.Unlock()
}

// SetMouseMuted toggles mouse click mute.
func (e *Engine) SetMouseMuted(m bool) {
	e.mu.Lock()
	e.mouseMuted = m
	e.mu.Unlock()
}

// IsMuted reports whether master playback is muted.
func (e *Engine) IsMuted() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.muted
}

// IsMouseMuted reports whether mouse playback is muted.
func (e *Engine) IsMouseMuted() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.mouseMuted
}

// ToggleMute switches master mute on/off.
func (e *Engine) ToggleMute() bool {
	e.mu.Lock()
	e.muted = !e.muted
	m := e.muted
	e.mu.Unlock()
	return m
}

// ToggleMouseMute switches mouse mute on/off.
func (e *Engine) ToggleMouseMute() bool {
	e.mu.Lock()
	e.mouseMuted = !e.mouseMuted
	m := e.mouseMuted
	e.mu.Unlock()
	return m
}
