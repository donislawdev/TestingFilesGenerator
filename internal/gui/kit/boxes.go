package kit

import (
	"strings"

	ui "github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/donislawdev/TestingFilesGenerator/internal/front/page"
	wording "github.com/donislawdev/TestingFilesGenerator/internal/front/words"
)

// boxes are the controls of a form: one for each kind of field, and a new kind is a new
// row in controls.
type boxes struct {
	// held is what each control on the screen holds, by its address.
	held   map[string]string
	change func(at, value string)
	// choose asks the system for a file, or for a folder, to put into a box.
	choose func(at string, folder bool)
}

var controls = map[page.Kind]func(b *boxes, p page.Field) ui.Element{
	page.Text:   (*boxes).typed,
	page.Number: (*boxes).typed,
	page.Path:   (*boxes).typed,
	page.Paths: func(b *boxes, p page.Field) ui.Element {
		return ui.NewTextarea(ui.InputProps{Value: p.Value, Placeholder: p.Empty, OnChange: func(v string) { b.put(p.At, v) }}).Height(ui.Px(size.area)).Fluid()
	},
	page.Choice: func(b *boxes, p page.Field) ui.Element {
		return choice(p.Value, options(p), func(v string) { b.put(p.At, v) }).Fluid()
	},
	page.Few: func(b *boxes, p page.Field) ui.Element {
		return group(p.Value, options(p), false, func(v string) { b.put(p.At, v) })
	},
	page.Several: func(b *boxes, p page.Field) ui.Element {
		return several(strings.Fields(p.Value), options(p), func(on []string) { b.put(p.At, strings.Join(on, " ")) }).Wrap()
	},
	page.Switch: func(b *boxes, p page.Field) ui.Element {
		return ui.NewSwitch(ui.SwitchProps{Checked: p.Value == "true", OnChange: func(on bool) {
			if on {
				b.put(p.At, "true")
				return
			}
			b.put(p.At, "false")
		}})
	},
}

// HasControl says whether a kind of field can be shown.
func HasControl(k page.Kind) bool { return controls[k] != nil }

func (b *boxes) control(p page.Field) Element {
	b.held[p.At] = p.Value
	e := controls[p.Kind](b, p).ID(ControlOf(p.At)).AccessibleName(p.Name).Invalid(p.Problem != "")
	// Read out with the name, because the Tab key does not come to the question mark.
	e.Widget.Accessibility.Description = plain(p.Help)
	// A slot gives a name of its own to what stands in it, and the control has to
	// keep the one it is looked for by.
	switch p.Kind {
	case page.Few, page.Switch:
		return Element{row(0, e)}
	case page.Path:
		return Element{row(GapS, append([]ui.Element{e.Grow(1).Basis(ui.Px(0))}, b.choosers(p)...)...).Fluid()}
	case page.Paths:
		return Element{col(GapS, e, row(GapS, b.choosers(p)...)).Fluid()}
	default:
		return Element{col(0, e).Fluid()}
	}
}

// choosers are the buttons that fill a path without typing it.
func (b *boxes) choosers(p page.Field) []ui.Element {
	var out []ui.Element
	for _, one := range []struct {
		there, folder       bool
		icon, word, further string
	}{{p.Files, false, "document", wording.ChooseFile, wording.AddFile}, {p.Folders, true, "folder-open", wording.ChooseFolder, wording.AddFolder}} {
		if !one.there {
			continue
		}
		ask := Press{Name: ChooserOf(p.At, one.folder), Word: one.word, Icon: one.icon, Do: func() { b.choose(p.At, one.folder) }}
		if p.Kind == page.Paths {
			ask.Word, ask.Tip = one.further, wording.TipAddTo
		}
		out = append(out, bareButton(ask).NoShrink())
	}
	return out
}

// ChooserOf is the name of the button that chooses a file, or a folder, for a box.
func ChooserOf(at string, folder bool) string {
	if folder {
		return "choose-folder-" + at
	}
	return "choose-file-" + at
}

func (b *boxes) typed(p page.Field) ui.Element {
	return ui.NewInput(ui.InputProps{Value: p.Value, Placeholder: p.Empty, OnChange: func(v string) { b.put(p.At, v) }}).Fluid()
}

func options(p page.Field) []Option {
	out := make([]Option, len(p.Options))
	for i, o := range p.Options {
		out[i] = Option(o)
	}
	return out
}

// put hands a new value back. The control holds it already.
func (b *boxes) put(at, value string) {
	b.held[at] = value
	b.change(at, value)
}
