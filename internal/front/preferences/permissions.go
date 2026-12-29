package preferences

import (
	"runtime"
	"slices"
	"strings"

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
	// unusable is why the file cannot be used, as it was read last.
	unusable error
	// refused is why changes were not made. It stays until a person changes something
	// again, however often the file is read meanwhile. unheard says that nobody was told.
	refused []error
	unheard bool

	waiting []edit
	saving  bool
	// turn counts the times the file was asked. Only the last answer is about the file as
	// it is.
	turn int
}

// edit is a change for a store, which knows the folders it may open.
type edit func(assistants.Store) assistants.Edit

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

// Read lets the assistants plan and read files, or stops them. Both begin anew where the
// file cannot be used: that is how a person gives the permission again, or takes all of it
// away.
func (p *Permissions) Read(on bool) {
	p.change(func(assistants.Store) assistants.Edit {
		return func(set assistants.Settings, _ error) (assistants.Settings, error) {
			set.Read = on
			return set, nil
		}
	})
}

// Act lets them make files.
func (p *Permissions) Act(on bool) {
	p.partly(func(_ assistants.Store, set assistants.Settings) (assistants.Settings, error) {
		set.Act = on
		return set, nil
	})
}

// Open opens a folder to them. One that holds more than test files is refused.
func (p *Permissions) Open(folder string) {
	p.partly(func(in assistants.Store, set assistants.Settings) (assistants.Settings, error) {
		full, err := in.Folder(folder)
		if err != nil {
			return set, err
		}
		return set.With(full), nil
	})
}

// Close takes a folder off the list.
func (p *Permissions) Close(folder string) {
	p.partly(func(_ assistants.Store, set assistants.Settings) (assistants.Settings, error) {
		left, _, err := set.Closed(folder)
		return left, err
	})
}

func (p *Permissions) partly(do func(assistants.Store, assistants.Settings) (assistants.Settings, error)) {
	p.change(func(in assistants.Store) assistants.Edit {
		return assistants.Partly(func(set assistants.Settings) (assistants.Settings, error) { return do(in, set) })
	})
}

func (p *Permissions) change(one edit) {
	p.waiting = append(p.waiting, one)
	if !p.saving {
		p.refused, p.unheard = nil, false
		p.next()
	}
	p.changed()
}

func (p *Permissions) next() {
	edits := p.waiting
	p.waiting, p.saving = nil, true
	p.begin(edits)
}

// begin makes changes beside the surface, one after the other, and reads what the file
// says then.
func (p *Permissions) begin(edits []edit) {
	p.turn++
	turn := p.turn
	jobs.Beside(p.post, func() {
		var set assistants.Settings
		var refused []error
		store, unusable := p.store()
		if unusable == nil {
			refused = made(store, edits)
			set, unusable = store.Load()
		} else if len(edits) > 0 {
			refused = []error{unusable}
		}
		p.post(func() { p.came(turn, set, unusable, refused) })
	})
}

// came takes in what the file says, unless it was asked again since.
func (p *Permissions) came(turn int, set assistants.Settings, unusable error, refused []error) {
	if turn != p.turn {
		return
	}
	p.Set, p.Known, p.unusable, p.saving = set, true, unusable, false
	p.refused = append(p.refused, refused...)
	p.unheard = p.unheard || len(refused) > 0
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

// Trouble is what a person has to know about the permissions: that a change was not made,
// or that the file cannot be used, with why. Both are empty while all is well.
func (p *Permissions) Trouble() (title, why string) {
	switch {
	case len(p.refused) > 0:
		return words.PermissionNotSaved, sentences(p.refused)
	case p.unusable != nil:
		return words.PermissionUnread, sentences([]error{p.unusable})
	}
	return "", ""
}

// Unheard says that a change was not made, once: whoever asks tells the person.
func (p *Permissions) Unheard() bool {
	if p.saving || !p.unheard {
		return false
	}
	p.unheard = false
	return true
}

// sentences are refusals for a person, each of them once.
func sentences(refused []error) string {
	var out []string
	for _, err := range refused {
		if says := words.Sentence(core.ShownText(text.Refusal(err, ""))); !slices.Contains(out, says) {
			out = append(out, says)
		}
	}
	return strings.Join(out, " ")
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

// made makes the changes one after the other and answers why some were not. One that is
// refused keeps no other from being made: somebody who takes a permission away right after
// a folder was refused has taken it away.
func made(store assistants.Store, edits []edit) (refused []error) {
	for _, one := range edits {
		if _, err := store.Change(one(store)); err != nil {
			refused = append(refused, err)
		}
	}
	return refused
}
