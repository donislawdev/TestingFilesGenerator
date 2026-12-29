//go:build !windows

package core

// Removable asks whether the system would let this file be deleted now. Outside
// Windows a file that is open can be deleted, and what decides is the folder it
// is in, where a run has just put a file of its own.
func Removable(string) error { return nil }
