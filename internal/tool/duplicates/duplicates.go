// Package duplicates is the tool that answers "which files do I have more than
// once?" - photos copied off a phone three times, a folder backed up inside
// itself, the same film under two names.
//
// It reads and never removes. What to throw away is a decision about somebody's
// photos, and a tool that offered to make it would be wrong once in a way
// nobody can undo.
//
// Two files are the same when every byte of them is, whatever they are called.
// Similar pictures - one of them made smaller by a messenger - are a different
// question, and this tool says nothing about them.
package duplicates

import (
	"context"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

// ID is the name of the tool after "tfg tool".
const ID = "duplicates"

// The names of what the tool works on and takes.
const (
	InputFolders = "folders"

	SettingKind   = "kind"
	SettingLeast  = "at_least"
	SettingHidden = "hidden"
)

// The two answers of the hidden setting.
const (
	hiddenSkip    = "skip"
	hiddenInclude = "include"
)

// The notes, in the order a run says them.
const (
	noteLooked     = "looked"
	noteGroups     = "groups"
	noteFree       = "free"
	noteFolders    = "folders"
	noteTwice      = "twice"
	noteSmall      = "small"
	noteEmpty      = "empty"
	noteHidden     = "hidden"
	noteLinks      = "links"
	noteNames      = "names"
	noteCloud      = "cloud"
	noteUnreadable = "unreadable"
	noteSystem     = "system"
	noteTied       = "tied"
)

// What a run that shows no copies concludes.
const (
	none      = "none"
	noneRead  = "none_read"
	onlySmall = "only_small"
	nothing   = "nothing"
)

// noted is what a run says beside its table.
var noted = []tool.Note{
	{ID: noteLooked, Says: "Files looked at:"},
	{ID: noteGroups, Says: "Groups of identical files:"},
	{ID: noteFree, Says: "Space you get back if you keep one of each group:", Bytes: true},
	{ID: noteFolders, Says: "Whole folders with exactly the same files in them, each shown as one row with a slash at the end:"},
	{ID: noteTied, Says: "Copies that have another name on the disk, so removing one frees nothing and it is not counted above:"},
	{ID: noteTwice, Says: "Given twice or lying inside another folder given, so looked through once:"},
	{ID: noteSmall, Says: "Copies not shown, because they are smaller than the size you set:"},
	{ID: noteEmpty, Says: "Left out, because they are empty and take no space:"},
	{ID: noteHidden, Says: "Left out, because they are hidden:"},
	{ID: noteSystem, Says: "Left out, because the system keeps them for itself (desktop.ini, Thumbs.db, .DS_Store):"},
	{ID: noteLinks, Says: "Left out, because they are links or not files, and none is followed:"},
	{ID: noteNames, Says: "Left out, because they are another name of a file already counted and take no space of their own:"},
	{ID: noteCloud, Says: "Left out, because they are only in the cloud and reading one would download it:"},
	{ID: noteUnreadable, Says: "Not read, so a copy among them would be missed:", Finding: true},
}

func init() {
	tool.Register(tool.Descriptor{
		ID:       ID,
		Effect:   tool.Reads,
		Title:    "Find duplicate files",
		Action:   "Find duplicates",
		Question: "Which files do I have more than once?",
		Detail: "Looks through folders and shows the files whose content is exactly the same, whatever they are called, with the space their copies take. " +
			"It only reads. Removing the copies you do not need is up to you.",
		Shows: []string{
			"files with exactly the same content, whatever they are called",
			"whole folders with the same files in them",
			"how much space the copies take",
			"files it could not read, where a copy may be missed",
		},
		Inputs: []tool.Input{{
			Name: InputFolders, Kind: tool.Folder, Many: true,
			Detail: "One folder or several, looked through with every folder in them. Two folders are compared with each other as well.",
		}},
		Settings: []format.Property{
			{
				Name: SettingKind, Kind: format.PropertyChoice, Choices: kinds(), Default: kindAll,
				Detail: "Which files to look at, told by the ending of the name.",
			},
			{
				Name: SettingLeast, Kind: format.PropertySize, Default: "1B",
				Detail: "Copies smaller than this are not shown. Set 1mb to see only the ones that take real space.",
			},
			{
				Name: SettingHidden, Kind: format.PropertyChoice, Choices: []string{hiddenSkip, hiddenInclude}, Default: hiddenSkip,
				Detail: "Hidden files and folders belong to programs, which often keep the same file twice on purpose. They are left out unless you choose `include`.",
			},
		},
		Columns: []tool.Column{
			{ID: "each", Says: "Size", Bytes: true},
			{ID: "copies", Says: "How many"},
			{ID: "to_free", Says: "To free", Bytes: true},
			{ID: "changed", Says: "Changed"},
			{ID: "where", Says: "Where", Path: true},
		},
		Notes: noted,
		Conclusions: []tool.Conclusion{
			{ID: none, Says: "No two of these files are the same."},
			{ID: noneRead, Says: "No two of the files that could be read are the same."},
			{ID: onlySmall, Says: "Every copy found is smaller than the size you set."},
			{ID: nothing, Says: "There was no file to compare."},
		},
		Run: run,
	})
}

// wanted is what the settings ask for, read once.
type wanted struct {
	kind   map[string]bool
	hidden bool
}

func run(ctx context.Context, in tool.Request, progress tool.Progress) (tool.Result, error) {
	least, err := core.ParseSize(in.Values[SettingLeast])
	if err != nil {
		return tool.Result{}, err
	}
	l := &look{
		want: wanted{kind: endingsOf(in.Values[SettingKind]), hidden: in.Values[SettingHidden] == hiddenInclude},
		tell: progress,
	}
	if err := l.start(core.SplitPaths(in.Inputs[InputFolders])); err != nil {
		return tool.Result{}, err
	}
	for i := range l.roots {
		if err := l.through(ctx, i); err != nil {
			return tool.Result{}, err
		}
	}
	if err := l.compare(ctx); err != nil {
		return tool.Result{}, err
	}
	return resultOf(l, l.answer(least)), nil
}
