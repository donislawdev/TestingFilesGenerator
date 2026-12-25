package guard

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"golang.org/x/sys/windows"

	"github.com/donislawdev/TestingFilesGenerator/internal/cli"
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

// TestAPhotoSomebodyHoldsIsNotCalledDamaged has another program hold a photo of
// every kind, all but the start of it, and asks for the reason the system gives.
// A BMP is not among them: it says how large it is before the part that is held.
// Until 2026-12-25 such a photo was called cut short or damaged, and nothing is
// wrong with it. The canary is the same folder once nobody holds the photos.
func TestAPhotoSomebodyHoldsIsNotCalledDamaged(t *testing.T) {
	kinds := []string{"jpg", "png", "webp", "avif", "jxl", "tiff", "gif"}
	dir, recipe := t.TempDir(), "version: 1\ntargets:\n  - {id: free, format: jpg, count: 1, size: 100kb}\n"
	for _, kind := range kinds {
		recipe += "  - {id: " + kind + ", format: " + kind + ", count: 1, size: 100kb}\n"
	}
	if code, _, errOut := run(t, "generate", writeRecipe(t, t.TempDir(), recipe), "--out", dir); code != cli.ExitOK {
		t.Fatalf("no photos to work on: %s", errOut)
	}
	var held []windows.Handle
	for _, kind := range kinds {
		f, err := os.Open(filepath.Join(dir, kind+"_0001."+kind))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = f.Close() })
		held = append(held, windows.Handle(f.Fd()))
	}
	past := func() *windows.Overlapped { return &windows.Overlapped{Offset: 64} }
	for _, h := range held {
		if err := windows.LockFileEx(h, windows.LOCKFILE_EXCLUSIVE_LOCK, 0, 1<<30, 0, past()); err != nil {
			t.Fatal(err)
		}
	}
	got := fitted(t, cli.ExitPartial, dir)
	if len(got.LeftOut.Failed) != len(kinds) {
		t.Errorf("%d photos are held and the tool names %+v", len(kinds), got.LeftOut.Failed)
	}
	refused := fmt.Sprintf("(system error %d)", windows.ERROR_LOCK_VIOLATION)
	for _, p := range got.LeftOut.Failed {
		if !strings.Contains(p.Error, refused) {
			t.Errorf("%s is held by another program, and the tool says %q", filepath.Base(p.Path), p.Error)
		}
	}
	for _, h := range held {
		if err := windows.UnlockFileEx(h, 0, 1<<30, 0, past()); err != nil {
			t.Fatal(err)
		}
	}
	// The GIF holds several pictures, and is refused for that.
	got = fitted(t, cli.ExitPartial, dir)
	if len(got.Photos) != len(kinds) {
		t.Errorf("nobody holds the photos any more, and the tool names %+v", got.LeftOut.Failed)
	}
	for _, p := range got.LeftOut.Failed {
		if strings.Contains(p.Error, refused) {
			t.Errorf("nobody holds %s any more, and the tool says %q", filepath.Base(p.Path), p.Error)
		}
	}
}
