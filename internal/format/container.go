package format

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// What a container is, apart from the format it writes: how it names its
// contents, and the three ways asking a format for contents can be refused.
// Split out of format.go on 2026-10-07, when eml - the first container that is
// not an archive - pushed that file past the size the shape guard allows.

// Members is how a container names the settings for contents of one format.
type Members struct {
	Count, Format, Size string
}

// NotAContainerError is contains asked of a format that holds nothing.
type NotAContainerError struct {
	Format     string
	Containers []string
}

// What happened, what can do it instead, and what to do about it.
func (e *NotAContainerError) What() string { return e.what().String() }

func (e *NotAContainerError) what() core.Said {
	return core.Says("format.NotAContainer", "%s holds no other files, so it cannot take contains", core.A("Format", e.Format))
}

func (e *NotAContainerError) Why() string { return e.why().String() }

func (e *NotAContainerError) why() core.Said {
	return core.Says("format.NotAContainerWhy", "the formats that can are %s", core.A("Containers", strings.Join(e.Containers, ", ")))
}

func (e *NotAContainerError) Instead() string { return e.instead().String() }

func (e *NotAContainerError) instead() core.Said {
	return core.Says("format.NotAContainerFix", "Drop contains, or change the format")
}

// Parts is what happened, why and what to do instead, for a reader that lays
// them out apart and in its own language.
func (e *NotAContainerError) Parts() (what, why, instead core.Said) {
	return e.what(), e.why(), e.instead()
}

func (e *NotAContainerError) Error() string { return e.Said().String() }

// Said is the whole refusal, for a window that says it in its own language.
func (e *NotAContainerError) Said() core.Said {
	return core.Says("format.NotAContainerWhole", "%s - %s. %s", core.A("What", e.what()), core.A("Why", e.why()), core.A("Fix", e.instead()))
}

// ContentsConflictError is contains stated beside format properties saying the
// same thing. Picking one would build a container holding something other than
// what the recipe says, and the recipe is what somebody reads in a review.
//
// It speaks of files rather than of an archive since a mail message became a
// container (review of #173).
type ContentsConflictError struct {
	Format string
	Keys   []string
}

func (e *ContentsConflictError) Error() string { return e.Said().String() }

// Said is the refusal, for a window that says it in its own language.
func (e *ContentsConflictError) Said() core.Said {
	if len(e.Keys) == 1 {
		return core.Says("format.ContentsConflictOne",
			"%s: contains and the %s property both say which files it holds. Keep contains and drop the property, or the other way round",
			core.A("Format", e.Format), core.A("Key", e.Keys[0]))
	}
	return core.Says("format.ContentsConflict",
		"%s: contains and the %s properties both say which files it holds. Keep contains and drop the properties, or the other way round",
		core.A("Format", e.Format), core.A("Keys", strings.Join(e.Keys, ", ")))
}

// NestingUnsupportedError is a container asked to hold its own format.
//
// A legitimate test case that needs a depth limit before it is allowed, and
// there is none yet. It says that rather than pretending the format is unknown.
type NestingUnsupportedError struct {
	Format string
}

func (e *NestingUnsupportedError) Error() string { return e.Said().String() }

// Said is the refusal, for a window that says it in its own language.
func (e *NestingUnsupportedError) Said() core.Said {
	return core.Says("format.NestingUnsupported",
		"%s cannot hold %s yet - a file inside a file of its own format needs a depth limit first. Hold a different format, or make the inner file its own target",
		core.A("Format", e.Format), core.A("Inner", e.Format))
}

// MemberRefusedError is a file a container carries that its own format
// refused to make - too small for it, a value it does not take. The refusal is
// about that file, and it says which one.
//
// It does not unwrap to the file's own refusal, on purpose. Wrapped with %w,
// a PNG refusing 1 B read as the container refusing its size to everything
// that asks errors.As for one: the engine raised the size of the container 64
// times and gave up with a fault of the program (O378, measured on 2026-12-15
// in zip, targz, eml, pdf, html and rtf). The sentence carries the file's own
// refusal whole.
type MemberRefusedError struct {
	said core.Said
	// member is the file's own refusal, read for its parts and never
	// unwrapped.
	member error
}

// MemberRefused is what a container gives back when planning a file it
// carries failed with err: a stop as the stop, a fault of the program as a
// fault, and a refusal as a MemberRefusedError saying said - the container's
// sentence about the file, which takes err with %w for its words.
func MemberRefused(ctx context.Context, said core.Said, err error) error {
	if stop := ctx.Err(); stop != nil {
		return stop
	}
	if core.IsDefect(err) {
		return core.Refuse(said)
	}
	return &MemberRefusedError{said: said, member: err}
}

func (e *MemberRefusedError) Error() string { return e.said.String() }

// Said is the whole refusal, for a window that says it in its own language.
func (e *MemberRefusedError) Said() core.Said { return e.said }

// What is the container's sentence with the file's own what in place of the
// file's whole refusal, and Why and Instead are the file's. A report that lays
// a refusal out in parts (tfg validate --json) gave the parts of the file
// alone until 2026-12-15, with nothing saying it was a file inside.
//
// Only a refusal that is itself in parts is read for them, and only while the
// sentence ends with it - the layouts of every container take the file's
// refusal last. Anything else is the whole sentence with no parts.
func (e *MemberRefusedError) What() string {
	whole := e.said.String()
	parted, ok := e.parted()
	if !ok {
		return whole
	}
	return strings.TrimSuffix(whole, e.member.Error()) + parted.What()
}

func (e *MemberRefusedError) Why() string {
	if parted, ok := e.parted(); ok {
		return parted.Why()
	}
	return ""
}

func (e *MemberRefusedError) Instead() string {
	if parted, ok := e.parted(); ok {
		return parted.Instead()
	}
	return ""
}

// parted is the file's own refusal in parts, when it is one and the
// container's sentence ends with it.
func (e *MemberRefusedError) parted() (inParts, bool) {
	parted, ok := e.member.(inParts)
	return parted, ok && strings.HasSuffix(e.said.String(), e.member.Error())
}

// inParts is a refusal that says what happened, why and what to do instead
// apart, for a reader that lays them out apart.
type inParts interface {
	What() string
	Why() string
	Instead() string
}

// Containers lists the formats that accept contains, for a message that tells
// somebody what to write instead.
func Containers() []string {
	mu.RLock()
	defer mu.RUnlock()
	var out []string
	for id, d := range registry {
		if d.Container != nil {
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}

// OneAtATime is what a container that writes the files inside it one after
// another holds at once, for the memory setting: the most any one of them holds
// (Plan.Holds). Never their sum - the second picture is written after the
// first has gone - and never nothing, because each of the five containers that
// hold pictures codes them while it writes (zip, targz, htmlfile, rtf and eml,
// docs/STABILITY-REVIEW-2026-10-26.md section 12.0). A container inside a
// container passes its own number up, so the deepest picture is the one that
// counts.
func OneAtATime[T any](inside []T, plan func(T) Plan) int64 {
	var most int64
	for _, f := range inside {
		most = max(most, plan(f).Holds)
	}
	return most
}

// insidePrefix starts the code of a note a container carries for the files
// inside it. inside_label_omitted is label_omitted said by a file the
// container holds and never by the container itself, so a script reading the
// code of a zip's note cannot take it for the zip's own (O377, the owner's
// choice of 2026-12-15 between three shapes, docs/MANIFEST.md on notes).
const insidePrefix = "inside_"

// insideExamples is how many files inside a note names before it counts the
// rest - the number the notes of a run are grouped with, for the same reason
// (manifest.noteExamples).
const insideExamples = 3

// NotesInside is what a container says about the notes of the files it
// carries: one note for each code, counting the files that carry it, naming
// the first few and saying the first one's own sentence. of gives each file's
// name inside the container and its plan.
//
// Every note of every file until 2026-12-15 was dropped, so a zip of PNGs too
// small for their labels said nothing of it in the manifest (O377). One note a
// file was not the answer: a container holds up to 10 000 of them, each note
// with its own sizes in the sentence, which grouping by sentence cannot fold.
// One a code keeps a container at a handful whatever it holds.
//
// A container inside a container passes its notes up whole: the code keeps
// its one prefix and the names get the inner container's name in front.
func NotesInside[T any](inside []T, of func(int, T) (string, Plan)) []Note {
	g := gathering{byCode: map[string]*gathered{}}
	for i, f := range inside {
		name, plan := of(i, f)
		for _, n := range plan.Notes {
			g.add(name, n)
		}
	}
	out := make([]Note, 0, len(g.order))
	for _, code := range g.order {
		in := g.byCode[code]
		out = append(out, Note{Code: code, Detail: in.said(), inside: in})
	}
	return out
}

// PictureName is how a note names a picture a page or a document shows, which
// has no file name of its own: the way a mail message names the same picture,
// counted from 1 in the order they are shown.
func PictureName(place int, extension string) string {
	return fmt.Sprintf("inline_%04d%s", place+1, extension)
}

// gathering is the notes of one container's files, by code, in the order
// each code was first seen.
type gathering struct {
	byCode map[string]*gathered
	order  []string
}

// gathered is one code of the notes inside a container.
type gathered struct {
	// code is the note the files said of themselves, without the prefix.
	code string
	// files is how many carry it, names the first insideExamples of them by
	// their path inside.
	files int
	names []string
	// first is the first file's own sentence, said beside its name.
	firstName string
	first     core.Said
}

// add counts one note of the file name inside.
func (g *gathering) add(name string, n Note) {
	one := gathered{code: n.Code, files: 1, names: []string{name}, firstName: name, first: n.Detail}
	if in := n.inside; in != nil {
		one = gathered{code: in.code, files: in.files, firstName: name + "/" + in.firstName, first: in.first}
		for _, inner := range in.names {
			one.names = append(one.names, name+"/"+inner)
		}
	}
	code := insidePrefix + one.code
	had, ok := g.byCode[code]
	if !ok {
		g.byCode[code], g.order = &one, append(g.order, code)
		return
	}
	had.files += one.files
	for _, name := range one.names {
		if len(had.names) < insideExamples {
			had.names = append(had.names, name)
		}
	}
}

// said is the note's sentence.
func (in *gathered) said() core.Said {
	if in.files == 1 {
		return core.Says("format.InsideNoteOne", "One file inside, %s, carries the note %s: %s",
			core.A("Name", in.firstName), core.A("Code", in.code), core.A("Note", in.first))
	}
	if more := in.files - len(in.names); more > 0 {
		return core.Says("format.InsideNotesMore", "%d files inside carry the note %s: %s and %d more. The first, %s: %s",
			core.A("Count", in.files), core.A("Code", in.code), core.A("Names", strings.Join(in.names, ", ")),
			core.A("More", more), core.A("Name", in.firstName), core.A("Note", in.first))
	}
	return core.Says("format.InsideNotes", "%d files inside carry the note %s: %s. The first, %s: %s",
		core.A("Count", in.files), core.A("Code", in.code), core.A("Names", strings.Join(in.names, ", ")),
		core.A("Name", in.firstName), core.A("Note", in.first))
}
