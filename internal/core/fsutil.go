package core

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// pathExists says whether something is at path. Used when walking up to find
// a directory that already exists, so the free space check works for an
// output directory that has not been created yet.
func pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// NearestFolder is the folder nearest to path that is there: path itself when
// it is a folder, the folder a file is in, or the first folder above a path
// nobody has made yet - the walk the free space check makes for an output
// folder a run is about to create. A relative path is read from the folder
// the program runs in, as a run reads it. Empty for an empty path, and when
// nothing on the way up is a folder, such as a drive that is not there.
//
// It asks the disk once for every step up, and a path on a share that is not
// there can keep each ask waiting for as long as the system takes to give up.
func NearestFolder(path string) string {
	if strings.TrimSpace(path) == "" {
		return ""
	}
	dir := existingAncestor(path)
	info, err := os.Stat(dir)
	if err != nil {
		return ""
	}
	if !info.IsDir() {
		return filepath.Dir(dir)
	}
	return dir
}

// PickerStart is the folder a picker opens in for what its box holds: the
// nearest folder (NearestFolder) when it holds at most most entries, the
// folder above it when that one does, and empty - the picker's own start -
// when neither does.
//
// The toolkit's picker lists the folder it opens in on the interface thread,
// and asks every entry whether it is a folder, before it draws: measured on
// 2026-12-02 with tools/probes/pickerlist, 60 us an entry up to 2000 and 110 us
// at 20000, so a folder of a million generated files - the output folder of
// an earlier run, which is what the box usually names - would hold the window
// still for about two minutes (review of #276). The folder above such a
// folder is usually small and shows it among its neighbours.
//
// It reads at most most+1 names of each folder, so a large one costs what a
// small one does.
func PickerStart(path string, most int) string {
	dir := NearestFolder(path)
	if dir == "" {
		return ""
	}
	if holdsAtMost(dir, most) {
		return dir
	}
	if up := filepath.Dir(dir); up != dir && holdsAtMost(up, most) {
		return up
	}
	return ""
}

// holdsAtMost says dir can be read and holds at most most entries.
func holdsAtMost(dir string, most int) bool {
	f, err := os.Open(dir)
	if err != nil {
		return false
	}
	names, err := f.Readdirnames(most + 1)
	// Only read from, so a failed close loses nothing - it is still an
	// answer about a folder this cannot vouch for.
	if closed := f.Close(); closed != nil || (err != nil && !errors.Is(err, io.EOF)) {
		return false
	}
	return len(names) <= most
}
