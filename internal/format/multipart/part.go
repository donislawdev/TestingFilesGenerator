package multipart

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// part is one file in the body, planned before a byte is written.
type part struct {
	desc format.Descriptor
	plan format.Plan
	// name is the file's name as a person reads it, and what the manifest's
	// notes name the file by.
	name string
	// head is every byte from the boundary line above the file to the blank
	// line under its headers, worked out once while planning.
	head string
}

// boundaryOf is the boundary of a body made with seed: a prefix no file in
// the body is made with and 16 hexadecimal digits of the seed, 35 characters,
// within the 70 and the alphabet RFC 2046 section 5.1.1 allows. Measured on
// 2026-12-16, the eight parsers of section 11.17 read boundaries up to 128
// characters, so the length is no test of its own.
//
// Nothing scans the files for it. A file inside is made with a seed of its
// own place (core.FileSeed), and the chance that its bytes carry a line break,
// two hyphens and these 35 characters is of the order of 2^-200 at a place.
func boundaryOf(seed uint64) string {
	return fmt.Sprintf("----tfgFormBoundary%016x", seed)
}

// headOf is the lines above one file: the boundary, the two headers and the
// blank line under them.
func headOf(s settings, boundary, name, mediaType string) string {
	var b strings.Builder
	b.WriteString("--" + boundary + s.eol)
	b.WriteString(`Content-Disposition: form-data; name="` + browserEscaped(s.field) + `"`)
	b.WriteString(nameParams(s.names, name))
	b.WriteString(s.eol)
	if t := partType(s.types, name, mediaType); t != "" {
		b.WriteString("Content-Type: " + t + s.eol)
	}
	b.WriteString(s.eol)
	return b.String()
}

// closingOf is the line that ends the body. The line break after it is what
// browsers and curl send, and every parser of section 11.17 reads the body
// with it and without it.
func closingOf(s settings, boundary string) string {
	return "--" + boundary + "--" + s.eol
}

// nameParams is the name of a file where filename_style puts it, starting
// with the semicolon that separates it from the field name.
func nameParams(style, name string) string {
	switch style {
	case Raw:
		return `; filename="` + name + `"`
	case RFC5987:
		return "; filename*=UTF-8''" + percentEncoded(name)
	case Both:
		return `; filename="` + browserEscaped(asciiOnly(name)) + `"; filename*=UTF-8''` + percentEncoded(name)
	case NoName:
		return ""
	}
	return `; filename="` + browserEscaped(name) + `"`
}

// partType is the Content-Type of a file's part, or nothing when part_type
// leaves the line out. mediaType is the type of what the file really is, and
// empty for the part of a form with no file chosen, which browsers send as
// application/octet-stream.
func partType(style, name, mediaType string) string {
	switch style {
	case NoType:
		return ""
	case OctetStream:
		return format.OctetStream
	case FromContent:
		if mediaType == "" {
			return format.OctetStream
		}
		return mediaType
	}
	return format.KnownNameTypes().Of(name)
}

// browserEscaped is a name the way the HTML standard has a browser write it
// into a form body: a quote as %22, a carriage return as %0D and a line feed
// as %0A, and every other character as it is, in UTF-8.
func browserEscaped(name string) string {
	return strings.NewReplacer(`"`, "%22", "\r", "%0D", "\n", "%0A").Replace(name)
}

// asciiOnly is a name with every character outside ASCII as an underscore,
// the fallback RFC 6266 section 4.3 has beside filename*.
func asciiOnly(name string) string {
	var b strings.Builder
	for _, r := range name {
		if r >= utf8.RuneSelf || r == utf8.RuneError {
			b.WriteByte('_')
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// percentEncoded is RFC 5987 section 3.2.1's encoding: the attr-char
// characters as they are, every other byte of the UTF-8 as %XX.
func percentEncoded(text string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(text); i++ {
		c := text[i]
		if c < 0x80 && attrChar(c) {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hex[c>>4])
		b.WriteByte(hex[c&15])
	}
	return b.String()
}

// attrChar says c is one RFC 5987 lets a value carry as it is.
func attrChar(c byte) bool {
	switch {
	case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		return true
	}
	return strings.IndexByte("!#$&+-.^_`|~", c) >= 0
}
