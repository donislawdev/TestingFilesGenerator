package audit

import (
	"context"
	"crypto/sha256"
	"errors"
	"hash"
	"io"
	"math"
	"os"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// OwnFile is a file a run wrote about itself, its manifest or the instructions
// beside it, as it was when the run ended. The person may have written into it
// since, and then it is theirs.
//
// It is for whoever cleans up on somebody else's word: an assistant told to tidy
// up, or a window with a button that says how many files go. A manifest is a list
// of files to delete, so it has to be still the one that run wrote. A person
// typing tfg cleanup names the manifest, and that decision is theirs.
type OwnFile struct {
	path string
	size int64
	sum  [sha256.Size]byte
}

// ErrChanged is a file a run wrote about itself that holds something else now.
var ErrChanged = errors.New("it changed since the run wrote it, so it was left as it is")

// Own remembers what a run has just written at path, and no path is no file. One
// that cannot be read comes back as a file that has changed, so that nothing is
// ever deleted on the word of it.
func Own(ctx context.Context, path string) (OwnFile, error) {
	if path == "" {
		return OwnFile{}, nil
	}
	unknown := OwnFile{path: path, size: -1}
	opened, seen, err := core.OpenRegular(path)
	if err != nil {
		return unknown, err
	}
	defer func() { _ = opened.Close() }()
	h := sha256.New()
	if err := hashRest(ctx, opened, h); err != nil {
		return unknown, err
	}
	return OwnFile{path: path, size: seen.Size(), sum: [sha256.Size]byte(h.Sum(nil))}, nil
}

// Wrote is a file at path that holds these bytes when nobody has touched it since.
func Wrote(path string, holds []byte) OwnFile {
	return OwnFile{path: path, size: int64(len(holds)), sum: sha256.Sum256(holds)}
}

// Path is where the file is, or nothing when the run wrote none.
func (f OwnFile) Path() string { return f.path }

// Read hands what the file holds to read, and says ErrChanged when it is not what
// the run wrote. Both are one pass over the file, so nothing can change it between
// them, and what read was given counts only once Read has come back without an
// error.
func (f OwnFile) Read(ctx context.Context, read func(io.Reader) error) error {
	opened, seen, err := core.OpenRegular(f.path)
	if err != nil {
		return err
	}
	defer func() { _ = opened.Close() }()
	if seen.Size() != f.size {
		return ErrChanged
	}
	h := sha256.New()
	readErr := read(io.TeeReader(opened, h))
	// Reading stops at the end of the document or at a fault in it, and the rest
	// of the file counts as well.
	if err := hashRest(ctx, opened, h); err != nil {
		return err
	}
	if [sha256.Size]byte(h.Sum(nil)) != f.sum {
		return ErrChanged
	}
	return readErr
}

// Remove takes the file away if it still is what the run wrote. One that is gone
// already is no failure, and neither is one the run never wrote.
func (f OwnFile) Remove(ctx context.Context) error {
	if f.path == "" {
		return nil
	}
	err := f.Read(ctx, func(io.Reader) error { return nil })
	if err == nil {
		err = os.Remove(f.path)
	}
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// hashRest feeds what is left of a file to h, and stops when ctx does.
func hashRest(ctx context.Context, f io.Reader, h hash.Hash) error {
	_, err := HashAtMost(ctx, f, math.MaxInt64, h, make([]byte, hashScratch))
	return err
}
