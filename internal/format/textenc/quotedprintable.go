package textenc

import "strings"

// quotedLine is the most characters of a line before the = that says it goes
// on, which makes 76 with it.
const quotedLine = 75

// QuotedPrintable is text in quoted-printable (RFC 2045 section 6.7): every
// byte outside printable ASCII, and the equals sign, as =XX, no line longer
// than 76 characters - soft line breaks where a line would be - and no space
// at the end of a line. column is how much of its line already stands before
// the text.
//
// Written here rather than taken from mime/quotedprintable, because the bytes
// it gives have to be these bytes on every Go version.
func QuotedPrintable(text string, column int, eol string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(text); i++ {
		c := text[i]
		token := string(c)
		if c == '=' || c < ' ' || c > '~' || (c == ' ' && i == len(text)-1) {
			token = "=" + string(hex[c>>4]) + string(hex[c&15])
		}
		if column+len(token) > quotedLine {
			b.WriteString("=" + eol)
			column = 0
		}
		b.WriteString(token)
		column += len(token)
	}
	return b.String()
}
