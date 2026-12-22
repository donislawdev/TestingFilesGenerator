package core

import (
	"io"
	"strings"
)

// BrokenLines passes what is written to it on in lines of Width characters, for
// base64 that a format breaks into lines.
//
// The break goes in front of the next character rather than behind the last one
// of a line, so the last line never ends in one - what follows brings its own.
type BrokenLines struct {
	W io.Writer
	// Break is what stands between two lines.
	Break string
	Width int
	// Written is how many bytes went on, the breaks among them.
	Written int64
	col     int
}

func (l *BrokenLines) Write(p []byte) (int, error) {
	written := 0
	for len(p) > 0 {
		if l.col == l.Width {
			if _, err := io.WriteString(l.W, l.Break); err != nil {
				return written, err
			}
			l.Written += int64(len(l.Break))
			l.col = 0
		}
		k := min(l.Width-l.col, len(p))
		if err := WriteAll(l.W, p[:k]); err != nil {
			return written, err
		}
		l.col += k
		l.Written += int64(k)
		written += k
		p = p[k:]
	}
	return written, nil
}

// PercentEncoded is text with every byte of its UTF-8 written as %XX but the
// ones plain says may stand as they are, which each specification lists for
// itself.
func PercentEncoded(text string, plain func(c byte) bool) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(text); i++ {
		c := text[i]
		if plain(c) {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hex[c>>4])
		b.WriteByte(hex[c&15])
	}
	return b.String()
}
