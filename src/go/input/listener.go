package input

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

// KeyHandler is invoked when a key press event occurs.
type KeyHandler func(key string, isDown bool)

// MouseHandler is invoked when a mouse button event occurs.
type MouseHandler func(btn string, isDown bool)

// HotkeyHandler is invoked when a registered global shortcut triggers.
type HotkeyHandler func(hotkey string)

// Listener captures global keyboard and mouse events with deduplication.
type Listener struct {
	mu            sync.Mutex
	running       bool
	stopChan      chan struct{}
	keyHandler    KeyHandler
	mouseHandler  MouseHandler
	hotkeyHandler HotkeyHandler
	// Deduplicate across multiple Linux event devices and suppress auto-repeat
	pressedKeys   map[uint16]bool
	lastEventTime map[uint16]time.Time
}

// NewListener creates an input event listener.
func NewListener(keyHandler KeyHandler, mouseHandler MouseHandler, hotkeyHandler HotkeyHandler) *Listener {
	return &Listener{
		keyHandler:    keyHandler,
		mouseHandler:  mouseHandler,
		hotkeyHandler: hotkeyHandler,
		stopChan:      make(chan struct{}),
		pressedKeys:   make(map[uint16]bool),
		lastEventTime: make(map[uint16]time.Time),
	}
}

// Start begins listening for global keyboard and mouse inputs.
func (l *Listener) Start() error {
	l.mu.Lock()
	if l.running {
		l.mu.Unlock()
		return nil
	}
	l.running = true
	l.stopChan = make(chan struct{})
	l.mu.Unlock()

	go l.listenEvdev()
	return nil
}

// Stop shuts down the global listener.
func (l *Listener) Stop() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.running {
		return
	}
	l.running = false
	close(l.stopChan)
}

type inputEvent struct {
	Time  syscall.Timeval
	Type  uint16
	Code  uint16
	Value int32
}

const (
	evKey = 0x01
)

func (l *Listener) listenEvdev() {
	matches, err := filepath.Glob("/dev/input/event*")
	if err != nil || len(matches) == 0 {
		return
	}

	for _, dev := range matches {
		go l.watchDevice(dev)
	}
}

func (l *Listener) watchDevice(path string) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()

	var ev inputEvent
	evSize := binary.Size(ev)
	buf := make([]byte, evSize)

	for {
		select {
		case <-l.stopChan:
			return
		default:
		}

		n, err := file.Read(buf)
		if err != nil || n < evSize {
			return
		}

		ev.Type = binary.LittleEndian.Uint16(buf[16:18])
		ev.Code = binary.LittleEndian.Uint16(buf[18:20])
		ev.Value = int32(binary.LittleEndian.Uint32(buf[20:24]))

		// Only handle EV_KEY events
		if ev.Type != evKey {
			continue
		}

		// Touchpad tool proximity/gesture events (BTN_TOOL_FINGER, etc.) are ignored
		if isTouchpadToolGesture(ev.Code) {
			continue
		}

		// Any code >= 256 is a mouse, pointer, or touchpad button event
		isButtonOrMouse := ev.Code >= 256

		l.mu.Lock()
		now := time.Now()

		if ev.Value == 0 {
			// Key / button released
			l.pressedKeys[ev.Code] = false
			l.mu.Unlock()
			continue
		}

		// Ignore auto-repeat (Value == 2) and debounce duplicate device reads
		if ev.Value != 1 {
			l.mu.Unlock()
			continue
		}

		// Deduplicate: ignore if already marked pressed or within 35ms of last fire
		if l.pressedKeys[ev.Code] || now.Sub(l.lastEventTime[ev.Code]) < 35*time.Millisecond {
			l.mu.Unlock()
			continue
		}

		l.pressedKeys[ev.Code] = true
		l.lastEventTime[ev.Code] = now
		l.mu.Unlock()

		if isButtonOrMouse {
			btnName := evdevCodeToMouse(ev.Code)
			if l.mouseHandler != nil && btnName != "" {
				l.mouseHandler(btnName, true)
			}
		} else {
			// Check global shortcut Ctrl+Alt+M (50 = Key M, 29/97 = Ctrl, 56/100 = Alt)
			if ev.Code == 50 && (l.pressedKeys[29] || l.pressedKeys[97]) && (l.pressedKeys[56] || l.pressedKeys[100]) {
				if l.hotkeyHandler != nil {
					l.hotkeyHandler("toggle_mute")
				}
			}
			keyName := evdevCodeToKey(ev.Code)
			if l.keyHandler != nil && keyName != "" {
				l.keyHandler(keyName, true)
			}
		}
	}
}

func isTouchpadToolGesture(code uint16) bool {
	// BTN_TOOL_FINGER (325) through BTN_TOOL_TRIPLETAP (327), BTN_TOOL_QUADTAP (328)
	return code >= 325 && code <= 329
}

func evdevCodeToMouse(code uint16) string {
	switch code {
	case 272, 330: // BTN_LEFT or BTN_TOUCH (trackpad tap/click)
		return "mouse_left"
	case 273: // BTN_RIGHT
		return "mouse_right"
	case 274: // BTN_MIDDLE
		return "mouse_middle"
	default:
		// Other pointer buttons (BTN_SIDE, BTN_EXTRA, etc.)
		if code >= 275 && code <= 287 {
			return "mouse_left"
		}
		return ""
	}
}

func evdevCodeToKey(code uint16) string {
	switch code {
	case 1:
		return "27" // ESC
	case 2:
		return "49" // 1
	case 3:
		return "50" // 2
	case 4:
		return "51" // 3
	case 5:
		return "52" // 4
	case 6:
		return "53" // 5
	case 7:
		return "54" // 6
	case 8:
		return "55" // 7
	case 9:
		return "56" // 8
	case 10:
		return "57" // 9
	case 11:
		return "48" // 0
	case 14:
		return "8" // Backspace
	case 15:
		return "9" // Tab
	case 16:
		return "81" // Q
	case 17:
		return "87" // W
	case 18:
		return "69" // E
	case 19:
		return "82" // R
	case 20:
		return "84" // T
	case 21:
		return "89" // Y
	case 22:
		return "85" // U
	case 23:
		return "73" // I
	case 24:
		return "79" // O
	case 25:
		return "80" // P
	case 28:
		return "13" // Enter
	case 29:
		return "17" // Left Ctrl
	case 30:
		return "65" // A
	case 31:
		return "83" // S
	case 32:
		return "68" // D
	case 33:
		return "70" // F
	case 34:
		return "71" // G
	case 35:
		return "72" // H
	case 36:
		return "74" // J
	case 37:
		return "75" // K
	case 38:
		return "76" // L
	case 42:
		return "16" // Left Shift
	case 44:
		return "90" // Z
	case 45:
		return "88" // X
	case 46:
		return "67" // C
	case 47:
		return "86" // V
	case 48:
		return "66" // B
	case 49:
		return "78" // N
	case 50:
		return "77" // M
	case 56:
		return "18" // Left Alt
	case 57:
		return "32" // Space
	case 103:
		return "38" // Up
	case 105:
		return "37" // Left
	case 106:
		return "39" // Right
	case 108:
		return "40" // Down
	default:
		// Do not return arbitrary synthetic key codes for pointer/touch buttons
		return ""
	}
}

// IsMuteHotkey checks if a key event matches Ctrl+Alt+M.
func IsMuteHotkey(ctrl, alt bool, key string) bool {
	return ctrl && alt && (strings.EqualFold(key, "77") || strings.EqualFold(key, "m"))
}
