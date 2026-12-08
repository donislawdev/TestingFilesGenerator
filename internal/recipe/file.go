package recipe

import (
	"io"
	"os"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// Reading a recipe off the disk, for every surface that opens one: the command
// line's generate, validate and fmt, and the window's Open recipe. Here rather
// than beside one of them, so the ceiling below is one rule however a file is
// opened.

// ReadFile reads a recipe file and refuses one that is over the ceiling.
//
// One rule in one place, and it used to be two. A helper asked the directory
// entry before the read and this asked nothing, which is the pattern this
// project keeps finding: an entry is a look, not a limit. The file can grow
// between the look and the read, and a named pipe reports a size of zero and
// then hands over as much as it likes. os.ReadFile has no ceiling of its own -
// it takes the entry as a starting size and reads to the end whatever that
// entry said.
//
// Reading a megabyte before refusing is the price, and it is the reason the
// look existed. It buys a rule nothing can get past and a refusal every one of
// the three readers gets for free - including recipe.Canonical, which asks
// about the shape of a document and says so in its own comment, so it would
// have formatted the first megabyte of a longer file and reported success.
//
// The size in the refusal is still the real one: it is asked of the open file
// after the read rather than of the path before it.
//
// One byte past the ceiling is read on purpose: reading exactly MaxBytes cannot
// tell a recipe of that size from a longer one cut off at it.
func ReadFile(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	return readOpened(f, path)
}

// ReadRegularFile is ReadFile for a path that has to be a file, and refuses a
// pipe, a device or a socket without waiting on it (core.OpenRegular). For a
// path somebody picked from a list rather than one handed over on purpose: the
// command line reads a pipe because somebody gave it one, and a picker pointed
// at a named pipe nobody writes to would wait on it for good.
func ReadRegularFile(path string) ([]byte, error) {
	f, _, err := core.OpenRegular(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	return readOpened(f, path)
}

// readOpened reads an open recipe file up to the ceiling - the rule both
// readers above share.
func readOpened(f *os.File, path string) ([]byte, error) {
	src, err := io.ReadAll(io.LimitReader(f, MaxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(src)) <= MaxBytes {
		return src, nil
	}
	// Asked again, and of the open file rather than the path, so a file that
	// grew is reported at the size it grew to. A pipe answers zero and the
	// count of what was read stands in - one past the ceiling, which is all
	// anybody can say about something that has no size to ask for.
	bytes := int64(len(src))
	if info, statErr := f.Stat(); statErr == nil && info.Size() > bytes {
		bytes = info.Size()
	}
	return nil, &TooLargeError{Name: path, Bytes: bytes}
}
