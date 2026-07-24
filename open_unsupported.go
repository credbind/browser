//go:build !aix && !darwin && !dragonfly && !freebsd && !linux && !netbsd && !openbsd && !solaris && !windows

package browser

import (
	"context"
	"fmt"
	"runtime"
)

func openDefault(context.Context, string) error {
	return fmt.Errorf("unsupported operating system %q", runtime.GOOS)
}
