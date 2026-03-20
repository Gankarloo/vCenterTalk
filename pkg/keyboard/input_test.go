package keyboard

import (
	"errors"
	"io"
	"strings"
	"testing"
)

func TestReadInteractiveInput(t *testing.T) {
	tests := []struct {
		name    string
		reader  io.Reader
		want    string
		wantErr bool
	}{
		{
			name:   "multiline input",
			reader: strings.NewReader("hello\nworld\n"),
			want:   "hello\nworld\n",
		},
		{
			name:   "empty input",
			reader: strings.NewReader(""),
			want:   "",
		},
		{
			name:   "single line",
			reader: strings.NewReader("hello"),
			want:   "hello",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ReadInteractiveInput(tt.reader)
			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("ReadInteractiveInput() = %q, want %q", got, tt.want)
			}
		})
	}
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) {
	return 0, errors.New("read error")
}

func TestReadInteractiveInput_Error(t *testing.T) {
	_, err := ReadInteractiveInput(errReader{})
	if err == nil {
		t.Error("expected error from failing reader, got nil")
	}
}
