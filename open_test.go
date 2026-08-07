package browser

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestValidateURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		url     string
		wantErr string
	}{
		{name: "HTTPS", url: "https://example.com/callback?code=a%26b#fragment"},
		{name: "HTTP localhost", url: "http://localhost:8080"},
		{name: "IPv6", url: "http://[::1]:8080/login"},
		{name: "empty", wantErr: "invalid URL"},
		{name: "relative", url: "/login", wantErr: "unsupported URL scheme"},
		{name: "no host", url: "https:path", wantErr: "no host"},
		{name: "file", url: "file:///tmp/example", wantErr: "unsupported URL scheme"},
		{name: "javascript", url: "javascript:alert(1)", wantErr: "unsupported URL scheme"},
		{name: "control character", url: "https://example.com/\ncommand", wantErr: "invalid URL"},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			err := validateURL(test.url)
			if test.wantErr == "" {
				if err != nil {
					t.Fatalf("validateURL() error = %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), test.wantErr) {
				t.Fatalf("validateURL() error = %v, want substring %q", err, test.wantErr)
			}
		})
	}
}

func TestOpenUsesBrowserOverride(t *testing.T) {
	t.Setenv("BROWSER", "test-browser")

	oldLookPath := lookPath
	oldCommand := command
	t.Cleanup(func() {
		lookPath = oldLookPath
		command = oldCommand
	})

	var gotExecutable string
	var gotArgs []string
	lookPath = func(file string) (string, error) {
		if file != "test-browser" {
			t.Fatalf("LookPath() file = %q", file)
		}
		return "/test/browser", nil
	}
	command = func(executable string, args ...string) *exec.Cmd {
		gotExecutable = executable
		gotArgs = append([]string(nil), args...)
		return exec.Command(os.Args[0], "-test.run=TestBrowserHelperProcess", "--")
	}

	const rawURL = "https://example.com/login?a=1&b=two"
	if err := Open(rawURL); err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	if gotExecutable != "/test/browser" {
		t.Errorf("executable = %q", gotExecutable)
	}
	if len(gotArgs) != 1 || gotArgs[0] != rawURL {
		t.Errorf("arguments = %#v, want URL as one argument", gotArgs)
	}
}

func TestPrintWritesValidatedURLWithoutLaunching(t *testing.T) {
	t.Setenv("BROWSER", "must-not-launch")

	oldLookPath := lookPath
	t.Cleanup(func() { lookPath = oldLookPath })
	lookPath = func(string) (string, error) {
		t.Fatal("Print consulted BROWSER")
		return "", nil
	}

	const rawURL = "https://example.com/login?state=a%26b#fragment"
	var output bytes.Buffer
	if err := Print(&output, rawURL); err != nil {
		t.Fatalf("Print() error = %v", err)
	}
	if got, want := output.String(), rawURL+"\n"; got != want {
		t.Fatalf("Print() output = %q, want %q", got, want)
	}
}

func TestPrintRejectsInvalidInput(t *testing.T) {
	var output bytes.Buffer
	if err := Print(&output, "file:///etc/passwd"); err == nil {
		t.Fatal("Print() error = nil")
	}
	if output.Len() != 0 {
		t.Fatalf("Print() wrote %q for invalid input", output.String())
	}
	if err := Print(nil, "https://example.com"); err == nil {
		t.Fatal("Print(nil) error = nil")
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestPrintReportsWriterFailure(t *testing.T) {
	err := Print(failingWriter{}, "https://example.com")
	if err == nil || !strings.Contains(err.Error(), "print URL") {
		t.Fatalf("Print() error = %v", err)
	}
}

func TestOpenRejectsURLBeforeBrowserLaunch(t *testing.T) {
	t.Setenv("BROWSER", "test-browser")

	oldLookPath := lookPath
	t.Cleanup(func() { lookPath = oldLookPath })
	lookPath = func(string) (string, error) {
		t.Fatal("LookPath called for an invalid URL")
		return "", nil
	}

	if err := Open("file:///etc/passwd"); err == nil {
		t.Fatal("Open() error = nil")
	}
}

func TestOpenReportsInvalidBrowserOverride(t *testing.T) {
	t.Setenv("BROWSER", "missing-browser")

	oldLookPath := lookPath
	t.Cleanup(func() { lookPath = oldLookPath })
	lookPath = func(string) (string, error) {
		return "", exec.ErrNotFound
	}

	err := Open("https://example.com")
	if err == nil || !strings.Contains(err.Error(), `BROWSER "missing-browser"`) {
		t.Fatalf("Open() error = %v", err)
	}
}

func TestOpenContextRejectsNilContext(t *testing.T) {
	t.Setenv("BROWSER", "test-browser")
	if err := OpenContext(nil, "https://example.com"); err == nil {
		t.Fatal("OpenContext() error = nil")
	}
}

func TestOpenContextHonorsCancellationBeforeLaunch(t *testing.T) {
	t.Setenv("BROWSER", "test-browser")

	oldLookPath := lookPath
	t.Cleanup(func() { lookPath = oldLookPath })
	lookPath = func(string) (string, error) {
		t.Fatal("LookPath called after context cancellation")
		return "", nil
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := OpenContext(ctx, "https://example.com"); !errors.Is(err, context.Canceled) {
		t.Fatalf("OpenContext() error = %v, want context.Canceled", err)
	}
}

func TestStartReturnsWithoutWaiting(t *testing.T) {
	oldLookPath := lookPath
	oldCommand := command
	t.Cleanup(func() {
		lookPath = oldLookPath
		command = oldCommand
	})

	marker := filepath.Join(t.TempDir(), "finished")
	lookPath = func(string) (string, error) { return os.Args[0], nil }
	command = launchHelperCommand(marker)

	ctx, cancel := context.WithCancel(context.Background())
	started := time.Now()
	if err := start(ctx, "test-browser"); err != nil {
		t.Fatalf("start() error = %v", err)
	}
	if elapsed := time.Since(started); elapsed >= time.Second {
		t.Fatalf("start() took %v; it appears to have waited for the browser", elapsed)
	}

	// Once start reports a successful handoff, cancellation must no longer
	// affect the browser process.
	cancel()

	deadline := time.Now().Add(2 * time.Second)
	for {
		if _, err := os.Stat(marker); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("browser was killed when its context was cancelled after handoff")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestStartReportsProcessStartFailure(t *testing.T) {
	oldLookPath := lookPath
	oldCommand := command
	t.Cleanup(func() {
		lookPath = oldLookPath
		command = oldCommand
	})

	lookPath = func(string) (string, error) { return os.Args[0], nil }
	command = func(string, ...string) *exec.Cmd {
		return exec.Command(filepath.Join(t.TempDir(), "missing"))
	}

	err := start(context.Background(), "test-browser")
	if err == nil {
		t.Fatal("start() error = nil")
	}
}

func launchHelperCommand(marker string) func(string, ...string) *exec.Cmd {
	return func(string, ...string) *exec.Cmd {
		cmd := exec.Command(os.Args[0], "-test.run=^TestLaunchHelperProcess$")
		cmd.Env = append(os.Environ(),
			"GO_WANT_LAUNCH_HELPER=1",
			"GO_LAUNCH_HELPER_MARKER="+marker,
		)
		return cmd
	}
}

func TestLaunchHelperProcess(t *testing.T) {
	if os.Getenv("GO_WANT_LAUNCH_HELPER") != "1" {
		return
	}

	time.Sleep(1200 * time.Millisecond)
	if err := os.WriteFile(os.Getenv("GO_LAUNCH_HELPER_MARKER"), nil, 0o600); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	os.Exit(0)
}

func TestBrowserHelperProcess(t *testing.T) {}
