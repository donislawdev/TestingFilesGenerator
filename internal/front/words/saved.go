package words

// ---- a set in a file of its own

const (
	SaveSet    = "Save this set"
	TipSaveSet = "Saves these settings to a file. Open it later to make the same files again, or give it to your build: the command line reads it too."
	SaveIt     = "Save"
	// SavedSets are the files of that kind, and EveryFile all the others, in the chooser of
	// the system.
	SavedSets = "Saved sets"
	EveryFile = "All files"

	OpenSet    = "Open a saved set"
	TipOpenSet = "Opens a file that was saved here, or any recipe of the command line, in place of the set on the screen."
	OpenIt     = "Open"

	SetNotSaved   = "The set was not saved"
	SavedNoFolder = "The folder for your files is not part of it, because it is a place on this computer. The window uses the folder you have chosen, and in a terminal you add --out."
)

// ---- a set on a preset

const (
	ToCreate    = "Open in Create"
	TipToCreate = "Starts a set with this preset, where you can add files of other formats or change its files one by one."
	// OnePreset stands under the name of the preset in a set, until its files are counted.
	OnePreset     = "Preset"
	EachFile      = "Change each file"
	TipEachFile   = "Puts every file of this preset into your set on its own, so you can change or remove each of them."
	NotEachFile   = "The files cannot be shown one by one"
	PresetRemove  = "Remove this preset"
	TipPresetGone = "Removes the files of this preset from the set. Nothing on your disk is deleted."
)

// PresetWith is how many files the preset of a set makes, under its name.
func PresetWith(n int64) string { return OnePreset + ", " + Files(n) }

// BuiltOn and OneByOne say where the set on the screen is from, beside the way back.
func BuiltOn(preset string) string { return "Your set starts with the preset " + preset }
func OneByOne(preset string) string {
	return "The files of " + preset + " are in your set one by one"
}

// ---- a file that cannot be opened

const (
	NotOpenedBody = "What is on the screen stays as it was."
	// NotShownBody is for a recipe that is right and has more in it than the window can show.
	NotShownBody     = NotOpenedBody + " To make these files, run tfg generate with this file in a terminal."
	NotOpenedAnother = "Choose another file"
	NotOpenedClose   = "Close"
	// NotTheSame is a file that comes back as another set, and nobody knows why.
	NotTheSame = "The window would make other files from it than the command line does."
)

// NotOpened is a file that is no set the window can show.
func NotOpened(name string) string { return name + " cannot be opened" }

// Opened says which file the set on the screen is from, beside the way back.
func Opened(name string) string { return "Opened " + name }

// MoreProblems is what the list of reasons has no room for.
func MoreProblems(n int) string { return "And " + Grouped(int64(n)) + " more." }

// NoPlaceFor is a line of a file that no box of the window can hold. of is the target it is
// about, as the file calls it.
func NoPlaceFor(of, setting, value string) string {
	line := " has no place for the line \"" + setting + ": " + value + "\"."
	if of == "" {
		return "The window" + line
	}
	return "Target " + of + ": the window" + line
}

// SeveralDamages is a target whose files are broken in more ways than the window has boxes for.
func SeveralDamages(of string) string {
	return "Target " + of + " has more than one kind of damage, and the window has room for one."
}

// TooManyParts and TooManyInside are a file with more in it than a form can show.
func TooManyParts(n, most int) string {
	return "It has " + Grouped(int64(n)) + " targets, and the window shows " + Grouped(int64(most)) + " at most."
}
func TooManyInside(n, most int) string {
	return "It lists " + Grouped(int64(n)) + " kinds of files inside archives, and the window shows " + Grouped(int64(most)) + " at most."
}

// SetSaved says which file holds the set now.
func SetSaved(name string) string { return "Saved as " + name }
