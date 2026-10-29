package input

import (
	"testing"
)

func TestEvdevCodeToKey(t *testing.T) {
	tests := []struct {
		code uint16
		want string
	}{
		{1, "27"},  // ESC
		{14, "8"},  // Backspace
		{28, "13"}, // Enter
		{30, "65"}, // A
		{57, "32"}, // Space
		{330, ""},  // BTN_TOUCH must not be treated as keyboard key
		{272, ""},  // BTN_LEFT must not be treated as keyboard key
	}

	for _, tt := range tests {
		got := evdevCodeToKey(tt.code)
		if got != tt.want {
			t.Errorf("evdevCodeToKey(%d) = %q, want %q", tt.code, got, tt.want)
		}
	}
}

func TestEvdevCodeToMouse(t *testing.T) {
	tests := []struct {
		code uint16
		want string
	}{
		{272, "mouse_left"},  // BTN_LEFT
		{330, "mouse_left"},  // BTN_TOUCH (trackpad click/tap)
		{273, "mouse_right"}, // BTN_RIGHT
		{274, "mouse_middle"},
		{325, ""}, // BTN_TOOL_FINGER ignored
	}

	for _, tt := range tests {
		got := evdevCodeToMouse(tt.code)
		if got != tt.want {
			t.Errorf("evdevCodeToMouse(%d) = %q, want %q", tt.code, got, tt.want)
		}
	}
}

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
