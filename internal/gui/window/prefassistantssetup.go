package window

import (
	"runtime"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"github.com/donislawdev/TestingFilesGenerator/internal/assistants"
	"github.com/donislawdev/TestingFilesGenerator/internal/commandline"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/command"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/parts"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// assistantSetup is the part of the AI assistants section that adds this program
// to an assistant app: the list of apps, the button that copies the text for the
// one chosen, and what to do with that text.
type assistantSetup struct {
	host Host
	app  *parts.Chooser
	apps map[string]assistants.App
	// how is what to do with the text of the app chosen.
	how *parts.QuietText
	// looking is the search for tfg on a worker, waited for by a guard, and
	// searching says one is under way. See copying for why it is on one.
	looking   sync.WaitGroup
	searching bool
}

func newAssistantSetup(h Host) *assistantSetup {
	s := &assistantSetup{host: h, apps: map[string]assistants.App{}}
	var names []string
	for _, app := range assistants.Apps() {
		name := app.Name
		if name == "" {
			name = text.AssistantOther()
		}
		names, s.apps[name] = append(names, name), app
	}
	s.app = parts.NewChooser(names, nil)
	s.app.SetSelected(names[0])
	s.app.OnChanged = func(string) { s.how.SetText(s.howTo()) }
	s.how = quietLine()
	s.how.SetText(s.howTo())
	return s
}

// rows is what the section ends with.
func (s *assistantSetup) rows(fields *parts.Fields) []fyne.CanvasObject {
	return []fyne.CanvasObject{
		parts.Grid(fields.Named(text.FieldAssistantApp(), parts.NoDetail, parts.Menu(s.app))),
		container.NewHBox(parts.NewButton(parts.Secondary, text.ButtonCopySetup(), s.copySetup)),
		s.how,
	}
}

// chosen is the app the list shows.
func (s *assistantSetup) chosen() assistants.App { return s.apps[s.app.Selected] }

func (s *assistantSetup) howTo() string { return text.Sentence(s.chosen().HowTo()) }

// copySetup puts the text for the app chosen on the clipboard, with the full path
// of tfg in it, because an app starts its servers without the PATH of a
// terminal. Where tfg is, is asked on a worker, one search at a time - a folder
// of PATH on a computer that does not answer holds it for 21 s (copying.press).
func (s *assistantSetup) copySetup() {
	if s.searching {
		return
	}
	s.searching = true
	s.looking.Add(1)
	go func() {
		defer s.looking.Done()
		program := commandline.Locate(command.ThisSystem())
		fyne.Do(func() { s.copied(program) })
	}()
}

func (s *assistantSetup) copied(program commandline.Program) {
	s.searching = false
	if program.Where == commandline.Missing {
		s.how.SetText(text.AssistantWithoutTfg())
		return
	}
	s.host.Copy(s.chosen().Setup(assistants.Program(program.Path(), runtime.GOOS), runtime.GOOS))
	s.how.SetText(text.AssistantCopied(s.howTo()))
}
