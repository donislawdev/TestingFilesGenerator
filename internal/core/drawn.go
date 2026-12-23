package core

// DrawKind keeps the numbers drawn for one entry apart.
type DrawKind uint64

// Drawn is a whole number below limit, always the same one for the same seed,
// entry and kind. It needs no state, so an entry that was built and thrown away
// leaves nothing to put back, and any entry can be asked for without the ones
// before it.
//
// The mixing is SplitMix64. A file holds millions of entries and each asks a few
// times, which is why this is not the hash the seeds of files come from.
func Drawn(seed uint64, n int64, kind DrawKind, limit uint64) int64 {
	x := seed + uint64(n)*0x9e3779b97f4a7c15 + uint64(kind)*0xd6e8feb86659fd93
	x = (x ^ x>>30) * 0xbf58476d1ce4e5b9
	x = (x ^ x>>27) * 0x94d049bb133111eb
	return int64((x ^ x>>31) % limit)
}
