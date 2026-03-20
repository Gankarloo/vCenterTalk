package vsphere

import (
	"context"
	"net/url"

	"github.com/vmware/govmomi"
	"github.com/vmware/govmomi/vim25/soap"
)

// NewClient creates a new govmomi client connected to the vCenter at the given URL.
// If insecure is true, TLS certificate verification is skipped.
func NewClient(ctx context.Context, rawURL, username, password string, insecure bool) (*govmomi.Client, error) {
	u, err := soap.ParseURL(rawURL)
	if err != nil {
		return nil, err
	}
	u.User = url.UserPassword(username, password)

	return govmomi.NewClient(ctx, u, insecure)
}
