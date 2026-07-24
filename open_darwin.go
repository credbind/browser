//go:build darwin

package browser

import "context"

func openDefault(ctx context.Context, rawURL string) error {
	return start(ctx, "open", rawURL)
}
