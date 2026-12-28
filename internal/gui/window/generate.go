package window

import (
	"errors"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"github.com/donislawdev/TestingFilesGenerator/internal/assistants"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/damage"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
	// The formats register themselves when this package is pulled in, and
	// without it the registry the menu is built from is empty.
	//
	// Found by running the built window rather than by any test, on 2026-08-05.
	// The list said "(Select one)" and had nothing under it, while every guard
	// was green - because the guard package pulls the registrations in for its
	// own use, so the registry is full there and was empty in the binary
	// somebody would actually be handed. The command line has carried the same
	// line in internal/cli since the beginning.
	_ "github.com/donislawdev/TestingFilesGenerator/internal/format/all"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/parts"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// Host is what a screen needs of the window it lives in.
//
// An interface with three methods rather than fyne.Window, and the reason is
// testable rather than tidy: a screen that took the whole window would need a
// real one to be exercised, and a real one needs a C compiler and a graphics
// environment. fyne.Window satisfies this, and so does a stand in that records
// what it was handed - which is what lets a guard close the window mid run on a
// machine with no screen.
type Host interface {
	SetContent(fyne.CanvasObject)
	SetCloseIntercept(func())
	Close()
	// ChooseDirectory asks the person where the files should go and calls back
	// with what they picked, or with nothing at all if they changed their mind.
	// from is what the box holds, and the picker opens in the folder nearest
	// to it (core.NearestFolder), so a person who typed part of a path or
	// picked a folder before starts there rather than where the toolkit starts.
	//
	// It always calls back, and that is the contract rather than an accident.
	// An implementation that stays silent on cancel leaves the caller unable to
	// tell "cancelled" from "still open", and it also leaves the caller's
	// handling of the empty answer as code no test can reach - which is how a
	// field ends up cleared by a cancelled picker with nothing to catch it.
	//
	// Here rather than in the screens because it is the one thing a screen
	// needs that only a real window can do. A stand in answers it with a path,
	// which is what lets a guard press the button on a machine with no screen.
	ChooseDirectory(from string, chosen func(string))

	// ChooseFile asks the person for one existing file, for a tool on the Tools
	// tab to read, and calls back with its path or with nothing - always, for
	// the reason ChooseDirectory gives. It opens beside from as that does.
	ChooseFile(from string, chosen func(string))

	// ChooseRecipe is ChooseFile for a recipe to open: the chooser offers
	// recipes first and every file after them, and calls back the same way.
	ChooseRecipe(from string, chosen func(string))

	// SetOnDropped takes the one function the toolkit calls when folders or
	// files are dropped onto the window, with where they landed. fyne.Window
	// has it, and a stand in keeps the function so a guard can drop onto a
	// window that has no screen - the toolkit's own test window throws it
	// away (fyne v2.8.2, test/window.go). See dropping.go.
	SetOnDropped(func(fyne.Position, []fyne.URI))

	// Copy puts text on the system's clipboard, on a press somebody made - the
	// checksum a tool worked out, so it can be pasted where it is needed. Only
	// a real window has a clipboard to put it on, and a stand in records it.
	Copy(text string)

	// Canvas is what the screens need for the keyboard: a shortcut is registered
	// on it, and so is where the keyboard starts.
	//
	// It widens this interface, which was deliberately narrow, so the reason is
	// worth stating. Everything else here is a thing only a real window can DO,
	// and a stand in answers it by recording. The keyboard is different: a
	// shortcut has to be registered somewhere the toolkit will look, and the
	// toolkit looks at the canvas. A stand in can hold one - the test driver
	// ships a windowless canvas that carries a shortcut handler - so this stays
	// answerable without a screen, which is the property that mattered.
	Canvas() fyne.Canvas

	// Remembered is the handful of things this window keeps between runs.
	//
	// Here for the same reason as Canvas: only a real window can store anything,
	// because the store belongs to the application the desktop knows about - and
	// a stand in answers it from a map, which is what lets a guard say what was
	// remembered without writing to anybody's disk. See remembered.go for what
	// is kept, what is deliberately not, and what it costs.
	Remembered() Remembered

	// Assistants is where the person's permission for AI assistants is kept.
	//
	// Asked of the window rather than opened by the screen, so a stand in
	// answers with a file of its own and no guard and no picture reads or
	// writes what the person at this computer allowed.
	Assistants() assistants.Store

	// OpenFolder asks the desktop to show a directory.
	//
	// Separate from OpenLink although both end at the same call, because a
	// screen has a PATH and the system takes an address - and turning one into
	// the other is not string concatenation. Measured on 2026-08-25 with
	// tools/probes/fileuri: the toolkit's own storage.NewFileURI escapes
	// nothing, so a directory called "a#b&c" arrives truncated at the hash and
	// a directory with a space arrives with the space in it. Building that
	// address belongs to the one place that knows what system this is.
	OpenFolder(path string)

	// OpenFile asks the desktop to open one file with whatever it opens that
	// kind with. The manifest of a finished run is the only thing the window
	// offers this way.
	//
	// Separate from OpenFolder although both end at the same call, because
	// they are not the same thing to the person pressing: a folder opens in a
	// file manager every desktop has, and a file opens in whatever is
	// registered for its kind - which on a machine where nothing is
	// registered for .json is a dialog asking what to use. Measured on this
	// machine on 2026-09-23: .json has no association of its own in the
	// registry and the manifest still opened, in the editor registered for
	// it. Two names rather than one keep that difference where somebody
	// reading this can see it.
	OpenFile(path string)

	// OpenLink hands an address to whatever the desktop uses for the web.
	//
	// The program does not fetch it. It asks the system to, on a press somebody
	// made, and sends nothing - which is the line untouchable rule 8 draws and
	// the reason a Donate button does not break it. See the rule for the
	// wording, and TestTheDonateButtonOpensTheSupportPage for the guard.
	//
	// On the interface for the same reason as the picker above: only a real
	// window can do it, and a stand in records the address instead - so a guard
	// can press the button on a machine with no browser and still ask where it
	// was going to go.
	OpenLink(url string)

	// Later runs something on the interface thread after a while, and hands
	// back the way to call it off. What the busy face waits on - see
	// BusyFaceAfter.
	//
	// On the interface rather than a timer in the screens, and it is the
	// same reason as Canvas: only a real window owns the thread that draws,
	// and only it can promise that a function fired by a clock lands there.
	// A stand in keeps the function and fires it when the guard says, which
	// is what lets a guard see the screen BEFORE the face arrives - under the
	// test driver a timer's goroutine would be a second writer to widgets
	// the guard is reading, and the race detector would be right.
	Later(after time.Duration, then func()) (callOff func())

	// SoftwareRendering reports whether this window is drawn by the software
	// renderer shipped beside the program rather than by the graphics driver.
	//
	// Only the real window knows, because only the process that loaded the
	// renderer does - a stand in answers whatever a guard set. The About
	// screen says so when it is true and nothing when it is not, because a
	// window drawn in software is slower and the person should be able to
	// read why, in the place they go to read what this program is.
	SoftwareRendering() bool

	// SettingsFolder is the folder the toolkit keeps this window's state in,
	// as the system spells it - what the Preferences screen names under "What
	// this window remembers", so a person can see the file rather than take a
	// sentence's word for it.
	SettingsFolder() string

	// SystemLanguage is the language the desktop is set to, as a tag such as
	// pl-PL, and empty when the system does not say. The Preferences screen
	// names what "Same as the system" comes to on this machine with it.
	SystemLanguage() string

	// MachineMemory is how much memory this machine gives the program, which
	// the memory setting's auto halves - core.MachineMemory in the real
	// window. Asked through here so the Preferences screen can say what auto
	// comes to on this machine, and a guard can draw that screen with a number
	// of its own rather than with the memory of whichever runner it is on.
	MachineMemory() (int64, error)

	// RestartWhenClosed asks for this program to start again once this window
	// has closed - the second half of Restart now, after the screens have
	// closed the window the way a person closing it does. Starting the new
	// one only after the old one is gone is what makes the new window find
	// everything the old one wrote down as it went: the output folder and the
	// size are written at the close, not before.
	RestartWhenClosed()
}

// Generate is the screen that produces files from settings somebody chose.
//
// One target: a format, a size, how many, where they go. The preset screen
// beside it is the other way in - a named question rather than a set of
// numbers - and the two share everything after "what should be produced".
type Generate struct {
	*runner

	host Host

	formatPick *parts.Chooser
	size       *parts.Entry
	sizing     singleSizing
	count      *parts.Entry
	id         *parts.Entry
	name       *parts.Entry
	outputFolder
	seed  *parts.Entry
	label *parts.Toggle

	// props are the fields drawn from whatever the chosen format declares, and
	// propBox is where they are put. Rebuilt on every change of format, because
	// the settings of a PNG are not the settings of a WAV.
	props   []parts.PropertyField
	propBox *fyne.Container

	// What to break about the files, in one piece rather than five fields.
	//
	// Grouped because the type ceiling is a real limit and the answer to it is
	// to move state out rather than raise the number - and because these five
	// are one thing: a menu, the fields whatever it chose declares, the box
	// they sit in and whether that box is folded away.
	damage damagePanel
	// settings is the fold those fields are put in, and settingsFolded is
	// whether it is away. The flag lives on the screen rather than in the fold
	// because the fold is built again on every change of format - one that
	// remembered nothing would spring open the moment somebody looked at
	// another format, which is the opposite of what folding it was for.
	//
	// It starts folded. The owner's decision of 2026-08-25: what a format
	// declares is optional, the boxes say so themselves, and the block is
	// 248 px of a screen that had 832 px of form in 849 px of room (O98).
	settings       *parts.Folding
	settingsFolded bool
	// ready says the screen is far enough built for a change of format to
	// redraw anything. Setting the first selection fires the callback from
	// inside buildFields, before the mark below exists and before the fields
	// that never move have been registered - so without this the settings of
	// the opening format are registered twice and a refusal about one of them
	// lands under a box that is not the one it is about. It only showed when a
	// format declaring settings became the first in the menu.
	ready bool
	// fixed is how many fields this screen has before a format declares any.
	// What comes after is thrown away and drawn again on every change.
	fixed int

	// tips is the sheet the field explanations are drawn on. One per screen,
	// because a window holds every screen at once and an explanation has to
	// land on the one somebody is looking at.
	tips *parts.Tips

	body fyne.CanvasObject
}

// NewGenerate builds the screen. links are the buttons to the other screens.
func NewGenerate(host Host, links ...fyne.CanvasObject) *Generate {
	g := &Generate{runner: newRunner(host.Later, host.Remembered, host.MachineMemory), host: host, tips: parts.NewTips(), settingsFolded: true}
	g.runner.settle = watchedSettle(host, g.runner, g.settle)
	g.runner.offer.through(host)
	copyBtn := offerCopy(g.runner, host, g.commandLine)
	// This screen is one target and draws its boxes under the bare key, so a
	// refusal that arrives carrying a position belongs to the box of that name.
	g.runner.readdress = withoutTheTarget
	// A box inside a folded section cannot be brought into view by scrolling,
	// so the section is opened first - see runner.unfold.
	g.runner.unfold = g.openFoldHolding
	// Before the fields, because Add reads it. These are the boxes settle
	// refuses when they are empty - a size that will not parse, a count and a
	// seed that are not whole numbers, and an id the engine will not run
	// without. Everything else on this screen can be left alone: a name
	// template has a default, and what a format declares it works out for
	// itself.
	g.fields.Require(format.SettingSize, engine.SettingCount, engine.SettingID,
		engine.SettingSeed, engine.SettingOutDir)
	// One box on this screen holds a size. What a format declares is named by
	// the declaration itself, in parts.PropertyFields.
	g.fields.InBytes(format.SettingSize)
	g.buildFields()

	// The actions sit outside the scrolling part, so they stay where they are
	// while the form moves. Inside it they were under the last field, which on
	// a form this tall meant scrolling to the end to press Generate - the same
	// complaint that moved the way between screens to the top.
	//
	// The progress and the refusal about the run as a whole belong with them:
	// what a run is doing is not a section of the form, and a message about a
	// press that just happened has to be where the press was.
	// The sheet goes over the whole screen rather than inside the scroll,
	// because a scroll clips what it draws - an explanation opened near the
	// foot of the form would be cut off at the edge of the viewport.
	g.body = g.tips.Over(container.NewBorder(
		nil,
		g.footer(railOf(host, nil, links), copyBtn),
		nil, nil,
		(g.keepScroll(parts.VScroll(parts.Screen(
			parts.Titled(text.TabOneTarget(), text.SubtitleGenerate()),
			g.settingsSection()...,
		)))),
	))
	// Everything built above belongs to the screen whatever format is chosen.
	// What a format declares comes after this mark and is replaced with it.
	g.fixed = g.fields.Len()

	// The format decides which settings exist, so the first one has to be
	// applied rather than waited for.
	g.ready = true
	g.onFormatChosen(g.formatPick.Selected)

	// Said last, once every box it reads exists.
	g.runner.destination = g.OutDir
	g.runner.follow = g.holdSmallest
	g.holdSmallest()
	g.runner.refreshLine()
	// A host that wants to wait for work in flight is told how, here as well
	// as in Open. A screen built on its own - which is how most of the
	// guards build one - never goes through Open, and would otherwise have
	// no way to wait for an answer that now comes back from a worker.
	offerSettling(host, []interface{ Settled() }{g})
	return g
}

// Object is the screen, to put in a window.
func (g *Generate) Object() fyne.CanvasObject { return g.body }

// Unscrolled is how tall this screen has to be for its form to show whole -
// what a first start opens at, because this is the screen it opens on. See
// firstOpening for why the other two screens are not asked.
func (g *Generate) Unscrolled() float32 { return unscrolledHeight(g.body, g.scroll) }

// FirstField is where the keyboard starts on this screen: the format, because
// everything else on the form follows from it.
func (g *Generate) FirstField() fyne.Focusable { return g.formatPick }

func (g *Generate) buildFields() {
	// Before the select below, which fills it as soon as a format is chosen.
	// The order is load bearing rather than tidy: choosing a format redraws the
	// settings that format declares, and the toolkit fires that the moment a
	// selection is set. Built the other way round this crashed on the way up,
	// which is how the order was found.
	g.propBox = parts.FieldColumn()

	// Every format this build registered, asked of the registry rather than
	// listed here. A list here would be a second place to edit, and the one that
	// gets forgotten - so a fourteenth format appears in this menu on the day it
	// is registered.
	ids := format.IDs()
	// The pictures come with the menu rather than being switched on here. They
	// used to be assigned on the next line, on this screen and on one of the
	// three format menus on the batch screen, and the two that nobody
	// remembered went twenty days without them.
	g.formatPick = parts.NewChooser(ids, g.onFormatChosen)
	if len(ids) > 0 {
		// The first rather than a favourite. Something has to be chosen, because
		// a menu showing nothing turns the first press of Generate into a
		// refusal about an empty value, and picking one by name here would be a
		// preference nothing else in this tool holds.
		g.formatPick.SetSelected(ids[0])
	}

	// Every damage this build registered, asked of the registry rather than
	// listed here - so a second one appears in this menu on the day it is
	// registered. The same menu every batch of the batch screen has - see
	// damageMenu.
	g.damage.box = parts.FieldColumn()
	g.damage.pick = damageMenu(g.onDamageChosen)

	g.size = entry(startingSize, "")
	g.sizing.build(g.size)
	g.count = entry("1", "")
	g.id = entry(startingBatchName, "")
	g.name = entry("", text.PlaceholderNameTemplate)
	g.outputFolder = newOutputFolder()
	g.seed = entry("0", "")

	g.label = parts.NewToggle(nil)
	g.label.SetChecked(true)
}

func entry(text, placeholder string) *parts.Entry {
	e := parts.NewEntry()
	e.SetText(text)
	e.SetPlaceHolder(placeholder)
	return e
}

// settingsSection is the target, in the order somebody fills it in.
//
// Every sentence under a field says what the field does and, where it matters,
// the consequence - which is docs/CLAUDE.md on writing for a reader, not a
// description of how any of it works.
// settingsSection is the panels this screen is made of, handed to the screen
// one by one.
//
// Returned as a list rather than wrapped in a box of its own, and that is the
// fix rather than a tidy-up: Screen puts GapSection between the panels it is
// given, so a screen that hands it ONE box gets that gap around the box and
// the toolkit's padding inside it. Measured on 2026-08-20 - two sections 7 px
// apart here against 23 px on the preset screen, which is the same relationship
// drawn two ways. Worse than uneven: 7 px is less than the padding inside a
// panel, so Output read as glued to the panel above it.
func (g *Generate) settingsSection() []fyne.CanvasObject {
	// Every field goes through the same call and every one of them can be told
	// it was the box that was refused - O73, and since 2026-08-12 without the
	// exceptions. The first argument is the key the engine names a setting by,
	// in recipe keys, and it is what a refusal is matched against.
	add := g.fields.Add
	return []fyne.CanvasObject{
		g.sections.section(sectionConfiguration, text.SectionConfiguration(),
			// The format used to be a section of its own holding one field.
			// A grouping of one groups nothing, and it cost a title, a surface
			// and two gaps - measured at about 60 px on a screen that was 119
			// px too tall. It belongs here anyway: what kind of file, how big,
			// how many and what they are called are one set of questions.
			add(engine.SettingFormat, text.FieldFormat(), text.HintFormat(),
				// Nothing longer to say, and the button is still wanted: the
				// line under the label lives behind it since the explanations
				// moved there, so an empty detail here is what puts that line
				// on screen at all.
				g.tips.Say(""), g.formatPick),
			// In the grid's columns since the prototype of 2026-09-23
			// (parts.Grid): the format, how big, how many and whether damaged
			// share one row of four, then what the group is called and what
			// the files are called. For a picture the way of giving the size
			// stands before its box since 2026-11-17, and damaged moves to the
			// second row.
			g.sizing.namedIn(g.fields, g.tips),
			add(format.SettingSize, text.FieldSize(), text.HintSize(), g.tips.Say(text.DetailSize()),
				parts.Numeric(g.size)),
			add(engine.SettingCount, text.FieldCount(), "", parts.NoDetail, parts.Numeric(g.count)),
			add(recipe.KeyDamage, text.FieldDamage(), text.HintDamage(),
				g.tips.Say(text.DetailDamage()), g.damage.pick),
			add(engine.SettingID, text.FieldTargetID(), text.HintTargetID(), g.tips.Say(text.DetailTargetID()), parts.Text(g.id)),
			add(engine.SettingName, text.FieldNameTemplate(), text.HintNameTemplate(),
				g.tips.Say(text.DetailNameTemplate()), parts.Text(g.name)),
			// The settings the chosen format declares land here, under the ones
			// every format has, across the whole row.
			g.propBox,
			g.damage.box,
		),
		g.sections.section(sectionOutput, text.SectionOutput(),
			parts.Wide(add(engine.SettingOutDir, text.FieldOutputDir(), text.HintOutputDir(), g.tips.Say(text.DetailOutputDir()),
				pathBox(g.host, g.outDir, parts.TakesFolder))),
			g.numberField(g.fields, g.tips),
			add(engine.SettingSeed, text.FieldSeed(), text.HintSeed(), g.tips.Say(text.DetailSeed()),
				parts.Numeric(g.seed)),
			g.fields.AddToggle(engine.SettingLabel, text.FieldLabel(), "", g.tips.Say(text.DetailLabel()), g.label),
		),
	}
}

// onFormatChosen redraws the settings the chosen format declares.
//
// Nothing here knows what a PNG or a WAV takes. The registry declares a name, a
// kind, a range or a closed set, a default and a sentence for each setting, and
// that is enough to draw the field - so a format that gains a setting gains its
// field, its wording and its refusal without a line of window code.
func (g *Generate) onFormatChosen(id string) {
	if !g.ready {
		return
	}
	g.propBox.RemoveAll()
	g.props = nil
	g.sizing.offerFor(id)
	offerDamagesFor(g.damage.pick, id)
	// The fields of the format that was chosen before this one go with their
	// boxes. Left in the registry they would be places a refusal could still be
	// put, under widgets no longer on the screen.
	g.fields.KeepFirst(g.fixed)

	// The damage parameters sit after the same mark, so they were just taken
	// away too. Deferred rather than called at the end because this function
	// has three ways out, and the one that returns early on an unknown format
	// would otherwise leave the screen holding a menu with no fields under it.
	// Whichever way it left, the format's fields are all in by then, so that is
	// where the parameters start.
	defer func() {
		g.damage.from = g.fields.Len()
		g.rebuildDamageFields()
	}()

	d, err := format.Get(id)
	if err != nil {
		// The registry filled this menu, so this cannot happen from a press. It
		// can happen from a build where the two have come apart, and saying so
		// beats a screen with no settings on it and no reason given.
		g.refuse(err)
		return
	}

	fields, objects := parts.PropertyFields(d, g.fields, g.tips)
	g.props = fields
	if len(objects) == 0 {
		g.settings = nil
		g.propBox.Refresh()
		return
	}
	g.settings = parts.NewInnerFolding(text.SettingsFor(d.ID), objects...)
	g.settings.OnChange = func(open bool) {
		g.settingsFolded = !open
		if !open {
			g.settings.Say(g.settingsSaid())
		}
	}
	g.settings.Say(g.settingsSaid())
	g.settings.Set(!g.settingsFolded)
	g.propBox.Add(g.settings.Object())
	g.propBox.Refresh()
}

// onDamageChosen redraws the fields the chosen damage declares.
//
// A press only. The rebuild that follows a change of format goes through
// rebuildDamageFields directly, because the format did not change what was
// chosen here - it took the widgets away and they have to come back the same.

// damagePanel is the damage half of the generate screen.
//
// The menu is built with the fields that are always here, because the chosen
// format must not take it away. Its PARAMETERS are rebuilt whenever the format
// is - they sit after the same mark, so a change of format takes them with it,
// and rebuilding both from one place keeps one rule instead of two.
type damagePanel struct {
	pick  *parts.Chooser
	props []parts.PropertyField
	box   *fyne.Container
	fold  *parts.Folding
	// folded is whether the parameters are away, kept here rather than in the
	// fold because the fold is built again on every rebuild and one that
	// remembered nothing would spring open unasked.
	folded bool
	// from is how many fields stand before the parameters in the registry:
	// the ones that are always here and the chosen format's. Set where the
	// format's fields are finished, the one place a change of format always
	// passes, so a change of damage takes away exactly what it drew last time.
	from int
}

func (g *Generate) onDamageChosen(string) {
	if !g.ready {
		return
	}
	g.rebuildDamageFields()
}

// rebuildDamageFields draws the parameters of whatever damage is chosen.
//
// Nothing when the choice is none, which is what this screen opens on. The
// fields come from parts.DeclaredFields, the same call the format settings and
// the preset parameters go through - so a damage that gains a parameter gains
// its field with no window code at all, which is what makes the registry
// answer D1 rather than this screen answering it.
func (g *Generate) rebuildDamageFields() {
	// The parameters of the damage chosen before go with their boxes, for the
	// reason the format's go in onFormatChosen. Without this each choice left
	// one more field in the registry, under nothing on the screen.
	g.fields.KeepFirst(g.damage.from)
	g.damage.box.RemoveAll()
	g.damage.props = nil
	g.damage.fold = nil

	id := g.damage.pick.Selected
	if id == "" || id == text.DamageNone() {
		g.damage.box.Refresh()
		return
	}

	d, err := damage.Get(id)
	if err != nil {
		// The registry filled this menu, so a press cannot get here. A build
		// where the two have come apart can, and saying so beats a screen with
		// a damage chosen and no reason given.
		g.refuse(err)
		g.damage.box.Refresh()
		return
	}

	fields, objects := parts.DeclaredFields(text.DamageOwner(d.ID), d.Parameters, g.fields, g.tips)
	g.damage.props = fields
	if len(objects) == 0 {
		g.damage.box.Refresh()
		return
	}

	g.damage.fold = parts.NewInnerFolding(text.DamageSettingsFor(d.ID), objects...)
	g.damage.fold.OnChange = func(open bool) { g.damage.folded = !open }
	g.damage.fold.Set(!g.damage.folded)
	g.damage.box.Add(g.damage.fold.Object())
	g.damage.box.Refresh()
}

// chosenDamage is what the screen asks the engine to break, or nothing.
//
// One entry rather than a list, and that is a limit of this screen rather than
// of the engine: the chain carries as many as a recipe names, and this menu
// offers one. The batch screen is where a list belongs, next to the other
// things a recipe says and a single target does not.
func (g *Generate) chosenDamage() damage.Chain {
	id := damageChosen(g.damage.pick)
	if id == "" {
		return nil
	}
	values := damage.Values{}
	for _, f := range g.damage.props {
		if v := f.Value(); v != "" {
			values[f.Name] = v
		}
	}
	return damage.Chain{{ID: id, Values: values}}
}

// settingsSaid is what the folded settings section says about itself.
//
// Only what was stated, and it matters here more than anywhere: this section
// arrives folded, so a value somebody typed and then had swallowed would be a
// setting they cannot see and did not remove.
func (g *Generate) settingsSaid() string { return parts.SettingsSaid(g.props) }

// holdSmallest holds Smallest back until the format's settings say how large
// the picture is - see holdSmallest in sizeword.go. After every change on the
// form, a new format included.
func (g *Generate) holdSmallest() {
	holdSmallest(g.sizing.way, g.formatPick.Selected, g.properties(), g.tips)
}

// openFoldHolding opens the section a refusal's box is in - the format's
// settings or the damage's.
//
// The same rule the batch screen states at length: a refusal that marks a box
// nobody can see reads as a button that did nothing. Asked of the tree rather
// than of the addresses, so a setting a format or a damage declares tomorrow
// is covered without a line here - see parts.Folding.Holds.
func (g *Generate) openFoldHolding(address string) {
	field := g.fields.Lookup(address)
	if field == nil {
		return
	}
	for _, fold := range []*parts.Folding{g.settings, g.damage.fold} {
		if fold != nil && fold.Holds(field.Control) {
			fold.Set(true)
		}
	}
}

// properties is what the user put in the generated fields, under the keys the
// format declared. An empty one is left out, because the registry reads a
// missing key and an empty value as the same thing - not stated - and a format
// that works its own answer out has to be allowed to. A hidden one says
// nothing - see parts.StatedValues.
func (g *Generate) properties() map[string]string { return parts.StatedValues(g.props) }

// settle turns what is on the screen into what the engine takes.
//
// It parses and it does not judge. Every rule about whether the numbers make
// sense - the minimum of the format, the ceiling on files, a name that is a
// path, two files heading for one name - belongs to the engine and is asked of
// it. That is G1, and it is why the window cannot come to accept something the
// command line refuses.
func (g *Generate) settle() ([]engine.Target, engine.Options, error) {
	var none engine.Options

	// Every box is read before any of them is given up on, so a screen with
	// three bad values marks three fields rather than the first one. See state.Spread
	// in run.go for what carries them and why this is not the window inventing
	// a rule of its own.
	var bad []error

	// smallest is a word rather than a number, read by name before the
	// number is asked for - the same order the flag and the recipe use.
	smallest := g.size.Text == core.SizeSmallest
	var bytesWanted int64
	if !smallest {
		var err error
		if bytesWanted, err = core.ParseSize(g.size.Text); err != nil {
			bad = append(bad, saying(format.SettingSize, err))
		}
	}
	count, err := wholeNumber(engine.SettingCount, text.FieldCount(), g.count.Text)
	// files is what the engine is handed, and it is only ever set on the branch
	// that has already been past the ceiling. Written this way rather than
	// converting further down, so the bound and the narrowing sit in one
	// expression - the same shape internal/recipe uses for the same number.
	// Reading it out of a variable set several lines later is what left a
	// scanner unable to see the check on 2026-08-20, and a check a reader
	// cannot follow is worth less than one they can.
	files := 0
	switch {
	case err != nil:
		bad = append(bad, err)
	// Asked before the list is built, because building it is the failure. The
	// same ceiling and the same sentence the command line uses, from core, so
	// there is no second opinion about how many files is too many. A count past
	// it used to reach make and panic with a stack trace.
	//
	// It names its box since 2026-08-18. It is a refusal about "how many" and
	// it went to the foot of the form with nothing marked, which is the same
	// defect as reading a number out of a box and losing the subject.
	case count > core.MaxFilesPerRun:
		bad = append(bad, saying(engine.SettingCount,
			errors.New(text.TooManyFiles(count, text.Refusal(core.ErrTooManyFiles, "")))))
	default:
		files = int(count)
	}
	seed, err := wholeNumber(engine.SettingSeed, text.FieldSeed(), g.seed.Text)
	if err != nil {
		bad = append(bad, err)
	}
	// Asked here and not left to the run, because Copy command settles the
	// form too and leaves an empty flag out - the copy of an emptied name
	// would run under the command line's own, where Generate refuses.
	if err := engine.MissingID(g.id.Text); err != nil {
		bad = append(bad, err)
	}

	if len(bad) > 0 {
		return nil, none, errors.Join(bad...)
	}

	return []engine.Target{{
		ID:         g.id.Text,
		Format:     g.formatPick.Selected,
		Sizes:      engine.Uniform(files, bytesWanted),
		Smallest:   smallest,
		NameTmpl:   g.name.Text,
		Label:      g.label.Checked,
		Properties: g.properties(),
		Damage:     g.chosenDamage(),
	}}, engine.Options{
		OutDir:        g.outDir.Text,
		Seed:          seed,
		Command:       "tfg-gui",
		ManifestName:  engine.DefaultManifestName,
		NumberIfTaken: g.numbers.Checked,
	}, nil
}
