// Package toolrun runs a tool beside a screen and says what it came to, as data that any
// screen can show. It draws nothing, and it knows no tool by name.
package toolrun

import (
	"context"
	"errors"
	"maps"
	"path/filepath"
	"strings"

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
	// Folder is where to look for what the run worked on or made.
	Folder string
}

// Fact is one thing under its name. Copied says that a person may want to take it
// somewhere, such as a path or a checksum.
type Fact struct {
	Name, Value string
	Copied      bool
}

// List is several things under one name.
type List struct {
	Name  string
	items []string
	words []core.Said
}

// Len is how many there are, and At one of them.
func (l List) Len() int { return len(l.items) }
func (l List) At(i int) string {
	if len(l.words) == len(l.items) {
		return core.ShownText(text.Sentence(l.words[i]))
	}
	return core.Shown(l.items[i])
}

// Make is the work of running a tool.
func Make(d tool.Descriptor, asked tool.Request) jobs.Work {
	return func(ctx context.Context, say func(jobs.Progress)) any {
		result, err := d.Start(ctx, asked, heard(say))
		if err != nil {
			return &Answer{Of: d, Asked: asked, Err: err, Stopped: ctx.Err() != nil || errors.Is(err, context.Canceled)}
		}
		return answered(d, asked, result)
	}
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
			a.Facts = append(a.Facts, Fact{Name: core.Shown(row[0]), Value: core.Shown(row[len(row)-1]), Copied: true})
		}
	}
	for _, n := range r.Notes {
		a.note(d, n)
	}
	return a
}

// note puts one thing beside its name, and several into a list.
func (a *Answer) note(d tool.Descriptor, n tool.Noted) {
	says := text.ToolNote(d.ID, n.ID, d.NoteSays(n.ID))
	all := List{Name: words.Named(says), items: d.Items(n, text.HumanBytes), words: n.Words}
	switch all.Len() {
	case 0:
		a.Remarks = append(a.Remarks, says)
		return
	case 1:
		one := all.At(0)
		// A number and a size are read and done with. A path, a command and a name are not.
		a.Facts = append(a.Facts, Fact{Name: all.Name, Value: one, Copied: strings.ContainsAny(one, `/\-.`) && !startsWithDigit(one)})
		return
	}
	a.Lists = append(a.Lists, all)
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

// folderOf is where a run put what it made, or the folder it worked in. One that takes a
// file or a folder says it itself.
func folderOf(d tool.Descriptor, asked tool.Request, r tool.Result) string {
	if r.Folder != "" {
		return whole(r.Folder)
	}
	if len(d.Inputs) == 0 || d.Inputs[0].Kind == tool.FileOrFolder {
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

// Text is the whole answer for the clipboard: every row with every path in full, every
// note, and what it came to. A table has a tab between its cells, which a spreadsheet puts
// into columns. A long answer takes a while, so it is worked out beside a screen.
func (a *Answer) Text() string {
	lines := a.Table.lines()
	for _, f := range a.Facts {
		lines = append(lines, text.ToolResultLine(f.Name, f.Value))
	}
	for _, l := range a.Lists {
		lines = append(lines, l.Name+":")
		for i := range l.Len() {
			lines = append(lines, l.At(i))
		}
	}
	lines = append(lines, a.Remarks...)
	if a.Says != "" {
		lines = append(lines, a.Says)
	}
	return strings.Join(lines, "\n")
}
