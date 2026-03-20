package vsphere

import (
	"context"
	"fmt"

	"github.com/vmware/govmomi"
	"github.com/vmware/govmomi/find"
	"github.com/vmware/govmomi/object"
)

// FindVM looks up a virtual machine by name using the govmomi Finder.
func FindVM(ctx context.Context, client *govmomi.Client, name string) (*object.VirtualMachine, error) {
	finder := find.NewFinder(client.Client, true)

	// Set the default datacenter so paths resolve correctly
	dc, err := finder.DefaultDatacenter(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to find default datacenter: %w", err)
	}
	finder.SetDatacenter(dc)

	vm, err := finder.VirtualMachine(ctx, name)
	if err != nil {
		return nil, fmt.Errorf("failed to find VM %q: %w", name, err)
	}

	return vm, nil
}
