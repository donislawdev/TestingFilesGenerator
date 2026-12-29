package guard

import (
	"os"
	"syscall"
	"testing"
)

// unremovable opens a file the way a program does that lets others read it and not
// delete it, until letGo.
func unremovable(t *testing.T, path string) (letGo func()) {
	t.Helper()
	return heldOpen(t, path, syscall.FILE_SHARE_READ)
}

// heldOpen opens a file and lets other programs do with it what shares names.
func heldOpen(t *testing.T, path string, shares uint32) (letGo func()) {
	t.Helper()
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	h, err := syscall.CreateFile(name, syscall.GENERIC_READ, shares, nil, syscall.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	open := true
	letGo = func() {
		if open {
			open = false
			_ = syscall.CloseHandle(h)
		}
	}
	t.Cleanup(letGo)
	return letGo
}

// unopenable is unremovable for a program that does not let others read the file either.
//
// A program that may back up every file reads it all the same. Git Bash turns that right
// on for an administrator and for whatever is started from it, measured on 2026-12-29,
// so the test needs another shell there.
func unopenable(t *testing.T, path string) (letGo func()) {
	t.Helper()
	letGo = heldOpen(t, path, 0)
	if f, err := os.Open(path); err == nil {
		_ = f.Close()
		letGo()
		t.Skip("this process may back up every file, so nobody keeps one from it")
	}
	return letGo
}
