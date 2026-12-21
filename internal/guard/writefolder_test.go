package guard

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// core.WriteNewFolder is how a kit that is a folder reaches the disk - Bruno's
// collection, docs/API-TESTING-2026-12-16.md section 12.3. It is asked here of
// the system the guard runs on, because the step that names the folder is a
// call of each system's own: whole or not at all, never over a name somebody
// holds - an empty folder included, which a plain rename replaces on Linux and
// macOS - and nothing of anybody else's removed when it gives up.
func TestAFolderIsWrittenWholeOrNotAtAll(t *testing.T) {
	dir := t.TempDir()
	stop := errors.New("stopped")
	// The canary: a folder left under the temporary name must be seen.
	if err := os.Mkdir(filepath.Join(dir, "planted"+core.WritingMarker), 0o755); err != nil {
		t.Fatal(err)
	}
	if left := folderLeft(filepath.Join(dir, "planted")); len(left) != 1 {
		t.Fatalf("a folder left under the temporary name is seen as %v, so the checks below would pass one", left)
	}

	whole := filepath.Join(dir, "whole")
	err := core.WriteNewFolder(whole, func(f *core.Folder) error {
		return errors.Join(f.Write("a.yml", []byte("a")), f.Write("b.yml", []byte("b")))
	})
	if got := newIn(t, whole, nil); err != nil || !slices.Equal(got, []string{"a.yml", "b.yml"}) || len(folderLeft(whole)) != 1 {
		t.Errorf("a folder written whole holds %v and left %v (%v)", got, folderLeft(whole), err)
	}

	half := filepath.Join(dir, "half")
	err = core.WriteNewFolder(half, func(f *core.Folder) error {
		_ = f.Write("a.yml", []byte("a"))
		return stop
	})
	if left := folderLeft(half); !errors.Is(err, stop) || len(left) > 0 {
		t.Errorf("a folder stopped half way left %v (%v)", left, err)
	}

	taken := filepath.Join(dir, "taken")
	err = core.WriteNewFolder(taken, func(f *core.Folder) error {
		if err := f.Write("a.yml", []byte("a")); err != nil {
			return err
		}
		return os.Mkdir(taken, 0o755)
	})
	if inside, left := newIn(t, taken, nil), folderLeft(taken); !errors.Is(err, fs.ErrExist) || len(inside) > 0 || len(left) != 1 {
		t.Errorf("a folder whose name was taken while it was filled wrote %v into theirs and left %v (%v)", inside, left, err)
	}

	theirs := filepath.Join(dir, "theirs")
	err = core.WriteNewFolder(theirs, func(f *core.Folder) error {
		_ = f.Write("a.yml", []byte("a"))
		if err := os.WriteFile(filepath.Join(theirs+core.WritingMarker, "theirs.txt"), []byte("mine"), 0o644); err != nil {
			return err
		}
		return stop
	})
	if got := newIn(t, theirs+core.WritingMarker, nil); !errors.Is(err, stop) || !slices.Equal(got, []string{"theirs.txt"}) {
		t.Errorf("giving up removed what somebody put into the folder, or kept its own: %v (%v)", got, err)
	}

	leftover := filepath.Join(dir, "leftover")
	if err := os.Mkdir(leftover+core.WritingMarker, 0o755); err != nil {
		t.Fatal(err)
	}
	called := false
	err = core.WriteNewFolder(leftover, func(*core.Folder) error { called = true; return nil })
	var nameTaken *core.NameTakenError
	if !errors.As(err, &nameTaken) || nameTaken.Path != leftover+core.WritingMarker || called || len(folderLeft(leftover)) != 1 {
		t.Errorf("a temporary name already taken was filled (%v) or refused with %v", called, err)
	}
}

// folderLeft is what stands under a folder's name and its temporary name.
func folderLeft(final string) []string {
	var left []string
	for _, p := range []string{final, final + core.WritingMarker} {
		if _, err := os.Lstat(p); err == nil {
			left = append(left, filepath.Base(p))
		}
	}
	return left
}
