//go:build !windows && !darwin

package core

import "io/fs"

// Linux marks neither a hidden name nor a file that is only in the cloud: a
// name is hidden by its dot, and the programs that keep files in the cloud
// there show nothing a listing could be asked about.
func cloudOnly(fs.FileInfo) bool { return false }

func markedHidden(fs.DirEntry) bool { return false }
