package words

// What stands around the help, and what the keys of the window do. The topics are in
// internal/front/help.
const (
	PlaceHelp = "Help"
	TipHelp   = "Explains the screen you are on, the words on it and the keys."
	HelpTitle = "Help"
	HelpBody  = "Choose a topic, or press F1 on any screen to read about that screen. The topics here work without the internet."
	ReadMore  = "Read more in the browser"

	BuiltTitle  = "What this program is built from"
	BuiltBody   = "Code, fonts and icons made by other people are part of this program. Each of them is used under its own licence."
	BuiltName   = "Name"
	BuiltUnder  = "Licence"
	BuiltAuthor = "Copyright"
)

// TipReadMore says which page the button opens.
func TipReadMore(address string) string { return "Opens " + address + " in your browser." }

// The keys that are not a press of a button on the screen, as they are written.
const (
	KeyHelp     = "F1"
	KeyExplain  = "Shift+F1"
	KeyLarger   = "Ctrl+Plus"
	KeySmaller  = "Ctrl+-"
	SaysSmaller = "Ctrl+Minus"
	KeyUsual    = "Ctrl+0"
	KeyFavorite = "Ctrl+D"
	KeySettings = "Ctrl+,"
	KeyCollapse = "Ctrl+B"
	KeyAdd      = "Ctrl+N"
	KeyNew      = "Ctrl+Shift+N"
	KeySave     = "Ctrl+S"
	KeyOpen     = "Ctrl+O"
	KeyEnter    = "Enter"
)

// What each key does, for the table of them.
const (
	DoesHelp     = "Opens this help on the screen you are on. Press it again to go back there."
	DoesExplain  = "Explains the setting you are on. Tab takes you back to it."
	DoesCreate   = "Goes to Create."
	DoesResults  = "Goes to Results."
	DoesMake     = "Creates the files, or starts the tool that is open."
	DoesPreview  = "Shows the files that would be created in a table, with what your system should do with each of them and why. Press it again to go back."
	DoesCopy     = "Copies the command that does the same in a terminal."
	DoesAdd      = "Opens the list of formats, to add one more to your set."
	DoesNew      = "Starts a new set. " + Undo + " brings back the one you had."
	DoesSave     = "Saves the settings on the screen to a file, to open them again later."
	DoesOpen     = "Opens a set that was saved to a file."
	DoesStop     = "Stops the run or the tool that is going. When something is open in front of it, such as a question, a drop-down list or the list of formats, it closes that instead."
	DoesCollapse = "Collapses the sidebar to its pictures, or gives it its names back."
	DoesLarger   = "Makes everything in the window larger."
	DoesSmaller  = "Makes everything in the window smaller."
	DoesUsual    = "Gives everything its usual size again."
)
