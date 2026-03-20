package keyboard

import "testing"

func TestProcessEscapes(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"no escapes", "hello", "hello"},
		{"backslash-n to newline", "hello\\nworld", "hello\nworld"},
		{"multiple newlines", "line1\\nline2\\nline3", "line1\nline2\nline3"},
		{"backslash-t to tab", "hello\\tworld", "hello\tworld"},
		{"escaped backslash", "hello\\\\world", "hello\\world"},
		{"no escapes plain", "no escapes here", "no escapes here"},
		{"empty string", "", ""},
		{"mixed escapes", "a\\nb\\tc\\\\d", "a\nb\tc\\d"},
		{"backslash-n at start", "\\nhello", "\nhello"},
		{"backslash-n at end", "hello\\n", "hello\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ProcessEscapes(tt.input)
			if got != tt.want {
				t.Errorf("ProcessEscapes(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
