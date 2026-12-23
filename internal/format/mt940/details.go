package mt940

import (
	"github.com/donislawdev/TestingFilesGenerator/internal/format/bankdata"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/entryfile"
)

// markers are what the numbered parts of field 86 begin with, and whether each
// has a line of its own.
var markers = map[string]struct {
	sign  byte
	alone bool
}{
	QuestionMark: {'?', false}, Caret: {'^', false}, Tilde: {'~', true}, LessThan: {'<', true},
}

// titleParts are the numbered parts that hold the title. A bank has six, and
// the others are where German banks go on with a longer one.
var titleParts = []string{"20", "21", "22", "23", "24", "25", "26", "27", "28", "29", "60", "61", "62", "63"}

const (
	partWidth = 27
	// lineWidth is how many characters a line of field 86 has.
	lineWidth = 65
	// longText is a title that fills the fifteen lines plain text may take,
	// beside everything else that stands there.
	longText = 800
)

// longest is the longest title field 86 has room for.
func longest(details string) int {
	if _, numbered := markers[details]; numbered {
		return len(titleParts) * partWidth
	}
	return longText
}

// details is field 86 without its tag and its last line ending.
func (b *book) details(dst []byte, t transaction) []byte {
	marker, numbered := markers[b.Of(Details)]
	switch {
	case numbered && marker.alone:
		return b.numbered(dst, t, marker.sign, b.eol)
	case numbered:
		b.detail = b.numbered(b.detail[:0], t, marker.sign, "")
	case b.Of(Details) == CodeWords:
		b.detail = b.words(b.detail[:0], t)
	default:
		b.detail = b.sentence(b.detail[:0], t)
	}
	return b.wrapped(dst, b.detail)
}

// joined adds texts one after another.
func joined(dst []byte, texts ...string) []byte {
	for _, s := range texts {
		dst = append(dst, s...)
	}
	return dst
}

// sentence is plain text with a few words before each part, the way of mBank.
func (b *book) sentence(dst []byte, t transaction) []byte {
	dst = joined(dst, t.kind.number, " ", t.kind.name)
	if p := t.party; p != nil {
		account, who := "; Z RACH.: ", "; OD: "
		if t.amount < 0 {
			account, who = "; NA RACH.: ", "; DLA: "
		}
		dst = joined(dst, account, p.Account, who, p.Name, " ", p.Street, " ", p.Town)
	}
	return append(joined(dst, "; TYT.: "), t.title...)
}

// words is the parts between slashes, each after a word that names it, the way
// of ING.
func (b *book) words(dst []byte, t transaction) []byte {
	if p := t.party; p != nil {
		dst = invoice(joined(dst, "/EREF/"), b.seed, t.number)
		dst = joined(dst, "//CNTP/PL", p.Account, "/", bankdata.BIC, "/", p.Name, "/", p.Town, "/")
	}
	return append(append(joined(dst, "/REMI/USTD//"), t.title...), '/')
}

// numbered is parts that begin with a marker and two digits. between is what
// stands before the marker of every part but the first.
func (b *book) numbered(dst []byte, t transaction, marker byte, between string) []byte {
	part := func(number string, texts ...string) {
		dst = joined(append(joined(dst, between), marker), number)
		dst = joined(dst, texts...)
	}
	dst = joined(append(joined(dst, t.kind.number), marker), "00", t.kind.name)
	part("10")
	dst = entryfile.Padded(dst, t.number%10_000, 4)
	for i, title := 0, t.title; len(title) > 0; i++ {
		cut := min(partWidth, len(title))
		part(titleParts[i])
		dst, title = append(dst, title[:cut]...), title[cut:]
	}
	if p := t.party; p != nil {
		part("30", p.Account[2:10])
		part("31", p.Account)
		part("32", p.Name)
		part("33", p.Street, " ", p.Town)
		part("38", "PL", p.Account)
	}
	return dst
}

// wrapped is text in lines of that many characters.
func (b *book) wrapped(dst, text []byte) []byte {
	for {
		end := lineEnd(text)
		dst = append(dst, text[:end]...)
		if text = text[end:]; len(text) == 0 {
			return dst
		}
		dst = append(dst, b.eol...)
	}
}

// lineEnd is where the first line of a text ends. No line begins with a colon
// or a hyphen, because a reader takes the first for the next field and the
// second for the end of the statement, so there the line before is one
// character shorter.
func lineEnd(text []byte) int {
	at, last := 0, 0
	for range lineWidth {
		if at == len(text) {
			return at
		}
		last = at
		// A letter of two bytes is one character of the line.
		at++
		for at < len(text) && text[at]&0xC0 == 0x80 {
			at++
		}
	}
	if at < len(text) && startsField(text[at]) && !startsField(text[last]) {
		return last
	}
	return at
}

func startsField(c byte) bool { return c == ':' || c == '-' }
