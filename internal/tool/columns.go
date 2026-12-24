package tool

import "strconv"

// Column is one column of the table a result holds.
type Column struct {
	// ID is the key of the heading in the words of every language.
	ID string
	// Says is the heading, in English.
	Says string
	// Bytes is a column of sizes. Its cells are written with Size, and each
	// surface shows them the way it shows every other size - 4.2 MB on the
	// command line, 4,2 MB in a Polish window.
	Bytes bool
	// Path is a column of files or folders. A window has less room than a
	// terminal and shortens them.
	Path bool
}

// Tabled says whether a result of this tool is a table with headings. Two
// columns are a name and its value, which a window shows as such, with nothing
// over them.
func (d Descriptor) Tabled() bool { return len(d.Columns) > 2 }

// Size is a number of bytes as a cell of a column of sizes.
func Size(n int64) string { return strconv.FormatInt(n, 10) }

// Cells is one row as somebody reads it, with every size said by human. A cell
// left empty stays empty.
func (d Descriptor) Cells(row []string, human func(int64) string) []string {
	out := make([]string, len(row))
	copy(out, row)
	for i, c := range d.Columns {
		if c.Bytes && i < len(row) {
			out[i] = sizeSaid(row[i], human)
		}
	}
	return out
}

// Items are the items of a note as somebody reads them, with every size said by
// human.
func (d Descriptor) Items(n Noted, human func(int64) string) []string {
	out := make([]string, len(n.Items))
	copy(out, n.Items)
	for _, declared := range d.Notes {
		if declared.ID != n.ID || !declared.Bytes {
			continue
		}
		for i := range out {
			out[i] = sizeSaid(out[i], human)
		}
	}
	return out
}

// sizeSaid is a cell or an item of a size as somebody reads it. One that is not
// a number - an empty cell - stays as it is.
func sizeSaid(written string, human func(int64) string) string {
	n, err := strconv.ParseInt(written, 10, 64)
	if err != nil {
		return written
	}
	return human(n)
}

// Headings are the names of the columns, in English.
func (d Descriptor) Headings() []string {
	out := make([]string, 0, len(d.Columns))
	for _, c := range d.Columns {
		out = append(out, c.Says)
	}
	return out
}
