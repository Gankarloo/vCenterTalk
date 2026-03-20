package keyboard

import (
	"context"
	"fmt"
	"testing"

	"github.com/vmware/govmomi/vim25/types"
)

func TestStringToScanCodes_EmptyString(t *testing.T) {
	codes, err := StringToScanCodes("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(codes) != 0 {
		t.Errorf("expected empty slice, got %d elements", len(codes))
	}
}

func TestStringToScanCodes_SimpleString(t *testing.T) {
	codes, err := StringToScanCodes("ab")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(codes) != 2 {
		t.Fatalf("expected 2 events, got %d", len(codes))
	}

	// 'a' -> HID 0x04
	wantA := int32(0x04<<16 | 7)
	if codes[0].UsbHidCode != wantA {
		t.Errorf("codes[0].UsbHidCode = %#x, want %#x", codes[0].UsbHidCode, wantA)
	}

	// 'b' -> HID 0x05
	wantB := int32(0x05<<16 | 7)
	if codes[1].UsbHidCode != wantB {
		t.Errorf("codes[1].UsbHidCode = %#x, want %#x", codes[1].UsbHidCode, wantB)
	}
}

func TestStringToScanCodes_WithNewlines(t *testing.T) {
	codes, err := StringToScanCodes("a\nb")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(codes) != 3 {
		t.Fatalf("expected 3 events, got %d", len(codes))
	}

	// Middle event should be Enter (HID 0x28)
	wantEnter := int32(0x28<<16 | 7)
	if codes[1].UsbHidCode != wantEnter {
		t.Errorf("codes[1].UsbHidCode = %#x, want %#x (Enter)", codes[1].UsbHidCode, wantEnter)
	}
}

func TestStringToScanCodes_UnsupportedChar(t *testing.T) {
	_, err := StringToScanCodes("hello€world")
	if err == nil {
		t.Error("expected error for unsupported character, got nil")
	}
}

// mockVM implements the KeyboardSender interface for testing
type mockVM struct {
	lastSpec  types.UsbScanCodeSpec
	callCount int
	err       error
}

func (m *mockVM) PutUsbScanCodes(ctx context.Context, spec types.UsbScanCodeSpec) (int32, error) {
	m.lastSpec = spec
	m.callCount++
	if m.err != nil {
		return 0, m.err
	}
	return int32(len(spec.KeyEvents)), nil
}

func TestSendString_CallsPutUsbScanCodes(t *testing.T) {
	mock := &mockVM{}
	err := SendString(context.Background(), mock, "hi")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.callCount != 1 {
		t.Errorf("expected 1 call to PutUsbScanCodes, got %d", mock.callCount)
	}
	if len(mock.lastSpec.KeyEvents) != 2 {
		t.Errorf("expected 2 key events, got %d", len(mock.lastSpec.KeyEvents))
	}
}

func TestSendString_EmptyString(t *testing.T) {
	mock := &mockVM{}
	err := SendString(context.Background(), mock, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Should still call PutUsbScanCodes with empty events
	if mock.callCount != 1 {
		t.Errorf("expected 1 call, got %d", mock.callCount)
	}
}

func TestSendString_PropagatesVMError(t *testing.T) {
	mock := &mockVM{err: fmt.Errorf("vm connection failed")}
	err := SendString(context.Background(), mock, "test")
	if err == nil {
		t.Error("expected error to be propagated, got nil")
	}
}

func TestSendString_ReturnsErrorForUnsupportedChar(t *testing.T) {
	mock := &mockVM{}
	err := SendString(context.Background(), mock, "hello€")
	if err == nil {
		t.Error("expected error for unsupported character, got nil")
	}
	if mock.callCount != 0 {
		t.Errorf("PutUsbScanCodes should not be called on conversion error, got %d calls", mock.callCount)
	}
}
