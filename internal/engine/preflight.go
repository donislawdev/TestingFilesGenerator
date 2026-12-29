package engine

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
)

// What has to be true before a run may start, and where the things it writes
// land.
//
// Split out of engine.go on 2026-09-05, when reading the output directory once
// instead of asking about every planned file twice took that file past the
// length ceiling. The guard's own message asks for a split by what the parts
// do rather than for a bigger number, and this is that part: no bytes are
// written from here, every function answers a question about a name.

// DefaultManifestName is where the manifest lands when nothing says otherwise.
//
// It lives here rather than in the caller because the engine has to know the
// name to protect it from being written over, and two copies of a file name
// are two things to keep in step.
const DefaultManifestName = "manifest.json"

// mayStart settles whether this run may start at all, before anything is
// written and before a dry run returns, and answers with the options the rest
// of the run uses.
//
// A run that may take a number takes it first, because every question after
// that one - how big its record is, whether anything is in its way, which name
// it claims - is about the names it will really write. And all of it comes
// before a dry run returns: a dry run exists to count and show before the disk
// is touched, so reporting success for a run that refuses to start on the very
// next line answers the wrong question.
//
// The directory is listed once for both of the steps that ask about names, and
// only when one of them asks. A directory can hold a million names, and the
// listing of it is the largest thing either step holds.
func (res *Result) mayStart(ctx context.Context, files []PlannedFile, opt Options) (Options, error) {
	names := listOnce(opt.OutDir)
	err := res.lastLeaves(ctx, opt, names)
	switch {
	case err != nil:
		return opt, err
	case res.last != nil:
		names = res.last.without(names)
		opt, err = res.takeNumber(files, opt, res.last.last.Number)
	default:
		opt, err = res.numberIfTaken(ctx, files, opt, names)
	}
	if err != nil {
		return opt, err
	}
	record, err := PredictRecord(ctx, files, opt)
	if err != nil {
		return opt, err
	}
	if res.last != nil {
		res.last.record = record
	}
	return opt, res.preflight(ctx, files, opt, record, names)
}

// listOnce is the listing of dir, read the first time it is asked for and
// handed back after that - nil included, which namesIn answers for a
// directory it could not read.
func listOnce(dir string) func() *listing {
	var (
		taken *listing
		read  bool
	)
	return func() *listing {
		if !read {
			taken, read = namesIn(dir), true
		}
		return taken
	}
}

// preflight answers whether this run may start, without writing anything.
//
// Both checks used to sit after the dry run had already returned, so
// --dry-run reported success for runs that would refuse to start.
//
// What the last run gives back counts as free already, when this one replaces it.
func (res *Result) preflight(ctx context.Context, files []PlannedFile, opt Options, record RecordSize, names func() *listing) error {
	// Free space first. Finding out at file five thousand of ten thousand
	// leaves a half written set and a full disk on a machine somebody works on.
	//
	// The record counts as well as the files, since 2026-10-26. A disk with
	// room for the files and not for the manifest took the files and refused
	// the manifest, which left files nothing can remove - the manifest is the
	// only authority over that (docs/STABILITY-REVIEW-2026-10-26.md, R08).
	// What it cannot promise is the space somebody else takes while the run
	// goes. Rounding every file up to a cluster is NOT added: NTFS keeps a small
	// file inside its directory record, so it would refuse runs that fit.
	if err := opt.hasRoom(files, record, res.last.freed()); err != nil {
		return err
	}

	// Pointing --out at a file rather than a directory is a mistake somebody
	// makes, and it used to arrive as two messages about one fault, the first
	// of them saying "there is nothing at that path" about a path that has
	// something at it. The system reports ENOTDIR and our mapping only knew
	// "missing", "no permission" and "already there".
	if info, err := os.Stat(opt.OutDir); err == nil && !info.IsDir() {
		return &RecipeError{Setting: SettingOutDir,
			Detail: core.Says("engine.OutDirIsAFile", "the output folder %s is a file, not a folder", core.A("Dir", core.Shown(opt.OutDir))),
			Remedy: core.Says("engine.OutDirIsAFileFix", "Choose a folder instead. One that does not exist yet will be created")}
	}

	// Whether anybody else is writing here comes before every other question
	// about a name, and the order is the message rather than tidiness. A run in
	// flight has already claimed its manifest name, so without this check a
	// second run into the same directory was told "manifest.json already exists
	// ... it is the only record of what an earlier run wrote" - a sentence
	// about a run that finished, said about one that is still going, which
	// sends somebody looking through a directory rather than waiting a minute.
	//
	// Asked here rather than only at the claim below because a dry run stops
	// before the claim. A preview that says a run would succeed, while another
	// run is filling the directory it would write into, is answering a question
	// nobody asked.
	if path := RunLockPath(opt.OutDir); core.PathExists(path) {
		return &RunInProgressError{Path: path, Dir: opt.OutDir}
	}
	// The manifest's reservation, which outlives the lock above: the lock is
	// given back when the files are written, and the reservation when the
	// manifest is. A run killed between the two leaves only this one, and a
	// manifest pointed outside the output directory has its reservation there
	// rather than beside the lock. Same fault, same remedy, same words.
	if path := manifest.ReservationPath(ManifestPath(opt)); core.PathExists(path) {
		return &RunInProgressError{Path: path, Dir: filepath.Dir(path)}
	}

	// The manifest is checked with the files it would describe, and leaving it
	// out cost exactly what it protects. A second run into the same directory
	// wrote a fresh manifest over the old one, so every file the old one listed
	// stopped being anybody's - cleanup reported nothing to remove and those
	// files could never be cleaned up by this tool again. It happened on a
	// successful run as readily as on a refused one, and on the successful one
	// it happened in silence.
	if path := ManifestPath(opt); !res.last.frees(path) && core.PathExists(path) {
		return &CollisionError{Path: path, Manifest: true}
	}
	// And the instructions beside it, in a run that will write them. An
	// earlier run's instructions describe that run's files, and a second run
	// writing over them would leave its manifest beside words about others.
	if explainedFiles(files) {
		if path := InstructionsPath(opt); !res.last.frees(path) && core.PathExists(path) {
			return &CollisionError{Path: path, Instructions: true}
		}
	}

	// Nothing else is written over either. This tool runs in directories that
	// belong to the user, so destroying their work is the one failure that
	// cannot be undone by running again.
	//
	// The temporary name is checked as well as the final one. It used to be
	// created with os.Create, which truncates, so a file already sitting under
	// that name lost its contents without a word while the collision check
	// looked only at the name the file ends up with. Asking the filesystem
	// instead, with O_EXCL at the write, was tried on 2026-08-25 and taken
	// back out - see writeOne for what it costs on Windows. So this check is
	// the whole of the protection rather than the friendlier half of it.
	//
	// Which run leaves such a file behind is worth being accurate about,
	// because the comment here used to get it wrong. The name carries the
	// process id, so a run killed outright leaves one that no later run can
	// meet: the next run builds a different name and walks past it. Nor is it
	// lost - verify names it as one of ours rather than as something nobody
	// asked for, and cleanup leaves it alone because untouchable rule 7 makes
	// the manifest the whole authority over what may be deleted, and a file
	// that never finished never reached one.
	// One listing of the directory rather than two questions of the filesystem
	// for every planned file.
	//
	// The comment that stood here named the cost - "a large run on a slow share
	// spends real time in here" - and until 2026-08-26 that time could not even
	// be interrupted, which is why the context arrived. Measured on 2026-09-05,
	// ten thousand planned names with half of them present: 1.937 s of stat
	// calls against 8.9 ms for one listing, ranges disjoint over eight
	// repetitions with a steady canary. That is a local disk. The share the old
	// comment was written for pays a round trip for each of those twenty
	// thousand questions.
	//
	// Names cannot hold a separator - checkFileName refuses both on every
	// system - so one listing of the output directory covers every planned file
	// and every temporary name beside it.
	taken := names()

	for _, f := range files {
		// Asked per file rather than once, so a preview of a hundred thousand
		// files can still be cancelled. That reasoning is unchanged by the
		// listing above, it is only much cheaper to be interrupted now.
		if err := ctx.Err(); err != nil {
			return err
		}
		path := filepath.Join(opt.OutDir, f.Name)
		if hit, onDisk := taken.holds(path, f.Name); hit {
			return &CollisionError{Path: path, OnDisk: onDisk}
		}
		temp := tempPathFor(opt.OutDir, f.Name)
		if hit, onDisk := taken.holds(temp, tempNameFor(f.Name)); hit {
			return &CollisionError{Path: temp, OnDisk: onDisk}
		}
	}
	return nil
}

// listing is what the output directory holds, kept two ways: every name as it
// is spelt, and every name folded the way a filesystem that ignores case
// compares them, pointing back at each spelling on the disk with that fold.
//
// Each, rather than the first. FoldName joins pairs a filesystem keeps apart:
// measured on 2026-10-27 on NTFS, STRASSE.txt and Stra\u00dfe.txt are two files
// side by side and both fold to strasse.txt, and a lookup of stra\u00dfe.txt finds
// the second. Keeping one spelling named STRASSE.txt - the file a refusal
// would then tell somebody to remove, and the wrong one. Found by CodeRabbit
// on #207 (docs/REVIEW-207-2026-10-27.md).
type listing struct {
	exact  map[string]struct{}
	folded map[string][]string
}

// namesIn is every name the output directory holds, or nil when it could not be
// listed at all.
//
// nil is not the same answer as empty, and the difference is the one failure
// this check exists to prevent. A directory that cannot be READ can still be
// one a file may be created in - both systems allow that combination - and
// treating it as empty would let a run write over somebody's work. So nil means
// "ask file by file" rather than "there is nothing there".
//
// A directory that does not exist yet is a different answer and a correct one:
// it holds no names, nothing can collide, and that is the ordinary case for a
// fresh run.
//
// The folded half costs one core.FoldName a name, measured at 254 ns on
// 2026-09-03 (docs/STABILITY-REVIEW-2026-09-02.md section 3.2) - about 2.5 ms
// for a directory of ten thousand, against the 1.9 s that asking the system
// about every planned name cost before the listing.
func namesIn(dir string) *listing { return listed(os.ReadDir(dir)) }

// fewNamesIn is namesIn for a list that is worked out again as somebody types. It
// gives up on a directory that holds more than most, with the nil that means
// "ask file by file", rather than read a million names for it.
func fewNamesIn(dir string, most int) *listing {
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		// Not there yet, or not to be opened: a pipe under this name would wait.
		return listed(nil, err)
	}
	opened, err := os.Open(filepath.Clean(dir))
	if err != nil {
		return listed(nil, err)
	}
	defer func() { _ = opened.Close() }()
	var entries []os.DirEntry
	for len(entries) <= most {
		more, err := opened.ReadDir(most + 1 - len(entries))
		entries = append(entries, more...)
		if errors.Is(err, io.EOF) {
			return listed(entries, nil)
		}
		if err != nil {
			return nil
		}
	}
	return nil
}

func listed(entries []os.DirEntry, err error) *listing {
	if errors.Is(err, fs.ErrNotExist) {
		return &listing{exact: map[string]struct{}{}, folded: map[string][]string{}}
	}
	if err != nil {
		return nil
	}
	l := &listing{exact: make(map[string]struct{}, len(entries)), folded: make(map[string][]string, len(entries))}
	for _, e := range entries {
		l.exact[e.Name()] = struct{}{}
		key := collisionKey(e.Name())
		l.folded[key] = append(l.folded[key], e.Name())
	}
	return l
}

// holds answers whether a name is already in use - from the listing when there
// is one, and from the filesystem when there is not - and, when it is in use
// under another spelling, which one.
//
// The listing asks the better question of the two. os.Stat follows a link, so
// a link pointing at nothing answered "no name here" and the run went on to
// replace it. A directory ENTRY is what a name being taken means, whatever it
// points at, and the rule this serves is that nothing already there is written
// over. So the listing refuses a little more than the stat did, in the
// direction that cannot lose somebody's work.
//
// The listing compared spellings alone until 2026-10-27, and on a system that
// ignores case that answered "free" for files_0001.txt beside FILES_0001.TXT:
// --dry-run said nothing was in the way, and the run wrote the other files and
// its manifest before the rename met the name (docs/STABILITY-REVIEW-2026-10-
// 26.md, R07). A folded match is only a candidate, though. FoldName answers
// whether two names could EVER be one file, on some system, and this has to
// answer whether they are one on THIS one - a Linux directory holds both
// spellings side by side and a run there is right to write its own. So the
// system is asked about the path itself: Lstat finds it where the two are one
// name, and not where they are two. Any answer other than "not there" counts
// as taken, the same direction as above. The spelling named is the one that is
// the same file as what Lstat found, and none is named when no candidate is -
// the refusal then shows the path alone rather than a guess.
//
// What this cannot see, named rather than implied: a pair a filesystem joins
// and FoldName does not. None is known - core/foldname.go records that
// cases.Fold agreed with the filesystems on every pair tools/probes/casefold
// asked about - and such a pair would still meet the protection at the
// rename, as every case did before.
func (l *listing) holds(path, name string) (bool, string) {
	if l == nil {
		// Lstat for the same reason: a link that points at nothing holds its name.
		// Only what is found counts, though. A directory that answers no question
		// would otherwise hold every number there is, and the search for a free one
		// would never end.
		_, err := os.Lstat(path)
		return err == nil, ""
	}
	if _, ok := l.exact[name]; ok {
		return true, ""
	}
	candidates := l.folded[collisionKey(name)]
	if len(candidates) == 0 {
		return false, ""
	}
	here, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, ""
	}
	if err != nil {
		return true, ""
	}
	dir := filepath.Dir(path)
	for _, onDisk := range candidates {
		if there, err := os.Lstat(filepath.Join(dir, onDisk)); err == nil && os.SameFile(here, there) {
			return true, onDisk
		}
	}
	return true, ""
}

// tempPathFor is the name a file is written under before it is renamed into
// place. One definition, used by the check above and by the write below, so
// the two cannot disagree about what is being protected.
func tempPathFor(outDir, name string) string {
	return filepath.Join(outDir, tempNameFor(name))
}

// tempNameFor is that name without the directory in front of it, which is what
// a directory listing gives back. Split out so the listing and the path cannot
// disagree about how the temporary name is spelt.
//
// core.SiblingName rather than a plain join since 2026-09-24: the join made a
// name from 238 bytes up too long for any file system in its temporary form,
// so a legal name was never written (O239).
func tempNameFor(name string) string {
	return core.SiblingName(name, fmt.Sprintf("%s%d", core.PartialMarker, os.Getpid()))
}

// manifestNameOf is where this run's record lands. One definition, because the
// preflight check, the claim and the save all have to mean the same file.
func manifestNameOf(opt Options) string {
	if opt.ManifestName == "" {
		return DefaultManifestName
	}
	return opt.ManifestName
}

// ManifestPath is the file this run's record lands in, for the callers that
// save it. The engine claims that name before the first file and refuses the
// run if it is taken, so a saver joining the path its own way is answering a
// question this package has already answered.
//
// Exported on 2026-08-27 because both savers did join it their own way. The
// window's did not handle an empty name at all, so a caller that left it blank
// would have asked the manifest to be written to the output directory itself -
// a rename of a file onto a directory. Nothing reached that, because all three
// screens fill the field in, and "nothing reaches it today" is the description
// of a fault waiting for a fourth screen rather than of a safe piece of code.
func ManifestPath(opt Options) string {
	return filepath.Join(opt.OutDir, manifestNameOf(opt))
}

// instructionsNameOf is the name of the instructions beside this run's
// manifest - its name with a different ending, see manifest.InstructionsName.
func instructionsNameOf(opt Options) string {
	return manifest.InstructionsName(manifestNameOf(opt))
}

// InstructionsPath is where this run's instructions land, when it writes any.
// Exported for the reason ManifestPath is: the check, the reservation, the
// save and the window's button have to mean the same file.
func InstructionsPath(opt Options) string {
	return filepath.Join(opt.OutDir, instructionsNameOf(opt))
}

// explained says whether any target was given a purpose, which is when a run
// writes instructions beside its manifest.
func explained(targets []Target) bool {
	for _, t := range targets {
		if t.Purpose != "" {
			return true
		}
	}
	return false
}

// explainedFiles is explained asked of a plan.
func explainedFiles(files []PlannedFile) bool {
	for _, f := range files {
		if f.Target.Purpose != "" {
			return true
		}
	}
	return false
}
