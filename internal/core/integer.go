package core

// Isqrt is an integer square root, so that the picture a size produces is the
// same on every machine. Floating point would almost certainly agree, and
// "almost certainly" is not what byte stability across platforms means.
func Isqrt(n uint64) uint64 {
	if n == 0 {
		return 0
	}
	x := n
	y := (x + 1) / 2
	for y < x {
		x = y
		y = (x + n/x) / 2
	}
	return x
}
