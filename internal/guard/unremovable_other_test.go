//go:build !windows

package guard

import (
	"os"
	"testing"
)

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
