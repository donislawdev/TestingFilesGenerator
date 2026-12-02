package guard

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// TestThePickerStartsInTheFolderNearestToTheBox asks where a Choose button's
// picker opens for what its box holds: in the folder itself, in the folder a
// file is in, in the first folder above a path nobody has made yet, and where
// the toolkit opens one by itself (nothing) for an empty box or a drive that
// is not there. The picker needs a real window, so the window guards ask only
// that the button hands over what the box holds.
//
// A canary of its own: the box handed on as it is, which is what the picker
// would get without the walk, has to miss somewhere.
func TestThePickerStartsInTheFolderNearestToTheBox(t *testing.T) {
	starts := pickerStarts(t)
	for _, miss := range startMisses(starts, core.NearestFolder) {
		t.Error(miss)
	}
	if len(startMisses(starts, func(box string) string { return box })) == 0 {
		t.Error("the box handed on as it is starts every picker where it should, so this table asks nothing")
	}
}

// pickerStart is what a box holds and the folder its picker should open in.
type pickerStart struct{ box, folder string }

func pickerStarts(t *testing.T) []pickerStart {
	t.Helper()
	dir := t.TempDir()
	file := filepath.Join(dir, "picked.txt")
	if err := os.WriteFile(file, []byte("abc"), 0o644); err != nil {
		t.Fatal(err)
	}
	here, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	starts := []pickerStart{
		{dir, dir},
		{file, dir},
		{filepath.Join(dir, "not", "made", "yet"), dir},
		{filepath.Join(file, "below"), dir},
		{".", here},
		{"a folder nobody made", here},
		{"", ""},
		{"   ", ""},
	}
	if gone := absentDrive(); gone != "" {
		starts = append(starts, pickerStart{filepath.Join(gone, "files"), ""})
	}
	return starts
}

// absentDrive is the root of a drive letter nothing answers to, or nothing
// off Windows and on a machine with every letter taken.
func absentDrive() string {
	if runtime.GOOS != "windows" {
		return ""
	}
	for letter := 'Z'; letter >= 'D'; letter-- {
		root := string(letter) + `:\`
		if _, err := os.Stat(root); err != nil {
			return root
		}
	}
	return ""
}

func startMisses(starts []pickerStart, nearest func(string) string) []string {
	var misses []string
	for _, s := range starts {
		if got := nearest(s.box); got != s.folder {
			misses = append(misses, fmt.Sprintf("a box holding %q opens its picker in %q, not %q", s.box, got, s.folder))
		}
	}
	return misses
}
