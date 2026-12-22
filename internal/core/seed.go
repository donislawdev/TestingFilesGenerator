package core

import (
	"crypto/sha256"
	"encoding/binary"
	// D11 promises the same bytes from the same seed, so a deliberate,
	// reproducible generator is the product rather than a weakness. Nothing
	// here ever makes a secret.
	// nosemgrep: go.lang.security.audit.crypto.math_random.math-random-used
	"math/rand/v2"
	"strconv"
)

// Seeds are derived, never consumed from a shared stream.
//
//	seed(target) = H(global seed, target id)
//	seed(file)   = H(seed(target), index)
//
// The naive alternative is one random stream that every target draws from in
// order. Adding a single file at the top then shifts the bytes of everything
// below it, every hash in someone's CI goes red at once, and after the second
// time that happens the team stops trusting the tool and goes back to keeping
// binaries in the repository - which is the problem this is here to solve.
//
// Deriving instead buys these for free: reordering targets changes nothing,
// adding or removing a target changes nothing for the others, and raising a
// count leaves the earlier files byte for byte identical.

// derive is the one hash all of them are: the seed above, the byte that keeps
// one question apart from another about the same place, and what is asked about.
func derive(above uint64, separator byte, of string) uint64 {
	var buf [9]byte
	binary.BigEndian.PutUint64(buf[:], above)
	buf[8] = separator
	h := sha256.New()
	h.Write(buf[:])
	h.Write([]byte(of))
	return binary.BigEndian.Uint64(h.Sum(nil)[:8])
}

// TargetSeed derives the seed of one target from the run seed and the target
// id. The id is the identity of the target, so changing it changes every file
// of that target on purpose.
func TargetSeed(runSeed int64, targetID string) uint64 {
	return derive(uint64(runSeed), 0, targetID)
}

// FileSeed derives the seed of one file from its target seed and its index.
func FileSeed(targetSeed uint64, index int) uint64 {
	return derive(targetSeed, 0, strconv.Itoa(index))
}

// SizeSeed derives the seed that settles how big one file of a size-range
// target is.
//
// It is separate from FileSeed rather than the same number, and the separator
// byte below is the whole of the difference. How big a file is and what is
// inside it are two questions about the same place, and drawing both from one
// stream would tie them together: every file of a given size would then start
// its content from the same state. Nothing breaks if they are tied, which is
// exactly why it would never be noticed.
//
// The index is what keeps rule 2 intact here. Sizes are derived per file, so
// raising a count leaves the sizes of the earlier files alone - a stream read
// in order would shift all of them, which is the failure the top of this file
// describes.
func SizeSeed(targetSeed uint64, index int) uint64 {
	return derive(targetSeed, 1, strconv.Itoa(index))
}

// DamageSeed derives the seed one damage uses for one file, from the file's
// seed and the damage's place in its chain.
//
// Its own separator byte, for the reason SizeSeed has one: the bytes a damage
// writes and the bytes the generator wrote are two questions about the same
// file, and drawing both from one state would tie the junk appended to a file
// to the content before it. The place in the chain is what gives two of the
// same damage on one file two different results.
func DamageSeed(fileSeed uint64, place int) uint64 {
	return derive(fileSeed, 2, strconv.Itoa(place))
}

// NewRand returns the random source for one file.
//
// It is deterministic given the seed and it is not shared between files. A
// generator that reaches for a global source would make its output depend on
// the order files happen to be produced in, which breaks the promise that the
// same recipe gives the same bytes.
func NewRand(seed uint64) *rand.Rand {
	return rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
}

// SeedLabel renders a seed the way it appears in the self describing label
// and in file names - short enough to read off a screenshot.
func SeedLabel(seed uint64) string {
	const hexDigits = "0123456789abcdef"
	out := make([]byte, 8)
	for i := 7; i >= 0; i-- {
		out[i] = hexDigits[seed&0xf]
		seed >>= 4
	}
	return string(out)
}
