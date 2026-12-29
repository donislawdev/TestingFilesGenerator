package guard

import (
	"syscall"
	"testing"
)

// unremovable locks a file the way "Locked" in Finder does, until letGo.
func unremovable(t *testing.T, path string) (letGo func()) {
	t.Helper()
	const locked = 0x2 // UF_IMMUTABLE of sys/stat.h
	if err := syscall.Chflags(path, locked); err != nil {
		t.Fatal(err)
	}
	letGo = func() { _ = syscall.Chflags(path, 0) }
	t.Cleanup(letGo)
	return letGo
}
