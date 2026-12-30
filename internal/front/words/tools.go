package words

import (
	"strings"
	"unicode"
)

// The screen of tools.
const (
	PlaceTools = "Tools"
	TipTools   = "Jobs on files you already have, such as checking an archive or shrinking photos."
	DoesTools  = "Goes to Tools."
	ToolsBody  = "Jobs on files you already have"

	WorkOnTitle   = "What to work on"
	SettingsTitle = "How to do it"
	DoesTitle     = "What it does"
	ShowsTitle    = "It shows you"

	EmptyFile   = "Path of the file"
	EmptyFolder = "Path of the folder"
	EmptyMany   = "One path on each line"

	ChooseFile   = "Choose a file"
	ChooseFolder = "Choose a folder"
	AddFile      = "Add a file"
	AddFolder    = "Add a folder"
	UseFile      = "Use this file"
	TipAddTo     = "Puts it on the list, under what is there already."

	ToolReady      = "Ready to start"
	OnlyReads      = "It only reads. Nothing on your disk is changed."
	ToolCannot     = "This cannot start yet"
	TipCopyTool    = "Copies the command that does the same in a terminal or in CI."
	TipStopTool    = "Stops the tool. Files it has finished stay."
	StartingNow    = "Starting..."
	ToolFinished   = "Finished"
	AnswerReady    = "The answer is ready"
	FilesReady     = "The new files are ready"
	NoFiles        = "No new file was needed"
	NoFilesMade    = "No new file was written"
	ToolNotWhole   = "Finished, but a part could not be done"
	SeeAnswer      = "See the answer"
	CopyAll        = "Copy the answer"
	TipCopyAll     = "Copies the whole answer, with every row and every path in full."
	Copy           = "Copy"
	CopiedOne      = "Copied"
	AnswerCopied   = "The whole answer is copied"
	NothingChanged = "Nothing on your disk was changed."
	SummaryTitle   = "Summary"
	TipSummary     = "Shows what the tool found in all, beside the table."
	AnotherFile    = "Another file"
	AnotherFolder  = "Another folder"
	TipAnother     = "Choose something else to do the same with. Everything else you set stays."
	OlderAnswer    = "This answer is about the earlier settings"
	OlderBody      = "You changed something since. Go back to the form and start the tool again for a new answer."
	CloseTool      = "A tool is still working"
	CloseToolBody  = "Close the window and it stops without an answer. Files it has finished stay, and no file is left half written."
	CloseToolNo    = "Keep it working"
	CloseBothBody  = "The tool that is working stops too."
)

// ChooseToStart says which box is still empty. what is the name of that box.
func ChooseToStart(what string) string { return "Choose the " + InSentence(what) + " to start" }

// NewFilesIn says where a tool put what it made.
func NewFilesIn(folder string) string { return "New files are in " + folder }

// CopyOf says what a button copies. what is the name of that thing.
func CopyOf(what string) string { return "Copies this: " + InSentence(what) }

// AboutPath says what an answer is about.
func AboutPath(path string) string { return "About " + path }

// AboutPaths is the same for several.
func AboutPaths(first string, more int) string {
	return "About " + first + " and " + Grouped(int64(more)) + " more"
}

// toolSays is what a tool does where its own sentence speaks of the command line.
var toolSays = map[string]string{
	"api-requests": "Writes the requests that send your files to an address, for curl, Postman, Bruno, k6 or JMeter. " +
		"Nothing is sent until you run them.",
	"api-judge": "Reads what the requests printed when you ran them, and says which files did not get the answer the manifest expects, and why.",
	"checksum-write": "Writes the checksum of every file in a folder into one file beside them. " +
		"Later, Verify a folder tells you whether anything has changed.",
	"checksum-check": "Reads a checksum file, such as SHA256SUMS, and checks every file it lists. Files it does not list are not looked at.",
}

// ToolSays is what a tool does, for a person at a screen. detail is the sentence of the
// register.
func ToolSays(id, detail string) string {
	if said, own := toolSays[id]; own {
		return said
	}
	return detail
}

// wideColon is the colon of Chinese and Japanese.
const wideColon = 0xFF1A

// Named is a sentence that a list follows, as the name of that list.
func Named(sentence string) string {
	return strings.TrimRightFunc(sentence, func(r rune) bool { return r == ':' || r == wideColon || unicode.IsSpace(r) })
}

// CountOf is the name of a list with how long it is.
func CountOf(name string, count int) string { return name + " (" + Grouped(int64(count)) + ")" }
