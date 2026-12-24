package format

import (
	"io"
	"math/bits"
)

// PaddingInFront is how much padding goes in front of a file's content so that
// a cut after its first cutAt bytes keeps the same share of the content as of
// the whole file (Request.CutAt): cutAt, less the before bytes that stand in
// front of that padding, less content*cutAt/whole rounded down.
//
// It is the answer before a format rounds it to what it can write, and zero or
// less means that even with no padding in front the cut keeps no more than the
// share. Each format that splits its padding around its content for a cut asks
// this, so the share is one rule (docs/TRUNCATE-2026-11-11.md sections 7.4 and
// 8.5).
//
// content*cutAt is worked out in 128 bits, because a large picture times a cut
// near the top of what a file can be passes an int64. The quotient fits as
// long as 0 < cutAt < whole and content <= whole, which the caller sees to.
func PaddingInFront(before, content, cutAt, whole int64) int64 {
	hi, lo := bits.Mul64(uint64(content), uint64(cutAt))
	kept, _ := bits.Div64(hi, lo, uint64(whole))
	return cutAt - before - int64(kept)
}

// ContentForACut is the most content a file of whole bytes can hold for a cut
// after its first cutAt bytes to keep the same share of it as of the file.
// before is the bytes in front of the content that are not padding and behind
// those after it. A longer content leaves no room for the padding that would
// make up for them. Zero or less means that no content is short enough, such as
// when what closes the file is longer than what the cut takes.
//
// A format that grows its content to fill the file asks this before it splits
// what is left with PaddingInFront. One whose head and end are a few bytes has
// no need to: they move the share by less than anybody would see.
func ContentForACut(before, behind, cutAt, whole int64) int64 {
	if cutAt <= 0 || cutAt >= whole {
		return whole - before - behind
	}
	// The head is lost to the part the cut keeps and the end to the part it
	// takes, so each is made up for by its own share.
	scaled := func(n, share int64) int64 {
		hi, lo := bits.Mul64(uint64(n), uint64(whole))
		if hi >= uint64(share) {
			return whole
		}
		quotient, _ := bits.Div64(hi, lo, uint64(share))
		return int64(min(quotient, uint64(whole)))
	}
	return whole - max(scaled(before, cutAt), scaled(behind, whole-cutAt))
}

// SplitFront is how much of a file's padding goes in front of its content for
// a cut after its first cutAt bytes, where the padding comes in pieces that
// cost least bytes before they carry anything - a PNG chunk, an ISO base media
// free box - so each side is nothing or at least that. before is what stands
// in front of the padding and pad all of it, both sides.
//
// The share is PaddingInFront. Where the pieces cannot land on it, the front
// grows, which moves the content later and cuts more of it - the "at least"
// missing promises - and a side too short for a piece goes to the front. The
// one way the cut keeps more is padding too short for the front the share
// wants: all of it goes in front then, and the cut keeps more than the share
// (docs/TRUNCATE-2026-11-11.md section 7.4). The manifest's cut reports what
// was kept either way.
func SplitFront(pad, before, content, cutAt, whole, least int64) int64 {
	if pad == 0 || cutAt <= 0 || cutAt >= whole {
		return 0
	}
	front := PaddingInFront(before, content, cutAt, whole)
	switch {
	case front <= 0:
		return 0
	case front < least:
		front = least
	}
	if pad-front < least {
		// Behind the content there is room for nothing or for less than a
		// piece, so the whole padding goes in front.
		return pad
	}
	return front
}

// AfterTheHead passes a stream on and, once its first Head bytes have gone on,
// calls Insert before the rest: padding a format puts between the headers an
// encoder writes first and the content that follows them. Insert gets the head
// as it went out, so a format can check that the encoder wrote the head it
// counted before it trusts the length. An Insert that fails stops the stream
// with its error.
type AfterTheHead struct {
	W      io.Writer
	Head   int64
	Insert func(w io.Writer, head []byte) error
	// head is what has gone on of the first Head bytes, and done says Insert
	// has been called.
	head []byte
	done bool
}

func (a *AfterTheHead) Write(p []byte) (int, error) {
	n := 0
	if !a.done {
		k := min(a.Head-int64(len(a.head)), int64(len(p)))
		written, err := a.W.Write(p[:k])
		a.head = append(a.head, p[:written]...)
		n = written
		if err != nil || int64(len(a.head)) < a.Head {
			return n, err
		}
		a.done = true
		if err := a.Insert(a.W, a.head); err != nil {
			return n, err
		}
		p = p[k:]
	}
	if len(p) == 0 {
		return n, nil
	}
	written, err := a.W.Write(p)
	return n + written, err
}

// TailHolder passes a stream on while keeping its last Keep bytes back, so a
// format can write something in front of them once the stream ends - padding
// in front of the end marker an encoder writes last.
type TailHolder struct {
	W    io.Writer
	Keep int
	// Tail is the bytes held back, Keep of them once that many have come.
	Tail []byte
	// Written is how many bytes went on to W.
	Written int64
}

func (t *TailHolder) Write(p []byte) (int, error) {
	n := len(p)
	buf := append(t.Tail, p...)
	if len(buf) > t.Keep {
		emit := buf[:len(buf)-t.Keep]
		if _, err := t.W.Write(emit); err != nil {
			return 0, err
		}
		t.Written += int64(len(emit))
		buf = buf[len(buf)-t.Keep:]
	}
	t.Tail = append([]byte(nil), buf...)
	return n, nil
}
