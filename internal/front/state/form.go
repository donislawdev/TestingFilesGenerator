package state

import (
	"slices"
	"strconv"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/damage"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/page"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/setting"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// The cards of a form, by the names a surface keeps their state under.
const (
	CardSize   = "size"
	CardInside = "inside"
	CardOwn    = "own"
	CardSame   = "same"
	CardRecord = "record"
)

// form is one part being written down as cards.
type form struct {
	part  *Part
	at    int
	desc  format.Descriptor
	wrong Wrong
	// number is what the names of the files carry in a used folder.
	number int
}

func formOf(s *Set, at int, wrong Wrong) form {
	return form{part: s.Parts[at], at: at, desc: s.Parts[at].descriptor(), wrong: wrong, number: s.Number}
}

// Form is the settings of the part at a place of the set, as cards.
func (s *Set) Form(at int, wrong Wrong) []page.Card {
	f := formOf(s, at, wrong)
	switch {
	case f.desc.Container == nil:
		return []page.Card{f.basics(), f.own()}
	case catalog.Of(f.part.Format).Kind != catalog.Archives:
		// An attachment is something few of these files need, so it comes last.
		return []page.Card{f.basics(), f.own(), f.inside(words.CardBeside, words.BesideSays)}
	}
	return []page.Card{f.basics(), f.inside(words.CardInside, words.InsideSays), f.own()}
}

// Whole is the settings that hold for every file of the set.
func (s *Set) Whole(wrong Wrong) []page.Card {
	card := func(id, title, says string, fields ...page.Field) page.Card {
		return page.Card{ID: id, Title: title, Says: says, Groups: []page.Group{{Fields: fields}}}
	}
	return []page.Card{
		card(CardSame, words.CardContent, words.ContentSays, s.seed(wrong), s.label(wrong)),
		card(CardRecord, words.CardRecord, words.RecordSays, s.record(wrong)...),
	}
}

// field is one setting of the part, holding what the part holds.
func (f form) field(key, name, help string, kind page.Kind) page.Field {
	return f.wrong.on(page.Field{At: core.TargetAddress(f.at+1, key), Name: name, Help: help, Kind: kind, Value: f.part.Value(key)})
}

// ---- size, number, names and damage

func (f form) basics() page.Card {
	way := f.field(KeyWay, words.SizeWay, text.DetailSizeWays(f.waysSaid()), page.Few)
	way.Options, way.Shapes = f.ways(), true
	fields := append([]page.Field{way}, f.sizes()...)
	if f.part.Value(KeyWay) != WayLimit {
		many := f.field(recipe.KeyCount, words.HowMany, words.HowManyHelp, page.Number)
		many.Empty = countUnsaid
		fields = append(fields, many)
	}
	names := f.field(recipe.KeyName, words.FileNames, words.FileNamesHelp, page.Text)
	names.Empty, names.Beside = f.part.ID+"_{n}", words.FirstName(f.part.firstName(f.number))
	broken := f.field(core.KeyDamage, words.Damage, words.DamageHelp, page.Choice)
	broken.Options, broken.Shapes = f.damages(), true
	fields = append(append(fields, names, broken), f.damageSettings()...)
	return page.Card{ID: CardSize, Title: words.CardSize, Groups: []page.Group{{Fields: fields}, f.notes()}}
}

// ways are the ways this part can be given a size. The smallest file there is
// can be asked only of a picture whose width and height are known.
func (f form) ways() []page.Option {
	out := []page.Option{
		{Value: WayExact, Label: text.SizeWayExact()},
		{Value: WayRange, Label: text.SizeWayRange()},
		{Value: WayLimit, Label: text.SizeWayBoundary()},
	}
	if engine.SmallestAnswered(f.desc, f.part.properties()) {
		out = append(out, page.Option{Value: WaySmallest, Label: text.SizeWaySmallest()})
	}
	return out
}

func (f form) waysSaid() []string {
	said := []string{text.SaysSizeWayExact(), text.SaysSizeWayRange(), text.SaysSizeWayBoundary()}
	if engine.TakesSmallest(f.desc) {
		said = append(said, text.SaysSizeWaySmallest())
	}
	return said
}

func (f form) sizes() []page.Field {
	size := func(key, name, help string) page.Field {
		field := f.field(key, name, help, page.Number)
		field.Beside = bytesBeside(field.Value)
		return field
	}
	switch f.part.Value(KeyWay) {
	case WayRange:
		return []page.Field{
			size(KeyLeast, words.SizeLeast, text.DetailSizeRange()),
			size(KeyMost, words.SizeMost, text.DetailSizeRange()),
		}
	case WayLimit:
		return []page.Field{size(recipe.KeyBoundary, words.SizeLimit, text.HintBoundary()+" "+text.DetailBoundary())}
	case WaySmallest:
		return nil
	}
	exact := size(recipe.KeySize, words.SizeExact, text.DetailSize())
	if f.part.rows > 0 {
		exact.Empty = words.FromContents
	}
	return []page.Field{exact}
}

// bytesBeside is a size in bytes, for the box that holds it written another way.
func bytesBeside(value string) string {
	n, err := core.ParseSize(value)
	if err != nil {
		return ""
	}
	return core.ExactBytes(n)
}

func (f form) damages() []page.Option {
	out := []page.Option{{Label: words.DamageNone}}
	for _, d := range damage.All() {
		if d.Fits(f.desc) || d.ID == f.part.Value(core.KeyDamage) {
			out = append(out, page.Option{Value: d.ID, Label: words.DamageName(d.ID)})
		}
	}
	return out
}

func (f form) damageSettings() []page.Field {
	d, err := damage.Get(f.part.Value(core.KeyDamage))
	if err != nil {
		return nil
	}
	return f.declared(text.DamageOwner(d.ID), damagePrefix, d.Parameters)
}

func (f form) notes() page.Group {
	outcome := f.field(recipe.KeyExpected, text.FieldExpected(), text.HintExpected()+" "+text.DetailExpected(), page.Choice)
	unsaid := words.NotStated
	if f.part.judged() {
		unsaid = words.Automatic
	}
	outcome.Options, outcome.Shapes = choices(recipe.KeyExpected, recipe.Outcomes(), unsaid), true
	fields := []page.Field{outcome}
	if f.part.takesReason() {
		reason := f.field(recipe.KeyExpectedReason, text.FieldReason(), text.HintReason()+" "+text.DetailReason(), page.Choice)
		reason.Options = choices(recipe.KeyExpectedReason, recipe.Reasons(), words.NotStated)
		fields = append(fields, reason)
	}
	for _, of := range []struct{ key, name, help string }{
		{recipe.KeyGroup, text.FieldGroup(), text.HintGroup() + " " + text.DetailGroup()},
		{recipe.KeyPurpose, text.FieldPurpose(), text.HintPurpose() + " " + text.DetailPurpose()},
		{recipe.KeySendAs, text.FieldSendAs(), text.HintSendAs() + " " + text.DetailSendAs()},
	} {
		field := f.field(of.key, of.name, of.help, page.Text)
		field.Empty = text.PlaceholderNotSet()
		fields = append(fields, field)
	}
	return page.Group{ID: "notes", Title: words.GroupExpected, Note: words.GroupExpectedNote, Fields: fields}
}

// takesReason says that the outcome somebody chose can have a rule behind it. A
// file to be accepted breaks none, but a recipe may say which rule it is about.
func (p *Part) takesReason() bool {
	outcome := p.Value(recipe.KeyExpected)
	return outcome != "" && (outcome != manifest.OutcomeAccept || p.values[recipe.KeyExpectedReason] != "")
}

// ---- the files inside an archive

func (f form) inside(title, says string) page.Card {
	card := page.Card{ID: CardInside, Title: title, Says: says, More: words.InsideAdd, MoreAt: ContainsAt(f.at)}
	for row := 1; row <= f.part.rows; row++ {
		kind := f.field(insideKey(row, recipe.KeyFormat), words.InsideFormat, "", page.Choice)
		kind.Options = formats(format.IDs())
		many := f.field(insideKey(row, recipe.KeyCount), words.InsideCount, "", page.Number)
		many.Empty = countUnsaid
		card.Groups = append(card.Groups, page.Group{
			ID: "inside-" + strconv.Itoa(row), InRow: true, Note: words.InsideDrop, Drop: core.TargetAddress(f.at+1, core.KeyContains+"["+strconv.Itoa(row)+"]"),
			Fields: []page.Field{
				many,
				kind,
				f.field(insideKey(row, recipe.KeySize), words.InsideSize, "", page.Number),
			},
		})
	}
	return card
}

// formats are these formats as a choice, by the names the gallery shows and in its order.
func formats(ids []string) []page.Option {
	var out []page.Option
	for _, one := range catalog.Formats() {
		if slices.Contains(ids, one.ID) {
			out = append(out, page.Option{Value: one.ID, Label: one.Title})
		}
	}
	return out
}

// ---- the settings of the format itself

// own is made from what the format declares, so a new format or a new setting
// needs no code here.
func (f form) own() page.Card {
	card := page.Card{ID: CardOwn, Title: words.Settings(catalog.Of(f.part.Format).Upper())}
	declared := f.part.offered()
	if len(declared) == 0 {
		card.Says = words.CardNoOwn
		return card
	}
	owner, prefix := text.FormatOwner(f.part.Format), core.KeyProperties+"."
	for start := 0; start < len(declared); {
		end := start + 1
		for end < len(declared) && declared[end].Group == declared[start].Group {
			end++
		}
		block := declared[start:end]
		group := page.Group{ID: block[0].Group, Fields: f.declared(owner, prefix, block), Hidden: f.hidden(block)}
		if block[0].Group != "" {
			group.Title, group.Note = text.SettingGroup(owner, block[0].Group), namesOf(block)
		}
		if len(group.Fields) > 0 || group.Hidden != "" {
			card.Groups = append(card.Groups, group)
		}
		start = end
	}
	return card
}

// hidden says which settings of a block are not on the screen and what would
// bring them back.
func (f form) hidden(block []format.Property) string {
	var rows []int
	for i, p := range f.desc.Properties {
		if slices.ContainsFunc(block, func(q format.Property) bool { return q.Name == p.Name }) {
			rows = append(rows, i)
		}
	}
	return setting.Hidden(f.desc.Properties, rows, f.part.property)
}

// namesOf is what a closed group holds, so nobody opens four to find one.
func namesOf(block []format.Property) string {
	names := make([]string, len(block))
	for i, p := range block {
		names[i] = text.SettingLabel(p.Name)
	}
	return strings.Join(names, ", ")
}

// declared is the settings of a list that change something now, as fields. joint are the
// limits two of them share.
func (f form) declared(owner text.Owner, prefix string, list []format.Property) []page.Field {
	r := register{owner: owner, all: list, wrong: f.wrong,
		at:     func(name string) string { return core.TargetAddress(f.at+1, prefix+name) },
		stated: func(name string) string { return f.part.values[prefix+name] },
		holds:  func(name string) string { return f.part.Value(prefix + name) }}
	if prefix != damagePrefix {
		r.all, r.joint = f.desc.Properties, f.desc.JointLimits
	}
	fields := r.fields(list)
	for i := range fields {
		_, key := Position(fields[i].At)
		fields[i].Shapes = fields[i].Shapes || f.sides(strings.TrimPrefix(key, prefix))
	}
	return fields
}

// sides says that a setting decides whether the smallest file can be asked for.
func (f form) sides(name string) bool {
	return (name == "width" || name == "height") && engine.TakesSmallest(f.desc)
}
