package window

import (
	"path/filepath"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

// What the Tools tab says about a run as words rather than as controls: the
// lines of a note, the verdict, what Copy all puts on the clipboard, and the
// folder Open folder leads to. Apart from the screen's type and from the
// toolkit (GUI rule 15), so a line is worded once whether a control draws it
// or the clipboard takes it.

// noteLines is one note of a result as lines: its sentence with the item on
// the same line when there is one, or followed by a line an item. When most
// is above nought, no more items than that, then how many were left out and
// where to see them. Each item goes through core.Shown, the same as on the
// command line, since an item is usually a file name and a name may hold a
// line break.
func noteLines(d tool.Descriptor, n tool.Noted, most int) []string {
	says := text.ToolNote(d.ID, n.ID, d.NoteSays(n.ID))
	items := d.Items(n, text.HumanBytes)
	if len(items) == 1 {
		return []string{says + " " + itemOf(n, items, 0)}
	}
	out := []string{says}
	for i := range items {
		if most > 0 && i == most {
			out = append(out, text.ToolMoreItems(len(items)-i, d.ID))
			break
		}
		out = append(out, itemOf(n, items, i))
	}
	return out
}

// itemOf is one item of a note: in the window's words where the tool gave
// some, and as the data it is otherwise.
func itemOf(n tool.Noted, items []string, i int) string {
	if len(n.Words) == len(items) {
		return core.ShownText(text.Sentence(n.Words[i]))
	}
	return core.Shown(items[i])
}

// verdictSaid is tool.Verdict.Said in the window's language.
func verdictSaid(v tool.Verdict) string {
	switch {
	case v.Outcome == tool.Match && v.Listed:
		return text.ToolListMatches(v.About)
	case v.Outcome == tool.Mismatch && v.Listed:
		return text.ToolListDoesNotMatch(v.About)
	case v.Outcome == tool.Match:
		return text.ToolMatches(v.About, v.Got)
	}
	return text.ToolDoesNotMatch(v.About, v.Got, v.Wanted)
}

// rowLine is one row of a result as a line: its name and the value the
// section shows beside it.
func rowLine(row []string) string {
	if len(row) < 2 {
		return strings.Join(row, "")
	}
	return text.ToolResultLine(row[0], row[len(row)-1])
}

// resultText is what Copy all puts on the clipboard: the result as the section
// shows it, in its order and in the window's language (the owner's choice of
// 2026-10-05) - every row, every note, the verdict.
//
// Every item of a note, where the section stops at NoteItemsShown. The
// section cuts a long list short so it stays a screen, and a list somebody
// copies is one they want whole.
func resultText(d tool.Descriptor, r tool.Result) string {
	lines := make([]string, 0, len(r.Rows)+len(r.Notes)+1)
	if d.Tabled() && len(r.Rows) > 0 {
		// With a tab between two cells, which is what a spreadsheet puts in
		// two columns, and every path whole.
		lines = append(lines, strings.Join(headingsOf(d), "\t"))
		for _, row := range r.Rows {
			lines = append(lines, strings.Join(cellsOf(d, row), "\t"))
		}
	} else {
		for _, row := range r.Rows {
			lines = append(lines, rowLine(row))
		}
	}
	for _, n := range r.Notes {
		lines = append(lines, noteLines(d, n, 0)...)
	}
	if r.Verdict.Outcome != tool.Unasked {
		lines = append(lines, verdictSaid(r.Verdict))
	}
	if said, ok := conclusionSaid(d, r); ok {
		lines = append(lines, said)
	}
	return strings.Join(lines, "\n")
}

// conclusionSaid is the conclusion a run came to, in the window's language,
// or nothing when it came to none.
func conclusionSaid(d tool.Descriptor, r tool.Result) (string, bool) {
	c, ok := d.Conclusion(r.Concluded)
	if !ok {
		return "", false
	}
	return text.ToolConclusion(d.ID, c.ID, c.Says), true
}

// ranIn is the folder a run of a tool worked in, for Open folder: the folder
// it was given, or the folder of the file it was given - the first thing the
// tool works on, which is the one its question is about. Empty when it was
// given nothing to work on, and where it takes a file or a folder, which only
// the run finds out about - tool.Result.Folder is the answer there.
func ranIn(d tool.Descriptor, in tool.Request) string {
	if len(d.Inputs) == 0 || d.Inputs[0].Kind == tool.FileOrFolder {
		return ""
	}
	named := in.Paths(d.Inputs[0])
	if len(named) == 0 {
		return ""
	}
	if d.Inputs[0].Kind != tool.Folder {
		return fromHere(filepath.Dir(named[0]))
	}
	return fromHere(named[0])
}

// fromHere is a folder by its whole path, which is what the system is asked to
// open.
func fromHere(folder string) string {
	if abs, err := filepath.Abs(folder); err == nil {
		return abs
	}
	return folder
}
