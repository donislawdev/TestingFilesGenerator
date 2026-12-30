package toolrun

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

// Table is the rows of an answer. There can be hundreds of thousands, so a row is put into
// words when it is asked for.
type Table struct {
	// Columns are in the order of the screen: the file first, as in every other list of
	// files, and the rest as the tool declares them.
	Columns []Column
	// Folder is the one every path is under, or nothing when they share none. The cells are
	// written from there.
	Folder string

	of   tool.Descriptor
	rows [][]string
	// groups says that some rows go on with what the row above them began.
	groups bool
}

// Column is one column: its heading, and whether it holds sizes or paths.
type Column struct {
	Title       string
	Bytes, Path bool
	// at is its place in a row of the tool.
	at int
}

func tableOf(d tool.Descriptor, rows [][]string) Table {
	t := Table{of: d, rows: rows}
	for i, c := range d.Columns {
		t.Columns = append(t.Columns, Column{Title: text.ToolColumn(d.ID, c.ID, c.Says), Bytes: c.Bytes, Path: c.Path, at: i})
	}
	if first := slices.IndexFunc(t.Columns, func(c Column) bool { return c.Path }); first > 0 {
		file := t.Columns[first]
		t.Columns = slices.Insert(slices.Delete(t.Columns, first, first+1), 0, file)
	}
	t.Folder = t.shared()
	t.groups = slices.ContainsFunc(rows, goesOn)
	return t
}

// goesOn says that a row belongs to the one above it.
func goesOn(row []string) bool { return len(row) > 0 && row[0] == "" }

// Begins says that something new begins at a row, in a table whose rows belong together.
func (t Table) Begins(i int) bool { return t.groups && i > 0 && !goesOn(t.rows[i]) }

// Len is how many rows there are.
func (t Table) Len() int { return len(t.rows) }

// Row is the cells of one, short enough for a column.
func (t Table) Row(i int) []string {
	out := t.whole(i)
	for n, c := range t.Columns {
		if c.Path && t.Folder != "" {
			out[n] = strings.TrimPrefix(out[n], withSlash(t.Folder))
		}
		out[n] = core.Shown(out[n])
	}
	return out
}

// whole is the cells of a row as they are, in the order of the columns.
func (t Table) whole(i int) []string {
	cells := t.of.Cells(t.rows[i], text.HumanBytes)
	out := make([]string, len(t.Columns))
	for n, c := range t.Columns {
		out[n] = cells[c.at]
	}
	return out
}

// Cell is one cell in full, under the heading of its column. Path is where it leads, when
// it is one, and Folder that this is a folder.
type Cell struct {
	Name, Value, Path string
	Folder            bool
}

// Full is a row with everything there is to say, without the cells that hold nothing.
func (t Table) Full(i int) []Cell {
	cells := t.of.Cells(t.rows[i], text.HumanBytes)
	var out []Cell
	for _, c := range t.Columns {
		raw := cells[c.at]
		if raw == "" {
			continue
		}
		cell := Cell{Name: c.Title, Value: core.Shown(raw)}
		if c.Path {
			// A tool ends the name of a folder with a slash.
			cell.Path, cell.Folder = whole(raw), strings.HasSuffix(raw, "/") || strings.HasSuffix(raw, string(filepath.Separator))
		}
		out = append(out, cell)
	}
	return out
}

func (t Table) lines() []string {
	if len(t.rows) == 0 {
		return nil
	}
	lines := make([]string, 0, len(t.rows)+1)
	heads := make([]string, len(t.Columns))
	for i, c := range t.Columns {
		heads[i] = c.Title
	}
	lines = append(lines, strings.Join(heads, "\t"))
	for i := range t.rows {
		cells := t.whole(i)
		for n := range cells {
			cells[n] = pasted(cells[n])
		}
		lines = append(lines, strings.Join(cells, "\t"))
	}
	return lines
}

// ---- the folder all of it is in

// shared is the folder all the paths are under. The root of a drive saves nobody a word, so
// that is none.
func (t Table) shared() string {
	folder := ""
	for _, row := range t.rows {
		folder = t.over(folder, row)
	}
	if folder == "." || filepath.Dir(folder) == folder {
		return ""
	}
	return folder
}

// over is the folder that a row is under together with the rows before it. Before the first
// one that is nothing.
func (t Table) over(folder string, row []string) string {
	for _, c := range t.Columns {
		if !c.Path || row[c.at] == "" {
			continue
		}
		in := filepath.Dir(filepath.Clean(row[c.at]))
		if folder == "" {
			folder = in
		}
		folder = above(folder, in)
	}
	return folder
}

// above is the nearest folder two folders are both under, or the root the first one is on
// when they share nothing.
func above(one, other string) string {
	for one != other && !strings.HasPrefix(other, withSlash(one)) && filepath.Dir(one) != one {
		one = filepath.Dir(one)
	}
	return one
}

func withSlash(folder string) string {
	if strings.HasSuffix(folder, string(filepath.Separator)) {
		return folder // the root of a drive ends in one
	}
	return folder + string(filepath.Separator)
}
