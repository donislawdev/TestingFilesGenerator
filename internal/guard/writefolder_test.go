package guard

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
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

// A folder is filled and published by what it is, not by its name.
//
// Between two files of a collection somebody else can move the folder being
// filled away and put their own under its name, or a link leading elsewhere.
// Written by name, the rest of the files would land there, and publishing by
// name would hand over a folder this tool never filled (review of #300).
// Windows refuses to move a folder that is held open, so there the name cannot
// be taken at all, and that is what is asked of it.
func TestAFolderSwappedWhileItIsFilledIsNeitherWrittenIntoNorPublished(t *testing.T) {
	for _, c := range []struct {
		what string
		put  func(name, elsewhere string) error
	}{
		{"a folder of theirs", func(name, _ string) error { return os.Mkdir(name, 0o755) }},
		{"a link to a folder of theirs", func(name, elsewhere string) error { return os.Symlink(elsewhere, name) }},
	} {
		t.Run(c.what, func(t *testing.T) {
			dir := t.TempDir()
			final, moved, elsewhere := filepath.Join(dir, "kit"), filepath.Join(dir, "moved"), filepath.Join(dir, "elsewhere")
			if err := os.Mkdir(elsewhere, 0o755); err != nil {
				t.Fatal(err)
			}
			tmp := final + core.WritingMarker
			var kept error
			err := core.WriteNewFolder(final, func(f *core.Folder) error {
				if err := f.Write("a.yml", []byte("a")); err != nil {
					return err
				}
				if kept = os.Rename(tmp, moved); kept != nil {
					return kept
				}
				// The canary is byname: written by name, it lands in what
				// took the name, which is what b.yml must not do.
				return errors.Join(c.put(tmp, elsewhere),
					os.WriteFile(filepath.Join(tmp, "byname"), nil, 0o644),
					f.Write("b.yml", []byte("b")))
			})
			if (kept != nil) != (runtime.GOOS == "windows") {
				t.Fatalf("moving away a folder being filled answered %v on %s", kept, runtime.GOOS)
			}
			if kept != nil {
				if left := folderLeft(final); len(left) > 0 {
					t.Errorf("a folder nobody could move away left %v (%v)", left, err)
				}
				return
			}
			var notOurs *core.NotOursError
			if !errors.As(err, &notOurs) || notOurs.Path != tmp {
				t.Errorf("a folder swapped for %s was published, or refused with %v", c.what, err)
			}
			if got := newIn(t, moved, nil); !slices.Equal(got, []string{"a.yml", "b.yml"}) {
				t.Errorf("the folder being filled holds %v once it was moved, and both files belong in it", got)
			}
			if got := newIn(t, tmp, nil); !slices.Equal(got, []string{"byname"}) {
				t.Errorf("%s holds %v, and it is left as it was put there", c.what, got)
			}
			if _, err := os.Lstat(final); err == nil {
				t.Errorf("%s was given the kit's name", c.what)
			}
		})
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
