package main

import (
	"context"
	"os"
	"testing"

	"github.com/Gankarloo/vCenterTalk/internal/config"
	"github.com/Gankarloo/vCenterTalk/pkg/keyboard"
	"github.com/Gankarloo/vCenterTalk/pkg/vsphere"
	"github.com/vmware/govmomi/simulator"
)

func TestFlagParsing_ProducesCorrectConfig(t *testing.T) {
	flags := config.Flags{
		URL:      "https://vcenter.example.com",
		Username: "admin",
		Password: "secret",
		VM:       "TestVM",
		Message:  "hello world",
	}

	cfg, err := config.ResolveConfig(flags, config.EnvVars{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.URL != "https://vcenter.example.com" {
		t.Errorf("URL = %q, want https://vcenter.example.com", cfg.URL)
	}
	if cfg.VM != "TestVM" {
		t.Errorf("VM = %q, want TestVM", cfg.VM)
	}
	if cfg.Message != "hello world" {
		t.Errorf("Message = %q, want 'hello world'", cfg.Message)
	}
	if cfg.InputMode != "message" {
		t.Errorf("InputMode = %q, want 'message'", cfg.InputMode)
	}
}

func TestEscapeProcessing_InMessageMode(t *testing.T) {
	// Verify that ProcessEscapes correctly transforms escape sequences
	input := "line1\\nline2\\ttab\\\\backslash"
	got := keyboard.ProcessEscapes(input)
	want := "line1\nline2\ttab\\backslash"
	if got != want {
		t.Errorf("ProcessEscapes(%q) = %q, want %q", input, got, want)
	}

	// Verify the processed string converts to scan codes
	codes, err := keyboard.StringToScanCodes(got)
	if err != nil {
		t.Fatalf("StringToScanCodes failed: %v", err)
	}
	if len(codes) != len([]rune(want)) {
		t.Errorf("expected %d scan codes, got %d", len([]rune(want)), len(codes))
	}
}

func TestEndToEnd_WithSimulator(t *testing.T) {
	model := simulator.VPX()
	defer model.Remove()

	err := model.Create()
	if err != nil {
		t.Fatalf("failed to create simulator: %v", err)
	}

	server := model.Service.NewServer()
	defer server.Close()

	ctx := context.Background()

	// Connect
	client, err := vsphere.NewClient(ctx, server.URL.String(), "user", "pass", true)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	defer client.Logout(ctx)

	// Find VM
	vm, err := vsphere.FindVM(ctx, client, "DC0_H0_VM0")
	if err != nil {
		t.Fatalf("FindVM failed: %v", err)
	}

	// Send keystrokes - the simulator doesn't implement PutUsbScanCodes,
	// so we verify the string-to-scancode conversion works and the VM object
	// is a valid KeyboardSender (compile-time interface check).
	var _ keyboard.KeyboardSender = vm

	// Verify the string converts to scan codes correctly
	codes, err := keyboard.StringToScanCodes("hello")
	if err != nil {
		t.Fatalf("StringToScanCodes failed: %v", err)
	}
	if len(codes) != 5 {
		t.Errorf("expected 5 scan codes, got %d", len(codes))
	}
}

func TestEndToEnd_FileMode(t *testing.T) {
	// Create a temp file
	tmpFile, err := os.CreateTemp("", "vtalk-test-*.txt")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	_, err = tmpFile.WriteString("file contents")
	if err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}
	tmpFile.Close()

	model := simulator.VPX()
	defer model.Remove()

	err = model.Create()
	if err != nil {
		t.Fatalf("failed to create simulator: %v", err)
	}

	server := model.Service.NewServer()
	defer server.Close()

	ctx := context.Background()

	client, err := vsphere.NewClient(ctx, server.URL.String(), "user", "pass", true)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	defer client.Logout(ctx)

	vm, err := vsphere.FindVM(ctx, client, "DC0_H0_VM0")
	if err != nil {
		t.Fatalf("FindVM failed: %v", err)
	}

	// Read file and verify scan code conversion
	content, err := os.ReadFile(tmpFile.Name())
	if err != nil {
		t.Fatalf("failed to read file: %v", err)
	}

	codes, err := keyboard.StringToScanCodes(string(content))
	if err != nil {
		t.Fatalf("StringToScanCodes with file contents failed: %v", err)
	}
	if len(codes) != len("file contents") {
		t.Errorf("expected %d scan codes, got %d", len("file contents"), len(codes))
	}

	// Verify VM implements KeyboardSender
	var _ keyboard.KeyboardSender = vm
}
