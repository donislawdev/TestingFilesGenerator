package pdf

// The parts of a zlib stream a scanned page puts together itself, around the
// bands it compressed one by one (RFC 1950 and RFC 1951).

import "compress/flate"

// closingBlock is the last block of a compressed picture: final, and empty -
// what a deflate writer closed with nothing more to write ends with.
var closingBlock = []byte{0x03, 0x00}

// zlibHeader is the two bytes a zlib stream starts with, the level in them
// told the way the zlib writer of Go tells it.
func zlibHeader(level int) []byte {
	var hint byte
	switch {
	case level == flate.DefaultCompression || level == 6:
		hint = 2
	case level <= 1:
		hint = 0
	case level <= 5:
		hint = 1
	default:
		hint = 3
	}
	h := []byte{0x78, hint << 6}
	h[1] += byte(31 - (uint16(h[0])<<8+uint16(h[1]))%31)
	return h
}

// storedLength is what n bytes come to written as they are in deflate blocks
// of the largest size a block may hold.
func storedLength(n int) int64 {
	blocks := (n + 0xffff - 1) / 0xffff
	return int64(n + 5*blocks)
}

// stored is raw in deflate blocks written as they are, so its length does not
// depend on what it shows - the label, which names the seed.
func stored(raw []byte) []byte {
	out := make([]byte, 0, storedLength(len(raw)))
	for len(raw) > 0 {
		n := min(len(raw), 0xffff)
		out = append(out, 0x00, byte(n), byte(n>>8), ^byte(n), ^byte(n>>8))
		out = append(out, raw[:n]...)
		raw = raw[n:]
	}
	return out
}

// adler32Combine is the Adler-32 of two pieces of data joined, from the sum
// of each and the length of the second (zlib, adler32_combine).
func adler32Combine(a, b uint32, n int64) uint32 {
	const base = 65521
	rem := uint64(n % base)
	sum1 := uint64(a & 0xffff)
	sum2 := (rem * sum1) % base
	sum1 += uint64(b&0xffff) + base - 1
	sum2 += uint64(a>>16) + uint64(b>>16) + base - rem
	if sum1 >= base {
		sum1 -= base
	}
	if sum1 >= base {
		sum1 -= base
	}
	if sum2 >= base<<1 {
		sum2 -= base << 1
	}
	if sum2 >= base {
		sum2 -= base
	}
	return uint32(sum1 | sum2<<16)
}
