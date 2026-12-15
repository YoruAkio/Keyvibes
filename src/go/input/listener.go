package input

import (
	"strings"
	"sync"
	"time"
)

// KeyHandler is invoked when a key press event occurs.
type KeyHandler func(key string, isDown bool)

// MouseHandler is invoked when a mouse button event occurs.
type MouseHandler func(btn string, isDown bool)

// HotkeyHandler is invoked when a registered global shortcut triggers.
type HotkeyHandler func(hotkey string)

const debounceWindow = 35 * time.Millisecond

// Listener captures global keyboard and mouse events with deduplication.
type Listener struct {
	mu            sync.Mutex
	running       bool
	stopChan      chan struct{}
	keyHandler    KeyHandler
	mouseHandler  MouseHandler
	hotkeyHandler HotkeyHandler
	// deduplicate across multiple devices and suppress auto-repeat
	pressedKeys   map[uint16]bool
	lastEventTime map[uint16]time.Time
	platform      platformState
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
	l.pressedKeys = make(map[uint16]bool)
	l.lastEventTime = make(map[uint16]time.Time)
	l.mu.Unlock()

	if err := l.startPlatform(); err != nil {
		l.mu.Lock()
		l.running = false
		l.mu.Unlock()
		return err
	}
	return nil
}

// Stop shuts down the global listener.
func (l *Listener) Stop() {
	l.mu.Lock()
	if !l.running {
		l.mu.Unlock()
		return
	}
	l.running = false
	close(l.stopChan)
	l.mu.Unlock()
	l.stopPlatform()
}

// pressKey records a key/button press and reports whether it is a new keydown worth playing.
func (l *Listener) pressKey(code uint16) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	if l.pressedKeys[code] || now.Sub(l.lastEventTime[code]) < debounceWindow {
		return false
	}
	l.pressedKeys[code] = true
	l.lastEventTime[code] = now
	return true
}

// releaseKey clears the pressed state for a key/button code.
func (l *Listener) releaseKey(code uint16) {
	l.mu.Lock()
	l.pressedKeys[code] = false
	l.mu.Unlock()
}

// debounce reports whether an event code may fire within the debounce window.
func (l *Listener) debounce(code uint16) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	if now.Sub(l.lastEventTime[code]) < debounceWindow {
		return false
	}
	l.lastEventTime[code] = now
	return true
}

// anyPressed reports whether any of the given key codes is currently held down.
func (l *Listener) anyPressed(codes ...uint16) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, code := range codes {
		if l.pressedKeys[code] {
			return true
		}
	}
	return false
}

// IsMuteHotkey checks if a key event matches Ctrl+Alt+M.
func IsMuteHotkey(ctrl, alt bool, key string) bool {
	return ctrl && alt && (strings.EqualFold(key, "77") || strings.EqualFold(key, "m"))
}
