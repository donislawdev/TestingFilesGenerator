package fastq

import (
	"fmt"
	// D11 promises the same bytes from the same seed, so a deliberate,
	// reproducible generator is the product rather than a weakness. Nothing
	// here ever makes a secret.
	// nosemgrep: go.lang.security.audit.crypto.math_random.math-random-used
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/entryfile"
)

// style is how this file writes a read.
type style struct {
	entryfile.Values
	seed uint64
}

func (s style) head(first []string) string {
	return strings.ReplaceAll(strings.Join(first, ""), "\n", s.EOL())
}

// reads is one read, or the two ends of one fragment. The label stands in the
// description of the first read, the one place a FASTQ file has for words.
func (s style) reads(label string) entryfile.Entry {
	e := entryfile.Entry{Before: s.name(1), OnlyClosing: true}
	if label != "" {
		e.Before = append(e.Before, entryfile.OnlyFirst(entryfile.Text(" "+label)))
	}
	e.After = []entryfile.Piece{entryfile.Text(s.EOL()), s.called()}
	if s.Of(Layout) == interleaved {
		e.After = append(append(e.After, s.name(2)...), entryfile.Text(s.EOL()), s.called())
	}
	return e
}

// name is the first line of a read, up to its description. Both ends of a
// fragment share everything but the end's number.
func (s style) name(end int) []entryfile.Piece {
	switch s.Of(ReadNames) {
	case sra:
		return []entryfile.Piece{entryfile.Text("@SRR0000001."), entryfile.Number(), entryfile.Text(fmt.Sprintf(".%d ", end)), entryfile.Number()}
	case nanopore:
		// A machine names a read by a UUID. The seed and the number make one.
		h := fmt.Sprintf("%016x", s.seed)
		id := "@" + h[:8] + "-" + h[8:12] + "-4" + h[12:15] + "-8" + h[15:] + fmt.Sprintf("%02d-", end)
		return []entryfile.Piece{
			entryfile.Text(id), padded(),
			entryfile.Text(" runid=" + h + " ch="), channel(), entryfile.Text(" read="), entryfile.Number(),
		}
	default:
		return []entryfile.Piece{entryfile.Text("@TFG01:1:FLOWCELL:1:1101:"), channel(), entryfile.Text(":"), entryfile.Number(), entryfile.Text(fmt.Sprintf(" %d:N:0:ACGTACGT", end))}
	}
}

// channel is where on the machine the read came from. It follows the number,
// so both ends of a fragment say the same.
func channel() entryfile.Piece {
	return entryfile.Made(4, func(dst []byte, d *entryfile.Draw) []byte { return strconv.AppendInt(dst, 1000+d.Number*7%9000, 10) })
}

func padded() entryfile.Piece {
	return entryfile.Made(19, func(dst []byte, d *entryfile.Draw) []byte { return entryfile.Padded(dst, d.Number, 12) })
}

// scale is the characters a quality is written with: what an unknown base gets,
// and sixteen a known one is drawn from. The good ones repeat, because most
// bases of a real run are good.
type scale struct {
	unknown byte
	known   string
}

var scales = map[string]scale{
	binned:  {'#', "FFFFFFFFFFFF:::,"},
	full:    {'#', "JIIHHGGFFEDB@<7-"},
	phred64: {'B', "hhhggggffedca^XP"},
}

// called is the bases of a read and the quality of each, with the line of the
// plus sign between them.
//
// One piece rather than two, because the two lines have one length and an
// unknown base has the lowest quality.
func (s style) called() entryfile.Piece {
	most, eol := s.Number(ReadLength), s.EOL()
	unknown, trimmed := s.Number(Unknown), s.On(Trimmed)
	marks := scales[s.Of(Scores)]
	plus := eol + "+" + eol
	return entryfile.Made(2*most+len(plus)+len(eol), func(dst []byte, d *entryfile.Draw) []byte {
		length := most
		if trimmed {
			length = (most+1)/2 + d.Rand.IntN(most/2+1)
		}
		start := len(dst)
		dst = append(bases(dst, d.Rand, length, unknown), plus...)
		return append(qualities(dst, d.Rand, start, length, marks), eol...)
	})
}

// bases is a read of this many letters, with this share of a hundred unknown.
func bases(dst []byte, rng *rand.Rand, length, unknown int) []byte {
	dst, read := random(dst, rng, length)
	for i, drawn := range read {
		read[i] = "ACGT"[drawn&3]
		if unknown > 0 && rng.IntN(100) < unknown {
			read[i] = 'N'
		}
	}
	return dst
}

// qualities is one character for every base that stands from start on.
func qualities(dst []byte, rng *rand.Rand, start, length int, marks scale) []byte {
	dst, scores := random(dst, rng, length)
	for i, drawn := range scores {
		scores[i] = marks.known[drawn&15]
		if dst[start+i] == 'N' {
			scores[i] = marks.unknown
		}
	}
	return dst
}

// random is dst with this many random bytes after it, and those bytes alone.
func random(dst []byte, rng *rand.Rand, n int) (whole, added []byte) {
	whole = slices.Grow(dst, n)[:len(dst)+n]
	added = whole[len(dst):]
	core.FillRandomLE(added, rng)
	return whole, added
}
