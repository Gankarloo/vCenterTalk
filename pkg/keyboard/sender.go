package keyboard

import (
	"context"

	"github.com/vmware/govmomi/vim25/types"
)

// KeyboardSender is the interface for sending USB scan codes to a VM.
type KeyboardSender interface {
	PutUsbScanCodes(ctx context.Context, spec types.UsbScanCodeSpec) (int32, error)
}

// StringToScanCodes converts a string to a slice of UsbScanCodeSpecKeyEvent.
func StringToScanCodes(text string) ([]types.UsbScanCodeSpecKeyEvent, error) {
	var events []types.UsbScanCodeSpecKeyEvent
	for _, r := range text {
		event, err := CharToScanCode(r)
		if err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, nil
}

// SendString converts text to USB scan codes and sends them to the VM.
func SendString(ctx context.Context, vm KeyboardSender, text string) error {
	events, err := StringToScanCodes(text)
	if err != nil {
		return err
	}

	spec := types.UsbScanCodeSpec{
		KeyEvents: events,
	}

	_, err = vm.PutUsbScanCodes(ctx, spec)
	return err
}
