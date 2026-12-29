//go:build !windows

package core

import (
	"errors"
	"io/fs"
)

// Removable asks whether the system would let this file be deleted now. Outside
// Windows a file that is open can be deleted, and what decides is the folder it
// is in, where a run has just put a file of its own.
func Removable(string) error { return nil }

// InUse says that the system refused a file. Outside Windows nobody but its rights keeps
// a file from being read.
func InUse(err error) bool { return errors.Is(err, fs.ErrPermission) }
