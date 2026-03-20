package config

import (
	"errors"
)

// Flags holds values provided via CLI flags.
type Flags struct {
	URL         string
	Username    string
	Password    string
	VM          string
	Message     string
	File        string
	Stdin       bool
	Interactive bool
}

// EnvVars holds values read from environment variables.
type EnvVars struct {
	URL      string
	Username string
	Password string
}

// Config holds the resolved configuration for the application.
type Config struct {
	URL       string
	Username  string
	Password  string
	VM        string
	Message   string
	File      string
	InputMode string // "message", "file", "pipe", or "interactive"
}

// ResolveConfig merges CLI flags and environment variables into a Config.
// CLI flags take priority over env vars. Returns an error if required fields
// are missing or if input validation fails.
func ResolveConfig(flags Flags, envVars EnvVars) (Config, error) {
	cfg := Config{
		URL:      resolve(flags.URL, envVars.URL),
		Username: resolve(flags.Username, envVars.Username),
		Password: resolve(flags.Password, envVars.Password),
		VM:       flags.VM,
		Message:  flags.Message,
		File:     flags.File,
	}

	if cfg.URL == "" {
		return Config{}, errors.New("vCenter URL is required (use -url flag or VCENTER_URL env var)")
	}
	if cfg.Username == "" {
		return Config{}, errors.New("vCenter username is required (use -username flag or VCENTER_USERNAME env var)")
	}
	if cfg.Password == "" {
		return Config{}, errors.New("vCenter password is required (use -password flag or VCENTER_PASSWORD env var)")
	}
	if cfg.VM == "" {
		return Config{}, errors.New("VM name is required (use -vm flag)")
	}

	// Count input sources — exactly one must be set
	inputCount := 0
	if cfg.Message != "" {
		inputCount++
	}
	if cfg.File != "" {
		inputCount++
	}
	if flags.Stdin {
		inputCount++
	}
	if flags.Interactive {
		inputCount++
	}

	if inputCount > 1 {
		return Config{}, errors.New("specify only one input source: -message, -file, piped stdin, or -i")
	}
	if inputCount == 0 {
		return Config{}, errors.New("specify an input source: -message, -file, piped stdin, or -i")
	}

	switch {
	case cfg.Message != "":
		cfg.InputMode = "message"
	case cfg.File != "":
		cfg.InputMode = "file"
	case flags.Stdin:
		cfg.InputMode = "pipe"
	case flags.Interactive:
		cfg.InputMode = "interactive"
	}

	return cfg, nil
}

// resolve returns the flag value if non-empty, otherwise the env value.
func resolve(flag, env string) string {
	if flag != "" {
		return flag
	}
	return env
}
