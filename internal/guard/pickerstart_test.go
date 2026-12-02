package guard

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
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

// TestAPickerDoesNotOpenInAFolderTooLargeToListAtOnce asks where the picker
// opens when the folder a box names holds more entries than the picker lists
// on the interface thread without holding the window still: in the folder
// above when that one is small, and at the picker's own start when it is not
// (core.PickerStart, review of #276). A ceiling of two entries, so the guard
// makes three files rather than thousands.
func TestAPickerDoesNotOpenInAFolderTooLargeToListAtOnce(t *testing.T) {
	const most = 2
	top := t.TempDir()
	crowded := filepath.Join(top, "crowded")
	for i := range most + 1 {
		if err := os.MkdirAll(filepath.Join(crowded, strconv.Itoa(i)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	small := filepath.Join(crowded, "0")
	for _, s := range []pickerStart{
		{small, small},
		{crowded, top},
		{filepath.Join(crowded, "a file not made"), top},
	} {
		if got := core.PickerStart(s.box, most); got != s.folder {
			t.Errorf("a box holding %q opens its picker in %q, not %q", s.box, got, s.folder)
		}
	}
	// The folder above crowded too: the picker's own start.
	for i := range most {
		if err := os.MkdirAll(filepath.Join(top, "more"+strconv.Itoa(i)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if got := core.PickerStart(crowded, most); got != "" {
		t.Errorf("a crowded folder under a crowded one opens its picker in %q, not at the picker's own start", got)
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
