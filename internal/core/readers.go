package core

import "runtime"

// ReadersFor is how many files to read at once from the disk a path is on.
//
// A disk with a moving head reads one file at a time, and asked for sixteen it
// spends its time travelling between them - and an external disk of that kind is
// where people keep the photos and the backups a tool looks through. A disk
// without one gets as many as the machine has threads, which is where the
// hashing of it stopped getting faster (internal/audit/parallel.go). A disk that
// does not say what it is - a share on the network, some USB boxes - gets a few,
// which neither of the two is much the worse for.
func ReadersFor(path string) int {
	moving, known := movesItsHead(path)
	switch {
	case !known:
		return min(4, runtime.GOMAXPROCS(0))
	case moving:
		return 1
	}
	return runtime.GOMAXPROCS(0)
}
