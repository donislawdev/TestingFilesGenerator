package preferences

import (
	"runtime"

	"github.com/donislawdev/TestingFilesGenerator/internal/assistants"
	"github.com/donislawdev/TestingFilesGenerator/internal/commandline"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/command"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/jobs"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/page"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// Permissions is what AI assistants may do on this computer, as a person changes it.
//
// What a screen shows is what the file says, and never what somebody hoped it would: a
// change goes to the disk first, and the file is read again after it. All of it belongs to
// the thread of the surface.
type Permissions struct {
	store func() (assistants.Store, error)
	post  func(func())
	// changed hears that there is something new to show.
	changed func()

	// Set is what is allowed. Known says that the file was read, and until then nothing
	// can be changed.
	Set   assistants.Settings
	Known bool
	// Wrong is why the last change was not made, or why the file cannot be used.
	Wrong error
	// Lost says that a change was not saved.
	Lost bool

	waiting []func(assistants.Store, *assistants.Settings) error
	saving  bool
	// turn counts the times the file was asked. Only the last answer is about the file as
	// it is.
	turn int
}

// NewPermissions is that, before the file is read. store finds the file.
func NewPermissions(store func() (assistants.Store, error), post func(func()), changed func()) *Permissions {
	return &Permissions{store: store, post: post, changed: changed}
}

// Saving says that a change is on its way to the disk.
func (p *Permissions) Saving() bool { return p.saving }

// Look reads the file again, because the command line or another window may have changed it.
func (p *Permissions) Look() {
	if !p.saving {
		p.begin(nil)
	}
}

// Read lets the assistants plan and read files, or stops them.
func (p *Permissions) Read(on bool) {
	p.change(func(_ assistants.Store, s *assistants.Settings) error { s.Read = on; return nil })
}

// Act lets them make files.
func (p *Permissions) Act(on bool) {
	p.change(func(_ assistants.Store, s *assistants.Settings) error { s.Act = on; return nil })
}

// Open opens a folder to them. One that holds more than test files is refused.
func (p *Permissions) Open(folder string) {
	p.change(func(in assistants.Store, s *assistants.Settings) error {
		full, err := in.Folder(folder)
		if err == nil {
			*s = s.With(full)
		}
		return err
	})
}

// Close takes a folder off the list.
func (p *Permissions) Close(folder string) {
	p.change(func(_ assistants.Store, s *assistants.Settings) (err error) {
		*s, _, err = s.Closed(folder)
		return err
	})
}

func (p *Permissions) change(edit func(assistants.Store, *assistants.Settings) error) {
	p.waiting = append(p.waiting, edit)
	if !p.saving {
		p.next()
	}
	p.changed()
}

func (p *Permissions) next() {
	edits := p.waiting
	p.waiting, p.saving, p.Lost = nil, true, false
	p.begin(edits)
}

// begin makes changes beside the surface, one after the other, and reads what the file
// says then.
func (p *Permissions) begin(edits []func(assistants.Store, *assistants.Settings) error) {
	p.turn++
	turn := p.turn
	jobs.Beside(p.post, func() {
		store, refused := p.store()
		if refused == nil {
			refused = made(store, edits)
		}
		lost := refused != nil && len(edits) > 0
		set, unusable := store.Load()
		if refused == nil {
			refused = unusable
		}
		p.post(func() { p.came(turn, set, refused, lost) })
	})
}

// came takes in what the file says, unless it was asked again since.
func (p *Permissions) came(turn int, set assistants.Settings, wrong error, lost bool) {
	if turn != p.turn {
		return
	}
	p.Set, p.Known, p.Wrong, p.Lost, p.saving = set, true, wrong, lost, false
	if len(p.waiting) > 0 {
		p.next()
	}
	p.changed()
}

// Card is the switches on the screen. The folders stand under them, because they are
// chosen and not typed.
func (p *Permissions) Card() page.Card {
	c := page.Card{ID: CardAssistants, Title: text.SectionAssistants(), Says: text.AssistantsScope()}
	if !p.Known {
		return c
	}
	fields := []page.Field{{At: KeyRead, Name: text.FieldAssistantsRead(), Kind: page.Switch, Value: onOff(p.Set.Read)}}
	if p.Set.Read {
		fields = append(fields, page.Field{At: KeyAct, Name: text.FieldAssistantsAct(), Kind: page.Switch, Value: onOff(p.Set.Act)})
	}
	c.Groups = []page.Group{{Fields: fields}}
	return c
}

func onOff(on bool) string {
	if on {
		return "true"
	}
	return "false"
}

// Says is what the assistants may do now, in a sentence.
func (p *Permissions) Says() string {
	switch {
	case !p.Known:
		return words.PermissionReading
	case p.saving:
		return text.AssistantsSaving()
	case !p.Set.Read:
		return text.AssistantsOff()
	case len(p.Set.Folders) == 0:
		return text.AssistantsNoFolder()
	case p.Set.Act:
		return text.AssistantsMayAct()
	}
	return text.AssistantsMayRead()
}

// Why is the last refusal for a person, or nothing.
func (p *Permissions) Why() string {
	if p.Wrong == nil {
		return ""
	}
	return words.Sentence(core.ShownText(text.Refusal(p.Wrong, "")))
}

// Setups are the assistants there is a setup for, by their ids.
func Setups() []page.Option {
	var out []page.Option
	for _, app := range assistants.Apps() {
		name := app.Name
		if name == "" {
			name = text.AssistantOther()
		}
		out = append(out, page.Option{Value: app.ID, Label: name})
	}
	return out
}

// HowTo says what to do with the setup of an assistant.
func HowTo(id string) string {
	app, _ := assistants.AppByID(id)
	return text.Sentence(app.HowTo())
}

// Setup is what connects an assistant with this program, for the clipboard, or false when
// tfg is not on this computer. It looks at every folder on PATH, so it runs beside a
// surface.
func Setup(id string) (string, bool) {
	program := commandline.Locate(command.ThisSystem())
	if program.Where == commandline.Missing {
		return "", false
	}
	app, _ := assistants.AppByID(id)
	return app.Setup(assistants.Program(program.Path(), runtime.GOOS), runtime.GOOS), true
}

// made makes the changes one after the other, up to the first that cannot be.
func made(store assistants.Store, edits []func(assistants.Store, *assistants.Settings) error) error {
	for _, edit := range edits {
		_, err := store.Change(func(set assistants.Settings, _ error) (assistants.Settings, error) {
			err := edit(store, &set)
			return set, err
		})
		if err != nil {
			return err
		}
	}
	return nil
}
