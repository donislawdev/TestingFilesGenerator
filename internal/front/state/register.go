package state

import (
	"cmp"
	"slices"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/page"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/setting"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// register is settings as one of the registers declares them, with what somebody put into
// them. A new setting there is a new field on every screen, with no code here.
type register struct {
	owner text.Owner
	// all is every setting of the owner, which says what hangs on what.
	all   []format.Property
	joint []format.JointLimit
	// at is the address of a setting, stated what somebody put into it, and holds what its
	// control holds now.
	at, stated, holds func(name string) string
	wrong             Wrong
}

// fields are the settings of a list that change something now.
func (r register) fields(list []format.Property) []page.Field {
	var out []page.Field
	for _, p := range list {
		if !p.Applies(r.all, r.stated) {
			continue
		}
		field := r.wrong.on(page.Field{At: r.at(p.Name), Name: text.SettingLabel(p.Name), Help: r.explained(p), Kind: page.Text, Value: r.holds(p.Name)})
		fill(&field, p, text.IsTool(r.owner))
		if by, follows := p.DefaultBy.For(r.holds(p.DefaultBy.Setting)); follows {
			field.Empty = cmp.Or(Written(by), text.PlaceholderNoLimit())
		}
		if field.Kind == page.Number && field.Value == "" && field.Beside == "" && field.Empty != words.Automatic && field.Empty != text.PlaceholderNotSet() {
			field.Beside = words.Default
		}
		field.Shapes = shapes(r.all, p.Name)
		out = append(out, field)
	}
	return out
}

// explained is the whole explanation of a setting, with the limit it shares with another
// one where it does.
func (r register) explained(p format.Property) string {
	said := setting.Detail(r.owner, p)
	for _, j := range r.joint {
		if j.Of == p.Name || j.By == p.Name {
			said += " " + setting.Joint(r.owner, j)
		}
	}
	return said
}

// leftEmpty is what the box of a number says while it is empty. The box is narrow,
// so a number that is worked out has one word there. A tool works nothing out: what it is
// not given it goes without.
func leftEmpty(p format.Property, ofATool bool) string {
	if p.Default == "" && p.DefaultBy.IsZero() {
		if ofATool {
			return text.PlaceholderNotSet()
		}
		return words.Automatic
	}
	return Written(p.Default)
}

// fill gives a field the control and the words its declaration asks for.
func fill(field *page.Field, p format.Property, ofATool bool) {
	field.Empty = setting.LeftAlone(p, ofATool)
	switch p.Kind {
	case format.PropertyBool:
		field.Kind = page.Switch
	case format.PropertyChoice:
		unsaid := ""
		if p.Default == "" {
			unsaid = words.Automatic
		}
		field.Options = choices(p.Name, catalog.Ordered(p), unsaid)
		if p.Name == recipe.KeyFormat {
			field.Options = formats(p.Choices)
		}
		field.Kind = page.Choice
		if fitsInARow(field.Options) {
			field.Kind = page.Few
		}
	case format.PropertyInt:
		field.Kind, field.Empty = page.Number, leftEmpty(p, ofATool)
		field.Beside = allowed(p)
	case format.PropertySize:
		field.Kind, field.Beside, field.Empty = page.Number, bytesBeside(field.Value), leftEmpty(p, ofATool)
	case format.PropertyDuration:
		field.Kind = page.Number
	case format.PropertyText:
		// A box for words, which is what every field starts as.
		field.Long = p.Text.TakesTheRow()
		if p.Text == format.TextFolder {
			field.Kind, field.Folders, field.Empty = page.Path, true, words.EmptyFolder
		}
	}
}

// allowed is the numbers a setting takes and what they count.
func allowed(p format.Property) string {
	if p.Min == 0 && p.Max == 0 {
		return ""
	}
	unit := words.UnitOf(p.Name)
	if p.Unit != "" {
		unit = text.Unit(p.Unit)
	}
	return strings.TrimSpace(words.Between(words.Grouped(p.Min), words.Grouped(p.Max)) + " " + unit)
}

// fitsInARow says that every value can stand on the screen at once.
func fitsInARow(options []page.Option) bool {
	letters := 0
	for _, o := range options {
		letters += len([]rune(o.Label))
	}
	return len(options) <= 4 && letters <= 26
}

// shapes says that other settings are shown, hidden or left to another default by what this
// one holds.
func shapes(declared []format.Property, name string) bool {
	return slices.ContainsFunc(declared, func(p format.Property) bool {
		return slices.Contains(p.OnlyWhen.Settings(), name) || p.DefaultBy.Setting == name
	})
}

// choices are values with the words for them, after a first one for "not said"
// where there is such a thing.
func choices(of string, values []string, unsaid string) []page.Option {
	var out []page.Option
	if unsaid != "" {
		out = append(out, page.Option{Label: unsaid})
	}
	for _, v := range values {
		out = append(out, page.Option{Value: v, Label: words.Choice(text.ChoiceName(of, v))})
	}
	return out
}
