// Command open opens an HTTP or HTTPS URL in a browser.
package main

import (
	"fmt"
	"os"

	"github.com/credbind/browser-go"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "usage: go run ./example/open <url>\n")
		os.Exit(2)
	}

	if err := browser.Open(os.Args[1]); err != nil {
		fmt.Fprintf(os.Stderr, "open URL: %v\n", err)
		os.Exit(1)
	}
}
