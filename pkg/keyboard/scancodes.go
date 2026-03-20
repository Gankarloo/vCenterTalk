package keyboard

import (
	"fmt"

	"github.com/vmware/govmomi/vim25/types"
)

type scanCodeEntry struct {
	hidCode int32
	shift   bool
}

// hidTable maps runes to their USB HID usage IDs and shift modifier state.
// Based on the USB HID Usage Tables for a US keyboard layout.
var hidTable = map[rune]scanCodeEntry{
	// Letters (lowercase)
	'a': {0x04, false}, 'b': {0x05, false}, 'c': {0x06, false}, 'd': {0x07, false},
	'e': {0x08, false}, 'f': {0x09, false}, 'g': {0x0a, false}, 'h': {0x0b, false},
	'i': {0x0c, false}, 'j': {0x0d, false}, 'k': {0x0e, false}, 'l': {0x0f, false},
	'm': {0x10, false}, 'n': {0x11, false}, 'o': {0x12, false}, 'p': {0x13, false},
	'q': {0x14, false}, 'r': {0x15, false}, 's': {0x16, false}, 't': {0x17, false},
	'u': {0x18, false}, 'v': {0x19, false}, 'w': {0x1a, false}, 'x': {0x1b, false},
	'y': {0x1c, false}, 'z': {0x1d, false},

	// Letters (uppercase) — same HID code, with shift
	'A': {0x04, true}, 'B': {0x05, true}, 'C': {0x06, true}, 'D': {0x07, true},
	'E': {0x08, true}, 'F': {0x09, true}, 'G': {0x0a, true}, 'H': {0x0b, true},
	'I': {0x0c, true}, 'J': {0x0d, true}, 'K': {0x0e, true}, 'L': {0x0f, true},
	'M': {0x10, true}, 'N': {0x11, true}, 'O': {0x12, true}, 'P': {0x13, true},
	'Q': {0x14, true}, 'R': {0x15, true}, 'S': {0x16, true}, 'T': {0x17, true},
	'U': {0x18, true}, 'V': {0x19, true}, 'W': {0x1a, true}, 'X': {0x1b, true},
	'Y': {0x1c, true}, 'Z': {0x1d, true},

	// Digits
	'1': {0x1e, false}, '2': {0x1f, false}, '3': {0x20, false}, '4': {0x21, false},
	'5': {0x22, false}, '6': {0x23, false}, '7': {0x24, false}, '8': {0x25, false},
	'9': {0x26, false}, '0': {0x27, false},

	// Shifted digits (symbols)
	'!': {0x1e, true}, '@': {0x1f, true}, '#': {0x20, true}, '$': {0x21, true},
	'%': {0x22, true}, '^': {0x23, true}, '&': {0x24, true}, '*': {0x25, true},
	'(': {0x26, true}, ')': {0x27, true},

	// Special keys
	'\n': {0x28, false}, // Enter
	'\t': {0x2b, false}, // Tab
	' ':  {0x2c, false}, // Space

	// Punctuation and symbols (unshifted)
	'-':  {0x2d, false},
	'=':  {0x2e, false},
	'[':  {0x2f, false},
	']':  {0x30, false},
	'\\': {0x31, false},
	';':  {0x33, false},
	'\'': {0x34, false},
	'`':  {0x35, false},
	',':  {0x36, false},
	'.':  {0x37, false},
	'/':  {0x38, false},

	// Punctuation and symbols (shifted)
	'_': {0x2d, true},
	'+': {0x2e, true},
	'{': {0x2f, true},
	'}': {0x30, true},
	'|': {0x31, true},
	':': {0x33, true},
	'"': {0x34, true},
	'~': {0x35, true},
	'<': {0x36, true},
	'>': {0x37, true},
	'?': {0x38, true},
}

// CharToScanCode converts a rune to a UsbScanCodeSpecKeyEvent.
// The UsbHidCode is encoded as (hidUsageID << 16 | 7) where 7 indicates
// HID usage page 0x07 (keyboard). The shift modifier is set for uppercase
// letters and shifted symbols.
func CharToScanCode(r rune) (types.UsbScanCodeSpecKeyEvent, error) {
	entry, ok := hidTable[r]
	if !ok {
		return types.UsbScanCodeSpecKeyEvent{}, fmt.Errorf("unsupported character: %q (U+%04X)", r, r)
	}

	event := types.UsbScanCodeSpecKeyEvent{
		UsbHidCode: entry.hidCode<<16 | 7,
	}

	if entry.shift {
		leftShift := true
		event.Modifiers = &types.UsbScanCodeSpecModifierType{
			LeftShift: &leftShift,
		}
	}

	return event, nil
}
