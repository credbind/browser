//go:build darwin

package browser

import (
	"context"
	"os"
	"os/exec"
	"reflect"
	"testing"
)

func TestOpenDefaultUsesOpen(t *testing.T) {
	oldLookPath := lookPath
	oldCommand := command
	t.Cleanup(func() {
		lookPath = oldLookPath
		command = oldCommand
	})
	lookPath = func(name string) (string, error) {
		if name != "open" {
			t.Fatalf("LookPath() name = %q", name)
		}
		return "/usr/bin/open", nil
	}
	var arguments []string
	command = func(_ string, args ...string) *exec.Cmd {
		arguments = append([]string(nil), args...)
		return exec.Command(os.Args[0], "-test.run=^TestBrowserHelperProcess$")
	}
	const rawURL = "https://example.com/login?a=1&b=2"
	if err := openDefault(context.Background(), rawURL); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(arguments, []string{rawURL}) {
		t.Fatalf("open arguments = %#v", arguments)
	}
}
