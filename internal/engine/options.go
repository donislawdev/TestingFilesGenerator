package engine

import (
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
)

// Options are the settings of one run.
type Options struct {
	OutDir  string
	Seed    int64
	DryRun  bool
	Command string

	// RecipeHash and Overrides describe where the settings of this run came
	// from. Both are empty for a run driven by flags alone.
	RecipeHash string
	Overrides  map[string]manifest.Override
	// Preset says which named question this run came from, when it came from
	// one. Nil for a recipe file and for flags on their own.
	Preset *manifest.Preset
	// ManifestName is the file the manifest lands in, relative to OutDir.
	ManifestName string
	// NumberIfTaken lets a run into a directory that already holds names it
	// would write - an earlier run's manifest above all - take a number on
	// every name, its manifest's too, rather than be refused. Off, the run is
	// refused as it always was. See numbering.go, and Result.Number for the
	// number it took.
	NumberIfTaken bool
	// ReplaceLast puts this run in the place of the newest one in the directory:
	// the files that run made are deleted first, unless somebody changed one of
	// them, and this run takes its number. A directory that holds no run is
	// written into as it would be without this. See replace.go, and
	// Result.Replaced for what went.
	ReplaceLast bool

	// AvailableBytes reports the free space at a path. It is injected so a
	// test can describe a small disk without owning one - and so that a test
	// of the guard writes kilobytes rather than trying for a petabyte when
	// the guard is broken. Nil means ask the operating system.
	AvailableBytes func(path string) (int64, error)

	// Memory is how much memory this run may take, the plan and the writing
	// together - the --memory flag, or Memory on the window's Preferences
	// screen. The zero value is auto, so a caller that never heard of it gets
	// half of what the machine gives the program rather than no limit.
	//
	// It sets two things (core.Memory.On): the ceiling the plan is refused
	// at, and how much the files being written at once may hold between them
	// before the next one waits (writeAll). The second never refuses anything.
	//
	// A small size is also how a test reaches the plan's ceiling. The ceiling
	// used to be a field of its own, MaxPlanBytes, injected so a guard need
	// not allocate two gigabytes to get there - and a second way in to one
	// number is a way for the two to come apart, so it went on 2026-10-27.
	Memory core.Memory

	// MachineMemory reports how much memory this machine gives the program,
	// which auto halves. Nil means ask the system (core.MachineMemory).
	// Injected for the reason AvailableBytes is: a test describes a machine of
	// two gigabytes without owning one.
	MachineMemory func() (int64, error)

	// OnProgress is called as the run advances. Nil means silence, which is
	// what every caller that has nobody to show it to should pass.
	//
	// NEVER TWO AT ONCE, though not always from the same goroutine. Until
	// 2026-09-06 this promised the stronger thing - "from the same goroutine
	// doing the work" - and both callers were built on it: the command line bar
	// moves last and printed without a lock, and the window's throttle reads
	// and writes a timestamp without one. The files are written over several
	// goroutines now, so the engine serialises these calls instead. The lock
	// gives happens-before, so both callers stay correct unchanged. What a
	// caller may NOT do is assume the goroutine, which is why the sentence is
	// here rather than only in the commit that changed it.
	//
	// Called often - once per write inside a file, not only once per finished
	// file - so rate limiting what actually reaches a screen belongs to the
	// caller. Without the writes inside a file, one 5 GB file would report
	// once, at the end.
	//
	// With several files in flight the byte count is the whole run's, so it
	// moves while any writer moves rather than tracking one file. It still
	// falls back when a file fails, exactly as it did before, because a file
	// that failed counts for nothing.
	OnProgress func(Progress)

	// OnPlanned is called while the plan is made, with how many files have
	// their size and name settled, out of how many. A picture is drawn to know
	// its size, so for thousands of them planning is a wait of its own, and one
	// OnProgress cannot show: it speaks once the first file is written. Always
	// from the goroutine that plans, and nil means silence.
	OnPlanned func(done, total int)

	// OnReplacing is called while the last run is checked and then deleted, with
	// how many of its files are over with, each out of total. Checking reads all
	// of them. Nil means silence.
	OnReplacing func(checked, removed, total int)
}

func (o Options) replacing(checked, removed, total int) {
	if o.OnReplacing != nil {
		o.OnReplacing(checked, removed, total)
	}
}

// hasRoom refuses a run whose files and record do not fit on the disk, once
// freed more bytes are free on it.
//
// A failure to read the free space is not a reason to refuse. A disk we cannot
// measure is not the same as a disk that is full.
func (o Options) hasRoom(files []PlannedFile, record RecordSize, freed int64) error {
	needed, sumErr := core.AddSizes(TotalBytes(files), record.Bytes())
	available, err := o.availableBytes(o.OutDir)
	if err == nil && sumErr == nil && available < needed-freed {
		return &SpaceError{Needed: needed, Available: available + freed, Path: o.OutDir, Replacing: freed > 0}
	}
	return nil
}

func (o Options) availableBytes(path string) (int64, error) {
	if o.AvailableBytes != nil {
		return o.AvailableBytes(path)
	}
	return core.AvailableBytes(path)
}
