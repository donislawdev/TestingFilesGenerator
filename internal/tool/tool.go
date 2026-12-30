// Package tool is the registry of the tools on the Tools tab and behind
// "tfg tool": small things a person does with files they already have, beside
// the generator rather than inside it.
//
// A tool declares what it works on and what it takes, and both surfaces are
// drawn from that declaration - the command line registers a flag per setting
// and the window a field per setting, through the same code that already draws
// the settings of a format, a preset and a damage. So a tool added tomorrow
// reaches both without a line of surface code, which is D1 kept by
// construction rather than by somebody remembering. Several dozen of these are
// planned (docs/NARZEDZIA-SUMY-2026-09-29.md), which is what makes the
// declaration worth having from the first one.
//
// This package sits above the engine and the audit on purpose. Tools are
// facades - a set of samples is a run of the engine, a test of a memory stick
// is generate, verify and cleanup - so they have to be able to reach both.
//
// The work of a tool is done without a window and without a console. It gets
// its values checked and defaulted, a context to stop on and a place to report
// progress, and it hands back data. Wording the answer is the surface's job.
package tool

import (
	"context"
	"fmt"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// InputKind is what an input names on the disk.
type InputKind string

// The kinds of input.
const (
	// File is one existing file, read and never written.
	File InputKind = "file"
	// Folder is one existing folder. Every file under it is read, and a tool
	// that writes adds one new file or one new folder to it - never over one
	// that is there.
	Folder InputKind = "folder"
	// FileOrFolder is either of the two, for a tool that does the same thing
	// to one photo and to a folder of them.
	FileOrFolder InputKind = "file or folder"
)

// Input is what a tool works on, as opposed to how it works - a path, given on
// the command line without a flag in front of it and chosen in the window with
// a picker.
type Input struct {
	// Name is the key of the input, in a request and in the words of every
	// language. Not a flag: inputs are positional.
	Name string
	Kind InputKind
	// Many is an input that takes several paths at once, held in a request as
	// one value (core.JoinPaths). It is the last input of its tool, because on the
	// command line it takes every path that is left.
	Many bool
	// Detail is the one sentence beside the field.
	Detail string
}

// Outcome is what a comparison came to. A tool that compares nothing leaves it
// Unasked.
type Outcome string

// The three answers. Kept as data rather than a sentence, because the two
// surfaces word it themselves - the window in its own language - and a
// sentence composed here would be English in both.
const (
	Unasked  Outcome = "none"
	Match    Outcome = "match"
	Mismatch Outcome = "mismatch"
)

// Verdict is the comparison a tool made, if it made one.
type Verdict struct {
	Outcome Outcome
	// About is what was compared - the name of an algorithm, for checksums,
	// or the name of the list every file was compared with. Data rather than
	// a word, so it is never translated (G8).
	About string
	// Wanted is what the request said it should be, and Got what it is. Both
	// are data and shown as they are, so a mismatch can be read without the
	// table beside it.
	Wanted string
	Got    string
	// Listed is a comparison of many files with a list that names them - a
	// checksum file - rather than of one value with another. Its answer is
	// said about the list, and what did not match is in the notes.
	Listed bool
}

// Said is the verdict in the words of the command line, which are English
// (D9). Empty when nothing was compared. The window says the same in its own
// language, and a guard holds its English to this sentence.
//
// No count is said, on purpose: "3 of 1 files" is wrong in English and every
// count reads differently in Polish. The counts are notes, each a name and a
// number (Note), which read the same whatever the number is.
func (v Verdict) Said() string {
	switch {
	case v.Outcome == Match && v.Listed:
		return fmt.Sprintf("Matches: every file %s lists is what it says.", v.About)
	case v.Outcome == Mismatch && v.Listed:
		return fmt.Sprintf("Does not match: %s lists files that are not what it says.", v.About)
	case v.Outcome == Match:
		return fmt.Sprintf("Matches: the %s is %s, as expected.", v.About, v.Got)
	case v.Outcome == Mismatch:
		return fmt.Sprintf("Does not match: the %s is %s and %s was expected.", v.About, v.Got, v.Wanted)
	}
	return ""
}

// Note is one thing a tool may say besides its table, declared once: a file
// written, how many files a list held, the names left out and why.
//
// Declared rather than composed in the tool, for the reason the settings are:
// both surfaces word it from the declaration, and a window says it in its own
// language through the registry's catalogue - so a tool that learns to say
// something new is heard in both without a line of surface code. The sentence
// holds no number, since a number is an item of the note and reads the same
// in every language.
type Note struct {
	// ID is the key of the note, in a result and in the words of every
	// language. Never shown: the command line prints Says, and --json carries
	// the same facts under keys of its own.
	ID string
	// Says is the sentence, in English, ending in a colon: the items follow.
	Says string
	// Bytes is a note about sizes. Its items are written with Size, and shown
	// as sizes the way the cells of a column of them are (Column.Bytes).
	Bytes bool
	// Finding is what a check holds against the thing it looked at, or a part of
	// the work that could not be done, as opposed to what is said in passing. A
	// run that fails or is partial says at least one, where the tool has any, so
	// a surface can put the reasons before the rest.
	Finding bool
}

// Conclusion is one answer a tool may come to about what it read - "safe to
// unpack", "not safe to unpack" - declared once, the way a note is.
//
// Declared rather than added to Outcome, which holds the one comparison a
// checksum makes. Each tool has answers of its own, and an answer added to a
// switch in the registry, in the window and in the command line is three
// edits that a guard listing the cases by hand would never miss. Declared,
// the window says it through the registry's catalogue and the guards that
// walk the registry hold it in every language on the day it arrives.
type Conclusion struct {
	// ID is the key of the conclusion, in a result and in the words of every
	// language.
	ID string
	// Says is the sentence, in English. No number, for the reason a note has
	// none: what is counted is in the notes above it.
	Says string
	// Fails is an answer the command line ends with VERIFY on - a check that
	// found something - and the window shows in the colour of a mismatch.
	Fails bool
}

// Noted is one note a run of a tool made, with what it is about.
type Noted struct {
	ID string
	// Items are data - paths, line numbers, a count - shown as they are in
	// every language.
	Items []string
	// Words is the items in words, one for each, where an item is more than
	// data - "line 3: blake2b" - so a window says it in its own language.
	// Empty where every item is data.
	Words []core.Said
}

// Request is one run of a tool: the paths it works on and the settings it was
// given. Values left out take the declared default before the tool sees them.
type Request struct {
	Inputs map[string]string
	Values map[string]string
	// Memory is how much the run may hold at once, and Shared says that
	// something else of this program works beside it, which takes half of that.
	Memory core.Memory
	Shared bool
}

// Room is how many bytes a run may hold at once. Nought is no limit, so half of the
// smallest limit there is stays that limit.
func (in Request) Room() int64 {
	room := in.Memory.On(core.MachineMemory).Run
	if in.Shared && room > 1 {
		return room / 2
	}
	return room
}

// Unfinished is the error of a run that had made something before it ended, and
// MadeIn the folder where that is.
type Unfinished interface{ MadeIn() string }

// Result is what a run of a tool hands back.
type Result struct {
	// Rows are the table a person reads, one entry per declared column. A row
	// whose first cell is empty goes on with what the row above it began.
	// Values in it are data - digests, names, numbers - and are shown as they
	// are in every language, except a size (Column.Bytes).
	Rows [][]string
	// Verdict is the comparison, when the request asked for one.
	Verdict Verdict
	// Notes are what the run has to say besides the table, in the order it
	// says them. Each is one the tool declared.
	Notes []Noted
	// Concluded is the key of the conclusion the run came to, one the tool
	// declared, or nothing.
	Concluded string
	// Data is the same answer typed, for --json. A script reading a digest
	// asks for checksums.sha256 rather than for the second cell of a row.
	Data any
	// Folder is where the run put what it made. A tool that writes names it
	// when it wrote something and leaves it empty when it did not, which is how
	// a surface tells the two apart.
	Folder string
	// Partial is a run that did some of what it was asked and not all - a
	// photo of a hundred that could not be read. What it did stands, the notes
	// name the rest, and a script is told by the exit code.
	Partial bool
}

// Progress is told how much of the work is done, in bytes. The total is what
// the tool expects to read. While it is zero the tool is still finding out what
// there is, and done is how many files it has found so far.
//
// Called from one goroutine at a time, whatever the tool runs beside itself -
// a window's bar is not written for two callers at once, and neither should
// any listener have to be. A tool reading several files at once counts through
// audit.Tally, which keeps that promise.
type Progress func(done, total int64)

// Effect is what a run of a tool does to the disk.
type Effect string

// The two effects.
const (
	// Reads is a tool that opens files and changes nothing.
	Reads Effect = "reads"
	// Writes is a tool that adds a file or a folder of its own. None changes
	// or removes what is already there.
	Writes Effect = "writes"
)

// Descriptor is one tool.
type Descriptor struct {
	// ID is the name after "tfg tool". A public name under untouchable rule 10.
	ID string
	// Follows is the tool whose output this one reads, or nothing. Every list
	// of tools puts it after that one (listed, in order.go), so the window
	// and tfg tool list never offer the second step first.
	Follows string
	// Effect is what a run does to the disk. Every tool says, and Register
	// refuses one that does not: an AI assistant may have been allowed to read
	// and not to write (internal/mcp), so a tool that writes and forgot to say
	// so would write for an assistant nobody allowed to.
	Effect Effect
	// Into is where a tool that writes puts its new files, in a sentence for
	// somebody who is about to start it. A tool that only reads has none.
	Into string
	// Title is what the tool is called where a person picks one from a list, and
	// Action what the button that starts it says.
	Title, Action string
	// Question is what the tool answers, asked the way a person asks it.
	Question string
	// Detail is one sentence on what the tool does.
	Detail string
	// Shows is what a run can answer with, for somebody who has not run it yet: each
	// a thing they will see, starting with a small letter.
	Shows []string
	// Inputs are what it works on, in the order they are given.
	Inputs []Input
	// Settings are how it works, as the same declaration a format's settings
	// are - so the window draws them with DeclaredFields and the command line
	// describes them with Allowed.
	Settings []format.Property
	// Columns are the headings of the table in a result. A tool whose answer
	// is a list of files too long for a table - every file of a folder - has
	// none, and says what it found in notes.
	Columns []Column
	// Notes are everything the tool may say besides the table.
	Notes []Note
	// Conclusions are every answer the tool may come to.
	Conclusions []Conclusion
	// Run does the work, on a request that has been checked and defaulted.
	Run func(ctx context.Context, in Request, progress Progress) (Result, error)
}

// reserved are the words after "tfg tool" that are operations rather than
// tools, so no tool can be called one of them.
var reserved = map[string]bool{"list": true, "show": true}

var registry = core.NewRegistry[Descriptor]("tool", func(id string, known []string) error {
	return &UnknownError{ID: id, Known: known}
})

// Register adds a tool. It panics on a declaration that could not work, the
// way format.Register and damage.Register do: these are faults in the build,
// found by the first test that imports the package.
func Register(d Descriptor) {
	if problem := unusable(d); problem != "" {
		panic(fmt.Sprintf("tool: %q %s", d.ID, problem))
	}
	if format.AnyConditional(d.Settings) {
		panic(fmt.Sprintf("tool: %q declares a setting with a condition, which only a format keeps", d.ID))
	}
	if format.AnyDefaultBy(d.Settings) {
		panic(fmt.Sprintf("tool: %q declares a default by another setting, which only a preset keeps", d.ID))
	}
	for i := range d.Settings {
		format.SortChoices(d.Settings[i].Choices)
	}
	registry.Add(d.ID, d)
}

// unusable is what is wrong with a declaration, or nothing.
func unusable(d Descriptor) string {
	switch {
	case reserved[d.ID]:
		return "is an operation of tfg tool and cannot name a tool"
	case d.Run == nil:
		return "has nothing to run"
	case d.Title == "" || d.Action == "":
		return "has no title or no word for the button that starts it"
	case d.Question == "" || d.Detail == "":
		return "has no question or no sentence describing it"
	case len(d.Shows) == 0:
		return "does not say what a run of it shows"
	case len(d.Columns) == 0 && len(d.Notes) == 0:
		return "declares neither columns nor notes, so a result would have nothing to say"
	}
	if problem := unusableEffect(d); problem != "" {
		return problem
	}
	if problem := unusableInput(d.Inputs); problem != "" {
		return problem
	}
	if problem := unusablePart("column", d.Columns, func(c Column) (string, string) { return c.ID, c.Says }); problem != "" {
		return problem
	}
	if problem := unusablePart("note", d.Notes, func(n Note) (string, string) { return n.ID, n.Says }); problem != "" {
		return problem
	}
	if problem := unusablePart("conclusion", d.Conclusions, func(c Conclusion) (string, string) { return c.ID, c.Says }); problem != "" {
		return problem
	}
	return clashingName(d)
}

// unusableEffect is what is wrong with what a tool says about the disk, or nothing.
func unusableEffect(d Descriptor) string {
	switch {
	case d.Effect != Reads && d.Effect != Writes:
		return "does not say whether it only reads or also writes"
	case (d.Effect == Writes) != (d.Into != ""):
		return "writes without saying where its files go, or says so and writes none"
	}
	return ""
}

// unusableInput is an input no path would ever reach, or nothing.
func unusableInput(inputs []Input) string {
	for i, in := range inputs {
		if in.Many && i < len(inputs)-1 {
			return "takes many paths as " + in.Name + " and declares an input after it, which no path would reach"
		}
	}
	return ""
}

// unusablePart is what is wrong with the columns, the notes or the conclusions a
// tool declares, or nothing. of is the key and the sentence of one.
func unusablePart[T any](kind string, declared []T, of func(T) (id, says string)) string {
	seen := map[string]bool{}
	for _, one := range declared {
		id, says := of(one)
		switch {
		case id == "" || says == "":
			return "declares a " + kind + " without a key or without a sentence"
		case seen[id]:
			return "declares the " + kind + " " + id + " twice"
		}
		seen[id] = true
	}
	return ""
}

// Conclusion is the conclusion of this tool with that key, if it declares one.
func (d Descriptor) Conclusion(id string) (Conclusion, bool) {
	for _, c := range d.Conclusions {
		if c.ID == id {
			return c, true
		}
	}
	return Conclusion{}, false
}

// Failed says whether a result is the answer of a check that found something:
// a comparison that did not match, or a conclusion the tool declared failing.
// One question for both surfaces - the command line ends with VERIFY on it and
// the window colours it - so they cannot disagree about which runs failed.
func (d Descriptor) Failed(r Result) bool {
	if r.Verdict.Outcome == Mismatch {
		return true
	}
	c, ok := d.Conclusion(r.Concluded)
	return ok && c.Fails
}

// NoteSays is the English of a note this tool declares, or nothing.
func (d Descriptor) NoteSays(id string) string {
	for _, n := range d.Notes {
		if n.ID == id {
			return n.Says
		}
	}
	return ""
}

// Finding says whether a note of this tool is something a check holds against what
// it looked at.
func (d Descriptor) Finding(id string) bool {
	for _, n := range d.Notes {
		if n.ID == id {
			return n.Finding
		}
	}
	return false
}

// clashingName is a name declared twice across inputs and settings, which would
// make a request ambiguous and two flags one.
func clashingName(d Descriptor) string {
	seen := map[string]bool{}
	for _, in := range d.Inputs {
		if seen[in.Name] {
			return "declares " + in.Name + " twice"
		}
		seen[in.Name] = true
	}
	for _, p := range d.Settings {
		if seen[p.Name] {
			return "declares " + p.Name + " twice"
		}
		seen[p.Name] = true
	}
	return ""
}

// Get is one tool by its id.
func Get(id string) (Descriptor, error) { return registry.Get(id) }

// All is every tool, by id, except that a tool following another comes after
// it (listed). The window offers them in this order and opens on the first.
func All() []Descriptor { return listed(registry.All()) }

// Names is the id of every tool, sorted.
func Names() []string { return registry.IDs() }

// SettingNames is what a tool takes, in the declared order.
func (d Descriptor) SettingNames() []string {
	return format.NamesOf(d.Settings)
}

// CheckEach is every problem with a request, inputs first, in a stable order -
// all of them rather than the first, so a form can mark every box at once.
func (d Descriptor) CheckEach(in Request) []error {
	var bad []error
	for _, want := range d.Inputs {
		if len(in.Paths(want)) == 0 {
			bad = append(bad, &MissingInputError{Tool: d.ID, Input: want})
		}
	}
	for _, err := range format.CheckStated(d.ID, d.Settings, in.Values, nil) {
		bad = append(bad, &SettingError{Err: err})
	}
	return bad
}

// Start checks a request, fills in the defaults and runs the tool.
//
// The only way in. A surface that called Run itself would hand a tool a value
// nobody checked, and each tool would then have to repeat what the declaration
// already says.
func (d Descriptor) Start(ctx context.Context, in Request, progress Progress) (Result, error) {
	if bad := d.CheckEach(in); len(bad) > 0 {
		return Result{}, bad[0]
	}
	values := make(map[string]string, len(d.Settings))
	for _, p := range d.Settings {
		values[p.Name] = p.Default
		if given := in.Values[p.Name]; given != "" {
			values[p.Name] = given
		}
	}
	if progress == nil {
		// Nobody is shown the progress, and a tool reports it all the same.
		progress = func(int64, int64) {}
	}
	in.Values = values
	result, err := d.Run(ctx, in, progress)
	if err != nil {
		return result, err
	}
	// A note nobody declared has no words in any language, so a window would
	// show a key. Refused loudly, as a fault in the build, rather than shown.
	for _, n := range result.Notes {
		if d.NoteSays(n.ID) == "" {
			return Result{}, core.Defect(fmt.Errorf("the tool %s said a note it never declared (%s). This is a fault in the build", d.ID, n.ID))
		}
	}
	// The same for a conclusion: one nobody declared has no words and no
	// answer to which exit code it is.
	if _, ok := d.Conclusion(result.Concluded); result.Concluded != "" && !ok {
		return Result{}, core.Defect(fmt.Errorf("the tool %s came to a conclusion it never declared (%s). This is a fault in the build", d.ID, result.Concluded))
	}
	return result, nil
}
