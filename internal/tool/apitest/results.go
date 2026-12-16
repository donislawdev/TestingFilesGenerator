package apitest

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// How a file of results is read.
//
// A run of a kit prints much besides its lines - curl the answer of every
// request, k6 whatever else it logs - so the reader looks for lines that
// start with "tfg" and a tab and lets the rest go by without keeping it,
// however long a line is. The file may be what Windows PowerShell 5.1 made of
// it: its > writes UTF-16 with a byte order mark, so one is read as what it
// says the file is.

// mostLine is the longest line of results read: a line of results is the
// prefix, an id plainID allows, a tab and three digits. A longer line that
// starts like one is named as unreadable, and any other long line is passed.
const mostLine = 4096

// mostStray is how many lines that are not an answer about a file of the
// manifest the judge names before refusing the results: lines that start like
// one and cannot be read, and ids the manifest does not hold. A kit's own
// results have none, and an id is at most 256 bytes, so this keeps them under
// three megabytes however long the file.
const mostStray = 10000

// result is one line of results: the id of a file and the status its request
// got, 0 for none.
type result struct {
	id   string
	code int
}

// eachResult reads a file of results and hands each line that starts like a
// result to each, with its number and whether it reads as one.
//
// A server's answer comes before the line curl prints after it, so it cannot
// have the last word about its own file - and a file named twice is not
// judged at all (judgeOne), so it cannot speak for another either. each
// returns false to stop the reading.
func eachResult(r io.Reader, each func(line int, got result, ok bool) bool) error {
	in, err := decoded(r)
	if err != nil {
		return err
	}
	for line := 1; ; line++ {
		text, long, err := nextLine(in)
		if err != nil && !errors.Is(err, io.EOF) {
			return err
		}
		if !offer(line, text, long, each) || err != nil {
			return nil
		}
	}
}

// offer gives each the line if it starts like a result, and says whether to
// read on.
func offer(line int, text []byte, long bool, each func(line int, got result, ok bool) bool) bool {
	if !bytes.HasPrefix(text, []byte(resultPrefix)) {
		return true
	}
	got, ok := parseResult(text, long)
	return each(line, got, ok)
}

// nextLine is the next line without its ending, or as much of it as
// mostLine allows with long set, the rest read and let go.
func nextLine(in *bufio.Reader) ([]byte, bool, error) {
	text, err := in.ReadSlice('\n')
	if !errors.Is(err, bufio.ErrBufferFull) {
		return bytes.TrimRight(text, "\r\n"), false, err
	}
	head := append([]byte(nil), text...)
	for errors.Is(err, bufio.ErrBufferFull) {
		_, err = in.ReadSlice('\n')
	}
	return head, true, err
}

// parseResult reads one line that starts with the prefix: an id, a tab, and
// a status - 000 or 0 for no answer, the first from curl and the second from
// k6.
func parseResult(text []byte, long bool) (result, bool) {
	if long {
		return result{}, false
	}
	fields := strings.Split(string(text[len(resultPrefix):]), "\t")
	if len(fields) != 2 || !plainID(fields[0]) {
		return result{}, false
	}
	switch status := fields[1]; {
	case status == "000" || status == "0":
		return result{id: fields[0]}, true
	case len(status) == 3:
		code, err := strconv.Atoi(status)
		if err == nil && code >= 100 && code <= 599 && status[0] != '+' {
			return result{id: fields[0], code: code}, true
		}
	}
	return result{}, false
}

// decoded is a reader of the file as UTF-8, whatever byte order mark it
// starts with.
func decoded(r io.Reader) (*bufio.Reader, error) {
	in := bufio.NewReaderSize(r, mostLine)
	head, err := in.Peek(3)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	switch {
	case bytes.HasPrefix(head, []byte{0xEF, 0xBB, 0xBF}):
		_, _ = in.Discard(3)
		return in, nil
	case bytes.HasPrefix(head, []byte{0xFF, 0xFE}):
		_, _ = in.Discard(2)
		return bufio.NewReaderSize(&utf16Reader{in: in}, mostLine), nil
	case bytes.HasPrefix(head, []byte{0xFE, 0xFF}):
		_, _ = in.Discard(2)
		return bufio.NewReaderSize(&utf16Reader{in: in, big: true}, mostLine), nil
	}
	return in, nil
}

// utf16Reader reads UTF-16 and hands it on as UTF-8.
type utf16Reader struct {
	in  *bufio.Reader
	big bool
	// pending is what is left of a character p had no room for.
	pending []byte
}

func (u *utf16Reader) Read(p []byte) (int, error) {
	n := copy(p, u.pending)
	u.pending = u.pending[n:]
	for n < len(p) {
		r, err := u.nextRune()
		if err != nil {
			return n, err
		}
		var b [utf8.UTFMax]byte
		w := utf8.EncodeRune(b[:], r)
		c := copy(p[n:], b[:w])
		u.pending = append(u.pending[:0], b[c:w]...)
		n += c
	}
	return n, nil
}

// nextRune is the next character, from one unit or from a pair of them.
func (u *utf16Reader) nextRune() (rune, error) {
	first, err := u.unit()
	if err != nil {
		return 0, err
	}
	r := rune(first)
	if !utf16.IsSurrogate(r) {
		return r, nil
	}
	second, err := u.unit()
	if err != nil {
		return 0, err
	}
	return utf16.DecodeRune(r, rune(second)), nil
}

// unit is the next sixteen bits. Half a unit at the end of the file is the
// end of it.
func (u *utf16Reader) unit() (uint16, error) {
	var b [2]byte
	if _, err := io.ReadFull(u.in, b[:]); err != nil {
		if errors.Is(err, io.ErrUnexpectedEOF) {
			err = io.EOF
		}
		return 0, err
	}
	if u.big {
		return uint16(b[0])<<8 | uint16(b[1]), nil
	}
	return uint16(b[1])<<8 | uint16(b[0]), nil
}
