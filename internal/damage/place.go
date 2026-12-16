package damage

import (
	"bytes"
	"fmt"
	"io"
	"slices"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// A damage aimed at one place of a format's structure (format.Place) rather
// than at bytes any file has. The format marks the place before its first byte,
// and the damage holds the bytes of the place back as they pass, changes them
// once the last one is in, and lets every other byte through as it comes - so
// the file keeps its length and a damage of this kind sits in a chain like any
// other (docs/PDF-PR2-2026-12-15.md section 13.2).

// Fits says whether this damage can break a file of the format d: one aimed at
// no place fits every format, one aimed at a place fits a format that marks it.
func (d Descriptor) Fits(f format.Descriptor) bool {
	return d.Place == "" || slices.Contains(format.Places(f), d.Place)
}

// Formats is every registered format this damage fits, none for a damage that
// fits all of them.
func (d Descriptor) Formats() []string {
	if d.Place == "" {
		return nil
	}
	var out []string
	for _, f := range format.All() {
		if d.Fits(f) {
			out = append(out, f.ID)
		}
	}
	return out
}

// placeStream is the part every damage aimed at a place shares.
type placeStream struct {
	out   io.Writer
	place string
	// fix changes the bytes of the place where they lie.
	fix func([]byte)
	// at and end are where the place starts and ends, -1 until it is marked.
	at, end int64
	// pos is how many bytes have come in.
	pos     int64
	held    []byte
	touched bool
	err     error
}

func newPlaceStream(out io.Writer, place string, fix func([]byte)) *placeStream {
	return &placeStream{out: out, place: place, fix: fix, at: -1, end: -1}
}

// MarkPlace takes the place this damage is aimed at and lets every other one
// go. A place marked after its first byte came in, marked twice, or marked
// with no bytes is a fault of the format, and the next write says so: the
// file would otherwise come out unchanged under a manifest naming the damage.
func (s *placeStream) MarkPlace(p format.Place) {
	if p.Name != s.place || s.err != nil {
		return
	}
	switch {
	case s.at >= 0:
		s.err = core.Defect(fmt.Errorf("damage: the place %s was marked twice, at %d and at %d", s.place, s.at, p.At))
	case p.Length <= 0:
		s.err = core.Defect(fmt.Errorf("damage: the place %s was marked %d B long", s.place, p.Length))
	case p.At < s.pos:
		s.err = core.Defect(fmt.Errorf("damage: the place %s was marked at %d after %d B had passed", s.place, p.At, s.pos))
	default:
		s.at, s.end = p.At, p.At+p.Length
		s.held = make([]byte, 0, p.Length)
	}
}

func (s *placeStream) Write(p []byte) (int, error) {
	if s.err != nil {
		return 0, s.err
	}
	n := len(p)
	for len(p) > 0 {
		k, err := s.take(p)
		if err != nil {
			return 0, err
		}
		p = p[k:]
	}
	return n, nil
}

// take moves the first bytes of p on - straight through, or into the place
// held back, released once its last byte is in - and says how many it took.
func (s *placeStream) take(p []byte) (int, error) {
	if k := s.passing(len(p)); k > 0 {
		if _, err := s.out.Write(p[:k]); err != nil {
			return 0, err
		}
		s.pos += int64(k)
		return k, nil
	}
	k := int(min(int64(len(p)), s.end-s.pos))
	s.held = append(s.held, p[:k]...)
	s.pos += int64(k)
	if s.pos == s.end {
		return k, s.release()
	}
	return k, nil
}

// passing is how many of the next n bytes go straight through: every one
// before the place is marked or after it ends, those before it starts, and
// none inside it.
func (s *placeStream) passing(n int) int {
	switch {
	case s.at < 0 || s.pos >= s.end:
		return n
	case s.pos < s.at:
		return int(min(int64(n), s.at-s.pos))
	}
	return 0
}

// release changes the bytes of the place, all of them in, and passes them on.
func (s *placeStream) release() error {
	before := bytes.Clone(s.held)
	s.fix(s.held)
	s.touched = !bytes.Equal(before, s.held)
	_, err := s.out.Write(s.held)
	s.held = nil
	return err
}

func (s *placeStream) Touched() bool { return s.touched }

// Finish passes on, unchanged, what came in of a place the file ended inside
// of. Nothing was changed then, and the engine refuses the file for that
// (NoChangeError) rather than losing the bytes.
func (s *placeStream) Finish() error {
	if s.err != nil {
		return s.err
	}
	if len(s.held) > 0 {
		_, err := s.out.Write(s.held)
		s.held = nil
		return err
	}
	return nil
}

// placeMarks is the writer a chain hands the generator when a damage in it is
// aimed at a place: the outermost stream, and every stream that wants the
// places told of each one. The offsets mean the same to all of them, because
// no damage moves a byte inside the file - a cut takes the tail, a damage that
// adds puts it after the end, and the rest write over bytes where they lie.
type placeMarks struct {
	io.Writer
	to []format.PlaceMapper
}

func (m placeMarks) MarkPlace(p format.Place) {
	for _, s := range m.to {
		s.MarkPlace(p)
	}
}

// withPlaces is w, telling every stream that wants them the places the
// generator marks - or w as it is when no stream does.
func withPlaces(w io.Writer, streams []Stream) io.Writer {
	var to []format.PlaceMapper
	for _, s := range streams {
		if m, ok := s.(format.PlaceMapper); ok {
			to = append(to, m)
		}
	}
	if len(to) == 0 {
		return w
	}
	return placeMarks{Writer: w, to: to}
}
