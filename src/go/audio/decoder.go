package audio

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/hajimehoshi/go-mp3"
	"github.com/jfreymuth/oggvorbis"
)

const (
	TargetSampleRate = 44100
	TargetChannels   = 2
	BytesPerSample   = 2 // 16-bit signed LE
	BytesPerFrame    = TargetChannels * BytesPerSample // 4 bytes
)

// DecodedSound stores the raw 44.1kHz 16-bit stereo PCM audio.
type DecodedSound struct {
	PCM        []byte
	SampleRate int
	Channels   int
}

// DecodeFile reads and converts WAV, OGG, or MP3 to 44.1kHz 16-bit stereo PCM.
func DecodeFile(filePath string) (*DecodedSound, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("reading audio file: %w", err)
	}

	ext := strings.ToLower(filepath.Ext(filePath))
	switch ext {
	case ".ogg":
		return decodeOgg(bytes.NewReader(data))
	case ".mp3":
		return decodeMp3(bytes.NewReader(data))
	case ".wav":
		return decodeWav(bytes.NewReader(data))
	default:
		if snd, err := decodeOgg(bytes.NewReader(data)); err == nil {
			return snd, nil
		}
		return decodeWav(bytes.NewReader(data))
	}
}

func decodeOgg(r io.Reader) (*DecodedSound, error) {
	reader, err := oggvorbis.NewReader(r)
	if err != nil {
		return nil, fmt.Errorf("oggvorbis: %w", err)
	}

	sampleRate := reader.SampleRate()
	channels := reader.Channels()

	var rawFloats []float32
	buf := make([]float32, 4096)
	for {
		n, err := reader.Read(buf)
		if n > 0 {
			rawFloats = append(rawFloats, buf[:n]...)
		}
		if err == io.EOF || n == 0 {
			break
		}
		if err != nil {
			return nil, err
		}
	}

	pcm := convertFloatToPCM(rawFloats, sampleRate, channels)
	return &DecodedSound{
		PCM:        pcm,
		SampleRate: TargetSampleRate,
		Channels:   TargetChannels,
	}, nil
}

func decodeMp3(r io.Reader) (*DecodedSound, error) {
	dec, err := mp3.NewDecoder(r)
	if err != nil {
		return nil, fmt.Errorf("mp3 decoder: %w", err)
	}

	raw, err := io.ReadAll(dec)
	if err != nil {
		return nil, err
	}

	srcRate := dec.SampleRate()
	pcm := resample16BitStereo(raw, srcRate, TargetSampleRate)

	return &DecodedSound{
		PCM:        pcm,
		SampleRate: TargetSampleRate,
		Channels:   TargetChannels,
	}, nil
}

func decodeWav(r io.ReadSeeker) (*DecodedSound, error) {
	var header [12]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return nil, err
	}
	if string(header[0:4]) != "RIFF" || string(header[8:12]) != "WAVE" {
		return nil, fmt.Errorf("invalid wav format")
	}

	var audioFormat uint16
	var numChannels uint16
	var sampleRate uint32
	var bitsPerSample uint16
	var dataBytes []byte

	for {
		var chunkHeader [8]byte
		if _, err := io.ReadFull(r, chunkHeader[:]); err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}
		chunkID := string(chunkHeader[0:4])
		chunkSize := binary.LittleEndian.Uint32(chunkHeader[4:8])

		if chunkID == "fmt " {
			fmtData := make([]byte, chunkSize)
			if _, err := io.ReadFull(r, fmtData); err != nil {
				return nil, err
			}
			if len(fmtData) >= 16 {
				audioFormat = binary.LittleEndian.Uint16(fmtData[0:2])
				numChannels = binary.LittleEndian.Uint16(fmtData[2:4])
				sampleRate = binary.LittleEndian.Uint32(fmtData[4:8])
				bitsPerSample = binary.LittleEndian.Uint16(fmtData[14:16])
			}
		} else if chunkID == "data" {
			dataBytes = make([]byte, chunkSize)
			if _, err := io.ReadFull(r, dataBytes); err != nil {
				return nil, err
			}
			break
		} else {
			if _, err := r.Seek(int64(chunkSize), io.SeekCurrent); err != nil {
				return nil, err
			}
		}
	}

	if len(dataBytes) == 0 {
		return nil, fmt.Errorf("no data chunk found in wav")
	}

	pcm := convertWavToPCM(dataBytes, audioFormat, int(numChannels), int(sampleRate), int(bitsPerSample))
	return &DecodedSound{
		PCM:        pcm,
		SampleRate: TargetSampleRate,
		Channels:   TargetChannels,
	}, nil
}

func convertFloatToPCM(samples []float32, srcRate, srcChannels int) []byte {
	var stereo []float32
	if srcChannels == 1 {
		stereo = make([]float32, len(samples)*2)
		for i, s := range samples {
			stereo[i*2] = s
			stereo[i*2+1] = s
		}
	} else if srcChannels == 2 {
		stereo = samples
	} else {
		frames := len(samples) / srcChannels
		stereo = make([]float32, frames*2)
		for f := 0; f < frames; f++ {
			stereo[f*2] = samples[f*srcChannels]
			stereo[f*2+1] = samples[f*srcChannels+1]
		}
	}

	var resampled []float32
	if srcRate == TargetSampleRate {
		resampled = stereo
	} else {
		srcFrames := len(stereo) / 2
		dstFrames := int(float64(srcFrames) * float64(TargetSampleRate) / float64(srcRate))
		resampled = make([]float32, dstFrames*2)
		ratio := float64(srcFrames) / float64(dstFrames)
		for i := 0; i < dstFrames; i++ {
			srcIdx := int(float64(i) * ratio)
			if srcIdx >= srcFrames {
				srcIdx = srcFrames - 1
			}
			resampled[i*2] = stereo[srcIdx*2]
			resampled[i*2+1] = stereo[srcIdx*2+1]
		}
	}

	out := make([]byte, len(resampled)*2)
	for i, s := range resampled {
		if s > 1.0 {
			s = 1.0
		} else if s < -1.0 {
			s = -1.0
		}
		val := int16(s * 32767.0)
		binary.LittleEndian.PutUint16(out[i*2:], uint16(val))
	}
	return out
}

func resample16BitStereo(src []byte, srcRate, dstRate int) []byte {
	if srcRate == dstRate || len(src) == 0 {
		return src
	}
	srcFrames := len(src) / 4
	dstFrames := int(float64(srcFrames) * float64(dstRate) / float64(srcRate))
	dst := make([]byte, dstFrames*4)
	ratio := float64(srcFrames) / float64(dstFrames)

	for i := 0; i < dstFrames; i++ {
		srcIdx := int(float64(i) * ratio)
		if srcIdx >= srcFrames {
			srcIdx = srcFrames - 1
		}
		copy(dst[i*4:(i+1)*4], src[srcIdx*4:(srcIdx+1)*4])
	}
	return dst
}

func convertWavToPCM(data []byte, format uint16, channels, rate, bits int) []byte {
	if format == 1 && bits == 16 {
		var stereo []byte
		if channels == 1 {
			samples := len(data) / 2
			stereo = make([]byte, samples*4)
			for i := 0; i < samples; i++ {
				copy(stereo[i*4:i*4+2], data[i*2:i*2+2])
				copy(stereo[i*4+2:i*4+4], data[i*2:i*2+2])
			}
		} else {
			stereo = data
		}
		return resample16BitStereo(stereo, rate, TargetSampleRate)
	}

	if format == 3 && bits == 32 {
		floats := make([]float32, len(data)/4)
		for i := range floats {
			bits := binary.LittleEndian.Uint32(data[i*4 : i*4+4])
			floats[i] = math.Float32frombits(bits)
		}
		return convertFloatToPCM(floats, rate, channels)
	}

	if format == 1 && bits == 8 {
		floats := make([]float32, len(data))
		for i, b := range data {
			floats[i] = (float32(b) - 128.0) / 128.0
		}
		return convertFloatToPCM(floats, rate, channels)
	}

	return data
}

// SlicePCM extracts a millisecond range from standard 44.1kHz 16-bit stereo PCM.
func SlicePCM(pcm []byte, startMs, durationMs int) []byte {
	if len(pcm) == 0 {
		return nil
	}

	bytesPerMs := float64(TargetSampleRate*BytesPerFrame) / 1000.0

	startByte := int(float64(startMs) * bytesPerMs)
	startByte = (startByte / BytesPerFrame) * BytesPerFrame

	if startByte >= len(pcm) {
		return nil
	}

	if durationMs <= 0 {
		return pcm[startByte:]
	}

	durBytes := int(float64(durationMs) * bytesPerMs)
	durBytes = (durBytes / BytesPerFrame) * BytesPerFrame

	endByte := startByte + durBytes
	if endByte > len(pcm) {
		endByte = len(pcm)
	}

	return pcm[startByte:endByte]
}

// ApplyVolume scales 16-bit PCM samples with saturation clamping to support up to 300% boost.
func ApplyVolume(pcm []byte, vol float64) []byte {
	if vol >= 0.99 && vol <= 1.01 {
		return pcm
	}
	if vol <= 0.01 {
		return make([]byte, len(pcm))
	}
	out := make([]byte, len(pcm))
	samples := len(pcm) / 2
	for i := 0; i < samples; i++ {
		s := int16(binary.LittleEndian.Uint16(pcm[i*2:]))
		scaled := float64(s) * vol
		if scaled > 32767 {
			scaled = 32767
		} else if scaled < -32768 {
			scaled = -32768
		}
		binary.LittleEndian.PutUint16(out[i*2:], uint16(int16(scaled)))
	}
	return out
}
