package guard

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// TestAFileOnlyInTheCloudIsNotRead marks a file the way OneDrive marks one it has
// moved off the disk, and asks the tool that reads every file of a folder to
// leave it out and say so. Reading it would download it. The canary is the same
// file without the mark, which is a copy.
func TestAFileOnlyInTheCloudIsNotRead(t *testing.T) {
	const offline = 0x1000 // FILE_ATTRIBUTE_OFFLINE
	dir := folderOf(t, map[string]string{"a.txt": "the same", "b.txt": "the same"})
	if got := duplicatesIn(t, dir); len(got.Groups) != 1 || got.LeftOut.CloudOnly != 0 {
		t.Fatalf("two files with one content are here, and the tool says %+v", got)
	}
	path := filepath.Join(dir, "b.txt")
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.SetFileAttributes(name, offline); err != nil {
		t.Fatal(err)
	}
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !core.CloudOnly(info) {
		t.Error("a file marked as being elsewhere is not told from one that is here")
	}
	if got := duplicatesIn(t, dir); len(got.Groups) != 0 || got.LeftOut.CloudOnly != 1 {
		t.Errorf("one of two files is only in the cloud, and the tool says %+v", got)
	}
}
