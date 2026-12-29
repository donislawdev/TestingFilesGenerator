package state

import (
	"cmp"
	"errors"
	"io/fs"
	"slices"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/page"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

// The cards of the form of a tool.
const (
	CardWorkOn = "work-on"
	CardHow    = "how"
)

// Toolbox is the tools with what somebody gave them to work on. What was given to one stays
// for when they come back to it. The address of a box is the name the tool has for it.
type Toolbox struct {
	id    string
	given map[string]values
}

// NewToolbox has nothing taken out of it yet.
func NewToolbox() *Toolbox { return &Toolbox{given: map[string]values{}} }

// ID is the chosen tool, or nothing before one is chosen, and Choose takes another one.
func (b *Toolbox) ID() string       { return b.id }
func (b *Toolbox) Choose(id string) { b.id = id }

// Tool is the chosen one as the register declares it.
func (b *Toolbox) Tool() tool.Descriptor {
	d, err := tool.Get(b.id)
	if err != nil {
		return tool.Descriptor{ID: b.id}
	}
	return d
}

// Value is what a box holds.
func (b *Toolbox) Value(at string) string {
	if v, stated := b.given[b.id][at]; stated {
		return v
	}
	for _, p := range b.Tool().Settings {
		if p.Name == at && p.Kind == format.PropertyChoice {
			return p.Default
		}
	}
	return ""
}

// Put gives a box a value.
func (b *Toolbox) Put(at, value string) {
	if b.given[b.id] == nil {
		b.given[b.id] = values{}
	}
	b.given[b.id][at] = value
}

// Take puts a path somebody chose into a box. A list keeps what it has and gets it once.
func (b *Toolbox) Take(at, path string) {
	if i := slices.IndexFunc(b.Tool().Inputs, func(in tool.Input) bool { return in.Name == at && in.Many }); i < 0 {
		b.Put(at, core.JoinPaths([]string{path}))
		return
	}
	list := core.ReadPathLines(b.Value(at))
	if !slices.Contains(list, path) {
		list = append(list, path)
	}
	b.Put(at, core.PathLines(list))
}

// Request is what the tool is asked to do.
func (b *Toolbox) Request() tool.Request {
	d := b.Tool()
	out := tool.Request{Inputs: map[string]string{}, Values: map[string]string{}}
	for _, in := range d.Inputs {
		if in.Many {
			out.Inputs[in.Name] = core.JoinPaths(core.ReadPathLines(b.Value(in.Name)))
			continue
		}
		out.Inputs[in.Name] = onePath(b.Value(in.Name))
	}
	for _, p := range d.Settings {
		value := b.Value(p.Name)
		if p.Text == format.TextFolder {
			value = onePath(value)
		}
		if value != "" {
			out.Values[p.Name] = value
		}
	}
	return out
}

// onePath is a path somebody typed or pasted. Copy as path in File Explorer puts it in
// quotes, which are no part of it.
func onePath(typed string) string {
	bare := strings.TrimSpace(typed)
	if bare == "" {
		return ""
	}
	if paths := core.SplitPaths(bare); strings.HasPrefix(bare, `"`) && len(paths) == 1 {
		return paths[0]
	}
	return typed
}

// Missing is what the first box is called that the tool cannot start without.
func (b *Toolbox) Missing() (name string, any bool) {
	asked := b.Request()
	for _, in := range b.Tool().Inputs {
		if len(asked.Paths(in)) == 0 {
			return text.SettingLabel(in.Name), true
		}
	}
	return "", false
}

// Place puts a refusal at the box it is about.
func (b *Toolbox) Place(refused error) Wrong {
	w := Wrong{at: map[string]error{}}
	fields := page.Fields(b.Form(Wrong{}))
	boxes := boxesOf(fields)
	for _, one := range Spread(refused) {
		if at := cmp.Or(core.SettingOf(one), b.holding(one)); boxes[at] {
			w.mark(at, withoutItsOwner(one))
			continue
		}
		w.Loose = append(w.Loose, one)
	}
	w.order = ordered(w, fields)
	return w
}

// holding is the box with the path that the system said no to, such as one with nothing at
// it, or nothing where the error is about another path.
func (b *Toolbox) holding(refused error) string {
	var system *fs.PathError
	if !errors.As(refused, &system) {
		return ""
	}
	for _, f := range page.Fields(b.Form(Wrong{})) {
		if slices.Contains(b.Paths(f.At), system.Path) {
			return f.At
		}
	}
	return ""
}

// Paths is what a box holds, for one that takes paths.
func (b *Toolbox) Paths(at string) []string {
	d, asked := b.Tool(), b.Request()
	for _, in := range d.Inputs {
		if in.Name == at {
			return asked.Paths(in)
		}
	}
	for _, p := range d.Settings {
		if p.Name == at && p.Text == format.TextFolder && asked.Values[at] != "" {
			return []string{asked.Values[at]}
		}
	}
	return nil
}

// Form is what the tool works on, and under it how it does that where there is a choice.
func (b *Toolbox) Form(wrong Wrong) []page.Card {
	d := b.Tool()
	inputs := make([]page.Field, len(d.Inputs))
	for i, in := range d.Inputs {
		inputs[i] = wrong.on(b.input(d, in))
	}
	cards := []page.Card{{ID: CardWorkOn, Title: words.WorkOnTitle, Groups: []page.Group{{Fields: inputs}}}}
	own := register{owner: text.ToolOwner(d.ID), all: d.Settings, wrong: wrong,
		at: func(name string) string { return name }, stated: b.Value, holds: b.Value}
	if how := own.fields(d.Settings); len(how) > 0 {
		cards = append(cards, page.Card{ID: CardHow, Title: words.SettingsTitle, Groups: []page.Group{{Fields: how}}})
	}
	return cards
}

func (b *Toolbox) input(d tool.Descriptor, in tool.Input) page.Field {
	f := page.Field{At: in.Name, Name: text.SettingLabel(in.Name), Help: text.ToolInput(d.ID, in.Name, in.Detail), Value: b.Value(in.Name),
		Kind: page.Path, Empty: words.EmptyFile, Files: in.Kind != tool.Folder, Folders: in.Kind != tool.File, Long: true}
	switch {
	case in.Many:
		f.Kind, f.Empty = page.Paths, words.EmptyMany
	case in.Kind == tool.Folder:
		f.Empty = words.EmptyFolder
	}
	return f
}
