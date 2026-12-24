package window

import (
	"path/filepath"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

// The table of a result that has one (tool.Descriptor.Tabled), worked out apart
// from the toolkit: which rows the window shows, in its own words, and how its
// paths are made short enough to stand in a column.

// resultTable is a table as the window draws it.
type resultTable struct {
	// folder is the one every path of the table is under, said once over it so
	// the paths can be written from there. Empty when they share none.
	folder   string
	headings []string
	rows     [][]string
	// paths marks the columns of paths, which wrap where the others do not.
	paths []bool
	// more is how many rows are left out.
	more int
}

func shownTable(d tool.Descriptor, rows [][]string, most int) resultTable {
	t := resultTable{headings: headingsOf(d), paths: make([]bool, len(d.Columns))}
	for i, c := range d.Columns {
		t.paths[i] = c.Path
	}
	t.more = max(len(rows)-most, 0)
	rows = rows[:len(rows)-t.more]
	t.folder = sharedFolder(rows, t.paths)
	for _, row := range rows {
		t.rows = append(t.rows, t.fromFolder(cellsOf(d, row), row))
	}
	return t
}

// fromFolder is a row with its paths written from the folder they all share.
func (t resultTable) fromFolder(cells, row []string) []string {
	for i := range cells {
		if t.paths[i] && t.folder != "" {
			cells[i] = core.Shown(under(t.folder, row[i]))
		}
	}
	return cells
}

// headingsOf is the headings of a tool's table in the window's language.
func headingsOf(d tool.Descriptor) []string {
	out := make([]string, 0, len(d.Columns))
	for _, c := range d.Columns {
		out = append(out, text.ToolColumn(d.ID, c.ID, c.Says))
	}
	return out
}

// cellsOf is a row as the window shows it: sizes the way it says every size, and
// names that cannot break a line.
func cellsOf(d tool.Descriptor, row []string) []string {
	cells := d.Cells(row, text.HumanBytes)
	for i := range cells {
		cells[i] = core.Shown(cells[i])
	}
	return cells
}

// sharedFolder is the folder all the paths of a table are under, or nothing when
// there is none, or when it is the root of a drive and saves nobody a word.
func sharedFolder(rows [][]string, paths []bool) string {
	var folders []string
	for _, row := range rows {
		folders = append(folders, foldersIn(row, paths)...)
	}
	if len(folders) == 0 {
		return ""
	}
	shared := folders[0]
	for _, folder := range folders[1:] {
		shared = above(shared, folder)
	}
	if shared == "." || filepath.Dir(shared) == shared {
		return ""
	}
	return shared
}

// foldersIn is the folder each path in a row is in. A folder ends in a slash
// here, and without the Clean it would be told to be in itself.
func foldersIn(row []string, paths []bool) []string {
	var out []string
	for i, cell := range row {
		if paths[i] && cell != "" {
			out = append(out, filepath.Dir(filepath.Clean(cell)))
		}
	}
	return out
}

// above is the nearest folder two folders are both under, or the root the first
// one is on when they share nothing.
func above(one, other string) string {
	for !holds(one, other) && filepath.Dir(one) != one {
		one = filepath.Dir(one)
	}
	return one
}

// holds says whether one folder is another or is above it.
func holds(folder, other string) bool {
	return folder == other || strings.HasPrefix(other, withSlash(folder))
}

func withSlash(folder string) string {
	if folder != "" && filepath.IsAbs(folder) && filepath.Dir(folder) == folder {
		return folder // the root of a drive ends in one
	}
	return folder + string(filepath.Separator)
}

// under is a path as it is written from a folder it is under. A folder keeps the
// slash it ends in, which is what tells it from a file.
func under(folder, path string) string {
	return strings.TrimPrefix(path, withSlash(folder))
}
