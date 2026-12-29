package preset

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/textenc"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

const (
	encodingID = "text-encoding"
	// sampleParam is not called size, and that is forced rather than chosen: a
	// preset parameter is a flag, --size is already one, and the build refuses
	// a preset that shadows it. See clashingParameter in internal/cli.
	sampleParam   = "sample"
	defaultSample = "4kb"

	encodingGroup   = "encoding"
	lineEndingGroup = "line-endings"

	// lineEndingSetting is the second axis. Written here rather than imported,
	// because no package owns the name the way textenc owns the first one - csv
	// declares a constant for it and log writes the string. What keeps this
	// honest is not the spelling but the guard: the set is built from whatever
	// the registry says carries this setting, so a format that gains it joins
	// the set and a renamed setting empties the group and reddens.
	lineEndingSetting = "line_ending"

	// encodingQuestion is announced by the preset AND written into the header
	// of an ejected recipe. Named once rather than typed twice.
	encodingQuestion = "Does my reader know which encoding a file is in, or is it guessing?"
)

func init() {
	Register(Preset{
		ID:       encodingID,
		Title:    "Text encoding",
		Question: encodingQuestion,

		Parameters: []format.Property{
			{
				Name: sampleParam, Kind: format.PropertySize,
				Default: defaultSample,
				Detail: "How big each file of the set is. UTF-16 stores two bytes for every " +
					"character, so an odd number is refused.",
			},
		},

		Requires: []string{"MVP"},
		Catches: []string{
			"a reader that assumes UTF-8 and shows a UTF-16 file with gaps between the letters, or as rows of boxes",
			"a byte order mark read as content, so the first field of an import starts with three stray characters",
			"an importer that guesses the encoding from the opening bytes and guesses differently for a longer file",
			"a CRLF file split into rows with an empty row after each one, or a carriage return kept inside the last field",
		},

		Says:   saidAboutTheEncodingSet,
		Expand: expandTextEncoding,
	})
}

// textFile is one file of the set: a format, the settings that make it what it
// is, and what a reasonably built reader should do with it.
type textFile struct {
	desc  format.Descriptor
	group string
	props map[string]string
	// label is what the file is named after - the setting that distinguishes it
	// from its neighbours, such as "utf-16le_bom" or "crlf".
	label            string
	expected, reason string
}

func (f textFile) id() string {
	return strings.ReplaceAll(f.group, "-", "_") + "_" + f.desc.ID + "_" + f.label
}

func (f textFile) name() string { return f.label + f.desc.Extension }

func (f textFile) draft(size int64) recipe.TargetDraft {
	return recipe.TargetDraft{
		ID: f.id(), Format: f.desc.ID, Count: "1",
		Size: strconv.FormatInt(size, 10), Name: f.name(), Group: f.group,
		Purpose:  f.purpose(),
		Expected: f.expected, ExpectedReason: f.reason,
		Properties: f.props,
	}
}

// purpose is what the instructions say about the file, worked out from the
// settings that make it what it is - so a format or an encoding the registry
// gains later is described rather than left blank.
func (f textFile) purpose() string {
	name := aFile(f.desc)
	if ending, ok := f.props[lineEndingSetting]; ok {
		return f.endingPurpose(name, ending)
	}
	encoding := strings.ToUpper(f.props[textenc.Setting])
	mark := ""
	switch f.props[textenc.SettingBOM] {
	case "true":
		mark = " that starts with a byte order mark"
	case "false":
		mark = " with no byte order mark"
	}
	if f.props[textenc.Setting] == textenc.UTF8 && f.props[textenc.SettingBOM] == "true" {
		return fmt.Sprintf("%s in UTF-8%s. Your reader should take it - the mark is legal, "+
			"and one shown as three stray characters, or carried into the first field of an import, is a fault.", name, mark)
	}
	if f.props[textenc.Setting] == textenc.UTF8 {
		return fmt.Sprintf("%s in UTF-8%s. Your reader should take it and show every character right.", name, mark)
	}
	return fmt.Sprintf("%s in %s%s, two bytes for every character. "+
		"Whether your reader takes UTF-16 at all is its own policy - check that it reads the text right or refuses it clearly, and never shows it as one character in three.", name, encoding, mark)
}

// endingPurpose is purpose for the line ending half.
func (f textFile) endingPurpose(name, ending string) string {
	own, _ := declared(f.desc, lineEndingSetting)
	switch {
	case f.expected != "accept":
		return fmt.Sprintf("%s whose lines end in %s, while this format uses %s. "+
			"Some readers refuse it and some read it wrong - check that yours reads every line right or refuses the file clearly.",
			name, endingNames[ending], endingNames[own.Default])
	case !slices.Contains(eitherEnding, f.desc.ID):
		return fmt.Sprintf("%s whose lines end in %s, the ending this format uses. Your reader should take it.", name, endingNames[ending])
	case ending == "crlf":
		return fmt.Sprintf("%s whose lines end in CR LF, the way Windows and Excel write them. "+
			"Your reader should take it - one that splits lines on LF alone keeps a carriage return at the end of every line.", name)
	default:
		return fmt.Sprintf("%s whose lines end in %s. Your reader should take it - "+
			"both endings are legal, and a reader that expects the other one sees a single long line or an empty one after each.", name, endingNames[ending])
	}
}

// endingNames are the two line endings as a sentence says them.
var endingNames = map[string]string{"crlf": "CR LF", "lf": "LF"}

// eitherEnding are the formats whose readers take both line endings, so the
// set says accept for both. Of any other format only the ending it writes by
// itself is stated: RFC 5545 and RFC 6350 ask for CR LF, and a shell that reads
// an .env file with CR LF keeps a carriage return in every value (measured
// 2026-12-23). A format added later is left open until somebody measures it,
// which is what MF5 asks for.
var eitherEnding = []string{"csv", "ini", "log", "ps1", "srt"}

// aFile is one file of a format as the opening of a sentence.
func aFile(desc format.Descriptor) string {
	return "A" + core.ArticleFor(desc.Name)[1:] + " " + desc.Name + " file"
}

// carrying is every format in this build that declares all of these settings.
//
// Asked of the registry rather than written down, which is the whole shape of
// this preset. The card for it, written on 2026-09-08, said the set was
// "utf-8 / utf-16 times a byte order mark times CRLF and LF on txt, md, csv and
// log" - and that set does not exist: txt has no line ending, csv has no
// encoding, and the two axes have no format in common. A list copied by hand
// goes stale green, so this one is not copied.
func carrying(settings ...string) []format.Descriptor {
	var out []format.Descriptor
	for _, id := range format.IDs() {
		desc, err := format.Get(id)
		if err == nil && declaresAll(desc, settings) {
			out = append(out, desc)
		}
	}
	return out
}

// declaresAll says whether one format has every one of these settings.
func declaresAll(desc format.Descriptor, settings []string) bool {
	for _, want := range settings {
		if _, ok := declared(desc, want); !ok {
			return false
		}
	}
	return true
}

// declared is one setting of a format as the format declares it.
func declared(desc format.Descriptor, name string) (format.Property, bool) {
	for _, p := range desc.Properties {
		if p.Name == name {
			return p, true
		}
	}
	return format.Property{}, false
}

// encodingCells is the encoding half of the set, with the combinations this
// build refuses left out and named.
//
// The product is not full and cannot be generated blind. XML in UTF-16 has to
// open with a byte order mark - the specification says so and the format
// refuses the combination - so two cells of eighteen do not exist. Generating
// them would refuse the whole set over a cell nobody asked for and nobody could
// remove, because we laid it out rather than them.
//
// Which cells those are is asked of the format rather than written here. The
// rule belongs to XML today and the next text format may have its own.
func encodingCells() (files []textFile, left []core.Said) {
	for _, desc := range carrying(textenc.Setting) {
		kept, dropped := cellsOfFormat(desc)
		files = append(files, kept...)
		left = append(left, dropped...)
	}
	return files, left
}

// cellsOfFormat is the encoding half for one format.
func cellsOfFormat(desc format.Descriptor) (files []textFile, left []core.Said) {
	enc, _ := declared(desc, textenc.Setting)
	for _, name := range enc.Choices {
		kept, dropped := cellsOfEncoding(desc, name)
		files = append(files, kept...)
		left = append(left, dropped...)
	}
	return files, left
}

// cellsOfEncoding is one format in one encoding, with and without a mark.
func cellsOfEncoding(desc format.Descriptor, encoding string) (files []textFile, left []core.Said) {
	for _, mark := range marks(desc) {
		props := map[string]string{textenc.Setting: encoding}
		label := encoding
		if mark != "" {
			props[textenc.SettingBOM] = mark
		}
		if mark == "true" {
			label += "_bom"
		}
		if why := refusedOutright(desc, props); !why.IsZero() {
			left = append(left, core.Says("preset.LeftOutAs", "%s as %s (%s)", core.A("Format", desc.ID), core.A("As", label), core.A("Why", why)))
			continue
		}
		files = append(files, textFile{
			desc: desc, group: encodingGroup, props: props, label: label,
			expected: outcomeFor(encoding), reason: reasonFor(encoding),
		})
	}
	return files, left
}

// marks is the byte order mark axis for one format, or one empty entry for a
// format that has an encoding and no mark to go with it.
//
// Both spellings rather than the declared choices, because a bool declares no
// closed set and a window draws it as a switch with two positions.
func marks(desc format.Descriptor) []string {
	if _, ok := declared(desc, textenc.SettingBOM); !ok {
		return []string{""}
	}
	return []string{"false", "true"}
}

// outcomeFor and reasonFor are the owner's decision of 2026-09-22, and the
// line they draw is between what every reader has to handle and what is
// somebody's declared policy.
//
// UTF-8 is the one encoding a modern reader cannot decline, with or without a
// mark: the mark is legal there, and a reader showing it as stray characters
// has a defect we can name. Whether a system handles UTF-16 at all is its own
// policy - "text uploads, UTF-8 only" is a correct system, not a broken one -
// and MF5 says we do not invent that answer.
func outcomeFor(encoding string) string {
	if encoding == textenc.UTF8 {
		return "accept"
	}
	return "unspecified"
}

func reasonFor(encoding string) string {
	if encoding == textenc.UTF8 {
		return ""
	}
	return "encoding_invalid"
}

// endingOutcome is what a reader should do with a line ending, and the reason
// when that is its own policy: every reader takes the usual ending of a format,
// and the other one only where both are in everyday use.
func endingOutcome(desc format.Descriptor, usual bool) (outcome, reason string) {
	if usual || slices.Contains(eitherEnding, desc.ID) {
		return "accept", ""
	}
	return "unspecified", "content_malformed"
}

// endingsOf is the line endings a format can be written with. nacha can be
// written with none at all, which is one long line rather than an ending to ask
// a reader about.
func endingsOf(p format.Property) []string {
	return slices.DeleteFunc(slices.Clone(p.Choices), func(name string) bool { return endingNames[name] == "" })
}

// lineEndingCells is the other half, and it is a separate half rather than a
// second axis of the first.
//
// ini and srt carry both settings and are asked about each alone: a reader
// takes the two apart one after the other, so their product is more files and
// no more answers. The set says out loud when a build has no format with both,
// because "where is the UTF-16 CSV" is the first question somebody reading it
// asks.
func lineEndingCells() []textFile {
	var out []textFile
	for _, desc := range carrying(lineEndingSetting) {
		ending, _ := declared(desc, lineEndingSetting)
		for _, name := range endingsOf(ending) {
			outcome, reason := endingOutcome(desc, name == ending.Default)
			out = append(out, textFile{
				desc:     desc,
				group:    lineEndingGroup,
				props:    map[string]string{lineEndingSetting: name},
				label:    name,
				expected: outcome, reason: reason,
			})
		}
	}
	return out
}

// refusedOutright is why this format will not take these settings at any size,
// or empty when it will.
//
// The format answers rather than this file. Asked at the size the format itself
// names as its smallest for these settings, so a refusal that comes back is
// about the settings and not about the room they need.
func refusedOutright(desc format.Descriptor, props map[string]string) core.Said {
	r := format.Request{Label: true, Properties: props}
	r.Bytes = format.SmallestRemembered(desc, r)
	_, err := desc.Plan(r)
	var bad *format.PropertyValueError
	if !errors.As(err, &bad) {
		return core.Said{}
	}
	// The reason alone where the format declares one. What the refusal says to change
	// is a setting this preset chose, and nobody can change it.
	value := func(name string) string { return props[name] }
	for _, r := range desc.Requirements() {
		if r.Refusal(desc.ID, desc.Properties, value) != nil {
			return r.Because
		}
	}
	return bad.Reason
}

// evenEnough refuses a size no file of this set could have.
//
// A whole file in UTF-16 has an even number of bytes, so an odd sample is not a
// file too small - it is a value that cannot be written, and the difference
// matters to the person reading the refusal. Left to the run it would arrive as
// a complaint about one file of twenty, with a floor a byte above what was
// asked for and advice to raise it.
//
// The codec answers, and it is asked without a mark so that the only thing left
// that can refuse is the width. The numbers in the message are its own.
func evenEnough(size int64) error {
	for _, name := range encodingsInTheSet() {
		codec, err := textenc.Parse(encodingID, map[string]string{textenc.Setting: name})
		if err != nil {
			continue
		}
		var below *format.BelowMinimumError
		if errors.As(codec.Check(encodingID, size), &below) {
			return &ImpossibleError{
				Preset:  encodingID,
				Setting: sampleParam,
				Detail:  core.Says("preset.TheSetHoldsFilesInAnd", "the set holds files in %s, and %s", core.A("Name", name), core.A("Reason", below.Reason)),
				Hint:    core.Says("preset.SetTheSettingToBOr", "Set the {setting} to %d B or %d B.", core.A("Size", size-1), core.A("Minimum", below.Minimum)),
			}
		}
	}
	return nil
}

// encodingsInTheSet is every encoding any format of this set is written in,
// once each and in the order the formats declare them.
func encodingsInTheSet() []string {
	var out []string
	seen := map[string]bool{}
	for _, desc := range carrying(textenc.Setting) {
		enc, _ := declared(desc, textenc.Setting)
		out = appendUnseen(out, seen, enc.Choices)
	}
	return out
}

func appendUnseen(out []string, seen map[string]bool, more []string) []string {
	for _, name := range more {
		if !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	return out
}

// roomEnough refuses the whole set when any one file of it is out of reach.
//
// The same rule as the boundary set, and the same reason: a set missing four of
// its twenty files still looks like a set, and the four that are missing are
// whichever ones the reader was weakest at. The floor named is the highest of
// them, because raising the sample to the first one would only produce the next
// refusal. A ceiling is the lowest one, for the same reason.
func roomEnough(files []textFile, size int64) error {
	var floor, ceiling int64
	var tallest, shortest textFile
	for _, f := range files {
		least, most := outOfReach(f, size)
		if least > floor {
			floor, tallest = least, f
		}
		if most > 0 && (ceiling == 0 || most < ceiling) {
			ceiling, shortest = most, f
		}
	}
	if ceiling > 0 {
		return &ImpossibleError{
			Preset:  encodingID,
			Setting: sampleParam,
			Detail:  core.Says("preset.WrittenAsCannotBeLargerThan", "%s written as %s cannot be larger than %d B, and every file of this set is the same size", core.A("ID", strings.ToUpper(shortest.desc.ID)), core.A("Label", shortest.label), core.A("Ceiling", ceiling)),
			Hint:    core.Says("preset.UseASettingOfAtMost", "Use a {setting} of %d B or less.", core.A("Most", ceiling)),
		}
	}
	if floor == 0 {
		return nil
	}
	return &ImpossibleError{
		Preset:  encodingID,
		Setting: sampleParam,
		Detail:  core.Says("preset.WrittenAsCannotBeSmallerThan", "%s written as %s cannot be smaller than %d B, and every file of this set is the same size", core.A("ID", strings.ToUpper(tallest.desc.ID)), core.A("Label", tallest.label), core.A("Floor", floor)),
		Hint:    core.Says("preset.SetTheSettingToBOr2", "Set the {setting} to %d B or more.", core.A("Floor", floor)),
	}
}

// outOfReach is the smallest size a file takes when this one is too small for
// it, or the largest when it is too large. Both are 0 when the size will do.
func outOfReach(f textFile, size int64) (least, most int64) {
	r := format.Request{Bytes: size, Label: true, Properties: f.props}
	_, err := f.desc.Plan(r)
	if err == nil {
		return 0, 0
	}
	var above *format.AboveMaximumError
	if errors.As(err, &above) {
		return 0, above.Maximum
	}
	return format.SmallestRemembered(f.desc, r), 0
}

// saidAboutTheEncodingSet names what the set does not hold.
//
// Two silences, and untouchable rule 6 is about both. The combinations this
// build refuses are left out, so a set of sixteen arrives where eighteen were
// described. And the two halves look like one grid and are not - somebody
// reading the file list will look for the UTF-16 CSV that no format in this
// build can produce.
func saidAboutTheEncodingSet(Args) []core.Said {
	var out []core.Said
	cells, left := encodingCells()
	if len(left) > 0 {
		out = append(out, core.Says("preset.EncodingLeftOut",
			"this build refuses %s of the encoding set, so it holds %s rather than %d. Left out: %s.",
			core.A("Refused", core.SaysN("preset.Combinations", "%d combination", "%d combinations", core.A("Count", len(left)))),
			core.A("Holds", core.SaysN("preset.Files", "%d file", "%d files", core.A("Count", len(cells)))),
			core.A("Described", len(cells)+len(left)), core.A("Left", core.Sentences(left))))
	}
	if both := carrying(textenc.Setting, lineEndingSetting); len(both) == 0 {
		out = append(out, core.Says("preset.EncodingNoGrid",
			"no format in this program has both an encoding and a line ending to choose, so this set is made of two parts and not of every pair of the two. Encodings: %s. Line endings: %s.",
			core.A("Encodings", strings.Join(idsOf(carrying(textenc.Setting)), ", ")),
			core.A("LineEndings", strings.Join(idsOf(carrying(lineEndingSetting)), ", "))))
	}
	return out
}

func idsOf(descs []format.Descriptor) []string {
	out := make([]string, 0, len(descs))
	for _, d := range descs {
		out = append(out, d.ID)
	}
	return out
}

func expandTextEncoding(args Args) ([]byte, error) {
	size, err := core.ParseSize(args[sampleParam])
	if err != nil {
		return nil, paramCause(sampleParam, err)
	}
	// Before the files are laid out, because this refusal is about the value
	// somebody typed and the one below it is about the set that value asks for.
	if err := evenEnough(size); err != nil {
		return nil, err
	}

	cells, _ := encodingCells()
	files := append(cells, lineEndingCells()...)
	if len(files) == 0 {
		return nil, &ImpossibleError{
			Preset: encodingID,
			Detail: core.Says("preset.NoFormatInThisBuildCarries", "no format in this program has an encoding or a line ending to choose, so there is no set to build"),
			Hint:   core.Says("preset.RunTfgFormatsToSeeWhat", "Run \"tfg formats\" to see what this build has."),
		}
	}
	if err := roomEnough(files, size); err != nil {
		return nil, err
	}

	targets := make([]recipe.TargetDraft, 0, len(files))
	for _, f := range files {
		targets = append(targets, f.draft(size))
	}
	return plan{preset: encodingID, question: encodingQuestion, targets: targets}.source()
}
