package picture

import (
	"cmp"
	"slices"
)

// Codes for the symbols of a JPEG, made for the picture at hand: the more often
// a symbol comes, the shorter its code.

// counts is how often each of the 256 symbols came.
type counts [256]int64

// codebook is a code for every symbol that came: how long it is and what its
// bits are, and the two lists the file carries it as.
type codebook struct {
	length [256]uint8
	code   [256]uint16
	// perLength is how many codes have each length from 1 to 16, and symbols
	// the symbols from the shortest code to the longest.
	perLength [17]uint8
	symbols   []uint8
}

// longest is the longest code a JPEG allows.
const longest = 16

// bookOf makes the codes. A code of nothing but ones is not allowed, so one
// symbol more than there is takes part, comes less often than any other, and
// takes that code away with it.
func bookOf(c *counts) *codebook {
	var lengths [257]int
	for i, n := range huffmanLengths(c) {
		lengths[i] = n
	}
	var per [64]int
	for _, n := range lengths {
		if n > 0 {
			per[n]++
		}
	}
	shorten(&per)
	// The symbol that is not there has the last of the longest codes.
	for n := longest; n > 0; n-- {
		if per[n] > 0 {
			per[n]--
			break
		}
	}
	return codesOf(c, per)
}

// huffmanLengths is the length of the best code of each symbol, with the one
// that is not there at the end.
func huffmanLengths(c *counts) [257]int {
	type node struct {
		weight int64
		// first is the smallest symbol under the node, which settles ties, so
		// one picture always gives one file.
		first       int
		left, right int
	}
	nodes := make([]node, 0, 514)
	var open []int
	for i, n := range c {
		if n > 0 {
			nodes = append(nodes, node{weight: n, first: i, left: -1, right: -1})
			open = append(open, len(nodes)-1)
		}
	}
	nodes = append(nodes, node{weight: 0, first: 256, left: -1, right: -1})
	open = append(open, len(nodes)-1)
	order := func(a, b int) int {
		return cmp.Or(cmp.Compare(nodes[b].weight, nodes[a].weight), cmp.Compare(nodes[a].first, nodes[b].first))
	}
	slices.SortFunc(open, order)
	for len(open) > 1 {
		a, b := open[len(open)-1], open[len(open)-2]
		nodes = append(nodes, node{weight: nodes[a].weight + nodes[b].weight, first: min(nodes[a].first, nodes[b].first), left: a, right: b})
		open = open[:len(open)-2]
		at, _ := slices.BinarySearchFunc(open, len(nodes)-1, order)
		open = slices.Insert(open, at, len(nodes)-1)
	}
	var out [257]int
	var down func(at, depth int)
	down = func(at, depth int) {
		if nodes[at].left < 0 {
			out[nodes[at].first] = max(depth, 1)
			return
		}
		down(nodes[at].left, depth+1)
		down(nodes[at].right, depth+1)
	}
	down(open[0], 0)
	return out
}

// shorten brings codes longer than 16 down to it, by the way of the standard
// (ITU-T T.81, figure K.3): two of the longest become one a step shorter, and a
// shorter one makes room for the other.
func shorten(per *[64]int) {
	for n := len(per) - 1; n > longest; n-- {
		for per[n] > 0 {
			shortenPair(per, n)
		}
	}
}

func shortenPair(per *[64]int, n int) {
	from := n - 2
	for per[from] == 0 {
		from--
	}
	per[n] -= 2
	per[n-1]++
	per[from+1] += 2
	per[from]--
}

// codesOf hands the lengths out, the shortest to the symbols that come most
// often, and numbers the codes in the order the reader of the file will.
func codesOf(c *counts, per [64]int) *codebook {
	book := &codebook{}
	for i, n := range c {
		if n > 0 {
			book.symbols = append(book.symbols, uint8(i))
		}
	}
	slices.SortStableFunc(book.symbols, func(a, b uint8) int { return cmp.Compare(c[b], c[a]) })
	code, at := uint16(0), 0
	for n := 1; n <= longest; n++ {
		book.perLength[n] = uint8(per[n])
		for range per[n] {
			s := book.symbols[at]
			book.length[s], book.code[s] = uint8(n), code
			code++
			at++
		}
		code <<= 1
	}
	return book
}

// bits is how many bits the symbols take under these codes, without the bits
// that follow each of them.
func (b *codebook) bits(c *counts) int64 {
	var sum int64
	for i, n := range c {
		sum += n * int64(b.length[i])
	}
	return sum
}
