//go:build !windows

package guard

import "testing"

// unremovable is for Windows alone. Everywhere else a file goes when its folder may be
// written to, whoever holds it open, and then the files of the run could not go either.
func unremovable(t *testing.T, _ string) (letGo func()) {
	t.Helper()
	t.Skip("on this system a file in a folder that can be written to can always be deleted")
	return nil
}
