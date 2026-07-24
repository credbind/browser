//go:build aix || dragonfly || freebsd || linux || netbsd || openbsd || solaris

package browser

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"strings"
	"unicode/utf16"
)

func openDefault(ctx context.Context, rawURL string) error {
	var launchErrors []error
	if isWSL() {
		if err := openFromWSL(ctx, rawURL); err == nil {
			return nil
		} else {
			launchErrors = append(launchErrors, fmt.Errorf("powershell.exe: %w", err))
		}
		// A WSL distribution can also have a Linux desktop. Fall through to
		// the normal launchers if Windows interoperability is unavailable.
	}

	for _, candidate := range []struct {
		name string
		args []string
	}{
		{name: "xdg-open", args: []string{rawURL}},
		{name: "gio", args: []string{"open", rawURL}},
	} {
		if err := start(ctx, candidate.name, candidate.args...); err != nil {
			launchErrors = append(launchErrors, fmt.Errorf("%s: %w", candidate.name, err))
			continue
		}
		return nil
	}

	return errors.Join(launchErrors...)
}

func openFromWSL(ctx context.Context, rawURL string) error {
	const environmentVariable = "GO_OPEN_BROWSER_URL"
	const script = `Start-Process "$Env:` + environmentVariable + `"`

	encodedScript := encodePowerShell(script)
	path, err := lookPath("powershell.exe")
	if err != nil {
		return err
	}

	cmd := command(path, "-NoProfile", "-NonInteractive", "-EncodedCommand", encodedScript)
	wslenv := os.Getenv("WSLENV")
	if wslenv != "" {
		wslenv += ":"
	}
	cmd.Env = replaceEnvironment(
		os.Environ(),
		environmentVariable, rawURL,
		"WSLENV", wslenv+environmentVariable+"/w",
	)

	return startCommand(ctx, cmd)
}

func replaceEnvironment(environment []string, replacements ...string) []string {
	replaced := make(map[string]string, len(replacements)/2)
	for i := 0; i < len(replacements); i += 2 {
		replaced[replacements[i]] = replacements[i+1]
	}

	result := make([]string, 0, len(environment)+len(replaced))
	for _, entry := range environment {
		name, _, found := strings.Cut(entry, "=")
		if _, ok := replaced[name]; found && ok {
			continue
		}
		result = append(result, entry)
	}
	for name, value := range replaced {
		result = append(result, name+"="+value)
	}
	return result
}

func encodePowerShell(script string) string {
	encoded := utf16.Encode([]rune(script))
	data := make([]byte, len(encoded)*2)
	for i, value := range encoded {
		binary.LittleEndian.PutUint16(data[i*2:], value)
	}
	return base64.StdEncoding.EncodeToString(data)
}

func isWSL() bool {
	if os.Getenv("WSL_INTEROP") != "" || os.Getenv("WSL_DISTRO_NAME") != "" {
		return true
	}

	data, err := os.ReadFile("/proc/sys/kernel/osrelease")
	if err != nil {
		return false
	}
	release := strings.ToLower(string(data))
	return strings.Contains(release, "microsoft") || strings.Contains(release, "wsl")
}
