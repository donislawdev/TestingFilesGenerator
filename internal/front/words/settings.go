package words

import "fmt"

// The button at the top of the sidebar.
const (
	Collapse    = "Collapse the sidebar"
	TipCollapse = "Leaves only the pictures of the sidebar, so the rest of the window gets more room."
	Expand      = "Expand the sidebar"
	TipExpand   = "Shows the names under the pictures again."
)

// What the settings say.

const (
	PlaceSettings = "Settings"
	TipSettings   = "How this window looks, how much memory runs may take, and what AI assistants may do."
	DoesSettings  = "Opens the settings."
	SettingsBody  = "Changes work at once. Nothing here changes the files you create."

	ThemeTitle   = "Theme"
	SameAsSystem = "Same as system"
	ChosenNow    = "Chosen"

	SizeTitle     = "Size"
	InterfaceSize = "Interface size"
	TextSize      = "Text size"
	TextSizeHelp  = "Makes only the text larger, and the rows that hold it. " + SameAsSystem + " follows the text size set in the accessibility settings of your computer."

	MemoryOwnSays  = "Runs may take the size you write here. Without one they use Automatic."
	MemorySizeHelp = "Such as 8 GB or 512 MB."

	RememberedBody = "For the next time it opens, this window keeps your settings, your favorite formats, the folder you chose for your files and its own size. All of it stays on this computer."
	RememberedSet  = "For the next time it opens, this window keeps your settings, your favorite formats, the folder you chose for your files, its own size and your last set. All of it stays on this computer."
	ForgetAll      = "Forget all of it"
	ForgetAsk      = "Forget what this window remembers?"
	ForgetBody     = "Your settings, your favorite formats and the set kept for the next start are cleared, and the window looks as it did at first. The files you created stay, and so does what AI assistants may do."
	ForgetYes      = "Forget"
	ForgetNo       = "Keep it"
	Forgotten      = "Forgotten"
	ForgottenBody  = "The next window opens the way the first one did."

	PermissionReading  = "Reading what is allowed..."
	PermissionNotSaved = "The permission was not saved"
	PermissionUnread   = "What assistants may do cannot be read"
	PrivacyTitle       = "What an assistant reads leaves this computer"
	PermissionKeptOpen = "The window stayed open because of that. Close it again to leave without the change."

	SetUpTitle     = "Set up an assistant"
	SetupCopied    = "The setup is copied"
	SetupNotCopied = "The setup was not copied"

	SettingsUnread = "Some settings cannot be read"
)

// KeptIn is the file that holds it.
func KeptIn(path string) string { return "Kept in " + path }

// themes are the names of the looks. The ids are in the file of the person.
var themes = map[string]string{
	"system": SameAsSystem, "dark": "Dark", "midnight": "Midnight", "plum": "Plum", "light": "Light", "paper": "Paper",
	"contrast": "High contrast", "terminal": "Terminal",
}

// Theme is the name of a look.
func Theme(id string) string { return themes[id] }

// Percent is a size of the window.
func Percent(n int) string { return fmt.Sprintf("%d%%", n) }

// AsSystem is the text size of the system, for the choice that follows it.
func AsSystem(percent int) string { return fmt.Sprintf("%s (%s)", SameAsSystem, Percent(percent)) }

// InterfaceSizeHelp explains the size of everything. most is the largest one that fits on
// the screen the window is on, or 0 when all of them do.
func InterfaceSizeHelp(most int) string {
	says := "Makes everything in this window larger or smaller: text, buttons and pictures. " + KeyLarger + " and " + SaysSmaller +
		" do the same on every screen, and " + KeyUsual + " goes back to 100%."
	if most > 0 {
		says += fmt.Sprintf(" On this screen the window fits up to %s.", Percent(most))
	}
	return says
}

// SettingsUnreadBody names what the file says that this version cannot read.
func SettingsUnreadBody(file, said string) string {
	return fmt.Sprintf("The file %s says %s. Until you choose again, the usual value is used.", file, said)
}

// UnreadMember is one of those things, as it stands in the file.
func UnreadMember(name, says string) string { return fmt.Sprintf("%q: %s", name, says) }
