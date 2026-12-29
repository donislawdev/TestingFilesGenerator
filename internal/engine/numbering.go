// Part of package engine. See engine.go.
package engine

import (
	"context"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
)

// A run into a directory that already holds one - Options.NumberIfTaken.
//
// Without it a second run into a directory is refused, because the manifest of
// the first is the only record able to remove its files (see preflight). That
// refusal is right and it stays the answer by default. What it cost was the
// window: somebody making twenty five files in twenty five settings had to
// choose a new directory twenty five times (docs/RUN-FOLDERS-2026-11-14.md).
//
// So a run told to may take a number instead. One number for the whole run,
// its manifest included, and the smallest at which every name it would write
// is free - the owner's decision of 2026-11-14, section 11.5 of that document.
//
// Counting from the manifest, rather than numbering only the names that
// collide, is the point of the rule and not a shortcut. A name can be free on
// the disk and still be in an earlier run's record: somebody deleted that run's
// files and kept its manifest. A run writing the same bytes under that name
// would hand its file to the earlier run's cleanup, which removes whatever
// matches its record (audit.look). A manifest lying in the directory holds its
// number, so its names cannot come back while it is there - and nothing has to
// read it to know that. Reading every record instead was weighed and turned
// down in section 11.1: this tool writes JSON files, and a JSON document that
// is not a manifest is read to its end before it is refused.
//
// The bytes do not move. A file's seed comes from the run's seed, its target's
// id and its place in the target (core.FileSeed), its label carries no name
// (format.Request.LabelSized), and a generator is never told the name. A
// numbered file is the file an empty directory would have got, under another
// name.

// numberIfTaken gives this run its number when it was asked to, renames the
// plan's files to carry it, and answers with the options the rest of the run
// uses - the manifest under its numbered name.
//
// The files are renamed where they stand rather than copied. A plan of a
// million files is hundreds of megabytes, and every caller plans afresh for
// each run - the command line, and the window's preview and run - so nothing
// runs a plan this has renamed a second time.
//
// names is the listing of the output directory, shared with preflight so a
// directory of a million is read once (mayStart).
func (res *Result) numberIfTaken(ctx context.Context, files []PlannedFile, opt Options, names func() *listing) (Options, error) {
	if !opt.NumberIfTaken || len(files) == 0 {
		return opt, nil
	}
	taken, exts := names(), map[*Target]string{}
	n, err := runNumber(ctx, taken, opt, explainedFiles(files), func(n int) bool {
		return filesFree(ctx, taken, files, opt.OutDir, n, exts)
	})
	if err != nil || n < 2 {
		return opt, err
	}
	if opt, err = res.takeNumber(files, opt, n); err == nil {
		res.noteNumber(n, files[0].Name)
	}
	return opt, err
}

// takeNumber puts the run under number n, one being the names as they were asked
// for.
func (res *Result) takeNumber(files []PlannedFile, opt Options, n int) (Options, error) {
	if n < 2 {
		return opt, nil
	}
	numbered := opt
	numbered.ManifestName = numberedRecord(manifestNameOf(opt), n)
	if err := numberFits(opt.OutDir, n, recordNames(manifestNameOf(numbered), explainedFiles(files))...); err != nil {
		return opt, err
	}
	if err := renumber(files, opt.OutDir, n); err != nil {
		return opt, err
	}
	res.Number = n
	return numbered, nil
}

// renumber gives the files their names under number n.
func renumber(files []PlannedFile, dir string, n int) error {
	exts := map[*Target]string{}
	for i := range files {
		name := numberedFile(files[i], n, exts)
		if err := numberFits(dir, n, name); err != nil {
			return err
		}
		files[i].Name = name
	}
	return nil
}

// NumberAhead gives the first files of a run the names the run would write now,
// for a list that is shown before it, and says which number they carry. One
// means that every name is written as asked. files are the first of each target
// and whole is every target with all of its files, because a name further down
// than the list goes can be the one that is taken.
//
// It is worked out again as somebody types, so it is kept short in two ways. A
// directory that holds more than aheadTaken names is asked about the names on
// the list alone, and so is a run of more than aheadNames files. The record of an
// earlier run gives its number away in both cases, so what is left to guess is a
// file somebody put there without one. The run itself looks at everything
// (numberIfTaken), so a wrong guess never writes over anything.
//
// last is the newest run in the directory, or one that is not there at all. A run
// that is to replace it takes its number, and whether all of its files may go is
// asked when it runs: that means reading them.
func NumberAhead(ctx context.Context, files []PlannedFile, whole []Target, opt Options, last LastRun) (int, error) {
	if opt.ReplaceLast && last.Number > 0 {
		return last.Number, renumber(files, opt.OutDir, last.Number)
	}
	if !opt.NumberIfTaken || len(files) == 0 {
		return 1, nil
	}
	taken, exts := fewNamesIn(opt.OutDir, aheadTaken), map[*Target]string{}
	n, err := runNumber(ctx, taken, opt, explainedFiles(files), func(n int) bool {
		one := func(f PlannedFile) bool { return filesFree(ctx, taken, []PlannedFile{f}, opt.OutDir, n, exts) }
		return filesFree(ctx, taken, files, opt.OutDir, n, exts) &&
			(taken == nil || filesIn(whole) > aheadNames || restFree(files, whole, one))
	})
	if err != nil || n < 2 {
		return 1, err
	}
	return n, renumber(files, opt.OutDir, n)
}

// Both were measured at more than twice as much on this project's Windows machine
// on 2026-12-29: a run of 100 000 files into a folder of 49 000 took a quarter of a
// second and 85 MB of memory to name, against 3 ms into an empty folder. That is
// too much to pay after every change of a setting.
const (
	aheadTaken = 20_000
	aheadNames = 40_000
)

// restFree is filesFree for the files a list does not hold. A name follows from
// its target and its place, so none of them has to be planned.
func restFree(files []PlannedFile, whole []Target, free func(PlannedFile) bool) bool {
	count := make(map[string]int, len(whole))
	for i := range whole {
		count[whole[i].ID] = len(whole[i].Sizes)
	}
	for i, last := range files {
		if i+1 < len(files) && files[i+1].Target == last.Target {
			continue
		}
		if !laterFree(last, count[last.Target.ID], free) {
			return false
		}
	}
	return true
}

// laterFree asks about every file of a target after one of them.
func laterFree(last PlannedFile, count int, free func(PlannedFile) bool) bool {
	ext := last.Desc.ExtensionFor(last.Target.Properties)
	for at := last.Index + 1; at < count; at++ {
		var err error
		if last.Name, err = renderName(last.Target, ext, at); err != nil {
			// The run is refused for this name, whatever its number is.
			return true
		}
		if !free(last) {
			return false
		}
	}
	return true
}

// numberFits refuses a run whose number makes one of its names longer than a
// system stores.
//
// Length is the only question a number can change. Planning asked every name
// the rest (Plan, checkFileName), and "-2" brings no separator, colon, reserved
// word or trailing dot with it - it only adds bytes. A name that was at the
// limit before is a name somebody asked for at the limit: the preset that asks
// how a system treats the longest name it stores has one (filename-handling,
// measured 2026-11-14: 257 bytes with -5). Writing it shortened would answer a
// different question under the same entry, so the run is refused and told
// where the name fits as asked.
func numberFits(dir string, n int, names ...string) error {
	for _, name := range names {
		if len(name) > core.MaxNameBytes {
			return &NumberTooLongError{Dir: dir, Name: name, Number: n}
		}
	}
	return nil
}

// NumberTooLongError is a run into a directory holding an earlier one, refused
// because the number it would take there makes a name too long.
//
// Its own type rather than the refusal of a long name, because the name was
// fine as asked: what has to change is the directory, and the window puts the
// refusal under that box and offers to open it (the window's inTheWay).
type NumberTooLongError struct {
	// Dir is the output directory the number came from.
	Dir string
	// Name is the first name the number made too long.
	Name string
	// Number is the number the run would have taken.
	Number int
}

func (e *NumberTooLongError) Error() string { return e.Said().String() }

// Said is the refusal, for a window that says it in its own language.
func (e *NumberTooLongError) Said() core.Said {
	return core.Says("engine.NumberTooLong",
		"%s already holds names this run would write, so its names would carry the number %d, and %s would then be %d bytes long. A file name holds at most %d bytes on some systems. Nothing was written. Generate into an empty folder, where every name is written as asked",
		core.A("Dir", core.Shown(e.Dir)), core.A("Number", e.Number), core.A("Name", core.Shown(e.Name)),
		core.A("Length", len(e.Name)), core.A("Most", core.MaxNameBytes))
}

// numbered is opt with the manifest under the name this run gave it, which is
// what claiming it, saving it and saying where it went all have to use.
func (res *Result) numbered(opt Options) Options {
	if res == nil || res.Number < 2 {
		return opt
	}
	opt.ManifestName = numberedRecord(manifestNameOf(opt), res.Number)
	return opt
}

// noteNumber says the run took a number, once, with a name to show what that
// looks like. Silence is banned (untouchable rule 6), and a name somebody did
// not ask for is the first thing they would otherwise go looking for.
func (res *Result) noteNumber(n int, example string) {
	res.RunNotes = append(res.RunNotes, core.Says("engine.Numbered",
		"the output folder already holds names this run would write, so every name of this run carries the number %d, as in %s. Nothing that was there has changed",
		core.A("Number", n), core.A("Example", core.Shown(example))))
}

// runNumber is the smallest number at which every name this run would write is
// free in its directory, one meaning no number at all. free answers that for the
// files, and the record is asked about here.
//
// The loop has no ceiling of its own and needs none. A number is passed over
// only when something in the directory holds one of its names, and a directory
// holds finitely many, so the first number past all of them is free. A ceiling
// would be a refusal nothing could reach (trap 2 in CLAUDE.md). It can be
// stopped, which is what a long one needs.
//
// The temporary names are not asked about here. They carry this process's id,
// so only a run of an earlier process with the same id could have left one,
// and preflight still asks - a leftover of that kind is refused as it always
// was.
func runNumber(ctx context.Context, taken *listing, opt Options, explains bool, free func(n int) bool) (int, error) {
	// An empty or missing directory is the ordinary first run, and it is
	// answered without walking the plan.
	if taken != nil && len(taken.exact) == 0 {
		return 1, nil
	}
	for n := 1; ; n++ {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		if recordFree(taken, opt, n, explains) && free(n) {
			return n, nil
		}
	}
}

// recordFree says whether the record of this run is free under number n: the
// manifest, the reservation a run holds it by, and the instructions in a run
// that writes them.
func recordFree(taken *listing, opt Options, n int, explains bool) bool {
	name := numberedRecord(manifestNameOf(opt), n)
	held := append(recordNames(name, explains), filepath.Base(manifest.ReservationPath(name)))
	for _, h := range held {
		if hit, _ := taken.holds(filepath.Join(opt.OutDir, h), h); hit {
			return false
		}
	}
	return true
}

// filesFree says whether every file of the plan is free under number n. It
// stops at the first that is not, so a number some earlier run holds costs one
// question rather than a pass over the plan.
func filesFree(ctx context.Context, taken *listing, files []PlannedFile, dir string, n int, exts map[*Target]string) bool {
	for i := range files {
		// Asked now and then rather than per file, and a cancelled walk
		// answers "not free" - the caller asks the context next and says so.
		if i%4096 == 0 && ctx.Err() != nil {
			return false
		}
		name := numberedFile(files[i], n, exts)
		if hit, _ := taken.holds(filepath.Join(dir, name), name); hit {
			return false
		}
	}
	return true
}

// recordNames is the record a run writes under the manifest name given: the
// manifest, and the instructions beside it in a run that writes them.
func recordNames(manifestName string, explains bool) []string {
	if !explains {
		return []string{manifestName}
	}
	return []string{manifestName, manifest.InstructionsName(manifestName)}
}

// numberedFile is the name of f under number n.
//
// Where the number goes is the owner's choice of 2026-11-14: after the batch in
// a name this tool put together, so the files of one run stand together in a
// listing (files-2_0001.pdf), and before the ending in a name somebody wrote
// whole, a template or a preset's (invoice_0001-2.pdf, 10mb_under_1kb-2.bin).
//
// The ending is the one the format gave the file, asked once a target, because
// ".tar.gz" is one ending and the last dot would split it.
func numberedFile(f PlannedFile, n int, exts map[*Target]string) string {
	t := f.Target
	switch {
	case n < 2:
		return f.Name
	case t == nil:
		return NumberedName(f.Name, "", f.Desc.Extension, n)
	case t.NameTmpl == "" && strings.HasPrefix(f.Name, t.ID):
		return NumberedName(f.Name, t.ID, "", n)
	}
	ext, ok := exts[t]
	if !ok {
		ext = f.Desc.ExtensionFor(t.Properties)
		exts[t] = ext
	}
	return NumberedName(f.Name, "", ext, n)
}

// NumberedName is name as a run under number n writes it. batch is the batch the
// name was put together from, or nothing when somebody wrote the name, and ext is
// the ending of its format.
func NumberedName(name, batch, ext string, n int) string {
	switch {
	case n < 2:
		return name
	case batch != "" && strings.HasPrefix(name, batch):
		return withNumber(name, len(batch), n)
	}
	return withNumber(name, beforeEnding(name, ext), n)
}

// numberedRecord is the manifest name under number n - before its ".json".
func numberedRecord(name string, n int) string {
	if n < 2 {
		return name
	}
	return withNumber(name, beforeEnding(name, ".json"), n)
}

// beforeEnding is where ext starts in name, compared without case. A name that
// does not end in it - a template somebody gave an ending of their own - takes
// the number before its last dot, and a name with no dot at its end.
func beforeEnding(name, ext string) int {
	if ext != "" && len(name) > len(ext) && strings.EqualFold(name[len(name)-len(ext):], ext) {
		return len(name) - len(ext)
	}
	if dot := strings.LastIndexByte(name, '.'); dot > 0 {
		return dot
	}
	return len(name)
}

// withNumber puts "-n" into name at.
func withNumber(name string, at, n int) string {
	return name[:at] + "-" + strconv.Itoa(n) + name[at:]
}
