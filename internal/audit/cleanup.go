package audit

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
)

// Cleanup removes a finished run. It removes what the manifest lists and
// nothing else, ever.
//
// This is the one command in the tool that destroys data, and it runs in
// directories that belong to somebody else. A person generates fixtures into a
// folder where they already keep something of their own, and the tool has no
// way of telling the two apart except the list it was handed. So the list is
// the whole authority: a file not in it is not touched, not counted, and not
// looked at.

// Disposition is what cleanup found for one file the manifest lists.
type Disposition string

const (
	// Ready is present, and its content is the content the manifest recorded.
	Ready Disposition = "ready"
	// Absent is already gone. Not an error - cleanup run twice has to be a
	// quiet no-op the second time, or people stop putting it in scripts.
	Absent Disposition = "absent"
	// Changed is present with content the manifest does not describe. Somebody
	// edited it or wrote over it, and whose work that is we cannot know.
	Changed Disposition = "changed"
	// Unreachable is present and could not be read, so we cannot tell whether
	// it is ours. Refusing is the only answer that is not a guess.
	Unreachable Disposition = "unreachable"
)

// Candidate is one file cleanup would remove, and what it found there.
type Candidate struct {
	Path        string
	Disposition Disposition
	Detail      string

	// seen is the file as it was when its content was found to be ours, from
	// the handle it was read through. Remove asks the disk again just before
	// it deletes and leaves the file alone when the answer differs - see
	// changedSince.
	seen os.FileInfo
}

// Removable says whether this candidate is one cleanup will delete.
//
// force covers Changed and nothing else. A file we could not read stays out of
// reach even with force, because force is a statement about whose work the
// file is, not about whether the disk is answering.
func (c Candidate) Removable(force bool) bool {
	return c.Disposition == Ready || (force && c.Disposition == Changed)
}

// Inspect works out what cleanup would do, touching nothing.
//
// It is a separate pass because the default run of cleanup deletes nothing and
// prints this list. A person gets to read what is about to disappear before it
// does, and CLI.md section 9 rules out asking them interactively.
func Inspect(ctx context.Context, dir string, c manifest.Claims) ([]Candidate, error) {
	return InspectTelling(ctx, dir, c, func(int) { /* nobody watches */ })
}

// InspectTelling is Inspect for somebody who watches. told hears how many files
// have been looked at, one call at a time.
func InspectTelling(ctx context.Context, dir string, c manifest.Claims, told func(done int)) ([]Candidate, error) {
	boundary := core.NewBoundary(dir)
	claimed := c.Files

	// Nothing is inspected and nothing is offered when one of these points
	// outside the directory. A list that points outside is not a list this tool
	// acts on, and the preview is where somebody decides - so it must not show
	// the entry as something it would remove.
	//
	// Resolved before anything is read and on one goroutine, for the reason
	// written out at claimedPaths and at parallel.go: a refusal that could
	// arrive from a worker would name whichever file lost the race.
	full, err := claimedPaths(boundary, claimed)
	if err != nil {
		return nil, err
	}

	// In order, because this list is what cleanup removes from and what it
	// printed to a person beforehand.
	tally := NewTally(func(done int64) { told(int(done)) })
	return InOrder(ctx, len(claimed), func(i int, scratch []byte) Candidate {
		defer tally.Add(1)
		return look(ctx, claimed[i], full[i], scratch)
	})
}

// look is what one claimed file comes to for cleanup: whether it may be
// removed, and if not, why not in the words a person needs.
func look(ctx context.Context, f manifest.ClaimedFile, full string, scratch []byte) Candidate {
	got, err := readListed(ctx, full, f.Bytes, scratch)
	if absent(err) {
		return Candidate{Path: f.Path, Disposition: Absent}
	}
	if err != nil {
		return Candidate{Path: f.Path, Disposition: Unreachable, Detail: err.Error()}
	}

	// Size before hash - readListed reads nothing of a file of the wrong
	// length, so one of obviously the wrong length does not cost a read of
	// however many gigabytes it is.
	if size := got.seen.Size(); size != f.Bytes {
		return Candidate{Path: f.Path, Disposition: Changed,
			Detail: fmt.Sprintf("it is %d B and the manifest recorded %d B", size, f.Bytes)}
	}
	// Changed under the read is changed, whatever the hash came to. Part of
	// what was hashed may be what this run wrote and part what somebody wrote
	// since, and a match on that says nothing about what is there now.
	if got.grew(f.Bytes) || got.moved() {
		return Candidate{Path: f.Path, Disposition: Changed,
			Detail: "it changed while it was being checked"}
	}
	if got.sum != f.SHA256 {
		return Candidate{Path: f.Path, Disposition: Changed,
			Detail: "its content is not the content this run wrote"}
	}
	return Candidate{Path: f.Path, Disposition: Ready, seen: got.last}
}

// changedSince says whether the file at full is no longer the file seen when
// it was checked, and why, in the words a person needs.
//
// Asked just before the file is deleted, and the reason is R01 of the review
// of 2026-10-21 (docs/STABILITY-REVIEW-2026-10-26.md). Inspect reads every
// file before Remove deletes any, so the first file was judged ours and then
// waited for the hashing of all the others - reproduced there with 257 files
// and a change 400 ms in: the changed file went, without --force, under exit
// 0. Asking again closes that wait down to the moment between this look and
// the deletion, which a file somebody is working on is very unlikely to fall
// into and which no portable call closes completely.
//
// Three questions, and each catches what the others do not. The identity is a
// file put in its place. The size is a file appended to. The time is a file
// written in place at the same length, measured on 2026-10-26 on NTFS to move
// at once, even while the writer still holds the file open. What it cannot
// see is a write in place that keeps the length and lands within the same tick
// of a coarse clock - FAT32 counts in two seconds.
func changedSince(full string, seen os.FileInfo) (string, bool) {
	now, err := os.Lstat(full)
	if err != nil {
		// Gone, or no longer answering. Either way os.Remove would have the
		// last word, and it is given it - this only stops a deletion.
		return "", false
	}
	if !os.SameFile(seen, now) || now.Size() != seen.Size() || !now.ModTime().Equal(seen.ModTime()) {
		return "it changed after it was checked, so it may not be ours. Run cleanup again to check it afresh", true
	}
	return "", false
}

// Outcome is what happened to one file.
type Outcome struct {
	Path    string
	Removed bool
	// Blocked is a file that is still on the disk and was not removed.
	//
	// It is not the same as "not removed". A file that was already gone is the
	// state the caller asked for, and counting it as a leftover would make
	// cleanup fail the second time it runs - which is exactly the run a script
	// makes. Only something still sitting there is a leftover.
	Blocked bool
	// Reason is filled in when the file was left alone, in the words a person
	// needs to decide what to do about it.
	Reason string
}

// Remove deletes the candidates that may be deleted.
//
// A file that cannot be removed does not stop the run. The rest of the list is
// still somebody's disk space, and stopping halfway would leave a directory in
// a state neither the manifest nor this report describes.
//
// Cancelling stops before the next file rather than in the middle of one. What
// was removed stays removed, and the caller reports both halves - there is no
// undo, so the report is the only record.
func Remove(ctx context.Context, dir string, cands []Candidate, force bool) ([]Outcome, error) {
	return Removal{Dir: dir, Force: force}.Remove(ctx, cands)
}

// Removal is how a list of files that were looked at is deleted.
type Removal struct {
	Dir string
	// Force takes a changed file as well.
	Force bool
	// Together stops at the first file that stays. It is for files that are worth
	// deleting only when all of them go.
	Together bool
	// Told hears before each file how many are over with. It may be nil.
	Told func(done int)
}

// removing is one pass over the files, and what it has learned of the folder.
type removing struct {
	boundary core.Boundary
	stored   storedNames
	force    bool
}

func (r Removal) begin() removing {
	// This pass works the boundary out for itself rather than taking Inspect's,
	// which is the same rule as the one below: the two passes are separated by
	// however long somebody spends reading the preview, and nothing learned
	// before that pause is carried across it.
	//
	// Inside this pass the boundary is settled once. What that does and does not
	// cover is worth being exact about, because this is the one operation here
	// that destroys data. Every entry still gets its own walk below the
	// boundary, asked of the filesystem at the moment that entry is removed - so
	// a link planted under the directory mid-run is still caught. What is not
	// re-asked is the directory the person named. Swapping that for a link
	// halfway through was never caught: the old reading resolved both ends
	// through the new link and found them agreeing, so it reported "inside" too.
	// Redirections above the boundary are the caller's own, as the comment on
	// crossesUnresolvedLink says.
	return removing{boundary: core.NewBoundary(r.Dir), stored: storedNames{dirs: map[string]storedDir{}}, force: r.Force}
}

// Stays is the first of the files that would not be deleted now. It asks all that
// Remove asks and deletes nothing, for somebody who wants every file gone or none.
func (r Removal) Stays(ctx context.Context, cands []Candidate) (first Outcome, stays bool, err error) {
	pass := r.begin()
	for _, c := range cands {
		if err := ctx.Err(); err != nil {
			return Outcome{}, false, err
		}
		_, left, err := pass.ask(c)
		if err != nil {
			return Outcome{}, false, err
		}
		if left != nil && left.Blocked {
			return *left, true, nil
		}
	}
	return Outcome{}, false, nil
}

// Remove deletes the files that may be deleted, in their order, and says what
// became of each - see the function of the same name.
func (r Removal) Remove(ctx context.Context, cands []Candidate) ([]Outcome, error) {
	pass := r.begin()
	var out []Outcome
	for i, c := range cands {
		if err := ctx.Err(); err != nil {
			return out, err
		}
		if r.Told != nil {
			r.Told(i)
		}
		one, err := pass.remove(c)
		if err != nil {
			return out, err
		}
		if out = append(out, one); one.Blocked && r.Together {
			return out, nil
		}
	}
	return out, ctx.Err()
}

func (r removing) remove(c Candidate) (Outcome, error) {
	full, left, err := r.ask(c)
	if err != nil {
		return Outcome{}, err
	}
	if left != nil {
		return *left, nil
	}
	if err := os.Remove(full); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			// It went away between the two passes. That is the state the
			// caller asked for, so it is not a failure.
			return Outcome{Path: c.Path, Reason: "it was already gone"}, nil
		}
		return Outcome{Path: c.Path, Blocked: true, Reason: err.Error()}, nil
	}
	return Outcome{Path: c.Path, Removed: true}, nil
}

// ask puts every question that comes before a file is deleted. left is what to say
// of a file that is not to be, and nil for one that may go.
func (r removing) ask(c Candidate) (full string, left *Outcome, err error) {
	if !c.Removable(r.force) {
		return "", &Outcome{
			Path:    c.Path,
			Blocked: c.Disposition != Absent,
			Reason:  skipReason(c, r.force),
		}, nil
	}
	// Asked again rather than carried over from Inspect. The two passes are
	// separated by however long a person spends reading the preview, and
	// this is the one operation in the tool that destroys data - so the
	// question is put to the filesystem in the state it is in now.
	full, err = resolved(r.boundary, c.Path)
	if err != nil {
		return "", nil, err
	}
	// Untouchable rule 7 in the one place a filesystem can bend it without
	// anybody noticing. os.Remove is given the name the manifest lists, and
	// on a filesystem that ignores case it will happily delete a file
	// stored under another spelling - measured on 2026-08-27, cleanup
	// removed REPORT_0001.TXT for a manifest listing report_0001.txt and
	// said "1 file removed", while verify on the same directory called that
	// file extra. Two commands, one directory, opposite answers, and the
	// destructive one was the one that assumed.
	//
	// So the name on the disk is read back and compared literally. Nothing
	// changes on a filesystem that keeps the spellings apart, because there
	// the file either is what the manifest says or was never found.
	if actual, known := r.stored.differing(full); known {
		return "", &Outcome{
			Path:    c.Path,
			Blocked: true,
			Reason: fmt.Sprintf("the folder holds this as %q. This filesystem treats the two spellings "+
				"as one file, so removing it here would delete a name the manifest does not list - "+
				"rename it back, or clean up against a manifest written for these names", actual),
		}, nil
	}
	// Only for a file judged ours. --force already covers a changed file,
	// and a file found changed and forced has nothing to compare against.
	if c.Disposition == Ready {
		if why, changed := changedSince(full, c.seen); changed {
			return "", &Outcome{Path: c.Path, Blocked: true, Reason: why}, nil
		}
	}
	return full, nil, nil
}

// storedNames answers what a directory really stored a name as, reading each
// directory once.
//
// Needed because os.Stat cannot answer it: on Windows and on a default APFS
// volume it finds a file under a spelling the directory does not hold, which is
// the whole point of those filesystems and the whole problem here.
type storedNames struct {
	dirs map[string]storedDir
}

// storedDir is the names of one directory by what they fold to. Most systems keep
// two spellings of a name apart, and then more holds the ones after the first.
type storedDir struct {
	first map[string]string
	more  map[string]struct{}
}

func storedIn(entries []os.DirEntry) storedDir {
	d := storedDir{first: make(map[string]string, len(entries)), more: map[string]struct{}{}}
	for _, e := range entries {
		key := core.FoldName(e.Name())
		if _, taken := d.first[key]; taken {
			d.more[e.Name()] = struct{}{}
			continue
		}
		d.first[key] = e.Name()
	}
	return d
}

// differing reports the spelling on the disk when it is not the spelling asked
// for, and whether there is one at all.
//
// A file that is absent, or a directory that cannot be read, returns false:
// this exists to stop a deletion that would take the wrong name, not to invent
// a second way for cleanup to fail. Whatever is really wrong is then reported
// by os.Remove in its own words, which is where it belongs.
func (s storedNames) differing(full string) (string, bool) {
	dir, want := filepath.Split(full)
	names, ok := s.dirs[dir]
	if !ok {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return "", false
		}
		names = storedIn(entries)
		s.dirs[dir] = names
	}
	actual, found := names.first[core.FoldName(want)]
	if _, held := names.more[want]; !found || held || actual == want {
		return "", false
	}
	return actual, true
}

func skipReason(c Candidate, force bool) string {
	switch c.Disposition {
	case Absent:
		return "it was already gone"
	case Changed:
		return "it has changed since it was written, so it may not be ours. Force the cleanup to remove it anyway"
	case Unreachable:
		if force {
			return "it could not be read, so there is no telling whether it is ours. Forcing the cleanup does not cover this"
		}
		return "it could not be read, so there is no telling whether it is ours"
	default:
		return "it was left alone"
	}
}
