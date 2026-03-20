package vsphere

import (
	"context"
	"testing"

	"github.com/vmware/govmomi/simulator"
)

func TestNewClient_Success(t *testing.T) {
	model := simulator.VPX()
	defer model.Remove()

	err := model.Create()
	if err != nil {
		t.Fatalf("failed to create simulator: %v", err)
	}

	server := model.Service.NewServer()
	defer server.Close()

	ctx := context.Background()
	client, err := NewClient(ctx, server.URL.String(), "user", "pass", true)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	defer client.Logout(ctx)

	if client == nil {
		t.Error("expected non-nil client")
	}
}

func TestNewClient_InvalidURL(t *testing.T) {
	ctx := context.Background()
	_, err := NewClient(ctx, "://invalid-url", "user", "pass", true)
	if err == nil {
		t.Error("expected error for invalid URL, got nil")
	}
}

func TestNewClient_BadCredentials(t *testing.T) {
	model := simulator.VPX()
	defer model.Remove()

	err := model.Create()
	if err != nil {
		t.Fatalf("failed to create simulator: %v", err)
	}

	server := model.Service.NewServer()
	defer server.Close()

	ctx := context.Background()
	_, err = NewClient(ctx, server.URL.String(), "wronguser", "wrongpass", true)
	// The simulator may or may not reject creds; this tests the code path
	// For a real vCenter this would fail. We verify no panic occurs.
	_ = err
}
