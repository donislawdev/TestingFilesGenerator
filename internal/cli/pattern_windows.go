//go:build windows

// Part of package cli. See cli.go.
package cli

import (
	"errors"
	"syscall"
)

// nameNotAllowed is whether Windows refused a path because a name in it holds
// a character no name may hold - * and ? among them. ERROR_INVALID_NAME, "the
// filename, directory name, or volume label syntax is incorrect", is 123. The
// standard library keeps the constant in an internal package, so the number
// is written here.
func nameNotAllowed(err error) bool {
	return errors.Is(err, syscall.Errno(123))
}
