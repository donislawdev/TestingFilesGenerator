package entryfile

import (
	// The same generator entry.go uses, for the reason it gives there.
	// nosemgrep: go.lang.security.audit.crypto.math_random.math-random-used
	"math/rand/v2"
	"sort"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/textenc"
)

// Limited is the entries of a file whose text has a limit, such as the title of
// a bank transfer. One of them cannot take all the bytes a file is still owed,
// so the file closes with as many as it needs.
//
// It writes UTF-8, and the encoding of the file is put on afterwards.
type Limited struct {
	Codec textenc.Codec
	// First is the number of the first entry these are asked for. The ones
	// before it stand in the head of the file.
	First int64
	// Append adds entry number n as it comes, with whatever stands between it
	// and the one before.
	Append func(dst []byte, n int64, rng *rand.Rand) []byte
	// Close adds one of the entries that close the file. It draws nothing,
	// because it is asked for one entry several times over.
	Close func(dst []byte, c Closing) []byte
	// MostText is the longest text an entry takes, and Slack how much longer
	// the identifier gets.
	MostText, Slack int
	// Fewest and Most are the sizes every closing entry can have, whichever
	// number it has. Most is at least twice Fewest, less one byte, so several
	// of them make any size from Fewest up.
	Fewest, Most int64
	// End is what stands after the last entry, where from is the first of those
	// that close the file. It has the same length for every number.
	End func(dst []byte, from, last int64) []byte
}

// Closing is an entry at the end of the file.
type Closing struct {
	// Number is its own, and From the number of the first entry that closes
	// the file.
	Number, From int64
	// Text is how many characters its text has, all of them ASCII, and Longer
	// how many more than usual its identifier has.
	Text, Longer int
}

// limited is Limited as core.FillRecords asks for it.
type limited struct {
	Limited
	next int64
	// text is an entry as it is written, and coded the same in the encoding of
	// the file. Both are kept, because a closing entry is measured many times.
	text, coded []byte
}

// Records is these entries for the loop that fills a file.
func (l Limited) Records() core.Record { return &limited{Limited: l, next: l.First} }

func (l *limited) Shortest() int64 { return l.Fewest + l.end() }

func (l *limited) Discard() { l.next-- }

// end is how many bytes stand after the last entry.
func (l *limited) end() int64 {
	l.text = l.End(l.text[:0], l.next, l.next)
	return l.size()
}

// size is what the text at hand takes in the file.
func (l *limited) size() int64 {
	l.coded = l.Codec.Append(l.coded[:0], l.text)
	return int64(len(l.coded))
}

func (l *limited) Append(dst []byte, rng *rand.Rand) []byte {
	l.text = l.Limited.Append(l.text[:0], l.next, rng)
	l.next++
	return l.Codec.Append(dst, l.text)
}

func (l *limited) AppendExact(dst []byte, _ *rand.Rand, n int64) []byte {
	from := l.next
	for owed := n - l.end(); owed > 0; l.next++ {
		size := owed
		if owed > l.Most {
			// The rest has to be an entry too, so it keeps enough for one.
			size = min(l.Most, owed-l.Fewest)
		}
		dst = l.close(dst, from, size)
		owed -= size
	}
	l.text = l.End(l.text[:0], from, l.next-1)
	return l.Codec.Append(dst, l.text)
}

// close adds the next entry with the longest text that keeps it within size.
// A character that starts a new line costs the line as well, so the last bytes
// are ones no text can take, and the identifier takes those.
func (l *limited) close(dst []byte, from, size int64) []byte {
	taking := func(text, longer int) int64 {
		l.text = l.Close(l.text[:0], Closing{Number: l.next, From: from, Text: text, Longer: longer})
		return l.size()
	}
	text := sort.Search(l.MostText, func(i int) bool { return taking(i+1, 0) > size })
	left := size - taking(text, 0)
	taking(text, int(min(left, int64(l.Slack))))
	return l.Codec.Append(dst, l.text)
}
