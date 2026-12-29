package text

// The words of the AI assistants section of the Preferences screen. What to do
// with the text for an app is not here: the command line says the same sentence,
// so it is one of the engine's (assistants.App.HowTo).

func SectionAssistants() string { return say("SectionAssistants", "AI assistants") }

// AssistantsScope says what the section is for before anything in it can be
// turned on: what an assistant gets and what it never gets.
func AssistantsScope() string {
	return say("AssistantsScope", "An assistant app on this computer, such as Claude Desktop, Codex or VS Code, can plan test files with this program and make them for you. Everything is off until you turn it on here, and only the folders you add are open to it. It never writes over a file and can remove only files it made itself.")
}

// AssistantsPrivacy says where what it reads goes, on its own, because that is not
// something this program can hold back.
func AssistantsPrivacy() string {
	return say("AssistantsPrivacy", "What it reads goes on to the company that runs the assistant, so add a folder made for test files.")
}

func FieldAssistantsRead() string {
	return say("FieldAssistantsRead", "Let assistants plan and read files")
}
func FieldAssistantsAct() string {
	return say("FieldAssistantsAct", "Let assistants make files")
}
func FieldAssistantsFolders() string {
	return say("FieldAssistantsFolders", "Folders open to assistants")
}

// AssistantsNoFolders stands in the list while it is empty.
func AssistantsNoFolders() string { return say("AssistantsNoFolders", "None yet.") }

func ButtonAddFolder() string { return say("ButtonAddFolder", "Add folder") }

// ButtonTakeOffList is beside a folder of the list. Not Remove, which beside the
// name of a folder reads as removing the folder.
func ButtonTakeOffList() string { return say("ButtonTakeOffList", "Take off the list") }

// The things the line under the list can say. Why a change did not take stands
// over it in red, and is one of the engine's sentences.
func AssistantsOff() string {
	return say("AssistantsOff", "Off. Assistants are not allowed to plan, read or make files.")
}
func AssistantsNoFolder() string {
	return say("AssistantsNoFolder", "Assistants can plan. They cannot read or make files until you add a folder.")
}
func AssistantsMayRead() string {
	return say("AssistantsMayRead", "Assistants can plan, and read files in the open folders.")
}
func AssistantsMayAct() string {
	return say("AssistantsMayAct", "Assistants can plan, and read and make files in the open folders.")
}

// AssistantsSaving stands there from a press until the change is in the file.
func AssistantsSaving() string { return say("AssistantsSaving", "Saving...") }

// AssistantsKeptOpen stands over why a change was not saved, when the window was
// being closed meanwhile.
func AssistantsKeptOpen() string {
	return say("AssistantsKeptOpen", "The window did not close, because your last change was not saved. Close it again to leave without it.")
}

func FieldAssistantApp() string { return say("FieldAssistantApp", "Assistant app") }

// AssistantOther is the last entry of the list of apps, for one that is not on it.
func AssistantOther() string  { return say("AssistantOther", "Another app") }
func ButtonCopySetup() string { return say("ButtonCopySetup", "Copy setup") }

// AssistantCopied is said once the text is on the clipboard, with what to do
// with it, which is the moment that sentence is needed.
func AssistantCopied(how string) string {
	return sayf("AssistantCopied", "Copied. {{.How}}", map[string]any{"How": how})
}

// AssistantWithoutTfg is a press of Copy setup on a computer with the window and
// no command line: the two are separate downloads, and an app starts the second.
func AssistantWithoutTfg() string {
	return say("AssistantWithoutTfg", "tfg was not found on this computer, so nothing was copied. Assistant apps start tfg, the command line of this program. Install it, or put the folder it is in on PATH, and press Copy setup again.")
}
