package core

import (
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
