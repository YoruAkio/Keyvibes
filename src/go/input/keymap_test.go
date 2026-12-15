package input

import "testing"

func TestWindowsVKToKey(t *testing.T) {
	tests := []struct {
		vk   uint32
		want string
	}{
		{0x41, "65"},  // A
		{0x5A, "90"},  // Z
		{0x31, "49"},  // 1
		{0x30, "48"},  // 0
		{0x1B, "27"},  // Escape
		{0x0D, "13"},  // Enter
		{0xA0, "16"},  // Left Shift
		{0xA2, "17"},  // Left Control
		{0xA4, "18"},  // Left Alt
		{0x25, "37"},  // Left Arrow
		{0x26, "38"},  // Up Arrow
		{0x27, "39"},  // Right Arrow
		{0x28, "40"},  // Down Arrow
		{0x20, "32"},  // Space
		{0x70, "112"}, // F1
		{0x4D, "77"},  // M
		{0xBA, "186"}, // Semicolon
		{0xDB, "219"}, // Left Bracket
		{0xFF, ""},    // unknown
	}

	for _, tt := range tests {
		if got := windowsVKToKey(tt.vk); got != tt.want {
			t.Errorf("windowsVKToKey(0x%X) = %q, want %q", tt.vk, got, tt.want)
		}
	}
}

func TestWindowsMouseButton(t *testing.T) {
	tests := []struct {
		wParam uint32
		want   string
	}{
		{wmLButtonDown, "mouse_left"},
		{wmRButtonDown, "mouse_right"},
		{wmMButtonDown, "mouse_middle"},
		{wmXButtonDown, "mouse_left"},
		{0x0200, ""},
	}
	for _, tt := range tests {
		if got := windowsMouseButton(tt.wParam); got != tt.want {
			t.Errorf("windowsMouseButton(0x%X) = %q, want %q", tt.wParam, got, tt.want)
		}
	}
}

func TestDarwinKeycodeToKey(t *testing.T) {
	tests := []struct {
		code uint32
		want string
	}{
		{0x00, "65"},  // A
		{0x0E, "69"},  // E
		{0x24, "13"},  // Return
		{0x31, "32"},  // Space
		{0x33, "8"},   // Backspace
		{0x35, "27"},  // Escape
		{0x37, "91"},  // Command
		{0x38, "16"},  // Shift
		{0x3A, "18"},  // Option
		{0x3B, "17"},  // Control
		{0x2E, "77"},  // M
		{0x2A, "220"}, // Backslash
		{0x7B, "37"},  // Left Arrow
		{0x7C, "39"},  // Right Arrow
		{0x7D, "40"},  // Down Arrow
		{0x7E, "38"},  // Up Arrow
		{0x7A, "112"}, // F1
		{0xFF, ""},    // unknown
	}
	for _, tt := range tests {
		if got := darwinKeycodeToKey(tt.code); got != tt.want {
			t.Errorf("darwinKeycodeToKey(0x%X) = %q, want %q", tt.code, got, tt.want)
		}
	}
}

func TestDarwinMouseButton(t *testing.T) {
	tests := []struct {
		button uint32
		want   string
	}{
		{0, "mouse_left"},
		{1, "mouse_right"},
		{2, "mouse_middle"},
		{3, "mouse_left"},
		{4, "mouse_left"},
		{9, ""},
	}
	for _, tt := range tests {
		if got := darwinMouseButton(tt.button); got != tt.want {
			t.Errorf("darwinMouseButton(%d) = %q, want %q", tt.button, got, tt.want)
		}
	}
}
