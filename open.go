package browser

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// Open validates rawURL and starts a request to open it in a browser.
// Only absolute HTTP and HTTPS URLs with a host are accepted.
//
// If the BROWSER environment variable is set, it must contain an executable
// name or path. Otherwise, Open asks the operating system to use the user's
// default browser.
//
// A nil error means the launch request was submitted successfully to the
// operating system or a browser or launcher process was started. Open does not
// wait for or verify browser navigation.
func Open(rawURL string) error {
	return OpenContext(context.Background(), rawURL)
}

// Print validates rawURL and writes it followed by one newline. It never
// consults BROWSER or starts a launcher. Callers use this explicitly selected
// path when a user must open an authorization URL themselves.
func Print(writer io.Writer, rawURL string) error {
	if writer == nil {
		return errors.New("browser: nil print writer")
	}
	if err := validateURL(rawURL); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(writer, rawURL); err != nil {
		return fmt.Errorf("browser: print URL: %w", err)
	}
	return nil
}

// OpenContext is like Open, but accepts a context that is checked before the
// launch begins. A nil context is invalid and causes OpenContext to return an
// error.
//
// Cancelling ctx after a successful launch cannot close the browser or stop
// navigation.
func OpenContext(ctx context.Context, rawURL string) error {
	if ctx == nil {
		return errors.New("browser: nil context")
	}
	if err := validateURL(rawURL); err != nil {
		return err
	}

	if browser := strings.TrimSpace(os.Getenv("BROWSER")); browser != "" {
		if err := start(ctx, browser, rawURL); err != nil {
			return fmt.Errorf("browser: BROWSER %q: %w", browser, err)
		}
		return nil
	}

	if err := openDefault(ctx, rawURL); err != nil {
		return fmt.Errorf("browser: default browser: %w", err)
	}
	return nil
}

func validateURL(rawURL string) error {
	u, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return fmt.Errorf("browser: invalid URL %q: %w", rawURL, err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("browser: unsupported URL scheme %q", u.Scheme)
	}
	if u.Hostname() == "" {
		return fmt.Errorf("browser: URL has no host: %q", rawURL)
	}
	return nil
}

var (
	lookPath = exec.LookPath
	command  = exec.Command
)

func start(ctx context.Context, executable string, args ...string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	path, err := lookPath(executable)
	if err != nil {
		return fmt.Errorf("find executable: %w", err)
	}

	return startCommand(ctx, command(path, args...))
}

func startCommand(ctx context.Context, cmd *exec.Cmd) error {
	// LookPath or command construction may have taken long enough for the
	// context to be cancelled.
	if err := ctx.Err(); err != nil {
		return err
	}

	if err := cmd.Start(); err != nil {
		return err
	}

	// Windows has no Unix-style zombie processes, and Release closes the
	// process handle without keeping a goroutine alive until the browser exits.
	if runtime.GOOS == "windows" {
		return cmd.Process.Release()
	}

	// Reap the child when it eventually exits. Process.Release can leave a
	// finished child as a zombie on Unix-like systems.
	go func() {
		_ = cmd.Wait()
	}()
	return nil
}
