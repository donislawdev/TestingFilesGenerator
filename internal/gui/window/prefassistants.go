package window

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"github.com/donislawdev/TestingFilesGenerator/internal/assistants"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/parts"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// assistantsPreference is the AI assistants section of the Preferences screen:
// what an assistant app may do with this program, in which folders, and the text
// that adds the program to the app - docs/MCP-2026-12-22.md section 7.
//
// The window's half of tfg mcp allow, deny and config. Both write one file, so
// what the section shows is read back from it after every press and each time
// the screen is come back to, and never kept here: a switch that says off while
// an assistant can write would be worse than no switch.
type assistantsPreference struct {
	host  Host
	store assistants.Store
	// changes writes what is pressed, beside the window.
	changes *permissionWriter

	fields    *parts.Fields
	read, act *parts.Toggle
	folders   *fyne.Container
	// problem is why the permission file could not be read or written, and
	// state what is allowed now in one sentence. The second is never empty.
	problem *parts.ErrorArea
	state   *parts.QuietText

	// setup adds the program to an app.
	setup *assistantSetup
	// failed is what the section says about the last change that did not take.
	failed permissionFailure

	// showing is true while the section puts what is allowed on its switches,
	// when their callbacks must not write it back.
	showing bool
	object  fyne.CanvasObject
}

// settingAssistantFolder names the list of folders among the fields, so a folder
// that is refused is refused under it, and settingAssistantRead the switch the
// section starts with.
const (
	settingAssistantFolder = "assistants-folder"
	settingAssistantRead   = "assistants-read"
)

func newAssistantsPreference(h Host) *assistantsPreference {
	a := &assistantsPreference{host: h, store: h.Assistants(), fields: parts.NewFields(), setup: newAssistantSetup(h)}
	a.changes = &permissionWriter{store: a.store, written: func(came permissionOutcome) { fyne.Do(func() { a.came(came) }) }}
	a.read = parts.NewToggle(func(on bool) { a.edit(func(s *assistants.Settings) error { s.Read = on; return nil }) })
	a.act = parts.NewToggle(func(on bool) { a.edit(func(s *assistants.Settings) error { s.Act = on; return nil }) })
	a.folders = parts.Column(parts.GapLabel)
	a.problem, a.state = parts.NewErrorArea(), quietLine()

	// The file is not read here. The window opens on another screen, and coming
	// to this one reads it, so a home folder that is slow to answer does not
	// hold up the start.
	a.show(assistants.Settings{}, nil)

	allowed := []fyne.CanvasObject{
		parts.Prose(text.AssistantsScope()),
		parts.Grid(
			a.fields.AddToggle(settingAssistantRead, text.FieldAssistantsRead(), "", parts.NoDetail, a.read),
			a.fields.AddToggle("assistants-act", text.FieldAssistantsAct(), "", parts.NoDetail, a.act),
			parts.Wide(a.fields.Add(settingAssistantFolder, text.FieldAssistantsFolders(), "", parts.NoDetail, a.folders)),
		),
		container.NewHBox(parts.NewButton(parts.Secondary, text.ButtonAddFolder(), a.addFolder)),
		a.problem.Object(),
		a.state,
	}
	a.object = parts.Section(text.SectionAssistants(), append(allowed, a.setup.rows(a.fields)...)...)
	return a
}

// quietLine is a sentence under a control that changes with it.
func quietLine() *parts.QuietText {
	line := parts.NewQuietText("")
	line.Wrapping = fyne.TextWrapWord
	return line
}

// edit has a press written that changes what the file says.
func (a *assistantsPreference) edit(what func(*assistants.Settings) error) {
	a.change(permissionChange{edit: what})
}

// change has one press written, and says so until the file is read back: the
// switch has moved already, and what it stands for is not so yet. What was said
// about the press before it goes.
func (a *assistantsPreference) change(what permissionChange) {
	if a.showing {
		return
	}
	a.failed = permissionFailure{}
	a.fields.Clear(settingAssistantFolder)
	a.state.SetText(text.AssistantsSaving())
	a.changes.put(what)
}

// came is told what came of the presses written so far. When another was made
// since, what the file said is old news and the end of that one is shown.
func (a *assistantsPreference) came(o permissionOutcome) {
	if o.failed != nil {
		a.failed.why, a.failed.ofFolder = o.failed, o.ofFolder
	}
	if a.changes.ended(o.upTo) {
		a.show(o.set, o.unusable)
	}
}

// lookAgain shows what the file says now, unless a press is being written and
// about to change it.
//
// The file is read on the thread that draws, the one thing of this section that
// is. Read beside the window it would come a moment after the screen, and the
// switches would jump in front of the person who had just come to them. It is a
// few hundred bytes in the home folder, which the toolkit reads the window's own
// settings from in the same way.
func (a *assistantsPreference) lookAgain() {
	if !a.changes.saving() {
		a.show(a.store.Load())
	}
}

// show puts on the screen what is allowed, why the file cannot be used when it
// cannot, and why the last press did not take when it did not.
func (a *assistantsPreference) show(set assistants.Settings, unusable error) {
	a.showing = true
	a.read.SetChecked(set.Read)
	a.act.SetChecked(set.Act)
	a.showing = false
	if set.Read {
		a.act.Enable()
	} else {
		a.act.Disable()
	}
	a.showFolders(set.Folders)
	a.state.SetText(allowedSentence(set))
	a.sayProblem(unusable)
}

// sayProblem says what is wrong where a person looks for it: a folder that was
// refused under the list of folders, and everything else under the section.
func (a *assistantsPreference) sayProblem(unusable error) {
	wrong := unusable
	if a.failed.ofFolder {
		a.fields.Mark(settingAssistantFolder, a.failed.why)
	} else if a.failed.why != nil {
		wrong = a.failed.why
	}
	said := core.ShownText(text.Refusal(wrong, ""))
	if a.failed.keptOpen {
		said = strings.TrimSpace(text.AssistantsKeptOpen() + "\n" + said)
	}
	a.problem.Say(said)
}

// allowedSentence is what the switches and the folders come to together.
func allowedSentence(set assistants.Settings) string {
	switch {
	case !set.Read:
		return text.AssistantsOff()
	case len(set.Folders) == 0:
		return text.AssistantsNoFolder()
	case set.Act:
		return text.AssistantsMayAct()
	default:
		return text.AssistantsMayRead()
	}
}

func (a *assistantsPreference) showFolders(open []string) {
	a.folders.RemoveAll()
	if len(open) == 0 {
		a.folders.Add(parts.Prose(text.AssistantsNoFolders()))
	}
	for _, folder := range open {
		remove := parts.NewButton(parts.Secondary, text.ButtonTakeOffList(), func() { a.takeOffList(folder) })
		a.folders.Add(parts.WithButton(parts.Prose(core.Shown(folder)), remove))
	}
	a.folders.Refresh()
}

// takeOffList closes a folder to assistants.
func (a *assistantsPreference) takeOffList(folder string) {
	a.edit(func(s *assistants.Settings) (err error) {
		*s, _, err = s.Closed(folder)
		return err
	})
}

// addFolder asks for a folder and opens it to assistants, or says under the list
// why it is not one to give.
func (a *assistantsPreference) addFolder() {
	a.host.ChooseDirectory("", func(chosen string) {
		if chosen != "" {
			a.change(permissionChange{opens: chosen})
		}
	})
}
