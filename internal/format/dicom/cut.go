package dicom

import (
	"context"
	"io"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// mostForACut is how many bytes the pictures and everything around them may
// take: all of the file, or fewer in one a damage will cut
// (format.Request.CutAt). The attributes take about a kilobyte in front of the
// pixels, so in a small file filled with pixels a cut in the middle would take
// more than half of them.
func (o order) mostForACut(r format.Request, around int64) int64 {
	if r.CutAt <= 0 {
		return r.Bytes
	}
	return min(r.Bytes, around+max(0, format.ContentForACut(around-o.syntax.tail(), o.syntax.tail(), r.CutAt, r.Bytes)))
}

// frontHead is what stands before the padding in front of the pixels: whose the
// private attributes of the group are, and the header of the one that holds it.
func (s syntax) frontHead(length int64) []byte {
	owner := &dataset{syntax: s}
	owner.text(privateOwner, "LO", "TFG")
	return s.header(owner.bytes(), frontPadding, "OB", uint32(length))
}

// splitForACut splits the padding of a file a damage will cut around its pixels,
// so that the cut keeps the share of them it keeps of the whole file. bare is
// the file without any padding.
//
// The standard has an attribute for padding and wants it last, so the part in
// front stands in a private one, which PS3.5 section 7.8 lets anybody add and
// readers pass over. It has an even length like every other. Where all of the
// padding goes in front the attribute at the end goes with it, because its
// header would be padding behind the pixels as well.
//
// A file nothing cuts is byte for byte what it was.
func (o order) splitForACut(r format.Request, bare int64, m *memo) {
	if r.CutAt <= 0 || r.CutAt >= r.Bytes {
		return
	}
	around, least := o.around(m.columns, m.rows), int64(len(o.syntax.frontHead(0)))
	pad := m.rest + o.syntax.tail()
	front := format.SplitFront(pad, around-o.syntax.tail(), bare-around, r.CutAt, r.Bytes, least)
	if front < least {
		return
	}
	if front == pad && pad%2 == 0 {
		m.front, m.rest, m.noTail = pad, 0, true
		return
	}
	// What is left behind the pixels is at least the header of its attribute,
	// and the one byte of an odd size stays with it.
	front = min(front+front%2, m.rest-m.rest%2)
	if front < least {
		return
	}
	m.front, m.rest = front, m.rest-front
}

// writeFront writes the padding in front of the pixels.
func (s syntax) writeFront(ctx context.Context, w io.Writer, m memo) error {
	if m.front == 0 {
		return nil
	}
	head := s.frontHead(0)
	fill := m.front - int64(len(head))
	if err := core.WriteAll(w, s.frontHead(fill)); err != nil {
		return err
	}
	return core.WriteRandomBE(ctx, w, m.seed+1, fill)
}
