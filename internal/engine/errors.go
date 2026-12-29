package engine

import (
	"errors"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// Errors carry what went wrong in a form the surface above can turn into an
// exit code, without the engine knowing anything about exit codes.
//
// The alternative is a switch on message text at the top of the program,
// where every failure mode nobody remembered to list quietly becomes a
// generic error - and CI, which can only tell situations apart by the code,
// stops being able to react.

// RecipeError is a request that is well formed but asks for something that
// makes no sense.
type RecipeError struct {
	// Detail is what is wrong. Because is why the rule exists and Remedy is
	// what to do instead - the other two of the three parts every refusal in
	// this tool has, kept apart so a report can carry them apart and a script
	// reading it does not have to take a sentence written for a person back to
	// pieces. Both may be empty, and then the whole refusal is in Detail and
	// reads exactly as it did before either field existed.
	Detail  core.Said
	Because core.Said
	Remedy  core.Said

	// Setting is which setting the refusal is about, where it is about one.
	//
	// It exists so a window can put the message beside the box that caused it.
	// UX8 asks for that in as many words - near where the error came from, and
	// in a window that means beside the field rather than at the foot of the
	// screen. Measured 2026-08-11: the refusal about "how many" sat 748 px
	// below the field it named, under every other field, and that distance
	// grows with each field added rather than with the size of the window.
	//
	// The command line ignores it and prints as it always has, so this is
	// additive. Empty is normal and means the refusal is about the run rather
	// than about one box - those keep landing where they land today.
	//
	// It is spelled as the recipe key rather than as either surface's label,
	// because the recipe keys are the vocabulary both surfaces already share.
	// A third naming here is a third thing to keep in step.
	Setting string
}

func (e *RecipeError) Error() string {
	return e.InTheWordsOf(core.LastSettingSegment(e.Setting))
}

// InTheWordsOf is this refusal with the setting named the way one surface names
// it - see core.SettingSlot. Error is this with the recipe key.
//
// One sentence assembled from the parts, joined the way these refusals have
// always read: what is wrong, a dash, why the rule is there, a full stop, what
// to do instead. A refusal that has not been cut into parts yet carries all of
// it in Detail and comes out exactly as it did before, so the two states are
// not a half finished middle - they are the same sentence written in one piece
// or in three.
func (e *RecipeError) InTheWordsOf(name string) string { return e.Reworded(name, nil) }

// Reworded is InTheWordsOf with the values worded by w - see core.Said.Reworded.
func (e *RecipeError) Reworded(name string, w core.Wording) string {
	if name == "" {
		name = core.LastSettingSegment(e.Setting)
	}
	return core.InTheWordsOf(e.Said().Reworded("", w), name)
}

// Said is the whole refusal, for a window that says it in its own language,
// with the setting slot left for the window to fill.
func (e *RecipeError) Said() core.Said {
	switch {
	case !e.Because.IsZero() && !e.Remedy.IsZero():
		return core.Says("engine.RefusalWhyFix", "%s - %s. %s",
			core.A("What", e.Detail), core.A("Why", e.Because), core.A("Fix", e.Remedy))
	case !e.Because.IsZero():
		return core.Says("engine.RefusalWhy", "%s - %s", core.A("What", e.Detail), core.A("Why", e.Because))
	case !e.Remedy.IsZero():
		return core.Says("engine.RefusalFix", "%s. %s", core.A("What", e.Detail), core.A("Fix", e.Remedy))
	}
	return e.Detail
}

// The three parts a report keeps apart, answering the same names the format and
// preset refusals answer so that nothing above has to know this type.
//
// The fields are Because and Remedy rather than Why and Fix because a field
// cannot share a name with a method, and the method names are the ones already
// spoken here - UnknownPropertyError has answered to them since the recipe
// reader started reporting four parts.
func (e *RecipeError) What() string {
	return core.InTheWordsOf(e.Detail.String(), core.LastSettingSegment(e.Setting))
}

func (e *RecipeError) Why() string {
	return core.InTheWordsOf(e.Because.String(), core.LastSettingSegment(e.Setting))
}

func (e *RecipeError) Instead() string {
	return core.InTheWordsOf(e.Remedy.String(), core.LastSettingSegment(e.Setting))
}

// AboutSetting lets a window place this message without knowing this type.
// The preset package answers the same question about its own refusals, and a
// window that type switched on both would grow a case for every error a screen
// can be shown.
func (e *RecipeError) AboutSetting() string { return e.Setting }

// The settings a refusal can point at. Recipe keys, and deliberately not the
// window's labels or the command line's flags - see RecipeError.Setting.
const (
	SettingID     = "id"
	SettingCount  = "count"
	SettingName   = "name"
	SettingOutDir = "output.dir"
	// The manifest is a name too, and it is checked by the same function as a
	// target file name - so without this both came back as "name". Measured on
	// the batch screen 2026-08-25: a manifest name the host cannot store marked
	// nothing, though output.manifest is a box on that screen.
	SettingOutputManifest = "output.manifest"
	// Two settings nothing refuses today, named here because a surface has to
	// name every box it draws. A screen that could only name the settings a
	// refusal already points at is a screen where marking a field is a
	// property of what somebody remembered to wire, which is the state this
	// window was in on 2026-08-12 - five fields could carry a refusal and
	// three could not. docs/UX.md section 7.0.
	SettingFormat = "format"
	SettingSeed   = "seed"
	SettingLabel  = "label"
)

// NoOutDir is the refusal of a run with no output directory.
//
// Its own function because two places give it: Plan, and the window's Copy
// command, which has to refuse an emptied box before any plan is made. The
// command line would otherwise take a line without --out to mean the folder
// the terminal is in, and write there while the window refuses.
func NoOutDir() error {
	return &RecipeError{Setting: SettingOutDir,
		Detail: core.Says("engine.NoOutDir", "no output folder was given"),
		// "or leave it out to use the current one" used to close this
		// sentence and it was removed on 2026-08-26. It is true of a
		// recipe file and of the command line, and it is a thing a person
		// CANNOT do in the window: there, leaving it out is exactly what
		// they just did, and all three screens refuse it. One refusal
		// cannot carry two surfaces' advice, and the half that survives is
		// the half that is true on both. O125.
		Remedy: core.Says("engine.NoOutDirFix", "Name a folder, for example ./fixtures")}
}

// atTarget gives a refusal from below the position of the target it happened
// in, so a screen showing twenty of them can mark the right box.
//
// Measured on 2026-08-25, on the batch screen: a batch asking for a 10 B PDF
// and a batch with a name the host cannot store both refused the run and
// marked nothing at all, because the refusal knew it was about "size" or
// "name" and the screen registers its boxes as targets[2].size. The same two
// refusals on the single batch screen marked their boxes, because that screen
// registers the bare key - so this was not a broken refusal but two
// vocabularies meeting.
//
// It does not switch on types, because everything that knows the setting it is
// about answers the same interface a window asks.
//
// A branch putting a format's own setting under properties, the way
// internal/recipe addresses the ones it can see, was written here and taken
// out the same day. The mutation runner said NOT CAUGHT, and it was right:
// nothing can see the difference. On the batch screen a property is refused by
// the recipe reader, which addresses it before this is reached, so the branch
// never ran there. On the single batch screen the address has its position
// dropped again and the last segment is the same either way. Thirty nine
// refusals came out identical with the branch and without it. A rule that is
// correct for a path nobody walks is the shape this project has taken out four
// times already - if such a path arrives, its guard will ask for the branch
// back.
//
// A refusal that does not know its setting is passed through untouched.
// Inventing a position for it would put a message about the whole run under
// one batch of twenty, which is worse than leaving it at the foot of the form
// where a message about the run belongs.
func atTarget(position int, t *Target, err error) error {
	var about interface{ AboutSetting() string }
	if !errors.As(err, &about) || about.AboutSetting() == "" {
		return err
	}
	setting := about.AboutSetting()
	// Already placed - worded here with a position of its own, or carried up
	// through more than one of these.
	if core.AddressNamesATarget(setting) {
		return err
	}
	// A refusal about a size belongs to the key that carried the number. The
	// format cannot know which one that was - it is handed a count of bytes and
	// answers about bytes - so the substitution happens here, where the target
	// is in hand. Without it a recipe written with "size-range" is refused at
	// "targets[1].size", which is a box that is not on the screen and not in
	// the file. Measured on 2026-09-06.
	if setting == core.SettingSize && t != nil && t.Range.Used {
		setting = core.SettingSizeRange
	}
	return &addressedError{err: err, at: core.TargetAddress(position, setting)}
}

// addressedError is a refusal with the position of the target added.
//
// It answers AboutSetting itself and hands everything else on, which is what
// makes it invisible to every other reader: the exit code still comes from the
// error underneath through errors.As, and so does the wording a field shows in
// its own words. The message is untouched, so the command line prints what it
// always printed.
type addressedError struct {
	err error
	at  string
}

func (a *addressedError) Error() string        { return a.err.Error() }
func (a *addressedError) Unwrap() error        { return a.err }
func (a *addressedError) AboutSetting() string { return a.at }

// SpaceError is refusing to start because the disk cannot hold the result.
//
// Free space is checked before the first byte rather than discovered at file
// five thousand of ten thousand. Filling up a working disk is the most
// expensive thing this tool can do to someone.
type SpaceError struct {
	Needed    int64
	Available int64
	Path      string
	// Replacing says that Available counts what the last run would give back, and Replaced
	// that it is gone already and this is what the disk has without it.
	Replacing, Replaced bool
}

func (e *SpaceError) Error() string { return e.Said().String() }

// Said is the refusal, for a window that says it in its own language.
func (e *SpaceError) Said() core.Said {
	if e.Replacing {
		return core.Says("engine.NoSpaceReplacing",
			"this run needs %d B with its manifest and %s would have %d B free without the last run - nothing was deleted and nothing was written. Ask for fewer files or a smaller size, or write to another disk by changing the output folder",
			core.A("Needed", e.Needed), core.A("Dir", core.Shown(e.Path)), core.A("Free", e.Available))
	}
	if e.Replaced {
		return core.Says("engine.NoSpaceReplaced",
			"the files of the last run were deleted, but the disk did not give their space back: this run needs %d B with its manifest and %s has %d B free, so nothing new was written. Ask for fewer files or a smaller size, or write to another disk by changing the output folder",
			core.A("Needed", e.Needed), core.A("Dir", core.Shown(e.Path)), core.A("Free", e.Available))
	}
	return core.Says("engine.NoSpace",
		"this run needs %d B with its manifest and %s has %d B free - nothing was written. Ask for fewer files or a smaller size, or write to another disk by changing the output folder",
		core.A("Needed", e.Needed), core.A("Dir", core.Shown(e.Path)), core.A("Free", e.Available))
}

// RunInProgressError is refusing to start because another run holds this
// directory.
//
// Its own type rather than a third state on CollisionError, because it is a
// different fault with a different remedy. A collision is a name that is taken
// and the answer is to move that file or write somewhere else. This is a run
// that has not finished, and the answer is usually to wait.
//
// The last sentence is there because a run killed outright cannot give the
// name back, and a person who is told only "another run is writing here" about
// a machine where nothing is running has been given a dead end. It names the
// file so that clearing it is one command rather than a hunt.
type RunInProgressError struct {
	Path string
	Dir  string
}

func (e *RunInProgressError) Error() string { return e.Said().String() }

// Said is the refusal, for a window that says it in its own language.
func (e *RunInProgressError) Said() core.Said {
	return core.Says("engine.RunInProgress",
		"another run is already writing into %s, so this one will not start. Two runs writing into one folder can write over each other's files without either of them saying so. Wait for it to finish, or generate into a different folder. If nothing is running, that run was stopped before it could tidy up - remove %s and try again",
		core.A("Dir", core.Shown(e.Dir)), core.A("Lock", core.Shown(e.Path)))
}

// CollisionError is refusing to write over something that is already there.
//
// This tool runs in directories that belong to the user. Overwriting without
// a word is the one mistake that destroys work rather than wasting time.
type CollisionError struct {
	Path string

	// Manifest tells the two apart. The remedy differs, and so does what is
	// lost by writing anyway: a data file costs the bytes, and the manifest
	// costs the record of every file an earlier run wrote - after which
	// cleanup cannot see them and nothing can.
	Manifest bool
	// Instructions is set when what is in the way is the instructions of an
	// earlier run, which describe that run's files.
	Instructions bool
	// OnDisk is the name in the directory when it is spelt differently from
	// the one this run would write - FILES_0001.TXT in the way of
	// files_0001.txt on a system that ignores case. Empty when the two are the
	// same spelling. Without it the refusal named a file nobody could find in
	// the listing.
	OnDisk string
}

func (e *CollisionError) Error() string { return e.Said().String() }

// Said is the refusal, for a window that says it in its own language.
func (e *CollisionError) Said() core.Said {
	if e.Instructions {
		return core.Says("engine.CollisionInstructions",
			"%s already exists and this run will not write over it. It says what the files of an earlier run are for. Generate into an empty folder, or name this run's manifest something else",
			core.A("Path", core.Shown(e.Path)))
	}
	if e.Manifest {
		return core.Says("engine.CollisionManifest",
			"%s already exists and this run will not write over it. It is the only record of what an earlier run wrote, and without it nothing can remove those files for you. Generate into an empty folder, or move the old manifest aside",
			core.A("Path", core.Shown(e.Path)))
	}
	if e.OnDisk != "" {
		return core.Says("engine.CollisionOtherCase",
			"%s already exists as %s, and this system does not tell the two names apart, so this run would write over it. Generate into an empty folder, or remove the file first",
			core.A("Path", core.Shown(e.Path)), core.A("OnDisk", core.Shown(e.OnDisk)))
	}
	return core.Says("engine.Collision",
		"%s already exists and this run will not write over it. Generate into an empty folder, or remove the file first",
		core.A("Path", core.Shown(e.Path)))
}

// MissingID is the refusal of a target with no id, or nil when it has one.
//
// Exported for the window, which asks it before it writes a command line as
// well as before a run: a line with --id left out runs under the id the command
// line fills in, so without this the copy of a form that Generate refuses would
// run.
func MissingID(id string) error {
	if id != "" {
		return nil
	}
	return &RecipeError{Setting: SettingID,
		Detail:  core.Says("engine.NoID", "a target has no id"),
		Because: core.Says("engine.NoIDWhy", "every target needs an id, because the content of its files follows from it and the manifest names the target by it")}
}
