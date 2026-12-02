package picture

import (
	"errors"
	"math"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// The refusal of a file too small for its pictures alone, given before any
// picture is made. Planning makes every picture to learn its length, and a
// thousand of them took 38 s to end in a refusal the count and the size
// already decided (O376).

// ExactUpTo is how many pictures are made to find the exact minimum before a
// size below their floor is refused with the floor instead. Measured on
// 2026-12-01 with tfg 0.6.0: about 40 ms a picture of the default size (an
// rtf of 1000 took 38 s, 100 took 4.3 s), so up to 16 cost well under a
// second, and the refusal they end in names a size that is accepted - which
// the window offers as a button. A tester asking for one picture in too small
// a file, the common mistake, keeps that.
const ExactUpTo = 16

// RefusedAtFloor says a size below the floor of these pictures is refused with
// the floor, before any is made, rather than after making them all.
func (s Settings) RefusedAtFloor() bool { return s.Count > ExactUpTo }

// Floor is the least a file holding besides and these pictures takes, worked
// out without making a picture. A picture that can be made at all is exactly
// Size bytes - an exact size or a refusal - so each takes what encoded makes
// of Size, and together they take that Count times. Saturates at the largest
// int64 rather than wrapping, so a ceiling compared with it still refuses.
//
// It is not the smallest size: the lines around each picture and anything
// planned after them come on top. Nought without pictures.
func (s Settings) Floor(besides int64, encoded func(int64) int64) int64 {
	if s.Count <= 0 {
		return 0
	}
	one := encoded(s.Size)
	if one > (math.MaxInt64-besides)/int64(s.Count) {
		return math.MaxInt64
	}
	return besides + one*int64(s.Count)
}

// AtFloor turns a format's refusal of a size too small, asked at the floor,
// into the refusal of the floor: the reason stays the format's own - how it
// writes its pictures - and the hint asks for more than the floor rather than
// for it, since the size it names may be refused in turn. Marked AtLeast so
// nothing offers it as a size and the engine does not walk from it.
func AtFloor(err error) error {
	var below *format.BelowMinimumError
	if errors.As(err, &below) {
		below.AtLeast = true
		below.Hint = core.Says("picture.FloorHint", "Lower %s or %s, or ask for more than %s.",
			core.A("Count", core.LabelTerm(Count)), core.A("Size", core.LabelTerm(Size)), core.A("Floor", core.ExactBytes(below.Minimum)))
	}
	return err
}
