package picture

import "math/bits"

// rounding turns the numbers of a block into the steps a JPEG keeps.
//
// Rounding each to the nearest step keeps the most, and costs bits where nobody
// sees them: a lone small number far down a block takes a dozen bits to say that
// there is something there. So a number may be kept a step smaller, or left
// out, when what that saves is worth more than what it loses. All the ways to do
// it for one block are gone through at once, from the first number to the last,
// keeping the cheapest way to have arrived at each (the dynamic programme video
// writers call a trellis).
type rounding struct {
	// step is each step in stored numbers, and per one over it.
	step [64]float32
	per  [64]float32
	// cost is what each symbol takes under the codes known, or nil for plain
	// rounding.
	cost *[256]float32
}

// worth is how much a bit is worth, as the square of an error measured in
// steps. Measured on 2026-12-24 over eight photos at five qualities, judged by
// the pixels (tools/probes/photo/rate.py): from 0.04 to 0.1 all come within one
// percent of each other, 5 percent under plain rounding, and at 0.18 the gain is
// gone.
const worth = 0.07

func roundingFor(table [64]uint16, known *books, kind int) *rounding {
	out := &rounding{}
	for i, v := range table {
		out.step[i] = float32(v) * fine
		out.per[i] = 1 / out.step[i]
	}
	if known == nil {
		return out
	}
	out.cost = &[256]float32{}
	for i, n := range known.rest[kind].length {
		if n == 0 {
			// A symbol the codes do not have yet would get a long one.
			n = longest
		}
		out.cost[i] = float32(n) * worth
	}
	return out
}

func (r *rounding) round(from []int16, to *[64]int16) {
	*to = [64]int16{}
	var in, whole [64]float32
	var kept [64]int
	n := 0
	for i, v := range from[:64] {
		in[i] = float32(v) * r.per[i]
		whole[i] = nearest(in[i])
		if i > 0 && whole[i] != 0 {
			kept[n] = i
			n++
		}
	}
	to[0] = int16(whole[0])
	if r.cost == nil {
		for _, i := range kept[:n] {
			to[i] = int16(whole[i])
		}
		return
	}
	if n > 0 {
		r.cheapest(&in, &whole, kept[:n], to)
	}
}

func nearest(v float32) float32 {
	if v < 0 {
		return float32(int32(v - 0.5))
	}
	return float32(int32(v + 0.5))
}

// cheapest finds the cheapest way through a block. kept are the places where
// something could be kept, and nought is the choice everywhere else.
func (r *rounding) cheapest(in, whole *[64]float32, kept []int, to *[64]int16) {
	w := ways{kept: kept}
	for i := 1; i < 64; i++ {
		w.lost[i] = w.lost[i-1] + in[i]*in[i]
	}
	end, endCost := 0, w.lost[63]+r.cost[symbolEnd]
	for k, at := range kept {
		r.keep(&w, k, in[at], whole[at])
		total := w.best[k] + w.lost[63] - w.lost[at]
		if at < 63 {
			total += r.cost[symbolEnd]
		}
		if total < endCost {
			end, endCost = k+1, total
		}
	}
	for k := end - 1; k >= 0; k = w.came[k] {
		to[kept[k]] = int16(w.as[k])
	}
}

// ways are the ways through a block found so far.
type ways struct {
	kept []int
	// lost is what leaving out every number up to a place costs.
	lost [64]float32
	// best is the cheapest way to have kept something at a place, came the
	// place before it on that way, and as what is kept there.
	best [64]float32
	came [64]int
	as   [64]float32
}

// keep finds the cheapest way to have kept something at the next place, where
// the block has one number and the nearest whole one is another.
func (r *rounding) keep(w *ways, k int, in, whole float32) {
	w.best[k] = -1
	for _, v := range smaller(whole) {
		off := in - v
		size := bits.Len(uint(magnitude(v)))
		cost, came := r.reach(w, k, size, off*off+float32(size)*worth)
		if w.best[k] < 0 || cost < w.best[k] {
			w.best[k], w.came[k], w.as[k] = cost, came, v
		}
	}
}

// reach is the cheapest way to a place from the ones before it, and which of
// them it comes from, for a number of so many bits that costs keep there.
func (r *rounding) reach(w *ways, k, size int, keep float32) (least float32, came int) {
	at := w.kept[k]
	least = -1
	for j := k; j >= 0; j-- {
		before, had := 0, float32(0)
		if j > 0 {
			before, had = w.kept[j-1], w.best[j-1]
		}
		cost := had + w.lost[at-1] - w.lost[before] + keep + r.after(at-before-1, size)
		if least < 0 || cost < least {
			least, came = cost, j-1
		}
	}
	return least, came
}

// after is what the symbols cost that say: so many noughts, then a number of
// this many bits.
func (r *rounding) after(run, size int) float32 {
	cost := float32(0)
	for ; run > 15; run -= 16 {
		cost += r.cost[symbolSixty]
	}
	return cost + r.cost[run<<4|size]
}

// smaller is a number and the next one toward nought, when that is not nought
// itself: leaving a number out is a way of its own.
func smaller(v float32) []float32 {
	switch {
	case v > 1:
		return []float32{v, v - 1}
	case v < -1:
		return []float32{v, v + 1}
	}
	return []float32{v}
}

func magnitude(v float32) int { return abs(int(v)) }
