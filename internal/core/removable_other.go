//go:build !windows && !darwin

package core

// Removable asks whether the system would let this file be deleted now. A file that is
// open can be deleted here, and what decides is the folder it is in, where a run has just
// put a file of its own. Linux can mark a file that nobody deletes too, but only an
// administrator sets that mark, and the deletion itself says so then.
func Removable(string) error { return nil }
