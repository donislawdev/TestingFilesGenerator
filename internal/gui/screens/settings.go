package screens

import (
	"strconv"

	"github.com/donislawdev/TestingFilesGenerator/internal/assistants"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	guide "github.com/donislawdev/TestingFilesGenerator/internal/front/help"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/jobs"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/kept"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/page"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/preferences"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// settings is the screen of the program's own settings. Each works as soon as it is
// changed, and there is nothing to save or to agree to.
type settings struct {
	quiet
	app    *App
	form   *kit.Form
	memory *preferences.Memory
	// allowed is what AI assistants may do, and folders the part of its card that is no
	// field.
	allowed *preferences.Permissions
	folders *kit.Slot
	// noted is what the window remembers, with what it could not read of that.
	noted *kit.Slot
	// assistant is the one whose setup a person wants, and copying says that it is being
	// put together.
	assistant string
	copying   bool
}

const scrollSettings = "settings"

func newSettings(a *App) *settings {
	s := &settings{app: a, assistant: preferences.Setups()[0].Value}
	s.allowed = preferences.NewPermissions(s.store, a.on.Post, s.permitted)
	s.folders, s.noted = a.on.Slot(s.permissions), a.on.Slot(s.remembered)
	s.form = kit.NewForm(a.on, s.put, func(string) { /* no row can be added here */ })
	s.form.Under(preferences.CardAssistants, func() kit.Element { return s.folders.Element() })
	s.form.Under(preferences.CardRemembered, func() kit.Element { return s.noted.Element() })
	return s
}

func (s *settings) topic() guide.ID { return guide.Settings }

// open reads again what another program may have changed. It writes nothing.
func (s *settings) open() {
	s.app.goTo(words.PlaceSettings)()
	s.allowed.Look()
}

func (s *settings) cards() []page.Card {
	now, sizes := s.app.sys.Chosen(), s.app.sys.Offered()
	if s.memory == nil {
		s.memory = preferences.NewMemory(s.app.keep.Now().MemoryLimit(), core.MachineMemory)
	}
	return []page.Card{preferences.Sizes(now, sizes.Whole, len(sizes.Whole) < len(kit.WholeSizes), sizes.Text, sizes.SystemText), s.memory.Card(), s.allowed.Card(),
		preferences.Remembered(s.app.keep.Now().Resume)}
}

func (s *settings) screen() kit.Element {
	cards := s.form.Cards(s.cards())
	size, memory, assistants, noted := cards[0], cards[1], cards[2], cards[3]
	theme := kit.Card(kit.Title(words.ThemeTitle), kit.Looks(s.looks(), func(id string) { s.app.sys.Choose(kept.InTheme(id)) }))
	blocks := []kit.Element{theme, size, memory, assistants, noted}
	switch s.app.on.Room() {
	case kit.Usual:
		blocks = []kit.Element{theme, kit.Beside(kit.GapL, size.Share(), memory.Share()).Wide(), assistants, noted}
	case kit.Large:
		blocks = []kit.Element{kit.Columns(2.0/3, kit.Column(kit.GapL, theme, assistants), kit.Column(kit.GapL, size, memory, noted))}
	case kit.Tight, kit.Small:
	}
	return kit.Screen(kit.Heading(words.PlaceSettings, words.SettingsBody), kit.Scroll(scrollSettings, kit.Column(kit.GapL, blocks...)))
}

// looks are the themes, and the choice that follows the computer.
func (s *settings) looks() []kit.LookTile {
	worn := s.app.sys.Chosen().Theme
	all := kit.Themes()
	tiles := make([]kit.LookTile, 0, len(all)+1)
	for _, t := range all {
		tiles = append(tiles, kit.LookTile{ID: t.ID, Name: words.Theme(t.ID), Themes: []*kit.Theme{t}, Chosen: worn != kept.SameAsSystem && t == kit.ThemeNamed(worn)})
	}
	return append(tiles, kit.LookTile{ID: kept.SameAsSystem, Name: words.SameAsSystem, Chosen: worn == kept.SameAsSystem,
		Themes: []*kit.Theme{kit.ThemeOfSystem(true, false), kit.ThemeOfSystem(false, false)}})
}

// ---- a change

// sizeOf is what a size is chosen for, by its box.
var sizeOf = map[string]func(int) kept.Choice{preferences.KeyWhole: kept.InSize, preferences.KeyText: kept.WithText}

func (s *settings) put(at, value string) {
	switch at {
	case preferences.KeyWhole, preferences.KeyText:
		if chosen, err := strconv.Atoi(value); err == nil {
			s.app.sys.Choose(sizeOf[at](chosen))
		}
		return
	case preferences.KeyRead:
		s.allowed.Read(value == "true")
	case preferences.KeyAct:
		s.allowed.Act(value == "true")
	case preferences.KeyResume:
		s.app.keep.Change(func(k *kept.Kept) { k.Start(value == "true") })
		s.noted.Fill()
	default:
		s.memory.Put(at, value)
		limit := s.memory.Limit()
		s.app.keep.Change(func(k *kept.Kept) { k.Limit(limit) })
		s.app.limited()
		// A memory nobody could read is named there until one is chosen.
		s.noted.Fill()
	}
	s.show()
}

func (s *settings) show() {
	if s.app.at == words.PlaceSettings && !s.form.Show(s.cards()) {
		s.app.again()
	}
}

// ---- assistants

// store is where the permissions of AI assistants are.
func (s *settings) store() (assistants.Store, error) {
	if s.app.Assistants != nil {
		return *s.app.Assistants, nil
	}
	return assistants.Open()
}

// permitted hears that the file with the permissions was read or written.
func (s *settings) permitted() {
	s.app.exit.busy()
	if s.app.exit.leave() {
		return
	}
	// A window that waits for its work to stop says it when it is about to go. Said now, it
	// would close over the words.
	unheard := !s.app.exit.closing && s.allowed.Unheard()
	if s.app.at == words.PlaceSettings {
		s.show()
		s.folders.Fill()
		return
	}
	if unheard {
		// Somebody who took a permission away has to know that it is still given.
		title, why := s.allowed.Trouble()
		s.app.on.Tell(kit.Careful, title, why)
	}
}

// permissions is what stands under the switches: the folders the assistants work in, what
// they may do now, and how to connect one.
func (s *settings) permissions() kit.Element {
	now := s.allowed
	parts := []kit.Element{kit.Notice(kit.Plain, words.PrivacyTitle, text.AssistantsPrivacy())}
	if now.Known && now.Set.Read {
		parts = append(parts, s.opened()...)
	}
	parts = append(parts, kit.Hint(now.Says()))
	if title, why := now.Trouble(); why != "" {
		parts = append(parts, kit.Notice(kit.Careful, title, why))
	}
	if now.Known && now.Set.Read {
		parts = append(parts, kit.Line(), kit.Title(words.SetUpTitle), s.setup())
	}
	return kit.Column(kit.GapM, parts...).Wide()
}

func (s *settings) opened() []kit.Element {
	parts := []kit.Element{kit.Title(text.FieldAssistantsFolders())}
	if len(s.allowed.Set.Folders) == 0 {
		parts = append(parts, kit.Hint(text.AssistantsNoFolders()))
	}
	for _, folder := range s.allowed.Set.Folders {
		says := core.Shown(folder)
		parts = append(parts, kit.Row(kit.GapS, kit.Path(says, says).Grow(), kit.Button(kit.Press{Name: "close " + folder, Word: text.ButtonTakeOffList(), Rank: kit.Inline,
			Do: func() { s.allowed.Close(folder) }})).Wide())
	}
	return append(parts, kit.Row(0, kit.Button(kit.Press{Word: text.ButtonAddFolder(), Icon: "content-add", Do: func() {
		s.app.sys.AskFor(Wanted{As: AFolder, Title: words.ChooseOpen, Yes: words.UseFolder, From: s.app.keep.Now().Folder}, s.allowed.Open)
	}})))
}

func (s *settings) setup() kit.Element {
	pick := kit.Pick(text.FieldAssistantApp(), s.assistant, optionsOf(preferences.Setups()), func(id string) {
		s.assistant = id
		s.folders.Fill()
	})
	copyIt := kit.Button(kit.Press{Word: text.ButtonCopySetup(), Icon: "content-copy", Do: s.copySetup})
	return kit.Column(kit.GapM, kit.Row(kit.GapS, pick, copyIt), kit.Hint(preferences.HowTo(s.assistant))).Wide()
}

func optionsOf(all []page.Option) []kit.Option {
	out := make([]kit.Option, len(all))
	for i, o := range all {
		out[i] = kit.Option(o)
	}
	return out
}

func (s *settings) copySetup() {
	if s.copying {
		return
	}
	s.copying = true
	of, on := s.assistant, s.app.on
	jobs.Beside(on.Post, func() {
		setup, found := preferences.Setup(of)
		on.Post(func() { s.found(setup, found) })
	})
}

// found takes in the setup somebody asked for, or that there is no tfg to set up.
func (s *settings) found(setup string, found bool) {
	s.copying = false
	on := s.app.on
	if !found {
		on.Tell(kit.Careful, words.SetupNotCopied, text.AssistantWithoutTfg())
		return
	}
	s.app.sys.Copy(setup, func() { on.Tell(kit.Fine, words.SetupCopied, "") })
}

// ---- what the window remembers

// remembered is what stands under the switch: what could not be read, the file, and the way
// to clear it.
func (s *settings) remembered() kit.Element {
	path := s.app.keep.Path()
	var parts []kit.Element
	if unread := s.app.keep.Now().UnreadChoices(); len(unread) > 0 {
		parts = append(parts, kit.Notice(kit.Careful, words.SettingsUnread, words.SettingsUnreadBody(core.Shown(path), unreadSaid(unread))))
	}
	if path != "" {
		parts = append(parts, kit.Path(words.KeptIn(core.Shown(path)), core.Shown(path)))
	}
	return kit.Column(kit.GapM, append(parts, kit.Row(0, kit.Button(kit.Press{Word: words.ForgetAll, Icon: "delete", Do: func() {
		s.app.on.Ask(kit.Ask{Title: words.ForgetAsk, Body: words.ForgetBody, Yes: words.ForgetYes, No: words.ForgetNo, Deletes: true, Do: s.forget})
	}})))...).Wide()
}

func (s *settings) forget() {
	s.app.keep.forget(func() { s.app.on.Tell(kit.Fine, words.Forgotten, words.ForgottenBody) })
	s.app.side.fit()
	s.memory = nil
	s.app.limited()
	s.app.sys.Choose(kept.InTheme(""), kept.InSize(0), kept.WithText(0))
	s.show()
}
