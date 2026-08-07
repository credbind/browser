// Package browser opens HTTP and HTTPS URLs in a user's browser.
//
// By default, Open asks the operating system to use its configured default
// browser. If BROWSER is set, its value is used as an executable name or path
// and the URL is passed to that executable as a single argument.
//
// The package starts a launch request and returns without waiting for browser
// navigation. A nil error does not confirm that the browser displayed the URL.
// Print is the explicitly selected, launch-free path for showing a validated
// URL to a user.
package browser
