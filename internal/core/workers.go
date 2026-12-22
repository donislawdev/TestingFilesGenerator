package core

import "runtime"

// Workers is how many goroutines a pass over n files gets, writing them or
// reading them back.
//
// GOMAXPROCS rather than a number, because the plateau measured for both sat
// at the thread count of the machine it was measured on, and a constant would
// describe that machine rather than the one the tool is run on
// (internal/audit/parallel.go and internal/engine/parallel.go have the
// numbers). Never more than there are files, so a pass over three does not
// start sixteen goroutines to have thirteen of them find nothing to do.
func Workers(n int) int { return max(1, min(n, runtime.GOMAXPROCS(0))) }
