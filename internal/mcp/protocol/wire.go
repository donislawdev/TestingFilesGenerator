package protocol

import (
	"bufio"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

// longestLine is the longest message read. The largest thing an assistant sends
// is a recipe, which has a ceiling of its own far below this.
const longestLine = 4 << 20

// lines reads messages, one a line.
type lines struct {
	in *bufio.Reader
}

// next is the next line without its line break, and whether it was too long to
// keep. The rest of such a line is read and dropped, so the one after it is
// found where it starts. The error is the end of the input.
func (l lines) next() (line []byte, tooLong bool, err error) {
	for {
		part, err := l.in.ReadSlice('\n')
		if len(line)+len(part) > longestLine {
			tooLong, line = true, nil
		}
		if !tooLong {
			line = append(line, part...)
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		if err != nil && (len(line) > 0 || tooLong) {
			// The last line of the input may end without a line break.
			err = nil
		}
		return line, tooLong, err
	}
}

// outbox is a stream with a goroutine of its own that writes to it, a line at a
// time. Whoever has a line hands it over and goes on.
//
// A pipe holds a few hundred lines, and a write to a full one waits until the
// other side reads, which an app may do late or never. Written where the
// requests are read, that wait would stop the server from hearing anything, a
// cancel and the end of the connection included.
type outbox struct {
	lines chan []byte
	// broken is closed once nobody reads what is written here.
	broken  chan struct{}
	breaks  sync.Once
	written chan struct{}

	mu   sync.Mutex
	over bool
}

// newOutbox starts one that holds at most room lines nobody has read yet.
func newOutbox(to io.Writer, room int) *outbox {
	b := &outbox{lines: make(chan []byte, room), broken: make(chan struct{}), written: make(chan struct{})}
	go b.write(to)
	return b
}

func (b *outbox) write(to io.Writer) {
	defer close(b.written)
	for line := range b.lines {
		if _, err := to.Write(line); err != nil {
			b.giveUp()
			return
		}
	}
}

func (b *outbox) giveUp() { b.breaks.Do(func() { close(b.broken) }) }

// unread is whether the other side stopped reading.
func (b *outbox) unread() bool {
	select {
	case <-b.broken:
		return true
	default:
		return false
	}
}

// put hands a line over, and reports whether there was room for it. There is
// none after end.
func (b *outbox) put(line []byte) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.over {
		return false
	}
	select {
	case b.lines <- line:
		return true
	default:
		return false
	}
}

// crowded is more than half of the room taken.
func (b *outbox) crowded() bool { return len(b.lines) > cap(b.lines)/2 }

// end takes no more lines and waits for the ones it has to be written, for at
// most the time given. A write nobody reads cannot be called back, so its
// goroutine is left to end with the process.
func (b *outbox) end(within time.Duration) {
	b.mu.Lock()
	if !b.over {
		b.over = true
		close(b.lines)
	}
	b.mu.Unlock()
	select {
	case <-b.written:
	case <-time.After(within):
	}
}

// asLine is a message the way it is sent.
//
// In ASCII alone: every other character goes out as an escape, so a message is
// one line to every reader and no code page can change it on the way. A name
// that is not UTF-8, which Linux allows, goes out with the replacement character
// rather than not at all.
func asLine(m object) []byte {
	text, err := json.Marshal(m, json.Deterministic(true), jsontext.AllowInvalidUTF8(true))
	if err != nil {
		text, _ = json.Marshal(refusal("", errorf(codeInternal, "the answer could not be written as JSON"), ""))
	}
	return append(escaped(text, notASCII), '\n')
}

// escaped is JSON with every character that is says yes to written as an
// escape. Outside its strings JSON is ASCII, so what is replaced always stands
// where an escape means the same character.
func escaped(text []byte, is func(rune) bool) []byte {
	out := make([]byte, 0, len(text))
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRune(text[i:])
		if is(r) {
			out = appendEscape(out, r)
		} else {
			out = append(out, text[i:i+size]...)
		}
		i += size
	}
	return out
}

func appendEscape(out []byte, r rune) []byte {
	for _, unit := range utf16.Encode([]rune{r}) {
		out = fmt.Appendf(out, `\u%04x`, unit)
	}
	return out
}

func notASCII(r rune) bool { return r > unicode.MaxASCII }

// unseen is a character a reader does not see and a model does: one that turns
// a line around, or spells a sentence in letters no screen shows. In a file name
// from somewhere else it is where instructions are hidden.
func unseen(r rune) bool { return notASCII(r) && !unicode.IsPrint(r) }

// Clean is text from the other side as one line of at most longest characters:
// what a log line and an error may repeat of it. Characters that move a
// terminal's cursor or reorder a line are dropped.
func Clean(text string, longest int) string {
	kept := strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return ' '
		case !unicode.IsPrint(r):
			return -1
		}
		return r
	}, text)
	runes := []rune(kept)
	if len(runes) <= longest {
		return kept
	}
	return string(runes[:longest]) + "..."
}
