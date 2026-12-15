package input

import "strconv"

// Windows low-level mouse hook messages.
const (
	wmLButtonDown uint32 = 0x0201
	wmRButtonDown uint32 = 0x0204
	wmMButtonDown uint32 = 0x0207
	wmXButtonDown uint32 = 0x020B
)

// windowsVKToKey converts a Windows virtual-key code to a Mechvibes/W3C numeric keycode.
func windowsVKToKey(vk uint32) string {
	switch {
	case vk >= 0x30 && vk <= 0x39: // 0-9
		return strconv.Itoa(int(vk))
	case vk >= 0x41 && vk <= 0x5A: // A-Z
		return strconv.Itoa(int(vk))
	case vk >= 0x60 && vk <= 0x69: // numpad 0-9
		return strconv.Itoa(int(vk))
	case vk >= 0x70 && vk <= 0x87: // F1-F24
		return strconv.Itoa(int(vk))
	}
	switch vk {
	case 0x08:
		return "8" // Backspace
	case 0x09:
		return "9" // Tab
	case 0x0D:
		return "13" // Enter
	case 0x10, 0xA0, 0xA1:
		return "16" // Shift
	case 0x11, 0xA2, 0xA3:
		return "17" // Ctrl
	case 0x12, 0xA4, 0xA5:
		return "18" // Alt
	case 0x13:
		return "19" // Pause
	case 0x14:
		return "20" // Caps Lock
	case 0x1B:
		return "27" // Escape
	case 0x20:
		return "32" // Space
	case 0x21:
		return "33" // Page Up
	case 0x22:
		return "34" // Page Down
	case 0x23:
		return "35" // End
	case 0x24:
		return "36" // Home
	case 0x25:
		return "37" // Left
	case 0x26:
		return "38" // Up
	case 0x27:
		return "39" // Right
	case 0x28:
		return "40" // Down
	case 0x2C:
		return "44" // Print Screen
	case 0x2D:
		return "45" // Insert
	case 0x2E:
		return "46" // Delete
	case 0x5B:
		return "91" // Left Windows
	case 0x5C:
		return "92" // Right Windows
	case 0x5D:
		return "93" // Menu
	case 0x6A:
		return "106" // Numpad Multiply
	case 0x6B:
		return "107" // Numpad Add
	case 0x6C:
		return "108" // Numpad Separator
	case 0x6D:
		return "109" // Numpad Subtract
	case 0x6E:
		return "110" // Numpad Decimal
	case 0x6F:
		return "111" // Numpad Divide
	case 0x90:
		return "144" // Num Lock
	case 0x91:
		return "145" // Scroll Lock
	case 0xBA:
		return "186" // ;:
	case 0xBB:
		return "187" // =+
	case 0xBC:
		return "188" // ,<
	case 0xBD:
		return "189" // -_
	case 0xBE:
		return "190" // .>
	case 0xBF:
		return "191" // /?
	case 0xC0:
		return "192" // `~
	case 0xDB:
		return "219" // [{
	case 0xDC:
		return "220" // \|
	case 0xDD:
		return "221" // ]}
	case 0xDE:
		return "222" // '"
	}
	return ""
}

// windowsMouseButton maps a Windows mouse hook message to a soundpack button name.
func windowsMouseButton(wParam uint32) string {
	switch wParam {
	case wmLButtonDown:
		return "mouse_left"
	case wmRButtonDown:
		return "mouse_right"
	case wmMButtonDown:
		return "mouse_middle"
	case wmXButtonDown:
		return "mouse_left"
	}
	return ""
}

// darwinKeycodeMap maps macOS virtual keycodes (ANSI layout) to Mechvibes/W3C numeric keycodes.
var darwinKeycodeMap = map[uint32]string{
	0x00: "65",  // A
	0x01: "83",  // S
	0x02: "68",  // D
	0x03: "70",  // F
	0x04: "72",  // H
	0x05: "71",  // G
	0x06: "90",  // Z
	0x07: "88",  // X
	0x08: "67",  // C
	0x09: "86",  // V
	0x0A: "220", // ISO Section
	0x0B: "66",  // B
	0x0C: "81",  // Q
	0x0D: "87",  // W
	0x0E: "69",  // E
	0x0F: "82",  // R
	0x10: "89",  // Y
	0x11: "84",  // T
	0x12: "49",  // 1
	0x13: "50",  // 2
	0x14: "51",  // 3
	0x15: "52",  // 4
	0x16: "54",  // 6
	0x17: "53",  // 5
	0x18: "187", // Equal
	0x19: "57",  // 9
	0x1A: "55",  // 7
	0x1B: "189", // Minus
	0x1C: "56",  // 8
	0x1D: "48",  // 0
	0x1E: "221", // Right Bracket
	0x1F: "79",  // O
	0x20: "85",  // U
	0x21: "219", // Left Bracket
	0x22: "73",  // I
	0x23: "80",  // P
	0x24: "13",  // Return
	0x25: "76",  // L
	0x26: "74",  // J
	0x27: "222", // Quote
	0x28: "75",  // K
	0x29: "186", // Semicolon
	0x2A: "220", // Backslash
	0x2B: "188", // Comma
	0x2C: "191", // Slash
	0x2D: "78",  // N
	0x2E: "77",  // M
	0x2F: "190", // Period
	0x30: "9",   // Tab
	0x31: "32",  // Space
	0x32: "192", // Grave
	0x33: "8",   // Delete (Backspace)
	0x35: "27",  // Escape
	0x36: "92",  // Right Command
	0x37: "91",  // Command
	0x38: "16",  // Shift
	0x39: "20",  // Caps Lock
	0x3A: "18",  // Option
	0x3B: "17",  // Control
	0x3C: "16",  // Right Shift
	0x3D: "18",  // Right Option
	0x3E: "17",  // Right Control
	0x40: "128", // F17
	0x41: "110", // Keypad Decimal
	0x43: "106", // Keypad Multiply
	0x45: "107", // Keypad Plus
	0x47: "144", // Keypad Clear
	0x4B: "111", // Keypad Divide
	0x4C: "13",  // Keypad Enter
	0x4E: "109", // Keypad Minus
	0x4F: "129", // F18
	0x50: "130", // F19
	0x51: "187", // Keypad Equals
	0x52: "96",  // Keypad 0
	0x53: "97",  // Keypad 1
	0x54: "98",  // Keypad 2
	0x55: "99",  // Keypad 3
	0x56: "100", // Keypad 4
	0x57: "101", // Keypad 5
	0x58: "102", // Keypad 6
	0x59: "103", // Keypad 7
	0x5A: "131", // F20
	0x5B: "104", // Keypad 8
	0x5C: "105", // Keypad 9
	0x60: "116", // F5
	0x61: "117", // F6
	0x62: "118", // F7
	0x63: "114", // F3
	0x64: "119", // F8
	0x65: "120", // F9
	0x67: "122", // F11
	0x69: "124", // F13
	0x6A: "127", // F16
	0x6B: "125", // F14
	0x6D: "121", // F10
	0x6F: "123", // F12
	0x71: "126", // F15
	0x72: "45",  // Help / Insert
	0x73: "36",  // Home
	0x74: "33",  // Page Up
	0x75: "46",  // Forward Delete
	0x76: "115", // F4
	0x77: "35",  // End
	0x78: "113", // F2
	0x79: "34",  // Page Down
	0x7A: "112", // F1
	0x7B: "37",  // Left Arrow
	0x7C: "39",  // Right Arrow
	0x7D: "40",  // Down Arrow
	0x7E: "38",  // Up Arrow
}

func darwinKeycodeToKey(code uint32) string {
	return darwinKeycodeMap[code]
}

// darwinMouseButton maps a macOS mouse button number to a soundpack button name.
func darwinMouseButton(button uint32) string {
	switch button {
	case 0:
		return "mouse_left"
	case 1:
		return "mouse_right"
	case 2:
		return "mouse_middle"
	case 3, 4:
		return "mouse_left"
	}
	return ""
}
