package words

import "time"

// What a screen says about a run that is in the folder already, and about the
// choice of what to do with it.
const (
	Earlier     = "When the folder already holds a run"
	KeepBoth    = "Keep both"
	ReplaceLast = "Replace it"
	MakeNothing = "Create nothing"
	EarlierHelp = "Keep both: the new files and their manifest get a number in their names, such as files-2_0001.pdf, and nothing already there changes. " +
		"Replace it: the files of the last run in the folder are deleted first, and the new ones take their place. If one of them was changed since, nothing is deleted and nothing is created. " +
		"Create nothing: the run is refused, so every run needs a folder of its own."

	TipReplace     = "Deletes the files of the last run in this folder, then writes the new ones. If one of them was changed since, nothing is deleted or created."
	TipReplaceNext = "Starts when the run that is going now has ended. Then it deletes the files of the last run in this folder and writes the new ones."
)

// HoldsRun says that the folder is not empty, and which run the choice under it is about.
func HoldsRun(when string) string { return "The last run in this folder was saved " + when + "." }

// InPlaceOf stands by the button that makes the files, where GoTo stands when nothing is
// deleted.
func InPlaceOf(folder string) string { return "in place of the last run in " + folder }

// SavedIn is when and where the files of a run were saved.
func SavedIn(when, folder string) string { return "Saved " + when + " in " + folder }

// EarlierSays is what will happen to that run.
func EarlierSays(replaced, stops bool) string {
	switch {
	case replaced:
		return "The files of that run are deleted first, and the new ones take their place. Other files stay. If one file of that run was changed since, nothing is deleted or created."
	case stops:
		return "You chose to create nothing then. Choose one of these to go on."
	}
	return "Its files stay, and the new ones carry a number."
}

// Moment is a time a person can place: the hour for today, and the day with it
// for any other.
func Moment(at, now time.Time) string {
	at = at.In(now.Location())
	if at.Format(time.DateOnly) == now.Format(time.DateOnly) {
		return "today at " + Clock(at)
	}
	return "on " + at.Format("2 January 2006") + " at " + Clock(at)
}

// ReplaceWith is the main button when the files of the last run go first.
func ReplaceWith(files int64) string { return "Replace with " + Files(files) }
