//go:build !windows

package core

import (
	"errors"
	"io/fs"
)

// InUse says that the system refused a file. Outside Windows nobody but its rights keeps
// a file from being read.
func InUse(err error) bool { return errors.Is(err, fs.ErrPermission) }
