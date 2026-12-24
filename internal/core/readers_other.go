//go:build !windows && !linux

package core

// movesItsHead is not asked on macOS: the disk inside every Mac made in the
// last years has no head, and what an external one is takes a framework this
// program does not link. The few readers of a disk that does not say are what
// it gets.
func movesItsHead(string) (moving, known bool) { return false, false }
