// Package toolrun runs a tool beside a screen and says what it came to, as data that any
// screen can show. It draws nothing, and it knows no tool by name.
package toolrun

import (
	"cmp"
	"context"
	"errors"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/jobs"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

// Answer is what one run of a tool came to.
type Answer struct {
	// Of is the tool, and Asked what it was asked to do.
	Of    tool.Descriptor
	Asked tool.Request
	// Err is why there is no answer, and Stopped that a person did not wait for it.
	Err     error
	Stopped bool
	// Says is the answer in a sentence, where the tool has one. Failed is a check that found
	// something, and Partial a run that could not do a part of the work.
	Says            string
	Failed, Partial bool
	// Facts, Lists and Remarks are what the tool noted: a thing under its name, several of
	// them, and a sentence alone. Table is the rows of a tool that makes a table.
	Facts   []Fact
	Lists   []List
	Remarks []string
	Table   Table
	// Folder is where the new files are, or for a tool that only reads, where it looked.
	Folder string
}

// Fact is one thing under its name. Copied is what goes to the clipboard, for a value that
// a person may want to take somewhere, such as a path or a checksum.
type Fact struct {
	Name, Value, Copied string
}

// List is several things under one name. A finding is why the answer is not simply fine, and
// may be a sentence alone, with nothing under it.
type List struct {
	Name    string
	Finding bool
	items   []string
	words   []core.Said
}

// Len is how many there are, and At one of them.
func (l List) Len() int { return len(l.items) }
func (l List) At(i int) string {
	if len(l.words) == len(l.items) {
		return core.ShownText(text.Sentence(l.words[i]))
	}
	return core.Shown(l.items[i])
}

// taken is one of them for the clipboard.
func (l List) taken(i int) string {
	if len(l.words) == len(l.items) {
		return l.At(i)
	}
	return pasted(l.items[i])
}

// Make is the work of running a tool.
func Make(d tool.Descriptor, asked tool.Request) jobs.Work {
	return func(ctx context.Context, say func(jobs.Progress)) any {
		result, err := d.Start(ctx, asked, heard(say))
		if err != nil {
			return &Answer{Of: d, Asked: asked, Err: err, Stopped: ctx.Err() != nil || errors.Is(err, context.Canceled), Folder: leftIn(err)}
		}
		return answered(d, asked, result)
	}
}

// leftIn is the folder with what a run had made before it ended, or nothing.
func leftIn(err error) string {
	var part tool.Unfinished
	if !errors.As(err, &part) || part.MadeIn() == "" {
		return ""
	}
	return whole(part.MadeIn())
}

// heard passes on how far a tool is. While it still looks for its files there is no end in
// sight, and it says how many it has found.
func heard(say func(jobs.Progress)) tool.Progress {
	return func(done, total int64) {
		if total <= 0 {
			say(jobs.Progress{Found: done})
			return
		}
		say(jobs.Progress{Read: done, ToRead: total})
	}
}

func answered(d tool.Descriptor, asked tool.Request, r tool.Result) *Answer {
	a := &Answer{Of: d, Asked: asked, Says: saysOf(d, r), Failed: d.Failed(r), Partial: r.Partial, Folder: folderOf(d, asked, r)}
	if d.Tabled() {
		a.Table = tableOf(d, r.Rows)
	} else {
		for _, row := range r.Rows {
			a.Facts = append(a.Facts, Fact{Name: core.Shown(row[0]), Value: core.Shown(row[len(row)-1]), Copied: pasted(row[len(row)-1])})
		}
	}
	for _, n := range r.Notes {
		a.note(d, n)
	}
	// Why a check failed is read before what else there is to say.
	slices.SortStableFunc(a.Lists, func(one, other List) int {
		switch {
		case one.Finding == other.Finding:
			return 0
		case one.Finding:
			return -1
		}
		return 1
	})
	return a
}

// Wrote says that there are new files on the disk.
func (a *Answer) Wrote() bool { return a.Of.Effect == tool.Writes && a.Folder != "" }

// note puts one thing beside its name, and several into a list.
func (a *Answer) note(d tool.Descriptor, n tool.Noted) {
	says := text.ToolNote(d.ID, n.ID, d.NoteSays(n.ID))
	all := List{Name: words.Named(says), Finding: d.Finding(n.ID), items: d.Items(n, text.HumanBytes), words: n.Words}
	switch {
	case all.Finding || all.Len() > 1:
		a.Lists = append(a.Lists, all)
	case all.Len() == 0:
		a.Remarks = append(a.Remarks, says)
	default:
		one := Fact{Name: all.Name, Value: all.At(0)}
		// A number and a size are read and done with. A path, a command and a name are not.
		if strings.ContainsAny(one.Value, `/\-.`) && !startsWithDigit(one.Value) {
			one.Copied = all.taken(0)
		}
		a.Facts = append(a.Facts, one)
	}
}

func startsWithDigit(s string) bool { return s != "" && s[0] >= '0' && s[0] <= '9' }

// saysOf is what a comparison or a conclusion comes to, in a sentence.
func saysOf(d tool.Descriptor, r tool.Result) string {
	concluded := ""
	if c, ok := d.Conclusion(r.Concluded); ok {
		concluded = text.ToolConclusion(d.ID, c.ID, c.Says)
	}
	return afterOther(verdict(r.Verdict), concluded)
}

// afterOther is two sentences, either of which may be missing.
func afterOther(one, other string) string {
	if one == "" || other == "" {
		return one + other
	}
	return words.InTurn(one, other)
}

func verdict(v tool.Verdict) string {
	switch {
	case v.Outcome == tool.Match && v.Listed:
		return text.ToolListMatches(v.About)
	case v.Outcome == tool.Mismatch && v.Listed:
		return text.ToolListDoesNotMatch(v.About)
	case v.Outcome == tool.Match:
		return text.ToolMatches(v.About, v.Got)
	case v.Outcome == tool.Mismatch:
		return text.ToolDoesNotMatch(v.About, v.Got, v.Wanted)
	}
	return ""
}

// folderOf is where a run put what it made, and for one that only reads the folder it
// worked in. A tool that writes and names no folder has written nothing.
func folderOf(d tool.Descriptor, asked tool.Request, r tool.Result) string {
	if r.Folder != "" {
		return whole(r.Folder)
	}
	if d.Effect == tool.Writes || len(d.Inputs) == 0 || d.Inputs[0].Kind == tool.FileOrFolder {
		return ""
	}
	given := asked.Paths(d.Inputs[0])
	switch {
	case len(given) == 0:
		return ""
	case d.Inputs[0].Kind == tool.File:
		return whole(filepath.Dir(given[0]))
	}
	return whole(given[0])
}

// whole is a path from the root, which is what the system is asked to open.
func whole(path string) string {
	if abs, err := filepath.Abs(path); err == nil {
		return abs
	}
	return path
}

// About is what the run worked on: the first thing it was given.
func (a *Answer) About() string {
	if len(a.Of.Inputs) == 0 {
		return ""
	}
	given := a.Asked.Paths(a.Of.Inputs[0])
	switch len(given) {
	case 0:
		return ""
	case 1:
		return words.AboutPath(core.Shown(given[0]))
	}
	return words.AboutPaths(core.Shown(given[0]), len(given)-1)
}

// AnswersTo says that a request is the one this is the answer to.
func (a *Answer) AnswersTo(asked tool.Request) bool {
	return maps.Equal(a.Asked.Inputs, asked.Inputs) && maps.Equal(a.Asked.Values, asked.Values)
}

// Headline is how the run ended, in one sentence.
func (a *Answer) Headline() string {
	switch {
	case a.Stopped:
		return a.stopped()
	case a.Err != nil:
		return words.Sentence(core.ShownText(text.Refusal(a.Err, "")))
	case a.Partial:
		return afterOther(a.Says, words.Ended(words.ToolNotWhole))
	case a.Says != "":
		return a.Says
	}
	return words.ToolFinished
}

// stopped is what a tool that somebody stopped leaves behind, in its own words where it has
// some.
func (a *Answer) stopped() string {
	var own interface{ Said() core.Said }
	if errors.As(a.Err, &own) {
		return words.Sentence(core.ShownText(text.Sentence(own.Said())))
	}
	return text.ToolStopped()
}

// point stands before every line of a list on the clipboard. A name out of an archive may
// begin with =, and a spreadsheet would take the line for something to work out.
const point = "* "

// Text is the whole answer for the clipboard: every row with every path in full, every
// note, and what it came to. A table has a tab between its cells, which a spreadsheet puts
// into columns. A long answer takes a while, so it is worked out beside a screen.
func (a *Answer) Text() string {
	lines := a.Table.lines()
	for _, f := range a.Facts {
		lines = append(lines, text.ToolResultLine(f.Name, cmp.Or(f.Copied, f.Value)))
	}
	for _, l := range a.Lists {
		lines = append(lines, l.Name+":")
		for i := range l.Len() {
			lines = append(lines, point+l.taken(i))
		}
	}
	lines = append(lines, a.Remarks...)
	if a.Says != "" {
		lines = append(lines, a.Says)
	}
	return strings.Join(lines, "\n")
}

// pasted is a value for the clipboard: as it is, so a path leads where it should. One that
// holds what nobody sees, such as the end of a line, is spelled out as on the screen,
// because in a terminal that would start a command.
func pasted(value string) string {
	for _, r := range value {
		if r == utf8.RuneError || unicode.In(r, unicode.Cc, unicode.Cf, unicode.Zl, unicode.Zp) {
			return core.Shown(value)
		}
	}
	return value
}
