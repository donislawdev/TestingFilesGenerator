package core

import (
	"encoding/binary"
	// D11 promises the same bytes from the same seed, so a deliberate,
	// reproducible generator is the product rather than a weakness. Nothing
	// here ever makes a secret.
	// nosemgrep: go.lang.security.audit.crypto.math_random.math-random-used
	"context"
	"io"
	"math/rand/v2"
)

// Bulk random bytes are drawn eight at a time, and the two byte orders are two
// functions rather than one function with a flag.
//
// Eight at a time rather than one is the whole point. Measured 2026-09-06 over
// 64 MiB through a 32 KiB buffer, repetitions interleaved with the order
// reversed: one draw per byte runs at 182 MB/s, eight bytes per draw at
// 2499 MB/s. The write path of an archive is slower than the disk underneath it
// when it draws a byte at a time (P2 in PERFORMANCE-REVIEW-2026-09-05.md).
//
// The orders stay separate because picking the wrong one is not a style
// mistake - it silently rewrites every file a format has ever produced, which
// is exactly what D11 forbids. A boolean argument would put that mistake one
// typo away and would read the same in review either way. Two names cannot be
// confused by accident, and the compiler cannot help with a flag.
//
// Neither function draws anything for an empty slice, and both spend exactly
// one draw on a trailing group shorter than eight bytes. That is what the ten
// call sites did before they were folded into here, so folding them in moved no
// bytes except where the owner asked for them to move.

// FillRandomBE fills b with random bytes, most significant byte of each draw
// first. This is the order bmp, gif, ico, opc, png, tiff and - since 0.3.0 -
// targz, wav and zip write.
func FillRandomBE(b []byte, rng *rand.Rand) {
	i := 0
	for ; i+8 <= len(b); i += 8 {
		binary.BigEndian.PutUint64(b[i:], rng.Uint64())
	}
	if i < len(b) {
		var eight [8]byte
		binary.BigEndian.PutUint64(eight[:], rng.Uint64())
		copy(b[i:], eight[:])
	}
}

// FillRandomLE fills b with random bytes, least significant byte of each draw
// first. This is the order avif, jpg, jxl and webp write.
func FillRandomLE(b []byte, rng *rand.Rand) {
	i := 0
	for ; i+8 <= len(b); i += 8 {
		binary.LittleEndian.PutUint64(b[i:], rng.Uint64())
	}
	if i < len(b) {
		var eight [8]byte
		binary.LittleEndian.PutUint64(eight[:], rng.Uint64())
		copy(b[i:], eight[:])
	}
}

// randomChunk is how much random padding is built before each write, and so how
// often a cancelled run is noticed. It divides by eight, because a draw is spent
// on every eight bytes and a chunk that did not would change what comes after it.
const randomChunk = 32 * 1024

// RandomPadding is random bytes drawn from one seed, for a format whose padding
// goes out in pieces with something of its own between them.
//
// They are never held at once: padding can be most of a file, so one buffer is
// the difference between a large file and a failed run. The buffer is kept from
// one piece to the next, because a format may have a thousand of them.
type RandomPadding struct {
	rng   *rand.Rand
	order drawOrder
	buf   []byte
}

// drawOrder is which of the two functions above fills a piece of padding. Only
// the two constructors below choose one, and what they are called says which.
type drawOrder int

const (
	mostFirst drawOrder = iota
	leastFirst
)

// RandomPaddingBE is padding in the order FillRandomBE has.
func RandomPaddingBE(seed uint64) *RandomPadding {
	return &RandomPadding{rng: NewRand(seed), order: mostFirst}
}

// RandomPaddingLE is padding in the order FillRandomLE has.
func RandomPaddingLE(seed uint64) *RandomPadding {
	return &RandomPadding{rng: NewRand(seed), order: leastFirst}
}

// Put writes the next n bytes to w, and nothing at all for n of zero or less.
func (p *RandomPadding) Put(ctx context.Context, w io.Writer, n int64) error {
	if piece := min(n, randomChunk); int64(len(p.buf)) < piece {
		p.buf = make([]byte, piece)
	}
	return putRandom(ctx, w, n, p.rng, p.order, p.buf)
}

// putRandom draws n bytes from rng into buf, a buffer at a time, and writes
// each one out.
//
// The generator and the buffer are arguments rather than read off a
// RandomPadding, and the filling is a call by name rather than through a value.
// Either would cost every caller of WriteRandomBE one more object on the heap,
// which was measured on 2026-12-22: 128 for a deck where there had been 126,
// and 128 is the ceiling of what a format may allocate.
func putRandom(ctx context.Context, w io.Writer, n int64, rng *rand.Rand, order drawOrder, buf []byte) error {
	for left := n; left > 0; {
		if err := ctx.Err(); err != nil {
			return err
		}
		chunk := buf[:min(left, int64(len(buf)))]
		if order == leastFirst {
			FillRandomLE(chunk, rng)
		} else {
			FillRandomBE(chunk, rng)
		}
		if err := WriteAll(w, chunk); err != nil {
			return err
		}
		left -= int64(len(chunk))
	}
	return nil
}

// WriteRandomBE writes n bytes of RandomPaddingBE, for a format whose padding is
// one piece.
func WriteRandomBE(ctx context.Context, w io.Writer, seed uint64, n int64) error {
	if n <= 0 {
		return nil
	}
	return putRandom(ctx, w, n, NewRand(seed), mostFirst, make([]byte, min(n, randomChunk)))
}
