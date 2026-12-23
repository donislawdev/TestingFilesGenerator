// Package srt generates SubRip subtitles, numbered cues with a start and an
// end.
//
// The program that named the format never wrote it down, so the readers are
// the standard: measured on 2026-12-23 with
// tools/probes/text-formats-readers.py against the srt, pysrt and pysubs2
// packages of Python and against ffmpeg. The default file is one all four read
// the same way, at every size.
package srt

import (
	"strconv"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/entryfile"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/textenc"
)

const id = "srt"

// Setting names. Public names, so each is spelled once.
const (
	CueLines = "cue_lines"
	Tags     = "tags"
)

// The values of tags beside none.
const (
	noTags   = "none"
	basic    = "basic"
	position = "position"
)

func init() {
	entryfile.Register(format.Descriptor{
		ID:         id,
		Name:       "SubRip subtitles",
		Extension:  ".srt",
		MediaType:  "application/x-subrip", // the name players and Matroska use, nothing is registered
		Padding:    format.PaddingChannel{Name: "the text of the last cue"},
		Label:      format.LabelVisible,
		Oracle:     "python-pysubs2",
		Properties: properties(),
	}, layout)
}

func properties() []format.Property {
	return append([]format.Property{
		{
			Name: CueLines, Kind: format.PropertyInt,
			Min: 1, Max: 20, Default: "2",
			Detail: "How many lines of text every subtitle has. Two is what subtitlers keep to, and a player draws more of them over the picture.",
		},
		{
			Name: Tags, Kind: format.PropertyChoice,
			Choices: []string{noTags, basic, position}, Default: noTags,
			Detail: "Which markup the first line of every subtitle carries. Styles and colour are italics, bold, underline and a colour in turn, " +
				"and position on the screen puts the subtitle at a place of the picture with {\\an8}. " +
				"A player that does not know the markup shows it as text.",
		},
		entryfile.LettersSetting("the subtitles"),
		entryfile.LineEndingSetting(entryfile.CRLF, "SubRip is a Windows program and writes crlf, and other programs often write lf."),
	}, append(textenc.Axes(textenc.Setting, textenc.SettingBOM), entryfile.PitfallSetting(
		"One thing readers of subtitles disagree about, in the first subtitles of the file. "+
			"Subtitles without numbers have none in the whole file, which ffmpeg refuses, "+
			"and times past 99 hours start the whole file at the hundredth hour. "+
			"At an empty line inside a subtitle some readers end it, and ffmpeg leaves out a subtitle without text.",
		pitfalls))...)
}

// trouble is the first cues of a file with a pitfall. A number stands for the
// milliseconds of a cue's slot.
type trouble []struct {
	from, to int64
	text     string
}

// slot is how long a cue and the gap after it take, in milliseconds, unless
// the file is so large that its cues would run past the hundredth hour.
const slot = 4000

// The pitfalls, by the value that asks for them. The empty ones change every
// cue of the file instead of adding one.
var pitfalls = map[string]trouble{
	"dot-in-time":      {{0, 3000, "The times of this subtitle have a dot"}},
	"empty-cue":        {{0, 3000, ""}},
	"empty-line":       {{0, 3000, "First line\n\nThird line"}},
	"end-before-start": {{3000, 1000, "This subtitle ends before it starts"}},
	"no-numbers":       {},
	"overlap":          {{0, 7000, "This subtitle is still shown"}, {4000, 7000, "when this one starts"}},
	"past-99-hours":    {},
}

func layout(v entryfile.Values, r format.Request) (entryfile.Layout, error) {
	codec, err := textenc.Parse(id, r.Properties)
	if err != nil {
		return entryfile.Layout{}, err
	}
	first := pitfalls[v.Of(entryfile.Pitfall)]
	s := style{Values: v, clock: newClock(r.Bytes, int64(len(first)), v.Has("past-99-hours"))}
	return entryfile.Layout{
		ID: id, Name: "SRT", Codec: codec,
		Head:       func(string) string { return s.head(first) },
		Taken:      int64(len(first)),
		Entry:      s.cue,
		Why:        core.Says("srt.HoldsWholeCues", "a file holds whole subtitles, and one of them needs that much"),
		Properties: v.Facts(),
		Notes:      s.notes(),
	}, nil
}

// notes is what a person has to know about a file too large for its subtitles
// to be shown within ninety nine hours.
func (s style) notes() []format.Note {
	if !s.clock.late || s.Has("past-99-hours") {
		return nil
	}
	return []format.Note{{
		Code:   "times_past_99_hours",
		Detail: core.Says("srt.TimesPast99Hours", "A file of this size holds so many subtitles that the last ones may start past 99 hours, which some players read as another time."),
	}}
}

// style is how this file writes a cue.
type style struct {
	entryfile.Values
	clock clock
}

// head is the cues of a pitfall, written out.
func (s style) head(first trouble) string {
	comma := ","
	if s.Has("dot-in-time") {
		comma = "."
	}
	var out []byte
	for i, c := range first {
		out = strconv.AppendInt(out, int64(i+1), 10)
		out = append(s.clock.span(append(out, '\n'), c.from, c.to, comma), '\n')
		out = append(append(out, c.text...), "\n\n"...)
	}
	return strings.ReplaceAll(string(out), "\n", s.EOL())
}

// cue is one subtitle. The first one carries the label as a line of its own,
// because the format has no place for a comment.
func (s style) cue(label string) entryfile.Entry {
	eol := entryfile.Text(s.EOL())
	var before []entryfile.Piece
	if !s.Has("no-numbers") {
		before = append(before, entryfile.Number(), eol)
	}
	before = append(before, s.clock.piece(), eol)
	if label != "" {
		before = append(before, entryfile.OnlyFirst(entryfile.Text(label+s.EOL())))
	}
	titles := entryfile.OneOf(entryfile.Titles(s.Of(entryfile.Letters))...)
	before = append(before, s.tagged(titles)...)
	for range s.Number(CueLines) - 2 {
		before = append(before, eol, titles)
	}
	if s.Number(CueLines) == 1 {
		before = append(before, entryfile.Text(" "))
	} else {
		before = append(before, eol)
	}
	return entryfile.Entry{Before: before, After: []entryfile.Piece{eol, eol}}
}

// closing is the end tag of each opening one.
var closing = map[string]string{"<i>": "</i>", "<b>": "</b>", "<u>": "</u>", `<font color="#ffcc00">`: "</font>"}

func (s style) tagged(text entryfile.Piece) []entryfile.Piece {
	opening := []string{"<i>", "<b>", "<u>", `<font color="#ffcc00">`}
	switch s.Of(Tags) {
	case basic:
		return []entryfile.Piece{
			entryfile.Kept(opening...), text,
			entryfile.Again(func(tag string) string { return closing[tag] }, opening...),
		}
	case position:
		return []entryfile.Piece{entryfile.Text(`{\an8}`), text}
	default:
		return []entryfile.Piece{text}
	}
}
