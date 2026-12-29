// Package words is the sentences of the new window that the window of today
// does not have.
//
// They stand here in English until the new window speaks the other languages.
// Then each one moves into the catalogue that internal/gui/text reads, and the
// constants become functions, because a language can be changed while the program
// runs. A sentence both windows say is taken from internal/gui/text already, in
// every language it has there.
package words

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// ---- places and headings

const (
	Program = "Testing Files Generator"

	PlaceCreate  = "Create"
	PlaceResults = "Results"
	PlaceDonate  = "Donate"
	PlaceGitHub  = "GitHub"

	TipCreate  = "Choose formats and create files."
	TipResults = "The files you created, and what your system should do with each of them."

	GalleryTitle = "What files do you need?"
	GalleryBody  = "Pick a format. Size, number and content come next. For every file you also get the answer your system should give: accept it or reject it."
	AddingTitle  = "Add a format to the set"
	AddingBody   = "It joins the files you already have in this set."
	SearchHint   = "Search by name, extension or what the file is for"
	Everything   = "All"
	Formats      = "Formats"
	NothingLike  = "Look for a name, an extension such as pdf, or a kind of file such as payments."
	ClearSearch  = "Clear the search"
	BackToTheSet = "Back to the set"

	SetHeading   = "Files in this set"
	WholeHeading = "For the whole set"
	CardContent  = "Content"
	ContentSays  = "The same settings and the same seed always make the same files."
	CardRecord   = "Manifest and folder"
	RecordSays   = "The manifest is a list saved beside the files. It says what your system should do with each of them, so a test can read it."
	AddFormat    = "Add another format"
	PartCopy     = "Copy this part"
	PartRemove   = "Remove this part"
	PartChange   = "Change format"
	TipCopy      = "Adds the same files to the set once more, for you to change."
	TipRemove    = "Removes these files from the set. Nothing on your disk is deleted."
	TipChange    = "Pick another format for this part of the set."
	Undo         = "Undo"

	WholeTitle    = "Content and manifest"
	WholeNote     = "Seed, label, list of files"
	WholeBody     = "These settings hold for every file of the set."
	NeedsLook     = "Needs a change"
	FormatChanged = "The format is changed"
)

// HelpWith is what a screen reader calls the question mark beside a name.
func HelpWith(name string) string { return "Help: " + name }

// SettingsGone names what a change of the format took with it.
func SettingsGone(format string, names []string) string {
	return format + " has no such settings, so these are gone: " + Joined(names, 4) + "."
}

// SearchNothing is the title of a search that found no format.
func SearchNothing(typed string) string {
	if r := []rune(typed); len(r) > 40 {
		typed = string(r[:40]) + "..."
	}
	return fmt.Sprintf("No format matches \"%s\"", typed)
}

// SmallestIs is under the name of a format: the smallest file it makes.
func SmallestIs(size string) string { return "from " + size }

// ---- the form

const (
	CardSize   = "Size and number"
	CardInside = "Files you put inside"
	CardBeside = "Attached files"
	CardNoOwn  = "This format has no settings of its own."

	SizeWay       = "Size"
	SizeExact     = "Exact size"
	SizeLeast     = "Smallest size"
	SizeMost      = "Largest size"
	SizeLimit     = "Limit to test"
	HowMany       = "How many files"
	HowManyHelp   = "The number of files of this format, from 1 to 1 000 000."
	FileNames     = "File names"
	FileNamesHelp = "{n} becomes the number of the file. Leave out the extension and it is added for you. Write another one and it is used as it stands, for a file whose name does not match what it holds."
	Damage        = "Damage on purpose"
	DamageHelp    = "Breaks every file in one way, such as cutting off its end, so you can see whether your system notices. The size stays what you asked for."
	DamageNone    = "No, the files are correct"

	GroupExpected     = "Expected result and notes"
	GroupExpectedNote = "What your system should do with these files, and why"
	NotStated         = "not stated"
	Automatic         = "automatic"
	FromContents      = "from the files inside"
	AsSmall           = "as small as they can be"

	InsideFormat = "Format"
	InsideCount  = "Files"
	InsideSize   = "Size of each"
	InsideAdd    = "Add files"
	InsideDrop   = "Remove these files"
	InsideSays   = "Until you add some, the archive holds what the settings below say. Leave the exact size empty and it follows from the files you put in."
	BesideSays   = "Each file you create carries these attachments."
	UsedFolder   = "Add to a used folder"
)

// damages are the ways to break a file, said as what happens to it. A guard asks
// for a name for every one of them.
var damages = map[string]string{
	"append-junk":       "Add random bytes after the end",
	"truncate":          "Cut off the end",
	"zero-head":         "Overwrite the start with zeros",
	"pdf-eof-marker":    "Spoil the end marker",
	"pdf-missing-pages": "Lose the pages",
	"pdf-startxref":     "Point to the wrong place for the table of objects",
	"pdf-stream-length": "State a wrong length of the content",
	"pdf-xref-offsets":  "Move the addresses of the objects",
}

// UnitOf is what a number counts, for a setting whose declaration leaves it to
// the sentence around it.
func UnitOf(setting string) string {
	if setting == "missing" {
		return "percent"
	}
	return ""
}

// DamageName is a way to break a file, or its id when nobody has named it yet.
func DamageName(id string) string {
	if name, named := damages[id]; named {
		return name
	}
	return id
}

// letters are the values that are read out letter by letter, so a list shows
// them the way everybody writes them.
var letters = map[string]bool{
	"ascii": true, "bmp": true, "ccd": true, "crlf": true, "ct": true, "get": true, "gif": true, "html": true,
	"jpg": true, "json": true, "lf": true, "mr": true, "pdf": true, "png": true, "ppd": true, "sra": true,
	"rle": true, "utc": true, "web": true, "xml": true, "zstd": false,
}

// Choice is a value of a list as a control shows it: a word starts with a
// capital, an abbreviation is all capitals, and a token somebody may look up or
// type elsewhere, such as utf-8 or aes-256, stays as it is.
func Choice(said string) string {
	switch {
	case said == "" || strings.ContainsAny(said, "0123456789"):
		if len(said) == 2 && said[0] == 'a' {
			return strings.ToUpper(said)
		}
		return said
	case letters[said]:
		return strings.ToUpper(said)
	}
	return first(said, unicode.ToUpper)
}

// Settings is the heading over the settings of one format.
func Settings(format string) string { return format + " settings" }

// Between is what a number takes, beside its box.
func Between(least, most string) string { return least + " to " + most }

// FirstName is a name the box of names gives, beside it.
func FirstName(name string) string { return "like " + name }

// Part is a part of the set in one line: 10 x PDF.
func Part(count, format string) string { return count + " x " + format }

// Each is the size of the files of a part, under its name.
func Each(size string) string { return size + " each" }

// FromTo is a range of sizes under the name of a part.
func FromTo(least, most string) string { return "from " + least + " to " + most }

// AroundLimit is a boundary set under the name of a part.
func AroundLimit(limit string) string { return "around " + limit }

// Damaged is what stands under the name of a part whose files are broken on
// purpose: how large they are, and that.
func Damaged(sizes string) string { return sizes + ", damaged" }

// Inside is how many files an archive holds, under the name of a part.
func Inside(n int64) string { return Files(n) + " inside" }

// Removed says that a part of the set is gone, beside the way back.
func Removed(part string) string { return part + " is removed from the set." }

// ---- what the set will give

const (
	YouWillGet       = "You will get"
	WillGetWait      = "Working out the files..."
	WillGetNot       = "The files show here when every setting is right."
	AllAccepted      = "All should be accepted"
	AllRejected      = "All should be rejected"
	Decides          = "Your rules decide"
	ExpectedTitle    = "Expected result"
	ExpectedAccepted = "Your system should accept every one of these files, because none of them is damaged or marked as one to reject. The answer for each file is saved beside the files too, in a list called the manifest, and your test can read it from there."
	ExpectedOther    = "The answer for each file is saved beside the files, in a list called the manifest, and your test can read it from there. In Results you see it for every file, with the reason."

	Preview     = "Preview"
	TipPreview  = "Lists the files that would be created. Nothing is written yet."
	BackToForm  = "Back to the settings"
	Create      = "Create files"
	TipCreateIt = "Writes the files, and beside them a list that says what your system should do with each."
	Change      = "Change"
	TipFolder   = "Choose the folder the files go to."
	ShowIt      = "Go to the field"
	TipShowIt   = "Opens the setting that needs a change."
	Stop        = "Stop"
	TipStop     = "Stops after the file that is being written. The files that are ready stay."
	StoppingNow = "Stopping..."
	EmptySet    = "The set is empty"
	EmptySetAdd = "Add a format to it first."
	ChooseIn    = "Choose the folder for the files"
	UseFolder   = "Use this folder"

	FolderUsed  = "The folder already holds some of these names, so the new files carry a number."
	KeepWorking = "You can keep working. Changes you make now are for the next run."
	PlanningNow = "Working out sizes and names..."
	Waiting     = "Waiting for the run before it"

	SetNeedsChange = "These files cannot be created yet"
	SeeResults     = "See the files"
	SeeWhy         = "See why"
	TipCreateNext  = "Starts when the run that is going now has ended."
	TipCopyCommand = "Copies the command that creates the same files, for a terminal, a script or CI."
	Copied         = "Command copied"
	NotCopied      = "Nothing was copied"
	PathCopied     = "Path copied"
	ClipboardBusy  = "Another program is holding the clipboard. Try again in a moment."

	BrowserDidNotOpen = "The browser did not open"
	FolderDidNotOpen  = "The folder did not open"
)

// DidNotOpen says which folder it was and what to look at.
func DidNotOpen(path string) string {
	return "It may have been moved or deleted since: " + path
}

// DidNotStart is what a person reads when the window never came up: why, what it
// needs on this system when that is worth saying, and what works without it.
func DidNotStart(cause, needs string) string {
	said := "The window could not be opened: " + Ended(cause) + " "
	if needs != "" {
		said += needs + " "
	}
	return said + "Everything the window does also works in a terminal, starting with: tfg --help"
}

// What a window needs on Linux, where not every computer has it.
const (
	NoDesktop    = "there is no desktop here to show it on"
	NeedsOnLinux = "On Linux it needs a desktop and GTK 4.12 or newer, which is the package gtk4 or libgtk-4-1."
)

// LastWords is what a person reads when the window cannot go on. Nothing of the
// program is on the screen then but this.
func LastWords(cause string) string {
	return "The program had to close because of an error: " + cause + "\n\n" +
		"Files that were already created are whole. Everything this window does also works in a terminal, starting with: tfg --help"
}

// PreviewBody says what the list before a run is, and that it is not all of it.
func PreviewBody(shown, files int64) string {
	if shown >= files {
		return "Nothing is written yet."
	}
	return "These are the first " + Grouped(shown) + ". Nothing is written yet."
}

// CreateNext is the button that puts one more run behind the one that is going.
func CreateNext(files int64) string { return "Queue " + Files(files) }

// SomeRejected is how many files of a mixed set should not get in.
func SomeRejected(files int64) string { return Grouped(files) + " should be rejected" }

// WaitingToo is how many runs wait for the one that is going.
func WaitingToo(n int64) string {
	if n == 1 {
		return "1 more run waits for this one."
	}
	return Grouped(n) + " more runs wait for this one."
}

// InSentence is a short sentence as a part of another one.
func InSentence(s string) string { return first(s, unicode.ToLower) }

// first changes the first letter, which takes more than a byte in most languages.
func first(s string, as func(rune) rune) string {
	letter, long := utf8.DecodeRuneInString(s)
	if long == 0 {
		return s
	}
	return string(as(letter)) + s[long:]
}

// Ended is a few words as a sentence.
func Ended(s string) string {
	if strings.HasSuffix(s, ".") {
		return s
	}
	return s + "."
}

// Sentence is a refusal as a sentence of its own. The engine writes one to stand
// after the name of the program, so it begins small and has no full stop. What is
// no plain word, as the name of a file, is left as it is.
func Sentence(s string) string {
	word, _, _ := strings.Cut(s, " ")
	if word != "" && strings.IndexFunc(word, func(r rune) bool { return !unicode.IsLetter(r) }) < 0 {
		s = first(s, unicode.ToUpper)
	}
	return Ended(s)
}

// PlannedOf is how many files have their size and name, beside PlanningNow, or
// were looked at, beside CheckingFiles.
func PlannedOf(done, total int64) string { return Grouped(done) + " of " + Grouped(total) }

// DamagedSo is a file broken on purpose, in the column that says why.
func DamagedSo(ways string) string { return "Damage: " + InSentence(ways) }

// InTurn is two sentences, one after the other.
func InTurn(a, b string) string { return Ended(a) + " " + b }

// WillGet is the heading of the list on the right.
func WillGet(files int64) string { return "You will get " + Files(files) }

// NextRun is that heading once the files are made. The names under it are not the
// ones on the disk then.
func NextRun(files int64) string { return "Next run: " + Files(files) }

// MoreLike is the last row of a list that shows only the first files of a part.
func MoreLike(n int64, format string) string {
	if n == 1 {
		return "and 1 more " + format + " file"
	}
	return "and " + Grouped(n) + " more " + format + " files"
}

// CreateMany is the main button.
func CreateMany(files int64) string { return "Create " + Files(files) }

// GoTo is where the files will be written.
func GoTo(folder string) string { return "to " + folder }

// TipGoTo is the whole path, for a folder that is too long for its line.
func TipGoTo(folder string) string { return "The files go to " + folder }

// NeedsChange names the part of a set that holds a wrong value.
func NeedsChange(part string) string { return part + " needs a change" }

// CreatingFile is the progress of a run.
func CreatingFile(at, of int64) string {
	return "Creating file " + Grouped(at) + " of " + Grouped(of)
}

// DeletingFile is how far deleting the files of a run is.
func DeletingFile(at, of int64) string {
	return "Deleting file " + Grouped(at) + " of " + Grouped(of)
}

// DoneOf is how much of a run is written.
func DoneOf(done, total string) string { return done + " of " + total }

// ---- results

const (
	NoFilesYet   = "No files yet"
	NoFilesBody  = "The files you create show here, with what your system should do with each of them."
	ChooseFormat = "Choose a format"
	OpenFolder   = "Open folder"
	TipDelete    = "Deletes only the files this run created. You confirm it first."
	Cancel       = "Cancel"

	ColumnFile   = "File"
	ColumnSize   = "Size, bytes"
	ColumnShould = "Your system should"
	ColumnWhy    = "Why"
	Accept       = "Accept it"
	Reject       = "Reject it"
	Sanitize     = "Clean it first"

	DetailSize     = "Size"
	DetailFolder   = "Folder"
	DetailPurpose  = "Purpose"
	DetailMore     = "In more detail"
	DetailReason   = "Reason in the manifest"
	NoFileHere     = "No file has this answer."
	Noted          = "Good to know"
	DeletingFiles  = "Deleting files"
	CheckingFiles  = "Checking that the files were not changed..."
	TipStopDelete  = "Stops after the file that is being deleted. The files that are left stay."
	DeletedStayed  = "A file that was changed after the run is never deleted. The manifest stays with the files that are left."
	ShowInFolder   = "Show in folder"
	CopyPath       = "Copy path"
	CloseDetail    = "Close the details"
	TipCloseDetail = "Closes the details and gives the table its room back."

	RunStopped    = "You stopped this run"
	RunFailed     = "The run could not finish"
	RunRefused    = "Nothing was created"
	FilesStay     = "The files that are ready are whole and stay."
	ListGone      = "The list of these files cannot be read"
	ListGoneBody  = "The manifest of this run is not in its folder any more, or another run has replaced it. The files are not touched by this."
	ReadingList   = "Reading the list of files..."
	WorkingOnIt   = "This run is still going"
	WorkingOnBody = "The list shows here when it ends."
)

// Created is what a run made, on top of Results.
func Created(made, failed int64) string {
	if failed == 0 {
		return Files(made) + " created, none skipped."
	}
	return Files(made) + " created, " + Grouped(failed) + " could not be."
}

// CreatedOf is a run that did not get to its end.
func CreatedOf(made, all int64) string {
	return Grouped(made) + " of " + Files(all) + " created."
}

// Counts of the filter over the list of results.
func AllOf(n int64) string        { return Everything + " " + Grouped(n) }
func ShouldAccept(n int64) string { return "Should accept " + Grouped(n) }
func ShouldReject(n int64) string { return "Should reject " + Grouped(n) }
func RulesDecide(n int64) string  { return "Your rules decide " + Grouped(n) }

// Clock is the time of a day, the same for every country.
func Clock(at time.Time) string { return at.Format("15:04") }

// WhichRun is what a screen reader calls the list of runs of this session.
const WhichRun = "Run to show"

// RunAt is one run in that list.
func RunAt(title, at string) string { return title + ", " + at }

// DeleteFiles is the button that leads to that question. The number is of the whole
// run, also while the table shows a part of it, and it is of nothing else that lies
// in the folder.
func DeleteFiles(files int64) string {
	if files == 1 {
		return "Delete the created file..."
	}
	return "Delete the " + Grouped(files) + " created files..."
}

// DeleteAsk is the question before the files of a run are deleted.
func DeleteAsk(files int64) string { return "Delete " + Files(files) + "?" }

// DeleteBody says what stays and that it cannot be undone.
const DeleteBody = "A file that was changed after the run stays, and so does everything the run did not create. This cannot be undone."

// DeleteYes is the button that does it.
func DeleteYes(files int64) string { return "Delete " + Files(files) }

// Deleted is what was deleted, and how many files stayed.
func Deleted(gone, stayed int64) string {
	if stayed == 0 {
		return Files(gone) + " deleted."
	}
	return Files(gone) + " deleted, " + Grouped(stayed) + " stayed, either changed after the run or impossible to delete."
}

// InstructionsStayed is said when the files of a run are gone and what the run
// wrote about them is not.
func InstructionsStayed(path string) string {
	return "The instructions of this run were changed after it, so they are still there: " + path
}

// Why is the reason beside the answer, for a file with no rule of its own.
const (
	WhyCorrect  = "A correct file"
	WhySeldom   = "Correct, and seldom seen"
	WhyNoAnswer = "Depends on what your system allows"
	WhyChosen   = "The answer you chose"
	WhyNotMade  = "This file could not be created"
)

// BesideLimit is how a file stands to the limit it was made around.
func BesideLimit(over int64) string {
	switch {
	case over < 0:
		return Grouped(-over) + " B under the limit"
	case over > 0:
		return Grouped(over) + " B over the limit"
	}
	return "Exactly the limit"
}

// WhyHolds is a file whose name says one format while it holds another.
func WhyHolds(format string) string { return "Holds " + format + ", not what the name says" }

// ---- closing

const (
	CloseAsk  = "Files are still being created"
	CloseBody = "Close the window and the run stops. The files that are ready stay, and the manifest lists them."
	CloseYes  = "Stop and close"
	CloseNo   = "Keep creating files"

	CloseDeleting     = "Files are still being deleted"
	CloseDeletingBody = "Close the window and deleting stops. The files that are left stay, and so does the manifest that lists them."
	CloseDeletingNo   = "Keep deleting"
)

// ---- numbers

// Files is a number of files in words.
func Files(n int64) string {
	if n == 1 {
		return "1 file"
	}
	return Grouped(n) + " files"
}

// Grouped is a number with a space between its thousands.
func Grouped(n int64) string {
	s := strconv.FormatInt(n, 10)
	for i := len(s) - 3; i > 0 && s[i-1] != '-'; i -= 3 {
		s = s[:i] + " " + s[i:]
	}
	return s
}

// Joined names a few things and counts the rest: a, b and 2 more.
func Joined(names []string, most int) string {
	if len(names) <= most {
		return strings.Join(names, ", ")
	}
	return strings.Join(names[:most], ", ") + " and " + strconv.Itoa(len(names)-most) + " more"
}
