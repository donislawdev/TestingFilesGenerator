package pixels

import (
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/imagedim"
)

// smallest is the shortest side a picture has.
const smallest = imagedim.Smallest

// Stored is a format that keeps the pixels as they are, so how large a file
// comes out is arithmetic rather than whatever an encoder decides, and the
// picture can be grown to fill the size asked for.
type Stored struct {
	// ID is the format, for a refusal.
	ID string
	// Around is everything in the file that is neither pixels nor padding.
	Around int64
	// Pixel is how many bytes a pixel takes, before a row is rounded up.
	Pixel int
	// Row is how many bytes a row this wide takes.
	Row func(width int) int64
	// Longest is the longest side the format can describe.
	Longest int
}

// Bytes is how many bytes the pixels of a picture take.
func (s Stored) Bytes(width, height int) int64 { return s.Row(width) * int64(height) }

// Choose settles the picture. Sides that were named are used as given and one
// left out is worked out from what is left. With neither named the picture is a
// square, or as near to one as fits: it puts the most pixels into the request
// and is what a person expects to see when they did not say.
func (s Stored) Choose(r format.Request) (width, height int, err error) {
	width, height, err = imagedim.Sides(s.ID, r.Properties, s.Longest, 0, 0)
	if err != nil || (width > 0 && height > 0) {
		return width, height, err
	}
	room := r.Bytes - s.Around
	switch {
	case height > 0:
		return s.widest(room, height), height, nil
	case width == 0:
		width = s.square(room)
	}
	return width, s.tallest(room, width), nil
}

// square is the side of the largest square whose first row fits in room.
func (s Stored) square(room int64) int {
	if room < s.Row(smallest) {
		return smallest
	}
	side := min(max(int(core.Isqrt(uint64(room/int64(s.Pixel)))), smallest), s.Longest)
	for side > smallest && s.Row(side) > room {
		side--
	}
	return side
}

// tallest is the tallest picture of this width that fits in room, one row at
// least.
func (s Stored) tallest(room int64, width int) int {
	return int(min(max(room/s.Row(width), smallest), int64(s.Longest)))
}

// widest is the widest picture of this height that fits in room, one pixel at
// least. The walk down undoes what Row rounds up.
func (s Stored) widest(room int64, height int) int {
	width := int(min(max(room/(int64(height)*int64(s.Pixel)), smallest), int64(s.Longest)))
	for width > smallest && s.Bytes(width, height) > room {
		width--
	}
	return width
}
