//go:build aix || dragonfly || freebsd || linux || netbsd || openbsd || solaris

package browser

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"testing"
	"unicode/utf16"
)

func TestOpenDefaultUsesXDGOpen(t *testing.T) {
	t.Setenv("WSL_INTEROP", "")
	t.Setenv("WSL_DISTRO_NAME", "")
	restoreLaunchHooks(t)
	var executable string
	var arguments []string
	lookPath = func(name string) (string, error) { return "/launcher/" + name, nil }
	command = func(name string, args ...string) *exec.Cmd {
		executable = name
		arguments = append([]string(nil), args...)
		return exec.Command(os.Args[0], "-test.run=^TestBrowserHelperProcess$")
	}
	const rawURL = "https://example.com/login?a=1&b=2"
	if err := openDefault(context.Background(), rawURL); err != nil {
		t.Fatal(err)
	}
	if executable != "/launcher/xdg-open" || !reflect.DeepEqual(arguments, []string{rawURL}) {
		t.Fatalf("launcher = %q %#v", executable, arguments)
	}
}

func TestOpenDefaultFallsBackToGIO(t *testing.T) {
	t.Setenv("WSL_INTEROP", "")
	t.Setenv("WSL_DISTRO_NAME", "")
	restoreLaunchHooks(t)
	lookPath = func(name string) (string, error) {
		if name == "xdg-open" {
			return "", exec.ErrNotFound
		}
		return "/launcher/gio", nil
	}
	var arguments []string
	command = func(_ string, args ...string) *exec.Cmd {
		arguments = append([]string(nil), args...)
		return exec.Command(os.Args[0], "-test.run=^TestBrowserHelperProcess$")
	}
	if err := openDefault(context.Background(), "https://example.com"); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(arguments, []string{"open", "https://example.com"}) {
		t.Fatalf("gio arguments = %#v", arguments)
	}
}

func TestOpenDefaultReportsLauncherFailures(t *testing.T) {
	t.Setenv("WSL_INTEROP", "")
	t.Setenv("WSL_DISTRO_NAME", "")
	restoreLaunchHooks(t)
	lookPath = func(string) (string, error) { return "", exec.ErrNotFound }
	err := openDefault(context.Background(), "https://example.com")
	if err == nil || !strings.Contains(err.Error(), "xdg-open") || !strings.Contains(err.Error(), "gio") {
		t.Fatalf("openDefault() error = %v", err)
	}
}

func TestOpenDefaultFromWSLUsesPowerShellEnvironment(t *testing.T) {
	t.Setenv("WSL_INTEROP", "1")
	t.Setenv("WSLENV", "EXISTING/u")
	restoreLaunchHooks(t)
	lookPath = func(name string) (string, error) {
		if name != "powershell.exe" {
			t.Fatalf("LookPath() name = %q", name)
		}
		return "/mnt/c/Windows/System32/WindowsPowerShell/v1.0/powershell.exe", nil
	}
	var launched *exec.Cmd
	command = func(_ string, _ ...string) *exec.Cmd {
		launched = exec.Command(os.Args[0], "-test.run=^TestBrowserHelperProcess$")
		return launched
	}
	const rawURL = "https://example.com/login?state=a&code=b"
	if err := openDefault(context.Background(), rawURL); err != nil {
		t.Fatal(err)
	}
	if environmentValue(launched.Env, "GO_OPEN_BROWSER_URL") != rawURL {
		t.Fatal("WSL URL environment was not preserved exactly")
	}
	if got := environmentValue(launched.Env, "WSLENV"); got != "EXISTING/u:GO_OPEN_BROWSER_URL/w" {
		t.Fatalf("WSLENV = %q", got)
	}
}

func TestEncodePowerShell(t *testing.T) {
	const script = `Start-Process "$Env:GO_OPEN_BROWSER_URL"`
	data, err := base64.StdEncoding.DecodeString(encodePowerShell(script))
	if err != nil {
		t.Fatal(err)
	}
	units := make([]uint16, len(data)/2)
	for index := range units {
		units[index] = binary.LittleEndian.Uint16(data[index*2:])
	}
	if got := string(utf16.Decode(units)); got != script {
		t.Fatalf("decoded script = %q", got)
	}
}

func restoreLaunchHooks(t *testing.T) {
	t.Helper()
	oldLookPath := lookPath
	oldCommand := command
	t.Cleanup(func() {
		lookPath = oldLookPath
		command = oldCommand
	})
}

func environmentValue(environment []string, name string) string {
	prefix := name + "="
	for _, entry := range environment {
		if strings.HasPrefix(entry, prefix) {
			return strings.TrimPrefix(entry, prefix)
		}
	}
	return ""
}
