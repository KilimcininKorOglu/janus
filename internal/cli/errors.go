// Package cli provides command-line argument parsing for Janus.
package cli

import "errors"

// CLI-specific errors.
var (
	// ErrListInterfaces indicates the user requested interface listing.
	ErrListInterfaces = errors.New("list interfaces requested")
)
