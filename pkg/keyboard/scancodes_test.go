package keyboard

import (
	"testing"

	"github.com/vmware/govmomi/vim25/types"
)

func boolPtr(b bool) *bool {
	return &b
}

func TestCharToScanCode_LowercaseLetters(t *testing.T) {
	tests := []struct {
		char     rune
		wantCode int32
	}{
		{'a', 0x04},
		{'b', 0x05},
		{'c', 0x06},
		{'z', 0x1d},
	}
	for _, tt := range tests {
		t.Run(string(tt.char), func(t *testing.T) {
			got, err := CharToScanCode(tt.char)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			wantHidCode := int32(tt.wantCode<<16 | 7)
			if got.UsbHidCode != wantHidCode {
				t.Errorf("CharToScanCode(%q) UsbHidCode = %#x, want %#x", tt.char, got.UsbHidCode, wantHidCode)
			}
			if got.Modifiers != nil && got.Modifiers.LeftShift != nil && *got.Modifiers.LeftShift {
				t.Errorf("CharToScanCode(%q) should not have shift modifier", tt.char)
			}
		})
	}
}

func TestCharToScanCode_UppercaseLetters(t *testing.T) {
	tests := []struct {
		char     rune
		wantCode int32 // HID usage ID (same as lowercase)
	}{
		{'A', 0x04},
		{'B', 0x05},
		{'Z', 0x1d},
	}
	for _, tt := range tests {
		t.Run(string(tt.char), func(t *testing.T) {
			got, err := CharToScanCode(tt.char)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			wantHidCode := int32(tt.wantCode<<16 | 7)
			if got.UsbHidCode != wantHidCode {
				t.Errorf("CharToScanCode(%q) UsbHidCode = %#x, want %#x", tt.char, got.UsbHidCode, wantHidCode)
			}
			if got.Modifiers == nil || got.Modifiers.LeftShift == nil || !*got.Modifiers.LeftShift {
				t.Errorf("CharToScanCode(%q) should have LeftShift modifier set", tt.char)
			}
		})
	}
}

func TestCharToScanCode_Digits(t *testing.T) {
	tests := []struct {
		char     rune
		wantCode int32
	}{
		{'1', 0x1e},
		{'2', 0x1f},
		{'3', 0x20},
		{'9', 0x26},
		{'0', 0x27},
	}
	for _, tt := range tests {
		t.Run(string(tt.char), func(t *testing.T) {
			got, err := CharToScanCode(tt.char)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			wantHidCode := int32(tt.wantCode<<16 | 7)
			if got.UsbHidCode != wantHidCode {
				t.Errorf("CharToScanCode(%q) UsbHidCode = %#x, want %#x", tt.char, got.UsbHidCode, wantHidCode)
			}
		})
	}
}

func TestCharToScanCode_SpecialChars(t *testing.T) {
	tests := []struct {
		name      string
		char      rune
		wantCode  int32
		wantShift bool
	}{
		{"space", ' ', 0x2c, false},
		{"newline", '\n', 0x28, false},
		{"tab", '\t', 0x2b, false},
		{"exclamation", '!', 0x1e, true}, // shift + 1
		{"at", '@', 0x1f, true},          // shift + 2
		{"hash", '#', 0x20, true},        // shift + 3
		{"dollar", '$', 0x21, true},      // shift + 4
		{"percent", '%', 0x22, true},     // shift + 5
		{"caret", '^', 0x23, true},       // shift + 6
		{"ampersand", '&', 0x24, true},   // shift + 7
		{"asterisk", '*', 0x25, true},    // shift + 8
		{"leftparen", '(', 0x26, true},   // shift + 9
		{"rightparen", ')', 0x27, true},  // shift + 0
		{"minus", '-', 0x2d, false},
		{"underscore", '_', 0x2d, true},
		{"equals", '=', 0x2e, false},
		{"plus", '+', 0x2e, true},
		{"leftbracket", '[', 0x2f, false},
		{"rightbracket", ']', 0x30, false},
		{"leftbrace", '{', 0x2f, true},
		{"rightbrace", '}', 0x30, true},
		{"backslash", '\\', 0x31, false},
		{"pipe", '|', 0x31, true},
		{"semicolon", ';', 0x33, false},
		{"colon", ':', 0x33, true},
		{"singlequote", '\'', 0x34, false},
		{"doublequote", '"', 0x34, true},
		{"backtick", '`', 0x35, false},
		{"tilde", '~', 0x35, true},
		{"comma", ',', 0x36, false},
		{"lessthan", '<', 0x36, true},
		{"period", '.', 0x37, false},
		{"greaterthan", '>', 0x37, true},
		{"slash", '/', 0x38, false},
		{"question", '?', 0x38, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CharToScanCode(tt.char)
			if err != nil {
				t.Fatalf("unexpected error for %q: %v", tt.char, err)
			}
			wantHidCode := int32(tt.wantCode<<16 | 7)
			if got.UsbHidCode != wantHidCode {
				t.Errorf("CharToScanCode(%q) UsbHidCode = %#x, want %#x", tt.char, got.UsbHidCode, wantHidCode)
			}
			hasShift := got.Modifiers != nil && got.Modifiers.LeftShift != nil && *got.Modifiers.LeftShift
			if hasShift != tt.wantShift {
				t.Errorf("CharToScanCode(%q) shift = %v, want %v", tt.char, hasShift, tt.wantShift)
			}
		})
	}
}

func TestCharToScanCode_UnsupportedChar(t *testing.T) {
	_, err := CharToScanCode('€')
	if err == nil {
		t.Error("expected error for unsupported character '€', got nil")
	}
}

// Verify return type is correct
func TestCharToScanCode_ReturnsCorrectType(t *testing.T) {
	got, err := CharToScanCode('a')
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	_ = types.UsbScanCodeSpecKeyEvent(got) // compile-time type check
}
