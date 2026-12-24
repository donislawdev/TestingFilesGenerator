package parts

import (
	"slices"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// NewPathList is a box that holds several paths, one on a line, for a path box
// that takes many (NewPathBox). As tall as PathRows lines, which is also what
// tells somebody more than one goes in.
func NewPathList() *Entry {
	e := &Entry{many: true}
	e.MultiLine = true
	e.ExtendBaseWidget(e)
	e.SetMinRowsVisible(PathRows)
	return e
}

// PathsIn is every path a path box holds.
func PathsIn(e *Entry) []string {
	if e.many {
		return core.ReadPathLines(e.Text)
	}
	if e.Text == "" {
		return nil
	}
	return []string{e.Text}
}

// PutPaths is paths chosen or dropped reaching their box. One path takes the
// place of whatever the box held. A list is added to, so photos can come from
// three folders in three drops, until a run has read it: what comes after that
// is the next thing to do, not more of the last.
func PutPaths(e *Entry, paths []string) {
	if !e.many {
		e.SetText(paths[0])
		return
	}
	var held []string
	if e.Text != e.done {
		held = PathsIn(e)
	}
	for _, p := range paths {
		if !slices.Contains(held, p) {
			held = append(held, p)
		}
	}
	e.SetText(core.PathLines(held))
	e.done = ""
}

// PathsDone says a run has finished with what a box holds.
func PathsDone(e *Entry) { e.done = e.Text }
