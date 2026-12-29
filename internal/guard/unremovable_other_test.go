//go:build !windows

package guard

import (
	"os"
	"testing"
)

// unremovable is for Windows alone. Everywhere else a file goes when its folder may be
// written to, whoever holds it open, and then the files of the run could not go either.
func unremovable(t *testing.T, _ string) (letGo func()) {
	t.Helper()
	t.Skip("on this system a file in a folder that can be written to can always be deleted")
	return nil
}

// unopenable takes away the right to read a file, until letGo.
func unopenable(t *testing.T, path string) (letGo func()) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root reads every file")
	}
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	return func() {
		if err := os.Chmod(path, 0o600); err != nil {
			t.Error(err)
		}
	}
}
