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
	TipOpenSet = "Opens a file that was saved here, or a recipe of the command line, in place of the set on the screen. Nothing changes when the window cannot show all of it."
	OpenIt     = "Open"

	NewSet      = "Start a new set"
	TipNewSet   = "Puts this set away and lets you choose a format for another one. The files you made stay on your disk."
	NewSetBegun = "You started a new set"

	SetNotSaved   = "The set was not saved"
	SavedNoFolder = "The folder for your files is not part of it, because it is a place on this computer. The window uses the folder you have chosen, and in a terminal you add --out."
)

// ---- the set the window starts with

const (
	StartWithLast     = "Start with my last set"
	StartWithLastHelp = "When the window opens, it shows the set you had when you closed it. The set is kept in the file below, with the passwords of test files in it. A value that was still wrong is not kept, and the set comes back as it was before that. Turn this off and it is deleted from there."

	LastSet         = "This is the set you had last time"
	LastSetUnopened = "Your last set cannot be opened"
	LastSetTooLong  = "Your last set was too long to keep"
	LastSetToFile   = "Save a set as long as this to a file with " + KeySave + ", and open it from there."

	// LastSetAsk is for a window that ended while it opened that set.
	LastSetAsk     = "Open your last set?"
	LastSetAskBody = "The last time this window opened it, the program ended right after. That may have had another reason, so you can try again."
	LastSetNo      = NewSet
)

// ---- a set on a preset

const (
	ToCreate    = "Open in Create"
	TipToCreate = "Starts a set with this preset, where you can add files of other formats or change its own files."
	// OnePreset stands under the name of the preset in a set, until its files are counted.
	OnePreset     = "Preset"
	EachFile      = "Change its files"
	TipEachFile   = "Puts the files of this preset into your set, so you can change or remove them. Files that are all alike stay together."
	NotEachFile   = "The files of this preset cannot be changed"
	PresetRemove  = "Remove this preset"
	TipPresetGone = "Removes the files of this preset from the set. Nothing on your disk is deleted."
)

// PresetWith is how many files the preset of a set makes, under its name.
func PresetWith(n int64) string { return OnePreset + ", " + Files(n) }

// BuiltOn and OneByOne say where the set on the screen is from, beside the way back.
func BuiltOn(preset string) string { return "The preset " + preset + " is in your set" }
func OneByOne(preset string) string {
	return "You can change the files of " + preset + " now"
}

// ---- a file that cannot be opened

const (
	NotOpenedBody = "What is on the screen stays as it was."
	// NotShownBody is for a recipe that is right and has more in it than the window can show.
	NotShownBody     = "Nothing is wrong with the file. To make its files, run tfg generate with it in a terminal. " + NotOpenedBody
	NotOpenedAnother = "Choose another file"
	NotOpenedClose   = "Close"
	// NotTheSame is a file that comes back as another set, and nobody knows why.
	NotTheSame = "The window would make other files from it than the command line does."
)

// NotOpened is a file that is no set the window can show.
func NotOpened(name string) string { return name + " cannot be opened" }

// NotShown is one the command line takes, with more in it than the window has boxes for.
func NotShown(name string) string { return "This window cannot show all of " + name }

// GoesTo says that the files go somewhere else than before, because the set names a folder.
func GoesTo(folder string) string {
	return "It names a folder, so your files go to " + folder + " now."
}

// NotCalled is a folder on another computer that a file names, and folder is where the files go
// in place of it.
func NotCalled(other, folder string) string {
	return "It names the folder " + other + " on another computer. The window did not look there, and your files go to " + folder +
		". To use that folder, choose it with " + Change + "."
}

// Opened says which file the set on the screen is from, beside the way back.
func Opened(name string) string { return "Opened " + name }

// MoreProblems is what the list of reasons has no room for.
func MoreProblems(n int) string { return "And " + Grouped(int64(n)) + " more." }

// NoPlaceFor is a line of a file that no box of the window can hold. of is the part of the set
// it is about, as the file calls it.
func NoPlaceFor(of, setting, value string) string {
	line := " has no place for the line \"" + setting + ": " + value + "\"."
	if of == "" {
		return "The window" + line
	}
	return "Part \"" + of + "\": the window" + line
}

// SeveralDamages is a part whose files are broken in more ways than the window has boxes for.
func SeveralDamages(of string) string {
	return "Part \"" + of + "\" has more than one kind of damage, and the window has room for one."
}

// TooManyParts and TooManyInside are a file with more in it than a form can show.
func TooManyParts(n, most int) string {
	return "It has " + Grouped(int64(n)) + " parts, and the window shows " + Grouped(int64(most)) + " at most."
}
func TooManyInside(n, most int) string {
	return "It lists " + Grouped(int64(n)) + " kinds of files inside archives, and the window shows " + Grouped(int64(most)) + " at most."
}

// SetSaved says which file holds the set now.
func SetSaved(name string) string { return "Saved as " + name }
