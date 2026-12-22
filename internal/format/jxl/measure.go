// The door the ladder ceilings are measured through.
//
// The ceilings in jxl.go are the one thing here that cannot be reasoned out -
// they are readings, and a reading is only worth having if it came off the
// code that actually runs. So this asks the real picture builder and the real
// encoder, rather than a copy of them kept in a probe, which is the shape that
// goes stale quietly and then reports a ceiling for a picture nobody draws.
//
// Used by tools/probes/jxlladder to produce the table, and by the guard in
// internal/guard/jxlladder_test.go to keep asking whether the table is still
// true. It costs an encode per call, which is why nothing on the generating
// path uses it.
package jxl

// FileSizeFor is how many bytes this generator produces for one picture with an
// empty skip box, the number the ceiling of a rung has to be at least as large
// as. label is passed in rather than derived, because its length moves with the
// size of the file asked for and the ceilings have to cover the longest one.
func FileSizeFor(width, height, quality int, seed uint64, label string) (int, error) {
	n, err := pictures.FileSize(width, height, quality, seed, label)
	return int(n), err
}

// Rungs is the ladder, for the guard and the probe that measure it.
func Rungs() [][4]int64 { return pictures.Rungs() }

// DefaultQuality is the quality the ceilings were measured at, so a probe
// cannot drift from the table by measuring a different one.
const DefaultQuality = defaultQuality

// MinimumBytes is the floor this format announces.
const MinimumBytes = minimumBytes
