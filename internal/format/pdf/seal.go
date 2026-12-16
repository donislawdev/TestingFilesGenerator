package pdf

// Encrypting a document's objects: every string and stream with the key of
// its object (ISO 32000-1 section 7.6.2), after compression, so a filter in
// a stream's dictionary describes what is under the encryption.
//
// One pass over the finished objects, so the code that builds an object
// never knows whether the document is locked, and every string is found the
// same way wherever it was written.

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/hex"
	"fmt"
	"io"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// seal is objects as l writes them: every string and stream encrypted, except
// those of the encryption dictionary, object own, which a reader has to read
// before it has a key.
func (l *lock) seal(objects []object, own int) ([]object, error) {
	out := make([]object, len(objects))
	for i, o := range objects {
		if i+1 == own {
			out[i] = o
			continue
		}
		sealed, err := l.sealObject(i+1, o)
		if err != nil {
			return nil, err
		}
		out[i] = sealed
	}
	return out, nil
}

// sealObject is object number o encrypted. A stream of bytes is encrypted
// into a buffer of its own, because the bytes of a compressed page are shared
// with every document of the same layout. A source is encrypted as it is
// written.
func (l *lock) sealObject(number int, o object) (object, error) {
	value, err := l.sealStrings(number, o.value)
	if err != nil {
		return object{}, err
	}
	o.value = value
	switch {
	case o.src != nil:
		o.src = sealedSource{src: o.src, lock: l, number: number}
	case o.isStream:
		if o.stream, err = l.sealBytes(number, 0, o.stream); err != nil {
			return object{}, err
		}
		// Encrypted data ends wherever it does, so the line break before
		// endstream is the document's own, as it is for a picture.
		o.binary = true
	}
	return o, nil
}

// sealStrings is value with every string in it encrypted for object number
// and written in hex, so its length follows from the length of the text
// alone. The strings are counted from 1 in the order they stand, which is
// what tells their initialisation vectors apart.
func (l *lock) sealStrings(number int, value string) (string, error) {
	if !strings.ContainsAny(value, "(<") {
		return value, nil
	}
	var b strings.Builder
	index := 0
	for i := 0; i < len(value); {
		var text []byte
		var end int
		switch {
		case strings.HasPrefix(value[i:], "<<"):
			b.WriteString("<<")
			i += 2
			continue
		case value[i] == '<':
			text, end = hexString(value, i)
		case value[i] == '(':
			text, end = literalString(value, i)
		default:
			b.WriteByte(value[i])
			i++
			continue
		}
		if end < 0 {
			return "", core.Defect(fmt.Errorf("pdf: a string of object %d does not end: %q", number, value[i:]))
		}
		index++
		sealed, err := l.sealBytes(number, index, text)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&b, "<%X>", sealed)
		i = end
	}
	return b.String(), nil
}

// hexString is the text of the hex string at value[at] and where it ends, or
// -1 for one that does not. A last digit on its own stands for a digit and a
// zero (ISO 32000-1 section 7.3.4.3).
func hexString(value string, at int) ([]byte, int) {
	end := strings.IndexByte(value[at:], '>')
	if end < 0 {
		return nil, -1
	}
	digits := strings.Join(strings.Fields(value[at+1:at+end]), "")
	if len(digits)%2 == 1 {
		digits += "0"
	}
	text, err := hex.DecodeString(digits)
	if err != nil {
		return nil, -1
	}
	return text, at + end + 1
}

// literalString is the text of the literal string at value[at] and where it
// ends, or -1 for one that does not: balanced parentheses kept, and every
// escape of ISO 32000-1 section 7.3.4.2 read.
func literalString(value string, at int) ([]byte, int) {
	var text []byte
	depth := 1
	for i := at + 1; i < len(value); i++ {
		switch c := value[i]; {
		case c == '\\':
			var used int
			text, used = escaped(text, value[i+1:])
			i += used
		case c == ')' && depth == 1:
			return text, i + 1
		default:
			depth += parentheses[c]
			text = append(text, c)
		}
	}
	return nil, -1
}

// parentheses is what a parenthesis inside a literal string does to how deep
// it is - a pair inside the string is part of its text.
var parentheses = map[byte]int{'(': 1, ')': -1}

// escapes are the characters a backslash turns into another.
var escapes = map[byte]byte{'n': '\n', 'r': '\r', 't': '\t', 'b': '\b', 'f': '\f'}

// escaped is text with what the backslash before rest stands for, and how
// many bytes of rest that took: a character, up to three octal digits, a line
// break that is no part of the string, or the next character as it is.
func escaped(text []byte, rest string) ([]byte, int) {
	switch {
	case rest == "":
		return text, 0
	case strings.HasPrefix(rest, "\r\n"):
		return text, 2
	case rest[0] == '\r' || rest[0] == '\n':
		return text, 1
	case escapes[rest[0]] != 0:
		return append(text, escapes[rest[0]]), 1
	case rest[0] < '0' || rest[0] > '7':
		return append(text, rest[0]), 1
	}
	n, code := 0, 0
	for n < 3 && n < len(rest) && rest[n] >= '0' && rest[n] <= '7' {
		code = code*8 + int(rest[n]-'0')
		n++
	}
	return append(text, byte(code)), n
}

// sealBytes is plain encrypted for object number, its string index or 0 for
// its stream.
func (l *lock) sealBytes(number, index int, plain []byte) ([]byte, error) {
	var b bytes.Buffer
	b.Grow(int(l.sealedLength(int64(len(plain)))))
	w, err := l.sealer(&b, number, index)
	if err != nil {
		return nil, err
	}
	if _, err := w.Write(plain); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// sealer encrypts what is written to it for object number into w, the
// initialisation vector first for AES. Close ends it, which pads AES to a
// whole block and leaves w open.
func (l *lock) sealer(w io.Writer, number, index int) (io.WriteCloser, error) {
	key := l.objectKey(number)
	if !l.aes() {
		c, err := rc4Cipher(key)
		if err != nil {
			return nil, err
		}
		return rc4Writer{cipher.StreamWriter{S: c, W: w}}, nil
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, core.Defect(fmt.Errorf("pdf: an AES key of %d B is refused: %w", len(key), err))
	}
	iv := derive(l.seed, "iv", number, index)
	if _, err := w.Write(iv[:aesBlock]); err != nil {
		return nil, err
	}
	return &cbcWriter{w: w, mode: cipher.NewCBCEncrypter(block, iv[:aesBlock]), rest: make([]byte, 0, aesBlock)}, nil
}

// objectKey is the key of object number (Algorithm 1), and for AES-256 the
// file key, which every object shares.
func (l *lock) objectKey(number int) []byte {
	if l.revision == 6 {
		return l.key
	}
	salt := []byte{byte(number), byte(number >> 8), byte(number >> 16), 0, 0}
	if l.aes() {
		salt = append(salt, "sAlT"...)
	}
	sum := md5Of(l.key, salt)
	return sum[:min(l.keyLength+5, len(sum))]
}

// rc4Writer is an RC4 stream that leaves the writer under it open on Close,
// which cipher.StreamWriter would close.
type rc4Writer struct{ s cipher.StreamWriter }

func (r rc4Writer) Write(p []byte) (int, error) { return r.s.Write(p) }
func (rc4Writer) Close() error                  { return nil }

// cbcWriter is AES in CBC mode over whatever is written to it, holding back
// less than a block until the next write or Close, which pads the last block
// the way PKCS #5 does - always, so a whole block of padding follows data
// that ends on a block.
type cbcWriter struct {
	w    io.Writer
	mode cipher.BlockMode
	rest []byte
	buf  []byte
}

// cbcChunk is the most a cbcWriter encrypts before it writes.
const cbcChunk = 32 * 1024

func (c *cbcWriter) Write(p []byte) (int, error) {
	n := len(p)
	if len(c.rest) > 0 {
		take := min(aesBlock-len(c.rest), len(p))
		c.rest, p = append(c.rest, p[:take]...), p[take:]
		if len(c.rest) < aesBlock {
			return n, nil
		}
		if err := c.flush(c.rest); err != nil {
			return 0, err
		}
		c.rest = c.rest[:0]
	}
	whole := len(p) / aesBlock * aesBlock
	for done := 0; done < whole; {
		k := min(whole-done, cbcChunk)
		if err := c.flush(p[done : done+k]); err != nil {
			return 0, err
		}
		done += k
	}
	c.rest = append(c.rest, p[whole:]...)
	return n, nil
}

// flush encrypts whole blocks of plain into a buffer of its own and writes
// them.
func (c *cbcWriter) flush(plain []byte) error {
	c.buf = append(c.buf[:0], plain...)
	c.mode.CryptBlocks(c.buf, c.buf)
	_, err := c.w.Write(c.buf)
	return err
}

func (c *cbcWriter) Close() error {
	pad := aesBlock - len(c.rest)
	for range pad {
		c.rest = append(c.rest, byte(pad))
	}
	return c.flush(c.rest)
}

// sealedSource is a source encrypted as it is written.
type sealedSource struct {
	src    source
	lock   *lock
	number int
}

func (s sealedSource) length() int64 { return s.lock.sealedLength(s.src.length()) }

func (s sealedSource) writeTo(ctx context.Context, w io.Writer) error {
	counted := format.Counter{W: w}
	sealed, err := s.lock.sealer(&counted, s.number, 0)
	if err != nil {
		return err
	}
	if err := s.src.writeTo(ctx, sealed); err != nil {
		return err
	}
	if err := sealed.Close(); err != nil {
		return err
	}
	if want := s.length(); counted.N != want {
		return core.Defect(fmt.Errorf("pdf: stream %d came out as %d B encrypted where its plan gives %d B", s.number, counted.N, want))
	}
	return nil
}
