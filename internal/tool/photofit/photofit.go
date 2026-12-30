// Package photofit makes photos small enough to send: under a size somebody was
// given, or as small as they go without looking any different.
//
// What it does with pixels is internal/picture. This is the choice of how far to
// go, where the new files are put, and what is said about each.
package photofit

import (
	"context"
	"strconv"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

// ID is what the tool is called after "tfg tool".
const ID = "photo-fit"

// The names of what the tool works on and takes.
const (
	InputPhotos = "photos"

	SettingLimit      = "limit"
	SettingLongest    = "longest_side"
	SettingDimensions = "dimensions"
	SettingSaveAs     = "save_as"
)

// The two answers about the width and the height.
const (
	dimensionsShrink = "shrink"
	dimensionsKeep   = "keep"
)

// saveSame keeps the kind of file a photo has.
const saveSame = "same"

// The notes, in the order a run says them.
const (
	noteSaved   = "saved"
	noteFits    = "fits"
	noteSmall   = "small"
	noteShrunk  = "shrunk"
	noteLarger  = "larger"
	noteWhite   = "white"
	noteAsJPG   = "as_jpg"
	noteTwice   = "twice"
	noteMade    = "made_before"
	noteHidden  = "hidden"
	noteLinks   = "links"
	noteCloud   = "cloud"
	noteFailed  = "failed"
	noteDetails = "details"
)

// What a run that made nothing concludes.
const (
	allFine  = "all_fine"
	noPhotos = "no_photos"
)

func init() {
	tool.Register(tool.Descriptor{
		ID:       ID,
		Effect:   tool.Writes,
		Into:     "The copies go beside your photos, or into a new folder when you choose a folder.",
		Title:    "Shrink photos",
		Action:   "Shrink the photos",
		Question: "How do I make a photo small enough to send?",
		Detail: "Writes a smaller copy of each photo, under the size you set or as small as it goes without a difference you would see. " +
			"Your photos stay as they are, and nothing leaves this computer.",
		Shows: []string{
			"every photo with its size before and after",
			"how much less there is to send",
			"photos that are already as small as they go",
		},
		Inputs: []tool.Input{{
			Name: InputPhotos, Kind: tool.FileOrFolder, Many: true,
			Detail: "One photo or several, or a folder with every folder in it. JPG, PNG, WebP, AVIF, JPEG XL, TIFF, BMP and GIF are read.",
		}},
		Settings: []format.Property{
			{
				Name: SettingLimit, Kind: format.PropertySize, Min: 1,
				Detail: "The largest the new file may be, such as 100kb or 2mb. Leave it empty to make each photo as small as it goes without a visible difference.",
			},
			{
				Name: SettingLongest, Kind: format.PropertyInt, Min: 1, Max: mostSide, Unit: "px",
				Detail: "The new photo is no longer than this on its longer side. Leave it empty to set no such limit. A smaller photo is never made larger.",
			},
			{
				Name: SettingDimensions, Kind: format.PropertyChoice, Choices: []string{dimensionsShrink, dimensionsKeep}, Default: dimensionsShrink,
				Detail: "What may give way to get under the limit. `shrink` makes the photo smaller in pixels before it starts to look bad. `keep` holds the width and height, and the photo may come out blurred.",
			},
			{
				Name: SettingSaveAs, Kind: format.PropertyChoice, Choices: []string{saveSame, "jpg", "png", "avif", "jxl"}, Default: saveSame,
				Detail: "The kind of file to write. `same` keeps JPG, PNG, AVIF and JPEG XL as they are, and turns the others into JPG or PNG. JPG opens everywhere, and AVIF is the smallest.",
			},
		},
		Columns: []tool.Column{
			{ID: "photo", Says: "Photo", Path: true},
			{ID: "before", Says: "Before", Bytes: true},
			{ID: "after", Says: "After", Bytes: true},
			{ID: "saved", Says: "Saved"},
			{ID: "pixels", Says: "Width and height"},
			{ID: "new", Says: "New file", Path: true},
		},
		Notes: declaredNotes(),
		Conclusions: []tool.Conclusion{
			{ID: allFine, Says: "No photo needed a smaller copy."},
			{ID: noPhotos, Says: "There was no photo to work on."},
		},
		Run: run,
	})
}

// declaredNotes is everything a run may remark on, in the order it is said.
func declaredNotes() []tool.Note {
	return []tool.Note{
		{ID: noteSaved, Says: "Less to send, all photos together:", Bytes: true},
		{ID: noteFits, Says: "Under the limit already, so no copy was made:"},
		{ID: noteSmall, Says: "Already about as small as they go without a visible difference, so no copy was made:"},
		{ID: noteShrunk, Says: "Made smaller in width and height to get under the limit:"},
		{ID: noteLarger, Says: "Larger than the original, because the new kind of file takes more space for a photo:"},
		{ID: noteWhite, Says: "Had see-through parts, which are white in the new file because a JPG has none:"},
		{ID: noteAsJPG, Says: "PNG files that would do better as JPG, which is made for photos. Set save_as to jpg for them:"},
		{ID: noteTwice, Says: "Given twice or lying inside a folder given, so done once:"},
		{ID: noteMade, Says: "Folders this tool made earlier, not looked into:"},
		{ID: noteHidden, Says: "Left out, because they are hidden:"},
		{ID: noteLinks, Says: "Left out, because they are links or not files, and none is followed:"},
		{ID: noteCloud, Says: "Left out, because they are only in the cloud and reading one would download it:"},
		{ID: noteFailed, Says: "Not made smaller:", Finding: true},
		{ID: noteDetails, Says: "The new files hold no location, date or camera details. The originals are as they were."},
	}
}

// asked is what the settings ask for, read once.
type asked struct {
	limit   int64
	longest int
	keep    bool
	saveAs  string
}

func askedOf(values map[string]string) (asked, error) {
	out := asked{keep: values[SettingDimensions] == dimensionsKeep, saveAs: values[SettingSaveAs]}
	if text := values[SettingLimit]; text != "" {
		limit, err := core.ParseSize(text)
		if err != nil {
			return asked{}, err
		}
		out.limit = limit
	}
	if text := values[SettingLongest]; text != "" {
		longest, err := strconv.Atoi(text)
		if err != nil {
			return asked{}, err
		}
		out.longest = longest
	}
	return out, nil
}

func run(ctx context.Context, in tool.Request, progress tool.Progress) (tool.Result, error) {
	want, err := askedOf(in.Values)
	if err != nil {
		return tool.Result{}, err
	}
	f := &find{tell: progress}
	if err := f.all(ctx, core.SplitPaths(in.Inputs[InputPhotos])); err != nil {
		return tool.Result{}, err
	}
	w := newWork(want, f, in.Room(), progress)
	done, err := w.through(ctx)
	if err != nil {
		return tool.Result{}, err
	}
	return resultOf(w, done)
}
