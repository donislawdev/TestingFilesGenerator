// Package customers builds the record the JSON, YAML and TOML formats hold: a
// customer with a number, a name, a mail address, an amount, a flag, two tags,
// a town with its postcode, and a note.
//
// The record and the order its values are drawn in are the same in all three.
// What stands around the values is each format's own, and is its Spelling.
package customers

import (
	// D11 promises the same bytes from the same seed, so a deliberate,
	// reproducible generator is the product rather than a weakness. Nothing
	// here ever makes a secret.
	// nosemgrep: go.lang.security.audit.crypto.math_random.math-random-used
	"math/rand/v2"
	"strconv"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

const (
	mailDomain = "@example.com"

	// maxIDDigits bounds the width of the record number, so the shortest whole
	// record holds for every draw rather than for the lucky one. A record is at
	// least one byte, so a document never holds more of them than it has bytes,
	// and a size is an int64: nineteen digits cover every file there can be.
	//
	// It is a constant rather than the width of the next number, and that is a
	// decision. Measured 2026-09-22 on YAML: at the floor the closing record
	// carries 27 B of slack, 18 of which is this reserve. Taking it would be
	// wrong three times over. Shortest is a worst case bound on three things,
	// the width of the number, the five words and the longer boolean, and
	// dropping one of them is arbitrary. core.FillRecords reads it once, so a
	// width that grew with the numbers would go stale inside its loop. And the
	// minimums of released formats stand on it (D11).
	maxIDDigits = 19

	// The amount is always six digits, a point and two more, and the postcode
	// is always five, so the arithmetic does not have to ask.
	amountDigits = 9
	zipDigits    = 5

	// longestBool is "false", the longer of the two.
	longestBool = 5

	// wordsInARecord is how many of its values are one word from the
	// vocabulary: the name, the name again in the mail address, two tags and
	// the town.
	wordsInARecord = 5
)

// Spelling is how one format writes the record. Every field is the literal text
// in front of a value, so what closes one value and opens the next is one piece
// and its length can be measured rather than predicted.
type Spelling struct {
	ID, Name, Mail, Amount, Active string
	// Null is the whole of a value that is null, its key included. Empty for a
	// format that leaves it out.
	Null                           string
	Tags, NextTag, City, Zip, Note string
	// More closes a record that has another after it, and Last the one that
	// closes the document.
	More, Last string
}

// fixed is every byte of a closing record that does not depend on a draw.
func (s Spelling) fixed() int {
	return len(s.ID) + len(s.Name) + len(s.Mail) + len(mailDomain) + len(s.Amount) + amountDigits +
		len(s.Active) + longestBool + len(s.Null) + len(s.Tags) + len(s.NextTag) +
		len(s.City) + len(s.Zip) + zipDigits + len(s.Note) + len(s.Last)
}

// Records is a core.Record. It carries the record number, so the ids count up
// the way a real export does.
type Records struct {
	spelling Spelling
	words    []string
	next     int64
}

// New builds records in this spelling, drawing from these words. Each format
// keeps its own vocabulary, because D11 freezes its bytes on its own.
func New(s Spelling, words []string) *Records {
	return &Records{spelling: s, words: words}
}

// Shortest is the smallest record a document can be closed with: the widest
// number, the longest word everywhere a word stands, the longer boolean and an
// empty note. It holds for every draw rather than for the lucky one.
func (r *Records) Shortest() int64 {
	return int64(maxIDDigits + wordsInARecord*core.Longest(r.words) + r.spelling.fixed())
}

// Append is core.Record: a record of whatever length it comes out.
func (r *Records) Append(dst []byte, rng *rand.Rand) []byte {
	dst = r.upToTheNote(dst, rng)
	dst = core.AppendPhrase(dst, r.words, rng, 3+rng.IntN(5))
	return append(dst, r.spelling.More...)
}

// AppendExact is core.Record: a record of n bytes, the ones that close the
// document included. The note takes up the difference.
//
// What stands in front of it is measured rather than worked out beside it.
// Arithmetic that has to agree with the bytes next to it is a defect waiting
// for the day somebody adds a field and updates one of the two.
func (r *Records) AppendExact(dst []byte, rng *rand.Rand, n int64) []byte {
	start := len(dst)
	dst = r.upToTheNote(dst, rng)
	used := int64(len(dst)-start) + int64(len(r.spelling.Last))
	dst = core.AppendFiller(dst, r.words, n-used, nil)
	return append(dst, r.spelling.Last...)
}

// Discard hands back the number the thrown away record took with it, so the
// closing record carries it instead and the ids read 1..N with nothing missing.
func (r *Records) Discard() { r.next-- }

// upToTheNote writes everything in front of the note.
//
// It appends rather than returning a new slice because a document of any size
// is millions of records, and one allocation per record is a multiple of the
// file in garbage. The resource guard measures that.
func (r *Records) upToTheNote(dst []byte, rng *rand.Rand) []byte {
	r.next++
	s := &r.spelling

	// Drawn before anything is written, in this order. The order is part of
	// the bytes.
	name := r.words[rng.IntN(len(r.words))]
	whole := 100000 + rng.IntN(899999)
	cents := rng.IntN(100)
	active := rng.IntN(2) == 0
	tagA := r.words[rng.IntN(len(r.words))]
	tagB := r.words[rng.IntN(len(r.words))]
	city := r.words[rng.IntN(len(r.words))]
	zip := 10000 + rng.IntN(90000)

	dst = append(dst, s.ID...)
	dst = strconv.AppendInt(dst, r.next, 10)
	dst = append(dst, s.Name...)
	dst = append(dst, name...)
	dst = append(dst, s.Mail...)
	dst = append(dst, name...)
	dst = append(dst, mailDomain...)
	dst = append(dst, s.Amount...)
	dst = core.AppendAmount(dst, whole, cents)
	dst = append(dst, s.Active...)
	dst = strconv.AppendBool(dst, active)
	dst = append(dst, s.Null...)
	dst = append(dst, s.Tags...)
	dst = append(dst, tagA...)
	dst = append(dst, s.NextTag...)
	dst = append(dst, tagB...)
	dst = append(dst, s.City...)
	dst = append(dst, city...)
	dst = append(dst, s.Zip...)
	dst = strconv.AppendInt(dst, int64(zip), 10)
	return append(dst, s.Note...)
}
