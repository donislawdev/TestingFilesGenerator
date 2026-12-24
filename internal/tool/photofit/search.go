package photofit

import (
	"context"
	"math"
)

// copyOf is a finished copy, not yet written to the disk.
type copyOf struct {
	file   []byte
	w, h   int
	level  int
	shrunk bool
}

// search finds the best copy of one photo.
type search struct {
	way  way
	want asked
	// w and h are the size to begin with: the photo's, or what the setting for
	// the longest side leaves of it.
	w, h int
	// began says whether that is smaller than the photo.
	began bool
	// size is how large the file of the photo is.
	size int64
}

// best is the copy the settings ask for.
//
// A photo over the limit uses up what the limit leaves it. One that was under it
// already is here because another kind or fewer pixels were asked for, and gets
// no larger than it takes to look the same.
func (s *search) best(ctx context.Context) (*copyOf, error) {
	sh := s.way.at(s.w, s.h)
	if s.want.limit == 0 || s.size <= s.want.limit {
		made, err := s.clean(sh)
		if err != nil || s.want.limit == 0 || int64(len(made.file)) <= s.want.limit {
			return made, err
		}
	}
	low := s.way.floor
	if s.want.keep {
		low = s.way.coarsest
	}
	made, least, err := s.finest(ctx, sh, [2]int{s.w, s.h}, low, s.way.top)
	if made != nil || err != nil {
		return made, err
	}
	if s.want.keep {
		return s.last(sh, [2]int{s.w, s.h}, low)
	}
	return s.smaller(ctx, least)
}

// last is the coarsest copy allowed, when it was said to be over the limit, or
// the refusal of a limit nothing gets under. It is written to know which, and so
// that the size a refusal offers is one that works: a try and the file it is of
// differ in size either way.
func (s *search) last(sh sheet, size [2]int, level int) (*copyOf, error) {
	file, err := sh.file(level)
	if err != nil {
		return nil, err
	}
	least := int64(len(file))
	if least <= s.want.limit {
		return &copyOf{file: file, w: size[0], h: size[1], level: level, shrunk: size != [2]int{s.w, s.h}}, nil
	}
	return nil, &TooSmallError{Limit: s.want.limit, Kind: s.way.kind, Least: least, Side: max(size[0], size[1]), Keep: s.want.keep}
}

// clean is the copy nobody would tell from the photo.
func (s *search) clean(sh sheet) (*copyOf, error) {
	was := s.way.was
	if s.began {
		// The marks of the first time are gone with the pixels.
		was = 0
	}
	level, err := sh.clean(was)
	if err != nil {
		return nil, err
	}
	file, err := sh.file(level)
	if err != nil {
		return nil, err
	}
	return &copyOf{file: file, w: s.w, h: s.h, level: level}, nil
}

// finest is the copy at the finest level that is under the limit, or nothing
// when the coarsest of those allowed is over it, and how large that one is.
//
// The levels are halved rather than walked, and the size asked for is what the
// file would be or nearly, so the file itself is held to the limit once more:
// one written over it is written again a level coarser, and the coarsest is
// written when it was said to be over by no more than a try can be.
func (s *search) finest(ctx context.Context, sh sheet, size [2]int, low, high int) (made *copyOf, least int64, err error) {
	least, err = s.sizeAt(ctx, sh, low)
	if err != nil || float64(least) > tryOver*float64(s.want.limit) {
		return nil, least, err
	}
	good := low
	if least <= s.want.limit {
		if good, err = s.finestSaid(ctx, sh, low, high); err != nil {
			return nil, 0, err
		}
	}
	for ; good >= low; good-- {
		file, err := sh.file(good)
		if err != nil {
			return nil, 0, err
		}
		if least = int64(len(file)); least <= s.want.limit {
			return &copyOf{file: file, w: size[0], h: size[1], level: good}, least, nil
		}
	}
	return nil, least, nil
}

// finestSaid is the finest level said to be under the limit, low being one.
func (s *search) finestSaid(ctx context.Context, sh sheet, low, high int) (int, error) {
	n, err := s.sizeAt(ctx, sh, high)
	if err != nil || n <= s.want.limit {
		return high, err
	}
	for high-low > 1 {
		middle := (low + high) / 2
		if n, err = s.sizeAt(ctx, sh, middle); err != nil {
			return 0, err
		}
		if n <= s.want.limit {
			low = middle
		} else {
			high = middle
		}
	}
	return low, nil
}

// sizeAt asks how large a level would be, unless the run was stopped.
func (s *search) sizeAt(ctx context.Context, sh sheet, level int) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	return sh.bytes(level)
}

const (
	// leastSide is the smallest a photo is made on its longer side. Smaller than
	// that it is a dot, and a refusal says more.
	leastSide = 32
	// mostTries is how many sizes are tried. Each is a guess from the two before
	// it, and the fourth is nearly always the last.
	mostTries = 12
	// leastAfter is how many guesses may all fall short before the smallest size
	// is tried.
	leastAfter = 4
	// enough is how much of the limit there is no use going on from, and apart
	// how close two sizes are when there is none in trying between them.
	enough = 0.94
	apart  = 1.02
	// tryOver is how much larger than the file a try may come out: a sixteenth
	// for a PNG and a tenth for an AVIF (picture.WritePNG, picture.WriteAVIF).
	tryOver = 1.12
)

// smaller finds the largest size at which the photo is under the limit without
// going under the floor, and then the finest level there. over is how large it
// is at the size it has.
func (s *search) smaller(ctx context.Context, over int64) (*copyOf, error) {
	high := point{max(s.w, s.h), over}
	for {
		low, best, err := s.largest(ctx, &high)
		if err != nil {
			return nil, err
		}
		if best == nil {
			w, h := within(s.w, s.h, high.side)
			return s.last(s.way.at(w, h), [2]int{w, h}, s.way.floor)
		}
		w, h := within(s.w, s.h, low.side)
		made, least, err := s.finest(ctx, best, [2]int{w, h}, s.way.floor, s.way.top)
		if err != nil {
			return nil, err
		}
		if made != nil {
			made.shrunk = true
			return made, nil
		}
		// The file came out a few bytes over what was worked out for it, so
		// this size is over the limit as well. high.side only goes down, which
		// is why this ends.
		high = point{low.side, least}
	}
}

// largest is the largest size at which the coarsest level that still looks like
// the photo is under the limit. high is the shortest side known to be over it,
// and is moved down on the way. Nothing comes back when no size is.
func (s *search) largest(ctx context.Context, high *point) (low point, best sheet, err error) {
	for tries := range mostTries {
		if high.side <= leastSide || low.side > 0 && s.near(low, *high) {
			break
		}
		at := leastSide
		// The parts of a file that do not shrink with the photo, a profile
		// above all, can make every guess fall short. The smallest size there
		// is settles whether any will do.
		if low.side > 0 || tries < leastAfter {
			at = s.guess(low, *high)
		}
		sh := s.way.at(within(s.w, s.h, at))
		n, err := s.sizeAt(ctx, sh, s.way.floor)
		if err != nil {
			return point{}, nil, err
		}
		if n <= s.want.limit {
			low, best = point{at, n}, sh
		} else {
			*high = point{at, n}
		}
	}
	return low, best, nil
}

// near says whether trying on is worth nothing.
func (s *search) near(low, high point) bool {
	return high.side-low.side < 2 || float64(low.bytes) >= enough*float64(s.want.limit) || float64(high.side) <= apart*float64(low.side)
}

// point is a size of the photo that was tried, and what it came to.
type point struct {
	side  int
	bytes int64
}

// guess is the next longer side to try. The bytes of a photo grow with a power
// of its side, 1.7 for most, and once there are two points the power is known.
func (s *search) guess(low, high point) int {
	aim := math.Log(float64(s.want.limit) * (1 + enough) / 2)
	power := 1.7
	if low.side > 0 && low.bytes > 0 && high.bytes > low.bytes {
		power = (math.Log(float64(high.bytes)) - math.Log(float64(low.bytes))) / math.Log(float64(high.side)/float64(low.side))
	}
	side := int(float64(high.side) * math.Exp((aim-math.Log(float64(max(high.bytes, 1))))/power))
	return min(max(side, low.side+1, leastSide), high.side-1)
}

// within is a width and a height with the longer of them at most so long, in the
// same shape and never larger.
func within(w, h, longest int) (int, int) {
	long := max(w, h)
	if longest <= 0 || long <= longest {
		return w, h
	}
	scaled := func(n int) int { return max(int((int64(n)*int64(longest)+int64(long)/2)/int64(long)), 1) }
	return scaled(w), scaled(h)
}
