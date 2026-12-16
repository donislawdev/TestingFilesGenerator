package pdf

// The objects of a document: their numbers, and the one place they are
// written.

import (
	"bytes"
	"context"
	"fmt"
	"io"
)

// The numbers of the objects every document has, in the order they have
// always come. Each page follows as a pair, the page and the stream it draws,
// and an object a setting adds is numbered after the last page - so a document
// that asks for nothing new keeps every number, and every byte, it had.
const (
	catalogNumber   = 1
	pagesNumber     = 2
	fontNumber      = 3
	infoNumber      = 4
	firstPageNumber = 5
)

// pageNumber is the number of page i, and contentNumber the number of the
// stream page i draws.
func pageNumber(i int) int    { return firstPageNumber + 2*i }
func contentNumber(i int) int { return pageNumber(i) + 1 }

// ref is a reference to object n.
func ref(n int) string { return fmt.Sprintf("%d 0 R", n) }

// object is one object of a document before it is written.
type object struct {
	// value is the object itself, a dictionary as a rule. For an object with
	// a stream it is the entries of the stream's dictionary other than its
	// length, which writeObjects says.
	value    string
	stream   []byte
	isStream bool
	// binary is a stream that does not end in a line break of its own, a
	// picture, so one is written after it and not counted in its length.
	binary bool
	// src is the stream when the plan does not hold it - an attached file,
	// or the picture of a scanned page - and nil for a stream of bytes.
	src source
}

// source is a stream written when the document is, not held by the plan:
// as long as it says it will be, which every offset after it rests on.
type source interface {
	length() int64
	writeTo(ctx context.Context, w io.Writer) error
}

// sourceStream is an object whose stream is a source.
func sourceStream(entries string, src source) object {
	return object{value: entries, isStream: true, src: src}
}

// part is a piece of a document in the order it is written: bytes this
// package made, or a source written when the document is. The parts are what
// the plan holds, so a document holds a few kilobytes a page and nothing of
// the files it carries or the pictures of its scanned pages, however large.
type part struct {
	bytes []byte
	src   source
}

func (p part) size() int64 {
	if p.src != nil {
		return p.src.length()
	}
	return int64(len(p.bytes))
}

// sizeOf is how long parts come to.
func sizeOf(parts []part) int64 {
	var n int64
	for _, p := range parts {
		n += p.size()
	}
	return n
}

// body is a document as it is put together: the parts finished so far, and
// the bytes after them in the buffer.
type body struct {
	bytes.Buffer
	parts []part
	done  int64
}

// offset is how far into the document the next byte lands.
func (b *body) offset() int64 { return b.done + int64(b.Len()) }

// attach puts src after the bytes so far.
func (b *body) attach(src source) {
	b.close()
	b.parts = append(b.parts, part{src: src})
	b.done += src.length()
}

// close ends the bytes so far as a part of their own.
func (b *body) close() {
	if b.Len() == 0 {
		return
	}
	b.parts = append(b.parts, part{bytes: bytes.Clone(b.Bytes())})
	b.done += int64(b.Len())
	b.Reset()
}

// finish is every part of the document.
func (b *body) finish() []part {
	b.close()
	return b.parts
}

// plain is an object with no stream.
func plain(value string) object { return object{value: value} }

// streamed is an object made of a stream: data, with entries in its
// dictionary besides the length.
func streamed(entries string, data []byte) object {
	return object{value: entries, stream: data, isStream: true}
}

// streamEnd is what follows the data of a stream of bytes: endstream, after
// a line break that is the document's own for a picture.
func (o object) streamEnd() string {
	if o.binary {
		return "\nendstream"
	}
	return "endstream"
}

// writeObjects writes objects one after another, numbered in order from 1,
// and says where in body each one starts.
//
// Every object passes through here and nowhere else, which is the point of it:
// a setting that changes how an object is written - its streams compressed,
// its strings and streams encrypted - changes it in one place.
func writeObjects(body *body, objects []object) []int64 {
	offsets := make([]int64, 0, len(objects))
	for i, o := range objects {
		offsets = append(offsets, body.offset())
		body.WriteString(objectHeader(i + 1))
		switch {
		case o.src != nil:
			// A file ends however its format ends, and a picture wherever its
			// rows do, so the line break before endstream is the document's
			// own and not counted in the length (ISO 32000-1 section 7.3.8.1).
			fmt.Fprintf(body, "<</Length %d%s>>\nstream\n", o.src.length(), o.value)
			body.attach(o.src)
			body.WriteString("\nendstream")
		case o.isStream:
			// The data of every stream this package draws ends in a line
			// break of its own, which counts in its length, so endstream
			// follows it directly. A picture's does not, so it gets one
			// that is the document's, as an attached file does.
			fmt.Fprintf(body, "<</Length %d%s>>\nstream\n", len(o.stream), o.value)
			body.Write(o.stream)
			body.WriteString(o.streamEnd())
		default:
			body.WriteString(o.value)
		}
		body.WriteString("\nendobj\n")
	}
	return offsets
}
