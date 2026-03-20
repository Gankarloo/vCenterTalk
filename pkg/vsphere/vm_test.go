package vsphere

import (
	"context"
	"testing"

	"github.com/vmware/govmomi/simulator"
)

func TestFindVM_ExistingVM(t *testing.T) {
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

	// VPX simulator creates VMs named like "DC0_H0_VM0"
	vm, err := FindVM(ctx, client, "DC0_H0_VM0")
	if err != nil {
		t.Fatalf("FindVM failed: %v", err)
	}
	if vm == nil {
		t.Error("expected non-nil VM")
	}
}

func TestFindVM_NonExistentVM(t *testing.T) {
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

	_, err = FindVM(ctx, client, "NonExistentVM")
	if err == nil {
		t.Error("expected error for non-existent VM, got nil")
	}
}
