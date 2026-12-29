package kit

import (
	ui "github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/donislawdev/TestingFilesGenerator/internal/front/page"
)

// boxes are the controls of a form: one for each kind of field, and a new kind is a new
// row in controls.
type boxes struct {
	// held is what each control on the screen holds, by its address.
	held   map[string]string
	change func(at, value string)
}

var controls = map[page.Kind]func(b *boxes, p page.Field) ui.Element{
	page.Text:   (*boxes).typed,
	page.Number: (*boxes).typed,
	page.Choice: func(b *boxes, p page.Field) ui.Element {
		return choice(p.Value, options(p), func(v string) { b.put(p.At, v) }).Fluid()
	},
	page.Few: func(b *boxes, p page.Field) ui.Element {
		return group(p.Value, options(p), false, func(v string) { b.put(p.At, v) })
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
	// A slot gives a name of its own to what stands in it, and the control has to
	// keep the one it is looked for by.
	if p.Kind == page.Few || p.Kind == page.Switch {
		return Element{row(0, e)}
	}
	return Element{col(0, e).Fluid()}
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
