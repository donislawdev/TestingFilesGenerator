package window

import (
	"runtime"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"github.com/donislawdev/TestingFilesGenerator/internal/assistants"
	"github.com/donislawdev/TestingFilesGenerator/internal/commandline"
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

	app  *parts.Chooser
	apps map[string]assistants.App
	// how is what to do with the text of the app chosen.
	how *parts.QuietText
	// looking is the search for tfg on a worker, waited for by a guard, and
	// searching says one is under way. See copying for why it is on one.
	looking   sync.WaitGroup
	searching bool

	// showing is true while the section puts what is allowed on its switches,
	// when their callbacks must not write it back.
	showing bool
	object  fyne.CanvasObject
}

// settingAssistantFolder names the list of folders among the fields, so a folder
// that is refused is refused under it.
const settingAssistantFolder = "assistants-folder"

func newAssistantsPreference(h Host) *assistantsPreference {
	a := &assistantsPreference{host: h, store: h.Assistants(), fields: parts.NewFields(), apps: map[string]assistants.App{}}
	a.changes = &permissionWriter{store: a.store, written: func() { fyne.Do(a.reload) }}
	a.read = parts.NewToggle(func(on bool) { a.change(func(s *assistants.Settings) error { s.Read = on; return nil }) })
	a.act = parts.NewToggle(func(on bool) { a.change(func(s *assistants.Settings) error { s.Act = on; return nil }) })
	a.folders = parts.Column(parts.GapLabel)
	a.problem, a.state = parts.NewErrorArea(), quietLine()

	var names []string
	for _, app := range assistants.Apps() {
		name := app.Name
		if name == "" {
			name = text.AssistantOther()
		}
		names, a.apps[name] = append(names, name), app
	}
	a.app = parts.NewChooser(names, nil)
	a.app.SetSelected(names[0])
	a.app.OnChanged = func(string) { a.how.SetText(a.howTo()) }
	a.how = quietLine()
	a.how.SetText(a.howTo())
	a.reload()

	a.object = parts.Section(text.SectionAssistants(),
		parts.Prose(text.AssistantsScope()),
		parts.Grid(
			a.fields.AddToggle("assistants-read", text.FieldAssistantsRead(), "", parts.NoDetail, a.read),
			a.fields.AddToggle("assistants-act", text.FieldAssistantsAct(), "", parts.NoDetail, a.act),
			parts.Wide(a.fields.Add(settingAssistantFolder, text.FieldAssistantsFolders(), "", parts.NoDetail, a.folders)),
		),
		container.NewHBox(parts.NewButton(parts.Secondary, text.ButtonAddFolder(), a.addFolder)),
		a.problem.Object(),
		a.state,
		parts.Grid(a.fields.Named(text.FieldAssistantApp(), parts.NoDetail, parts.Menu(a.app))),
		container.NewHBox(parts.NewButton(parts.Secondary, text.ButtonCopySetup(), a.copySetup)),
		a.how,
	)
	return a
}

// quietLine is a sentence under a control that changes with it.
func quietLine() *parts.QuietText {
	line := parts.NewQuietText("")
	line.Wrapping = fyne.TextWrapWord
	return line
}

// change has one press written, and says so until the file is read back: the
// switch has moved already, and what it stands for is not so yet.
func (a *assistantsPreference) change(what permissionChange) {
	if a.showing {
		return
	}
	a.state.SetText(text.AssistantsSaving())
	a.changes.put(what)
}

// reload shows what the file says, and why the last press did not take when it
// did not. While a press is still being written it does nothing, because the
// file is about to say something else, and the end of the writing comes here.
func (a *assistantsPreference) reload() {
	if a.changes.atWork() {
		return
	}
	set, wrong := a.store.Load()
	if failed := a.changes.wentWrong(); failed != nil {
		wrong = failed
	}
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
	a.problem.Say(core.ShownText(text.Refusal(wrong, "")))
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
	a.fields.Clear(settingAssistantFolder)
	a.change(func(s *assistants.Settings) (err error) {
		*s, _, err = s.Closed(folder)
		return err
	})
}

// addFolder asks for a folder and opens it to assistants, or says under the list
// why it is not one to give.
func (a *assistantsPreference) addFolder() {
	a.host.ChooseDirectory("", func(chosen string) {
		if chosen == "" {
			return
		}
		folder, err := a.store.Folder(chosen)
		if err != nil {
			a.fields.Mark(settingAssistantFolder, err)
			return
		}
		a.fields.Clear(settingAssistantFolder)
		a.change(func(s *assistants.Settings) error { *s = s.With(folder); return nil })
	})
}

// chosenApp is the app the list shows.
func (a *assistantsPreference) chosenApp() assistants.App { return a.apps[a.app.Selected] }

func (a *assistantsPreference) howTo() string { return text.Sentence(a.chosenApp().HowTo()) }

// copySetup puts the text for the app chosen on the clipboard, with the full path
// of tfg in it, because an app starts its servers without the PATH of a
// terminal. Where tfg is, is asked on a worker, one search at a time - a folder
// of PATH on a computer that does not answer holds it for 21 s (copying.press).
func (a *assistantsPreference) copySetup() {
	if a.searching {
		return
	}
	a.searching = true
	a.looking.Add(1)
	go func() {
		defer a.looking.Done()
		program := commandline.Locate(thisSystem())
		fyne.Do(func() { a.copied(program) })
	}()
}

func (a *assistantsPreference) copied(program commandline.Program) {
	a.searching = false
	if program.Where == commandline.Missing {
		a.how.SetText(text.AssistantWithoutTfg())
		return
	}
	a.host.Copy(a.chosenApp().Setup(assistants.Program(program.Path(), runtime.GOOS), runtime.GOOS))
	a.how.SetText(text.AssistantCopied(a.howTo()))
}
