//go:build windows

package browser

import (
	"context"
	"errors"
	"testing"
)

func TestOpenDefaultUsesShellExecute(t *testing.T) {
	oldShellExecuteURL := shellExecuteURL
	t.Cleanup(func() { shellExecuteURL = oldShellExecuteURL })
	var received string
	shellExecuteURL = func(rawURL string) error {
		received = rawURL
		return nil
	}
	const rawURL = "https://example.com/login?a=1&b=2"
	if err := openDefault(context.Background(), rawURL); err != nil {
		t.Fatal(err)
	}
	if received != rawURL {
		t.Fatalf("ShellExecuteW URL = %q", received)
	}
}

func TestOpenDefaultWindowsHonorsCancellation(t *testing.T) {
	oldShellExecuteURL := shellExecuteURL
	t.Cleanup(func() { shellExecuteURL = oldShellExecuteURL })
	shellExecuteURL = func(string) error {
		t.Fatal("ShellExecuteW called after cancellation")
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := openDefault(ctx, "https://example.com"); !errors.Is(err, context.Canceled) {
		t.Fatalf("openDefault() error = %v", err)
	}
}
