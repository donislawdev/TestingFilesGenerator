package chooser

import (
	"path/filepath"
	"strings"
	"unicode"
)

// FolderToOpen is the folder to show in place of one on a Mac. A program is a folder
// there, and so is an installer and many a document: opened by its path it starts
// instead of being shown. The first folder above it that is none of those is opened,
// where Finder shows it as one thing.
//
// What makes it one is an ending, and which endings do is up to the programs that are
// installed. So every ending that starts with a letter counts. A folder named v1.0 has
// none, and neither has one whose whole name starts with a dot.
func FolderToOpen(path string) string {
	for {
		above := filepath.Dir(path)
		ending := filepath.Ext(strings.TrimLeft(filepath.Base(path), "."))
		if above == path || len(ending) < 2 || !unicode.IsLetter([]rune(ending)[1]) {
			return path
		}
		path = above
	}
}
