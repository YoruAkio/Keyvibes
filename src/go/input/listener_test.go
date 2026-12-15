package input

import (
	"testing"
	"time"
)

func TestIsMuteHotkey(t *testing.T) {
	if !IsMuteHotkey(true, true, "77") {
		t.Errorf("expected Ctrl+Alt+77 to trigger mute")
	}
	if !IsMuteHotkey(true, true, "m") {
		t.Errorf("expected Ctrl+Alt+M to trigger mute")
	}
	if IsMuteHotkey(false, true, "m") {
		t.Errorf("expected Alt+M without Ctrl to not trigger mute")
	}
}

func TestListenerDebounceAndPressState(t *testing.T) {
	l := NewListener(nil, nil, nil)

	if !l.pressKey(30) {
		t.Fatal("expected first press to fire")
	}
	if l.pressKey(30) {
		t.Fatal("expected held key auto-repeat to be suppressed")
	}
	l.releaseKey(30)
	// still inside the 35ms debounce window
	if l.pressKey(30) {
		t.Fatal("expected press inside debounce window to be suppressed")
	}

	l.mu.Lock()
	l.lastEventTime[30] = time.Now().Add(-time.Second)
	l.mu.Unlock()
	if !l.pressKey(30) {
		t.Fatal("expected press after debounce window to fire")
	}
	if !l.anyPressed(30) {
		t.Fatal("expected key to be marked as pressed")
	}
	l.releaseKey(30)
	if l.anyPressed(30) {
		t.Fatal("expected released key not to be marked as pressed")
	}
}

func TestListenerMouseDebounce(t *testing.T) {
	l := NewListener(nil, nil, nil)
	if !l.debounce(0x101) {
		t.Fatal("expected first mouse press to fire")
	}
	if l.debounce(0x101) {
		t.Fatal("expected duplicate mouse press inside debounce window to be suppressed")
	}
}
