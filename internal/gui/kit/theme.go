package kit

import (
	ui "github.com/wailsapp/wails/v3/pkg/fluidui"
)

// kinds is how many kinds of files have a colour: Kind of the format catalogue.
const kinds = 8

// Theme is one look of the program.
type Theme struct {
	ID   string
	Dark bool
	// strong is for people who need the contrast: full lines around everything,
	// and the one that is chosen is filled with the accent.
	strong bool
	// mono writes everything in the letters of a terminal.
	mono bool
	// control and corner are how round a control and a card are.
	control, corner float64
	surfaces
	letters
	signals
	kinds [kinds]ink
}

// surfaces are what things stand on, and the lines between them.
type surfaces struct{ window, side, card, raised, line, field ink }

// letters are what is written, from the most important to the least.
type letters struct{ ink, soft, faint ink }

// signals are the colours that mean something.
type signals struct {
	accent, onAccent, accentWash ink
	// main and onMain are the button that matters most, where it is not the
	// accent.
	main, onMain    ink
	good, warn, bad ink
}

var rgb = ui.RGB

var onDark = [kinds]ink{rgb(0x74B9F2), rgb(0xC6A0F5), rgb(0x6FD3A0), rgb(0xAEBBCB), rgb(0x8FD06A), rgb(0xEFB55C), rgb(0xF290AE), rgb(0x62CFC8)}

var onLight = [kinds]ink{rgb(0x1B66A8), rgb(0x7A4BB8), rgb(0x187043), rgb(0x55606E), rgb(0x427018), rgb(0x8E5806), rgb(0xAB345B), rgb(0x136C6F)}

// themes are in the order Settings shows them. A new one is a new value here, and
// no screen has to know about it.
var themes = []*Theme{
	{ID: "dark", Dark: true, control: 8, corner: 12,
		surfaces: surfaces{window: rgb(0x17191D), side: rgb(0x111316), card: rgb(0x1E2126), raised: rgb(0x272B32), line: rgb(0x31363F), field: rgb(0x15171B)},
		letters:  letters{ink: rgb(0xECEEF1), soft: rgb(0xB4BBC6), faint: rgb(0x939CA9)},
		signals:  signals{accent: rgb(0xF2B65A), onAccent: rgb(0x231703), accentWash: rgb(0x3A2F1E), good: rgb(0x6FCF97), warn: rgb(0xF0B45A), bad: rgb(0xF08A7E)},
		kinds:    onDark,
	},
	{ID: "midnight", Dark: true, control: 8, corner: 12,
		surfaces: surfaces{window: rgb(0x0F1624), side: rgb(0x0A101B), card: rgb(0x161F31), raised: rgb(0x1F2A40), line: rgb(0x2C3A55), field: rgb(0x0C1320)},
		letters:  letters{ink: rgb(0xE8EEF8), soft: rgb(0xAEBBD0), faint: rgb(0x8E9DB6)},
		signals:  signals{accent: rgb(0x6FB7F0), onAccent: rgb(0x06192A), accentWash: rgb(0x1A3049), good: rgb(0x6FCF97), warn: rgb(0xF0B45A), bad: rgb(0xF08A7E)},
		kinds:    onDark,
	},
	{ID: "plum", Dark: true, control: 8, corner: 12,
		surfaces: surfaces{window: rgb(0x1B1521), side: rgb(0x140F19), card: rgb(0x241C2C), raised: rgb(0x2F2539), line: rgb(0x3E324B), field: rgb(0x17111C)},
		letters:  letters{ink: rgb(0xF1ECF5), soft: rgb(0xC2B6CC), faint: rgb(0xA598B1)},
		signals:  signals{accent: rgb(0xE79AD5), onAccent: rgb(0x2B0B25), accentWash: rgb(0x40233C), good: rgb(0x6FCF97), warn: rgb(0xF0B45A), bad: rgb(0xF08A7E)},
		kinds:    onDark,
	},
	{ID: "light", control: 8, corner: 12,
		surfaces: surfaces{window: rgb(0xF6F5F2), side: rgb(0xECEAE5), card: rgb(0xFFFFFF), raised: rgb(0xF1EFEA), line: rgb(0xDCD8D0), field: rgb(0xFFFFFF)},
		letters:  letters{ink: rgb(0x1F1C17), soft: rgb(0x565047), faint: rgb(0x69625A)},
		signals:  signals{accent: rgb(0x945700), onAccent: rgb(0xFFFFFF), accentWash: rgb(0xF6E8CF), main: rgb(0xF2B65A), onMain: rgb(0x231703), good: rgb(0x1A6F3E), warn: rgb(0x8F5A00), bad: rgb(0xB3372B)},
		kinds:    onLight,
	},
	{ID: "paper", control: 8, corner: 12,
		surfaces: surfaces{window: rgb(0xF3ECDD), side: rgb(0xE8DDC8), card: rgb(0xFBF7EC), raised: rgb(0xF0E7D5), line: rgb(0xD6C8AD), field: rgb(0xFFFDF7)},
		letters:  letters{ink: rgb(0x33291B), soft: rgb(0x5B4E3A), faint: rgb(0x665842)},
		signals:  signals{accent: rgb(0x1B665B), onAccent: rgb(0xFFFFFF), accentWash: rgb(0xD3E4DA), good: rgb(0x19643A), warn: rgb(0x7E4F00), bad: rgb(0xA33226)},
		kinds:    [kinds]ink{rgb(0x1A5E9B), rgb(0x7145AB), rgb(0x16663D), rgb(0x4E5864), rgb(0x3C6616), rgb(0x7F4E05), rgb(0xA33358), rgb(0x116265)},
	},
	{ID: "contrast", Dark: true, strong: true, control: 6, corner: 8,
		surfaces: surfaces{window: rgb(0x000000), side: rgb(0x000000), card: rgb(0x000000), raised: rgb(0x1C1C1C), line: rgb(0xFFFFFF), field: rgb(0x000000)},
		letters:  letters{ink: rgb(0xFFFFFF), soft: rgb(0xFFFFFF), faint: rgb(0xE6E6E6)},
		signals:  signals{accent: rgb(0xFFE23D), onAccent: rgb(0x000000), accentWash: rgb(0x2E2800), good: rgb(0x7CF2B0), warn: rgb(0xFFD84D), bad: rgb(0xFFB0A6)},
		kinds:    [kinds]ink{rgb(0x9AD5FF), rgb(0xE0BFFF), rgb(0x7CF2B0), rgb(0xFFFFFF), rgb(0xB6F58A), rgb(0xFFD166), rgb(0xFFB8CE), rgb(0x7DF0EA)},
	},
	{ID: "terminal", Dark: true, mono: true, control: 2, corner: 2,
		surfaces: surfaces{window: rgb(0x0B0E0B), side: rgb(0x060806), card: rgb(0x0F140F), raised: rgb(0x18221A), line: rgb(0x2B472D), field: rgb(0x060806)},
		letters:  letters{ink: rgb(0xCFF7CC), soft: rgb(0x93D190), faint: rgb(0x74B271)},
		signals:  signals{accent: rgb(0x4AF07A), onAccent: rgb(0x03150A), accentWash: rgb(0x11351B), good: rgb(0x4AF07A), warn: rgb(0xF2D84B), bad: rgb(0xFF8577)},
		kinds:    [kinds]ink{rgb(0x7DB2FF), rgb(0xE394FF), rgb(0x5AF08A), rgb(0xC8D0C8), rgb(0xA6E22E), rgb(0xFFC23D), rgb(0xFF92A6), rgb(0x4FE3E0)},
	},
}

// Themes are all of them, in the order Settings shows them.
func Themes() []*Theme { return themes }

// ThemeNamed is a theme by its id, or the first one for an id that is not there,
// such as one that a newer version of the program wrote.
func ThemeNamed(id string) *Theme {
	for _, t := range themes {
		if t.ID == id {
			return t
		}
	}
	return themes[0]
}

// ThemeOfSystem is what "Same as system" means now.
func ThemeOfSystem(dark, contrast bool) *Theme {
	switch {
	case contrast:
		return ThemeNamed("contrast")
	case dark:
		return ThemeNamed("dark")
	}
	return ThemeNamed("light")
}

// Library is the theme in the words of the drawing library, for the controls it
// draws by itself.
func (t *Theme) Library() ui.Theme {
	var base ui.Theme
	base.Background, base.Foreground = t.window, t.ink
	base.Card, base.CardForeground = t.card, t.ink
	base.Popover, base.PopoverForeground = t.raised, t.ink
	base.Primary, base.PrimaryForeground = t.accent, t.onAccent
	base.Secondary, base.SecondaryForeground = t.raised, t.ink
	base.Muted, base.MutedForeground = t.raised, t.soft
	base.Accent, base.AccentForeground = t.chosen()
	base.Destructive, base.DestructiveForeground = t.bad, t.window
	base.Border, base.Input, base.Ring = t.line, t.line, t.accent
	base.Sidebar, base.SidebarForeground = t.side, t.ink
	base.SidebarPrimary, base.SidebarPrimaryForeground = t.accent, t.onAccent
	base.SidebarAccent, base.SidebarAccentForeground = t.accentWash, t.ink
	base.SidebarBorder, base.SidebarRing = t.line, t.accent
	base.Radius, base.Dark = t.control, t.Dark
	return base
}

// Bar is the colours of the title bar: its ground, its words and the line around
// the window.
func (t *Theme) Bar() (ground, words, line ink) { return t.side, t.soft, t.line }

// chosen is the look of the one that is on, so it cannot be taken for one of the
// others.
func (t *Theme) chosen() (fill, word ink) {
	switch {
	case t.strong:
		return t.accent, t.onAccent
	case t.Dark:
		return mix(t.card, t.accent, 0.16), t.accent
	}
	return t.accentWash, mix(t.accent, t.ink, 0.2)
}

// button is the colour of the main button and of the words on it.
func (t *Theme) button() (fill, word ink) {
	if t.main.A != 0 {
		return t.main, t.onMain
	}
	return t.accent, t.onAccent
}

// edge is the quiet line around a card. A field keeps the full one: it can be
// typed in.
func (t *Theme) edge() ink {
	if t.strong {
		return t.line
	}
	return mix(t.card, t.line, 0.55)
}

// ring is how wide the line around what has the keyboard is. High contrast keeps
// a heavier one.
func (t *Theme) ring() float64 {
	if t.strong {
		return 3
	}
	return 1.5
}
