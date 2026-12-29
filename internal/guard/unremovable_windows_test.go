package guard

import (
	"syscall"
	"testing"
)

// unremovable opens a file the way a program does that lets others read it and not
// delete it, until letGo.
func unremovable(t *testing.T, path string) (letGo func()) {
	t.Helper()
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	h, err := syscall.CreateFile(name, syscall.GENERIC_READ, syscall.FILE_SHARE_READ, nil, syscall.OPEN_EXISTING, 0, 0)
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
