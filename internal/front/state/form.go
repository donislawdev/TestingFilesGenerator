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

// Form is the settings of the part at a place of the set, as cards.
func (s *Set) Form(at int, wrong Wrong) []page.Card {
	f := form{part: s.Parts[at], at: at, desc: s.Parts[at].descriptor(), wrong: wrong, number: s.Number}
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
	field := func(key, name, help string, kind page.Kind) page.Field {
		return wrong.on(page.Field{At: key, Name: name, Help: help, Kind: kind, Value: s.Value(key)})
	}
	seed := field(recipe.KeySeed, text.FieldSeed(), text.HintSeed()+" "+text.DetailSeed(), page.Number)
	seed.Empty = "0"
	record := field(recipe.KeyOutputManifest, text.FieldManifest(), text.HintManifest()+" "+text.DetailManifest(), page.Text)
	record.Empty = engine.DefaultManifestName
	earlier := field(KeyEarlier, words.Earlier, words.EarlierHelp, page.Few)
	earlier.Options = []page.Option{{Value: EarlierKeep, Label: words.KeepBoth}, {Value: EarlierReplace, Label: words.ReplaceLast},
		{Value: EarlierStop, Label: words.MakeNothing}}
	card := func(id, title, says string, fields ...page.Field) page.Card {
		return page.Card{ID: id, Title: title, Says: says, Groups: []page.Group{{Fields: fields}}}
	}
	return []page.Card{
		card(CardSame, words.CardContent, words.ContentSays, seed,
			field(recipe.KeyDefaultsLabel, text.FieldLabel(), text.DetailLabel(), page.Switch)),
		card(CardRecord, words.CardRecord, words.RecordSays, record, earlier),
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
// file to be accepted breaks none.
func (p *Part) takesReason() bool {
	outcome := p.Value(recipe.KeyExpected)
	return outcome != "" && outcome != manifest.OutcomeAccept
}

// ---- the files inside an archive

func (f form) inside(title, says string) page.Card {
	card := page.Card{ID: CardInside, Title: title, Says: says, More: words.InsideAdd, MoreAt: ContainsAt(f.at)}
	for row := 1; row <= f.part.rows; row++ {
		kind := f.field(insideKey(row, recipe.KeyFormat), words.InsideFormat, "", page.Choice)
		kind.Options = formats()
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

// formats is every format as a choice, by the names the gallery shows.
func formats() []page.Option {
	var out []page.Option
	for _, one := range catalog.Formats() {
		out = append(out, page.Option{Value: one.ID, Label: one.Title})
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

// declared is the settings of a list that change something now, as fields.
func (f form) declared(owner text.Owner, prefix string, list []format.Property) []page.Field {
	whole := list
	if prefix != damagePrefix {
		whole = f.desc.Properties
	}
	value := func(name string) string { return f.part.values[prefix+name] }
	var out []page.Field
	for _, p := range list {
		if !p.Applies(whole, value) {
			continue
		}
		field := f.field(prefix+p.Name, text.SettingLabel(p.Name), f.explained(owner, p), page.Text)
		fill(&field, p)
		field.Shapes = shapes(whole, p.Name) || f.sides(p.Name)
		out = append(out, field)
	}
	return out
}

// explained is the whole explanation of a setting, with the limit it shares with
// another one where it does.
func (f form) explained(owner text.Owner, p format.Property) string {
	said := setting.Detail(owner, p)
	for _, j := range f.desc.JointLimits {
		if j.Of == p.Name || j.By == p.Name {
			said += " " + setting.Joint(owner, j)
		}
	}
	return said
}

// leftEmpty is what the box of a number says while it is empty. The box is narrow,
// so a number that is worked out has one word there.
func leftEmpty(p format.Property) string {
	if p.Default == "" && p.DefaultBy.IsZero() {
		return words.Automatic
	}
	return setting.LeftAlone(p, false)
}

// fill gives a field the control and the words its declaration asks for.
func fill(field *page.Field, p format.Property) {
	field.Empty = setting.LeftAlone(p, false)
	switch p.Kind {
	case format.PropertyBool:
		field.Kind = page.Switch
	case format.PropertyChoice:
		unsaid := ""
		if p.Default == "" {
			unsaid = words.Automatic
		}
		field.Options = choices(p.Name, catalog.Ordered(p), unsaid)
		field.Kind = page.Choice
		if fitsInARow(field.Options) {
			field.Kind = page.Few
		}
	case format.PropertyInt:
		field.Kind, field.Empty = page.Number, leftEmpty(p)
		field.Beside = allowed(p)
	case format.PropertySize:
		field.Kind, field.Beside, field.Empty = page.Number, bytesBeside(field.Value), leftEmpty(p)
	case format.PropertyDuration:
		field.Kind = page.Number
	case format.PropertyText:
		// A box for words, which is what every field starts as.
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

// shapes says that other settings are shown or hidden by what this one holds.
func shapes(declared []format.Property, name string) bool {
	return slices.ContainsFunc(declared, func(p format.Property) bool { return slices.Contains(p.OnlyWhen.Settings(), name) })
}

// sides says that a setting decides whether the smallest file can be asked for.
func (f form) sides(name string) bool {
	return (name == "width" || name == "height") && engine.TakesSmallest(f.desc)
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
