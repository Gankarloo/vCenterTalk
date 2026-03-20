package config

import (
	"testing"
)

func TestResolveConfig_FlagOverridesEnv(t *testing.T) {
	flags := Flags{
		URL:      "https://flag-vcenter.example.com",
		Username: "flaguser",
		Password: "flagpass",
		VM:       "TestVM",
		Message:  "hello",
	}
	envVars := EnvVars{
		URL:      "https://env-vcenter.example.com",
		Username: "envuser",
		Password: "envpass",
	}

	cfg, err := ResolveConfig(flags, envVars)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.URL != "https://flag-vcenter.example.com" {
		t.Errorf("URL = %q, want flag value", cfg.URL)
	}
	if cfg.Username != "flaguser" {
		t.Errorf("Username = %q, want flaguser", cfg.Username)
	}
	if cfg.Password != "flagpass" {
		t.Errorf("Password = %q, want flagpass", cfg.Password)
	}
}

func TestResolveConfig_FallbackToEnv(t *testing.T) {
	flags := Flags{
		VM:      "TestVM",
		Message: "hello",
	}
	envVars := EnvVars{
		URL:      "https://env-vcenter.example.com",
		Username: "envuser",
		Password: "envpass",
	}

	cfg, err := ResolveConfig(flags, envVars)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.URL != "https://env-vcenter.example.com" {
		t.Errorf("URL = %q, want env value", cfg.URL)
	}
	if cfg.Username != "envuser" {
		t.Errorf("Username = %q, want envuser", cfg.Username)
	}
	if cfg.Password != "envpass" {
		t.Errorf("Password = %q, want envpass", cfg.Password)
	}
}

func TestResolveConfig_MissingURL(t *testing.T) {
	flags := Flags{VM: "TestVM", Message: "hello", Username: "u", Password: "p"}
	envVars := EnvVars{}

	_, err := ResolveConfig(flags, envVars)
	if err == nil {
		t.Error("expected error for missing URL, got nil")
	}
}

func TestResolveConfig_MissingUsername(t *testing.T) {
	flags := Flags{VM: "TestVM", Message: "hello", URL: "https://vc.example.com", Password: "p"}
	envVars := EnvVars{}

	_, err := ResolveConfig(flags, envVars)
	if err == nil {
		t.Error("expected error for missing username, got nil")
	}
}

func TestResolveConfig_MissingPassword(t *testing.T) {
	flags := Flags{VM: "TestVM", Message: "hello", URL: "https://vc.example.com", Username: "u"}
	envVars := EnvVars{}

	_, err := ResolveConfig(flags, envVars)
	if err == nil {
		t.Error("expected error for missing password, got nil")
	}
}

func TestResolveConfig_MissingVM(t *testing.T) {
	flags := Flags{Message: "hello", URL: "https://vc.example.com", Username: "u", Password: "p"}
	envVars := EnvVars{}

	_, err := ResolveConfig(flags, envVars)
	if err == nil {
		t.Error("expected error for missing VM name, got nil")
	}
}

func TestResolveConfig_MessageProvided(t *testing.T) {
	flags := Flags{
		URL: "https://vc.example.com", Username: "u", Password: "p",
		VM: "TestVM", Message: "hello",
	}
	cfg, err := ResolveConfig(flags, EnvVars{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Message != "hello" {
		t.Errorf("Message = %q, want hello", cfg.Message)
	}
	if cfg.File != "" {
		t.Errorf("File = %q, want empty", cfg.File)
	}
}

func TestResolveConfig_FileProvided(t *testing.T) {
	flags := Flags{
		URL: "https://vc.example.com", Username: "u", Password: "p",
		VM: "TestVM", File: "test.txt",
	}
	cfg, err := ResolveConfig(flags, EnvVars{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.File != "test.txt" {
		t.Errorf("File = %q, want test.txt", cfg.File)
	}
}

func TestResolveConfig_BothMessageAndFile(t *testing.T) {
	flags := Flags{
		URL: "https://vc.example.com", Username: "u", Password: "p",
		VM: "TestVM", Message: "hello", File: "test.txt",
	}
	_, err := ResolveConfig(flags, EnvVars{})
	if err == nil {
		t.Error("expected error when both message and file provided, got nil")
	}
}

func TestResolveConfig_NeitherMessageNorFile(t *testing.T) {
	flags := Flags{
		URL: "https://vc.example.com", Username: "u", Password: "p",
		VM: "TestVM",
	}
	_, err := ResolveConfig(flags, EnvVars{})
	if err == nil {
		t.Error("expected error when neither message nor file provided, got nil")
	}
}

func TestResolveConfig_InputMode(t *testing.T) {
	base := Flags{
		URL: "https://vc.example.com", Username: "u", Password: "p",
		VM: "TestVM",
	}

	tests := []struct {
		name      string
		flags     Flags
		wantMode  string
		wantError bool
	}{
		{
			name:     "message mode",
			flags:    Flags{URL: base.URL, Username: base.Username, Password: base.Password, VM: base.VM, Message: "hello"},
			wantMode: "message",
		},
		{
			name:     "file mode",
			flags:    Flags{URL: base.URL, Username: base.Username, Password: base.Password, VM: base.VM, File: "f.txt"},
			wantMode: "file",
		},
		{
			name:     "pipe mode",
			flags:    Flags{URL: base.URL, Username: base.Username, Password: base.Password, VM: base.VM, Stdin: true},
			wantMode: "pipe",
		},
		{
			name:     "interactive mode",
			flags:    Flags{URL: base.URL, Username: base.Username, Password: base.Password, VM: base.VM, Interactive: true},
			wantMode: "interactive",
		},
		{
			name:      "stdin and message conflict",
			flags:     Flags{URL: base.URL, Username: base.Username, Password: base.Password, VM: base.VM, Stdin: true, Message: "hello"},
			wantError: true,
		},
		{
			name:      "stdin and file conflict",
			flags:     Flags{URL: base.URL, Username: base.Username, Password: base.Password, VM: base.VM, Stdin: true, File: "f.txt"},
			wantError: true,
		},
		{
			name:      "stdin and interactive conflict",
			flags:     Flags{URL: base.URL, Username: base.Username, Password: base.Password, VM: base.VM, Stdin: true, Interactive: true},
			wantError: true,
		},
		{
			name:      "interactive and message conflict",
			flags:     Flags{URL: base.URL, Username: base.Username, Password: base.Password, VM: base.VM, Interactive: true, Message: "hello"},
			wantError: true,
		},
		{
			name:      "interactive and file conflict",
			flags:     Flags{URL: base.URL, Username: base.Username, Password: base.Password, VM: base.VM, Interactive: true, File: "f.txt"},
			wantError: true,
		},
		{
			name:      "no input source",
			flags:     Flags{URL: base.URL, Username: base.Username, Password: base.Password, VM: base.VM},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := ResolveConfig(tt.flags, EnvVars{})
			if tt.wantError {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if cfg.InputMode != tt.wantMode {
				t.Errorf("InputMode = %q, want %q", cfg.InputMode, tt.wantMode)
			}
		})
	}
}
