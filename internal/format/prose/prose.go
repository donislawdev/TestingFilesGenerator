// Package prose is what plain text and Markdown share: a file that is words
// from its first character to its last, with the label as its first line, in
// whichever encoding was asked for.
package prose

import (
	"context"
	"fmt"
	"io"
	"maps"
	// D11 promises the same bytes from the same seed, so a deliberate,
	// reproducible generator is the product rather than a weakness. Nothing
	// here ever makes a secret.
	// nosemgrep: go.lang.security.audit.crypto.math_random.math-random-used
	"math/rand/v2"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/textenc"
)

const (
	// lineWidth is where the words wrap. Long enough to look like prose, short
	// enough that an editor does not scroll sideways.
	lineWidth = 72

	// Chunk is how much is built before a write. It also sets how often
	// cancellation is noticed, so it stays small enough that interrupting a
	// multi gigabyte file feels immediate.
	Chunk = 32 * 1024
)

// Kind is one format of this sort.
type Kind struct {
	// ID is the format, and Name how a refusal spells it.
	ID, Name string
	// AfterLabel closes the line the label stands on.
	AfterLabel string
	// Facts is what the format says about its content in the manifest, beside
	// the encoding.
	Facts map[string]any
	// Words is what the file is filled with.
	Words []string
}

// Descriptor is what the formats of this sort declare alike. What is left to
// each is its names, what its padding is called and the version of its
// generator.
func (k Kind) Descriptor() format.Descriptor {
	return format.Descriptor{
		ID:          k.ID,
		Fidelity:    format.FidelityFull,
		Determinism: format.DeterminismByte,

		// An empty file is a valid text file, and a valid Markdown document.
		MinBytes: format.Fixed(0),

		// The content itself, which takes as many bytes as it is given.
		Padding: format.PaddingChannel{Where: format.PlacementEnd},
		Label:   format.LabelVisible,

		// No reference tool: a reader is handed a path and nothing else, so it
		// would have to GUESS which encoding the file claims - and a checker
		// that guesses agrees with a file written in the wrong one. The layer
		// that can be TOLD is the structural check, and that is where the
		// encoding is verified.
		Oracle:     format.OracleNone,
		Properties: textenc.Axes(textenc.Setting, textenc.SettingBOM),
		Generator:  k,
	}
}

// memo carries what writing needs to know, worked out once during planning.
type memo struct {
	of    string
	label string // what closes its line included, empty when absent
	seed  uint64
	codec textenc.Codec
	// source is how many bytes of ASCII content the file holds, which is the
	// ordered size less the mark and divided by the width of a character.
	// Everything written counts in these rather than in file bytes, so the
	// filling loop is the same in every encoding.
	source int64
}

// Plan is the plan of one file.
func (k Kind) Plan(r format.Request) (format.Plan, error) {
	if r.Bytes < 0 {
		return format.Plan{}, &format.BelowMinimumError{
			Format:    k.Name,
			Requested: r.Bytes,
			Minimum:   0,
			Reason:    core.Says("format.AFileCannotHoldFewerThan", "a file cannot hold fewer than zero bytes"),
			Hint:      core.Says("format.AskFor0BOrMore", "Ask for 0 B or more."),
		}
	}

	codec, err := textenc.Parse(k.ID, r.Properties)
	if err != nil {
		return format.Plan{}, err
	}
	if err := codec.Check(k.Name, r.Bytes); err != nil {
		return format.Plan{}, err
	}
	props := maps.Clone(k.Facts)
	props[textenc.Setting] = codec.Name()
	props[textenc.SettingBOM] = codec.HasBOM()
	props["line_ending"] = "lf"

	p := format.Plan{Bytes: r.Bytes, Exact: true, Determinism: format.DeterminismByte, Properties: props}
	m := memo{of: k.ID, seed: r.Seed, codec: codec, source: codec.Source(r.Bytes)}
	if r.Label {
		line := r.LabelText(k.ID) + k.AfterLabel
		if int64(len(line)) <= m.source {
			m.label = line
		} else {
			// The number is what the label COSTS in this encoding, not how
			// long it is to read. In UTF-16 those differ by a factor of two,
			// and a note off by half is worse than no note.
			p.Notes = append(p.Notes, format.NoRoomForTheLabel(codec.Cost(int64(len(line))), r.Bytes))
		}
	}
	p.Properties[format.PropertyLabelEmbedded] = m.label != ""
	p.Memo = m
	return p, nil
}

// Text is a file being written, past its byte order mark and its label.
type Text struct {
	id string
	w  io.Writer
	// Rand is this file's own source of draws. A generator reaching for a
	// shared one would make its output depend on the order files are made in.
	Rand *rand.Rand
	// Left is how many characters are still owed.
	Left int64
}

// Begin writes the mark and the label, and hands back the rest to be written.
func (k Kind) Begin(w io.Writer, p format.Plan) (*Text, error) {
	m, ok := p.Memo.(memo)
	if !ok || m.of != k.ID {
		return nil, core.Defect(fmt.Errorf("%s: the plan was not produced by this generator", k.ID))
	}
	// The mark is bytes rather than text, so it goes out as itself. Everything
	// after it is characters, so it goes through the encoder.
	if err := core.WriteAll(w, m.codec.Preamble()); err != nil {
		return nil, err
	}
	t := &Text{id: k.ID, w: m.codec.Writer(w), Rand: core.NewRand(m.seed), Left: m.source}
	if m.label == "" {
		return t, nil
	}
	return t, t.Put([]byte(m.label))
}

// Put writes b, which counts against what is owed.
func (t *Text) Put(b []byte) error {
	t.Left -= int64(len(b))
	return core.WriteAll(t.w, b)
}

// Write is a file of nothing but words, which is what plain text is. A format
// with a structure of its own writes that and fills the rest.
func (k Kind) Write(ctx context.Context, w io.Writer, p format.Plan) error {
	t, err := k.Begin(w, p)
	if err != nil {
		return err
	}
	return t.Fill(ctx, k.Words)
}

// Fill writes words until nothing is owed. The last one may end up clipped, and
// that is the right trade: the size is the promise.
func (t *Text) Fill(ctx context.Context, words []string) error {
	buf := make([]byte, 0, Chunk+16)
	col := 0
	for t.Left > 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		buf = buf[:0]
		for len(buf) < Chunk && t.Left > int64(len(buf)) {
			buf, col = AppendWrapped(buf, col, words[t.Rand.IntN(len(words))])
		}
		if int64(len(buf)) > t.Left {
			buf = buf[:t.Left]
		}
		// A round that emits nothing would spin here for ever, and a run that
		// hangs is worse than one that fails - nobody can tell it apart from a
		// very large file. Found by mutation testing, not by reasoning.
		if len(buf) == 0 {
			return core.Defect(fmt.Errorf("%s: made no progress with %d B still owed", t.id, t.Left))
		}
		if err := t.Put(buf); err != nil {
			return err
		}
	}
	return nil
}

// AppendWrapped adds a word behind col columns of a line, on the next line when
// this one has no room for it, and says how long the line is now.
func AppendWrapped(dst []byte, col int, word string) ([]byte, int) {
	if col+len(word)+1 > lineWidth {
		dst = append(dst, '\n')
		col = 0
	} else if col > 0 {
		dst = append(dst, ' ')
		col++
	}
	return append(dst, word...), col + len(word)
}
