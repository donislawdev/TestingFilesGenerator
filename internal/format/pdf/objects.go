package pdf

// The objects of a document: their numbers, and the one place they are
// written.

import (
	"bytes"
	"fmt"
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
}

// plain is an object with no stream.
func plain(value string) object { return object{value: value} }

// streamed is an object made of a stream: data, with entries in its
// dictionary besides the length.
func streamed(entries string, data []byte) object {
	return object{value: entries, stream: data, isStream: true}
}

// writeObjects writes objects one after another, numbered in order from 1,
// and says where in body each one starts.
//
// Every object passes through here and nowhere else, which is the point of it:
// a setting that changes how an object is written - its streams compressed,
// its strings and streams encrypted - changes it in one place.
func writeObjects(body *bytes.Buffer, objects []object) []int {
	offsets := make([]int, 0, len(objects))
	for i, o := range objects {
		offsets = append(offsets, body.Len())
		fmt.Fprintf(body, "%d 0 obj\n", i+1)
		if o.isStream {
			// The data of every stream here ends in a line break of its own,
			// which counts in its length, so endstream follows it directly.
			fmt.Fprintf(body, "<</Length %d%s>>\nstream\n", len(o.stream), o.value)
			body.Write(o.stream)
			body.WriteString("endstream")
		} else {
			body.WriteString(o.value)
		}
		body.WriteString("\nendobj\n")
	}
	return offsets
}
