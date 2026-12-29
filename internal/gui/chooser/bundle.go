package chooser

import (
	"os"
	"path/filepath"
	"strings"
)

// startsWhenOpened are the endings of folders that start or install something when
// macOS is asked to open them, whatever is inside.
var startsWhenOpened = map[string]bool{
	".app": true, ".pkg": true, ".mpkg": true, ".workflow": true, ".action": true, ".prefpane": true, ".saver": true, ".scptd": true,
}

// FolderToOpen is the folder to show in place of one on a Mac. A program is a folder
// there, and opened by its path it starts instead of being shown. The first folder above
// it that is none of those is opened, where Finder shows it as one thing.
//
// A folder of a person may have any ending, such as report.final, so an ending of its
// own does not make it a program. Asked of macOS 27.2 about its own folders
// (2026-12-29): every program had the file that is looked for here.
func FolderToOpen(path string) string {
	for {
		above := filepath.Dir(path)
		if above == path || !starts(path) {
			return path
		}
		path = above
	}
}

// starts follows a link, as the system does when it opens one.
func starts(path string) bool {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	if startsWhenOpened[strings.ToLower(filepath.Ext(path))] {
		return true
	}
	_, err := os.Stat(filepath.Join(path, "Contents", "Info.plist"))
	return err == nil
}
