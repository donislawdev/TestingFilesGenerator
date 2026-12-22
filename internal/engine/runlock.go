package engine

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
)

// reserveManifest takes the name a run's manifest will have, before the first
// file is written, and turns a refusal into the words that fit it.
//
// Claiming it at save time already stopped two runs from both writing a
// manifest, but it happened at the end - so a second run wrote its whole set
// of files and only then found out it had nowhere to record them. Measured on
// 2026-08-03: two runs started together under different ids ended 0 and 5,
// with sixteen files on the disk and eight of them in nobody's manifest.
// Taking the name here turns that into a refusal before anything is written.
//
// Its own function since 2026-09-29, when the reservation moved to the
// manifest's temporary name (O252) and Run went past the size a person can
// follow.
func reserveManifest(manifestPath, outDir string) (*manifest.Reservation, error) {
	reservation, err := manifest.Claim(manifestPath)
	if err == nil {
		return reservation, nil
	}
	// The reservation name held by somebody is a run going or a run killed,
	// not a finished one - the same fault and the same remedy as the lock,
	// so the same words. Asked before the collision below, because that
	// refusal is a fs.ErrExist too.
	var held *core.NameTakenError
	if errors.As(err, &held) {
		return nil, &RunInProgressError{Path: held.Path, Dir: filepath.Dir(manifestPath)}
	}
	// Only a name that is genuinely taken is a collision. Reporting every
	// failure that way said "manifest.json already exists ... it is the only
	// record of what an earlier run wrote" about an empty directory the user
	// simply had no permission to write in - a sentence that is untrue and
	// sends somebody looking for a run that never happened. Measured on
	// 2026-08-04 with write denied on the output directory.
	if errors.Is(err, fs.ErrExist) {
		return nil, &CollisionError{Path: manifestPath, Manifest: true}
	}
	return nil, core.Refuse(core.Says("engine.CannotStart", "cannot start a run in %s: %w",
		core.A("Dir", core.Shown(outDir)), core.A("Cause", err)))
}

// claimRunLock takes the name that says this directory has a run in it.
//
// core.CreateNew rather than os.Create, and that is the whole claim: it refuses
// a name something already holds and it believes the refusal only when Lstat
// finds something there, so a directory reached through a link still works.
// The file stays empty. Nothing reads it, so there is nothing in it to be read
// half written. What it is comes back with it, so the release removes this
// file rather than whatever holds the name by then.
func claimRunLock(path string) (os.FileInfo, error) {
	fh, err := core.CreateNew(path, 0o666)
	if err != nil {
		return nil, err
	}
	// A lock made and then failing to close is still a lock, and nothing
	// would ever give it back - every later run into the directory would be
	// told a run is going. Taken back here, by what it is.
	own, err := core.Finish(fh, nil)
	if err != nil {
		_ = core.RemoveOwn(path, own)
		return nil, err
	}
	return own, nil
}

// releaseRunLock gives the name back, if it still holds our lock.
//
// By identity rather than by name since 2026-09-29, the third window of O252:
// a name removed by name removes whatever somebody put there after us.
//
// The failure is dropped on purpose. A run that finished and could not remove
// its own lock has nothing useful to say to the person - the files are written
// and the manifest is saved - and the next run into that directory will name
// the file and say what to do about it.
func releaseRunLock(path string, own os.FileInfo) {
	_ = core.RemoveOwn(path, own)
}

// RunLockPath is the name a run holds while it writes into a directory.
//
// Exported for the same reason ManifestPath is: more than one part of the tool
// has to mean the same file. The check above asks whether it is taken, the run
// takes it, and a guard has to be able to put one there and watch a second run
// refuse.
//
// It does not depend on the manifest name, and that independence is the whole
// point. Two runs pointing output.manifest at different files are two runs
// writing into one directory, which is the case the manifest claim cannot see.
func RunLockPath(outDir string) string {
	return filepath.Join(outDir, core.RunLockName)
}

// holdDirectory makes the output directory and takes it for this run, and hands
// back what gives it back. A directory with a run in it is refused.
func holdDirectory(outDir string) (release func(), err error) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, core.Refuse(core.Says("engine.CannotCreateOutDir", "cannot create the output directory %s: %w",
			core.A("Dir", core.Shown(outDir)), core.A("Cause", err)))
	}

	// The claim of the directory and the claim of the manifest's name are not
	// the same one. This one does not depend on what the manifest is called, so
	// a recipe that points output.manifest somewhere of its own is held by it
	// exactly as a default run is.
	//
	// That difference is the whole of it. Measured on 2026-09-07 with two runs
	// started on the same instant, eight times: twice both ended 0, both said
	// sixty files, and sixty files existed - the second run's, over the first
	// run's names. verify against the first manifest then reported sixty wrong
	// hashes for a run that had been told it succeeded. With the same manifest
	// name reserveManifest already refused that, four times out of four, which
	// is why this is the same mechanism rather than a new one.
	lockPath := RunLockPath(outDir)
	lock, err := claimRunLock(lockPath)
	if err != nil {
		if errors.Is(err, fs.ErrExist) {
			return nil, &RunInProgressError{Path: lockPath, Dir: outDir}
		}
		return nil, core.Refuse(core.Says("engine.CannotStart", "cannot start a run in %s: %w",
			core.A("Dir", core.Shown(outDir)), core.A("Cause", err)))
	}
	return func() { releaseRunLock(lockPath, lock) }, nil
}
