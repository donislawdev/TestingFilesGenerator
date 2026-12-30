package recipe

import (
	"maps"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/goccy/go-yaml"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// Writing a recipe from values somebody typed, rather than reading one.
//
// This exists for the window. A screen that edits a recipe has to end up with a
// document, because the document is what gets judged - Parse holds every rule
// about sizes, counts, clashing keys and closed lists, and a surface that
// decided any of them itself would be a second opinion the engine never agreed
// to. So the screen collects text and this turns the text into a recipe.
//
// It lives here rather than in the window for two reasons. The recipe package
// owns the shape of the document, so a key added to the schema is added in one
// place. And nothing above layer 2 has any business knowing this is YAML.
//
// Hand written YAML would have been the obvious way and it is the wrong one.
// The size-boundaries preset writes its document with fmt.Fprintf, and the
// comment above it explains that this is safe because every value is one the
// package built itself. That comment was wrong until 2026-08-05: the id carried
// the caller's text, so "1\rB" reached the document raw and broke it, because a
// carriage return sits in the middle where the size parser trims only the ends.
// Found by fuzzing rather than by reading.
//
// Here EVERY value is somebody's typing. A person can put a colon, a quote, a
// newline or a carriage return in a file name template, and any of those would
// end a hand written line early - producing either a syntax error blamed on the
// user or, far worse, a document that parses into something they did not ask
// for. So this marshals, and the library does the quoting.

// Document is a recipe as a screen holds it: every value as the text somebody
// typed, none of it judged yet.
//
// Text rather than parsed values throughout, and that is the point rather than
// laziness. A size is "2mb" until Parse says otherwise, a count is "ten" until
// Parse refuses it, and the refusal that comes back names the setting - so the
// box that was wrong gets marked without the window ever having parsed
// anything. See internal/front/state and docs/GUI.md section 2, G1.
//
// An empty string is left out of the document entirely, which is how a surface
// says "I did not state this". Untouchable rule 5 needs that difference to
// exist: a window that filled every key in could never record which values were
// its own invention.
type Document struct {
	Seed     string
	OutDir   string
	Manifest string
	// Label is defaults.label, and a pointer because a switch has no third
	// position for silence. Nil leaves the defaults section out.
	Label *bool
	// Extends is the id of the preset the recipe builds on, and empty when
	// it stands alone. With is what the screen typed into that preset's
	// parameters, by name, with the ones left empty absent - so that a
	// parameter nobody stated is written nowhere and stands in from its
	// default, which is what the manifest then records as defaulted.
	Extends string
	With    map[string]string
	Targets []TargetDraft
}

// PresetAlone says that the document is a preset with what was set in it and nothing a
// command can only take from a recipe. The command line makes it with --preset, and
// records the preset's own recipe. Anything else is made from a file, and that file is
// what gets recorded.
func (d Document) PresetAlone() bool {
	return d.Extends != "" && len(d.Targets) == 0 && d.Manifest == "" && (d.Label == nil || *d.Label)
}

// TargetDraft is one entry of the targets list, as typed.
type TargetDraft struct {
	ID     string
	Format string
	Count  string
	Name   string
	Group  string
	// Purpose says in a sentence or two what these files are and why they are
	// in the set. See Target.Purpose.
	Purpose string
	// SendAs is the name to hand the files over under. See Target.SendAs.
	SendAs string
	// Three ways of saying how big, and this type deliberately accepts all
	// three at once. Two of them together is a refusal Parse already words and
	// addresses - "states both a size and a size-range" - so a screen offering
	// three boxes gets that refusal placed under the right one, and does not
	// need a mode of its own to keep in step with the rules.
	Size      string
	SizeRange string
	Boundary  string

	Expected       string
	ExpectedReason string

	Properties map[string]string
	// Contains is nil when the target states no contents, and an empty list
	// when it states an archive holding nothing - two different files.
	Contains []ContentDraft
	// Damage is what to break about the files, in the order to break it - a
	// list for the reason Target.Damage is one, although a screen offers one.
	Damage []DamageDraft
}

// DamageDraft is one entry of a damage list, as typed: which damage, and the
// settings it takes by name. An entry with no settings is written as the
// name alone, the way a person writes it.
type DamageDraft struct {
	Type   string
	Values map[string]string
}

// ContentDraft is one entry of a contains list, as typed.
type ContentDraft struct {
	Format string
	Count  string
	Size   string
}

// Compose writes the document these values describe.
//
// The result is source rather than a parsed recipe, because source is what the
// rest of the tool consumes: Parse judges it, Hash identifies it for the
// manifest, and a run started from a window is then the same run as one started
// from a file.
func Compose(d Document) ([]byte, error) {
	// Refused before anything is written, and addressed, so a window marks the
	// box rather than showing a sentence about a character nobody can see.
	if err := refuseUnwritable(d); err != nil {
		return nil, err
	}

	doc := yaml.MapSlice{{Key: "version", Value: SchemaVersion}}

	if d.Seed != "" {
		doc = append(doc, yaml.MapItem{Key: "seed", Value: written(d.Seed)})
	}
	// The preset before the targets, because that is the order the run
	// takes them in.
	if d.Extends != "" {
		doc = append(doc, yaml.MapItem{Key: KeyExtends, Value: written(presetScheme + d.Extends)})
	}
	if with := withSection(d); len(with) > 0 {
		doc = append(doc, yaml.MapItem{Key: KeyWith, Value: with})
	}
	if d.Label != nil {
		doc = append(doc, yaml.MapItem{Key: "defaults",
			Value: yaml.MapSlice{{Key: "label", Value: *d.Label}}})
	}
	if out := outputSection(d); len(out) > 0 {
		doc = append(doc, yaml.MapItem{Key: "output", Value: out})
	}

	// Always present, even when empty. A document with no targets is refused by
	// Parse with a sentence about asking for no files, which is the answer a
	// screen with nothing on it should get - better than a syntax error, and
	// better than silence.
	targets := make([]yaml.MapSlice, 0, len(d.Targets))
	for _, t := range d.Targets {
		targets = append(targets, targetEntry(t))
	}
	doc = append(doc, yaml.MapItem{Key: "targets", Value: targets})

	// Sequences are indented under their key, which is not the marshaller's
	// default and is what every recipe in docs/RECIPE.md looks like.
	//
	// It matters because of what somebody does with a composed recipe next. The
	// header of an ejected one says "edit it, commit it, it is an ordinary
	// recipe from here on", so a target gets pasted in from the documents - and
	// at the flat default, that paste sits at a different indent from the
	// entries above it and the file stops parsing, with the error pointing at
	// the line the person just added. Caught by
	// TestARecipeBuildingOnAPresetGivesTheBytesOfTheEjectedOneWithItsTargetsAppended
	// on 2026-09-22, which appends a target the way a person would.
	return yaml.MarshalWithOptions(doc, yaml.IndentSequence(true))
}

// withSection is the preset's parameters, sorted for the reason properties
// are: this text is hashed into the manifest. Written whenever the map holds
// anything, extends or no extends - a with section without extends is a
// refusal Parse words, and dropping it here would turn that into silence.
func withSection(d Document) yaml.MapSlice {
	var with yaml.MapSlice
	for _, name := range slices.Sorted(maps.Keys(d.With)) {
		with = append(with, yaml.MapItem{Key: name, Value: written(d.With[name])})
	}
	return with
}

func outputSection(d Document) yaml.MapSlice {
	var out yaml.MapSlice
	if d.OutDir != "" {
		out = append(out, yaml.MapItem{Key: "dir", Value: written(d.OutDir)})
	}
	if d.Manifest != "" {
		out = append(out, yaml.MapItem{Key: "manifest", Value: written(d.Manifest)})
	}
	return out
}

// targetEntry writes one target, in the order somebody fills a form in rather
// than the order the reader happens to check things.
func targetEntry(t TargetDraft) yaml.MapSlice {
	entry := yaml.MapSlice{}
	add := func(key, value string) {
		if value != "" {
			entry = append(entry, yaml.MapItem{Key: key, Value: written(value)})
		}
	}
	// The keys where a number belongs are written as a number. See bareNumber.
	addNumber := func(key, value string) {
		if value != "" {
			entry = append(entry, yaml.MapItem{Key: key, Value: bareNumber(value)})
		}
	}

	add("id", t.ID)
	add("format", t.Format)
	addNumber("count", t.Count)
	addNumber("size", t.Size)
	add("size-range", t.SizeRange)
	addNumber("boundary", t.Boundary)
	add("name", t.Name)
	add(KeySendAs, t.SendAs)
	add("group", t.Group)
	add(KeyPurpose, t.Purpose)

	if e := expectationEntry(t); e != nil {
		entry = append(entry, yaml.MapItem{Key: "expected", Value: e})
	}
	if len(t.Properties) > 0 {
		props := yaml.MapSlice{}
		// Sorted, because map order in Go is randomised and this text is
		// hashed into the manifest. Two runs of one screen have to compose the
		// same bytes or recipe_hash would move on its own.
		for _, name := range slices.Sorted(maps.Keys(t.Properties)) {
			props = append(props, yaml.MapItem{Key: name, Value: written(t.Properties[name])})
		}
		entry = append(entry, yaml.MapItem{Key: "properties", Value: props})
	}
	// Not len() > 0: an empty list is an archive holding nothing, and is
	// written as one - see TargetDraft.Contains.
	if t.Contains != nil {
		inside := make([]yaml.MapSlice, 0, len(t.Contains))
		for _, c := range t.Contains {
			one := yaml.MapSlice{}
			if c.Format != "" {
				one = append(one, yaml.MapItem{Key: "format", Value: written(c.Format)})
			}
			if c.Count != "" {
				one = append(one, yaml.MapItem{Key: "count", Value: bareNumber(c.Count)})
			}
			if c.Size != "" {
				one = append(one, yaml.MapItem{Key: "size", Value: bareNumber(c.Size)})
			}
			inside = append(inside, one)
		}
		entry = append(entry, yaml.MapItem{Key: "contains", Value: inside})
	}
	if len(t.Damage) > 0 {
		entry = append(entry, yaml.MapItem{Key: KeyDamage, Value: damageEntries(t.Damage)})
	}
	return entry
}

// damageEntries writes a damage list: the name alone where nothing else was
// stated, and a mapping starting with type where something was, which are
// the two forms damages reads. The settings sorted, for the reason
// properties are.
func damageEntries(chain []DamageDraft) []any {
	out := make([]any, 0, len(chain))
	for _, d := range chain {
		if len(d.Values) == 0 {
			out = append(out, written(d.Type))
			continue
		}
		one := yaml.MapSlice{{Key: KeyDamageType, Value: written(d.Type)}}
		for _, name := range slices.Sorted(maps.Keys(d.Values)) {
			one = append(one, yaml.MapItem{Key: name, Value: written(d.Values[name])})
		}
		out = append(out, one)
	}
	return out
}

// bareNumber is a value written the way a person writes it - 1024 rather than
// "1024".
//
// Everything in a Document is text, because a screen holds text and Parse is
// the one thing allowed to judge it. Marshalling that text straight gives
// size: "1024" - correct YAML, read back as the same number, and not what this
// project's own documents show. RECIPE.md writes count: 25 and size: 2mb, and a
// recipe this program composed is a document somebody then edits and commits,
// so it has to look like the ones they have already read. Noticed 2026-09-22,
// when the first preset to compose its recipe rather than print it put
// size: "74" in front of somebody.
//
// Only a plain decimal is turned, and only where a number belongs. A size may
// be "2mb" and a name may be "007" - a name quietly becoming the number seven
// would be this doing harm rather than tidying. The round trip through
// FormatInt is what refuses "007", "+5" and " 5": they parse, and they are not
// how the number is written.
func bareNumber(value string) any {
	n, err := strconv.ParseInt(value, 10, 64)
	if err != nil || n < 0 || value != strconv.FormatInt(n, 10) {
		return written(value)
	}
	return n
}

// written is a value the way the document carries it: as itself, unless it
// holds a character nobody reading the file can see, or begins with a question
// mark and a space.
//
// The second is how YAML begins a key, and goccy/go-yaml v1.19.2 writes such a
// value without quotes and then cannot read it: a purpose of "? why" made a
// recipe nobody could open. It is the only beginning it misses - measured on
// 2026-12-22 on every text of up to three characters YAML gives a meaning to
// (tools/probes/recipequotes).
//
// The first is what the rest of this is about. Such a value is written in double quotes with that character as an escape,
// and everything else in it as it is. Measured on 2026-09-24 (O244), when the
// preset of unusual file names put a right to left override, a zero width
// space, a byte order mark and a line separator into a recipe: the library
// wrote every one of them raw into an unquoted value. A person editing that
// recipe - which is what the header of an ejected one invites - could not see
// what they were editing, and a YAML 1.1 reader (PyYAML 6.0.3) refused the
// whole document at the line separator, which it takes for a line break.
//
// A value with nothing of the kind is written exactly as before, so no recipe
// this tool composed until then moves by a byte.
func written(value string) any {
	if !core.HoldsUnseen(value) && !strings.HasPrefix(value, "? ") || !utf8.ValidString(value) {
		return value
	}
	return escapedText(value)
}

// escapedText is a value that goes into the document in double quotes, with
// escapes.
type escapedText string

// MarshalYAML writes the value the way Go quotes a string, and that is YAML's
// double quoted form for everything that can reach here. The library takes
// the bytes as they are rather than choosing a style of its own - measured on
// 2026-09-24 on ten names, each read back as itself by the library, by Parse
// and by PyYAML.
//
// Go writes a quote and a backslash with a backslash in front, a character it
// cannot print as a backslash, a u and four hex digits, or a capital U and
// eight past the first plane, and a control character by its short name or as
// a backslash, an x and two hex digits. YAML reads every one of those the same
// way. The one form where they part is a byte that is not UTF-8, which Go
// writes as an x escape and YAML would read as a character - and written sends
// such a value on unchanged rather than here.
func (e escapedText) MarshalYAML() ([]byte, error) {
	return []byte(strconv.Quote(string(e))), nil
}

// expectationEntry writes the short form when there is no reason and the long
// one when there is, which is the same choice a person writing the file by hand
// makes. Nil when nothing was stated.
//
// A reason with no outcome is written out as it stands rather than tidied away,
// because Parse refuses that pairing with a sentence saying an expectation needs
// an outcome. Dropping it here would turn a refusal into silence.
func expectationEntry(t TargetDraft) any {
	switch {
	case t.Expected == "" && t.ExpectedReason == "":
		return nil
	case t.ExpectedReason == "":
		return written(t.Expected)
	default:
		return yaml.MapSlice{
			{Key: "outcome", Value: written(t.Expected)},
			{Key: "reason", Value: written(t.ExpectedReason)},
		}
	}
}

// refuseUnwritable rejects text that cannot make the round trip into a document
// and back out as itself.
//
// Measured on 2026-08-18 against goccy/go-yaml v1.19.2, and both findings are
// the library's rather than ours. A carriage return inside a value makes Marshal
// emit a literal block scalar that its OWN parser then rejects, so the tool
// would write a broken document and blame whoever typed it. A tab is dropped in
// silence: "one\ttwo" is composed and read back as "onetwo".
//
// Neither is acceptable and neither can be fixed here, so the third answer is to
// say no. That is the same choice parseSpread made for the size-boundaries
// preset after a carriage return broke its document - refuse the characters a
// value is not written with, rather than trusting the writer to escape them.
//
// Every control character goes, not only the two measured. A tab, a newline or a
// bell in a group name, an id or a file name is never what somebody meant, the
// two that are known to break are invisible on screen, and a rule covering the
// class does not have to be revisited the next time the library changes how it
// quotes. The refusals are addressed, so each lands under its own box.
func refuseUnwritable(d Document) error {
	p := &problems{name: composedName}

	// The place is named the way every refusal of a recipe names it - the
	// target as a sentence, the setting in its slot - so each surface says it
	// in its own words: the key on the command line, the label of the box in
	// a window.
	check := func(at, value string) {
		p.notUTF8(at, value, core.Says("recipe.TheSettingIsNotUTF8", "the {setting} is not valid UTF-8 text"))
		if bad, found := firstControl(value); found {
			p.holdsControl(at, core.Says("recipe.TheSettingHoldsTheCharacter", "the {setting} holds the character %q, which a setting cannot hold", core.A("Bad", bad)))
		}
	}
	notUTF8In := func(where spot, setting, value string) {
		p.notUTF8(where.of(setting), value, core.Says("recipe.HasASettingThatIsNotUTF8", "%s has {a} {setting} that is not valid UTF-8 text", core.A("At", where)))
	}
	checkIn := func(where spot, setting, value string) {
		notUTF8In(where, setting, value)
		if bad, found := firstControl(value); found {
			p.holdsControl(where.of(setting), core.Says("recipe.HoldsTheCharacterWhichCannotBe",
				"%s has {a} {setting} holding the character %q, which a setting cannot hold", core.A("At", where), core.A("Bad", bad)))
		}
	}

	check("seed", d.Seed)
	check("output.dir", d.OutDir)
	check("output.manifest", d.Manifest)
	check(KeyExtends, d.Extends)
	for _, name := range slices.Sorted(maps.Keys(d.With)) {
		check(KeyWith+"."+name, d.With[name])
	}

	for i, t := range d.Targets {
		where := targetSpot(i, t.ID)
		checkIn(where, "id", t.ID)
		checkIn(where, "format", t.Format)
		checkIn(where, "count", t.Count)
		checkIn(where, "size", t.Size)
		checkIn(where, "size-range", t.SizeRange)
		checkIn(where, "boundary", t.Boundary)
		checkIn(where, "name", t.Name)
		checkIn(where, "group", t.Group)
		checkIn(where, KeyPurpose, t.Purpose)
		// send-as may hold a control character, and it is the one typed value
		// that may. It is a name somebody sends on purpose, the document carries
		// it as an escape inside double quotes, and the reader takes it back
		// from there.
		notUTF8In(where, KeySendAs, t.SendAs)
		checkIn(where, "expected", t.Expected)
		checkIn(where, "expected.reason", t.ExpectedReason)

		// Sorted, so a document with two bad properties reports them in the
		// same order twice.
		for _, name := range slices.Sorted(maps.Keys(t.Properties)) {
			checkIn(where, "properties."+name, t.Properties[name])
		}
		for j, c := range t.Contains {
			inside := where.entry("contains", j)
			checkIn(inside, "format", c.Format)
			checkIn(inside, "count", c.Count)
			checkIn(inside, "size", c.Size)
		}
		unwritableDamage(checkIn, where, t.Damage)
	}

	return p.err()
}

// holdsControl is the refusal of a value with a control character in it.
func (p *problems) holdsControl(at string, what core.Said) {
	p.add(at, what,
		core.Says("recipe.SettingsAreWrittenDownAsText", "settings are written down as text, and a control character either breaks the text or is dropped without a word"),
		core.Says("recipe.RemoveItItIsUsuallyA", "remove it - it is usually a stray tab or a line break from pasting"))
}

// notUTF8 refuses a value that is not UTF-8, which Linux allows the name of a
// folder to be. It was written down as it stood until 2026-12-22, and the
// refusal came from the reader, asking somebody who had written no file to save
// it as UTF-8. Found by FuzzComposedRecipe.
func (p *problems) notUTF8(at, value string, what core.Said) {
	if utf8.ValidString(value) {
		return
	}
	p.add(at, what,
		core.Says("recipe.SettingsAreWrittenDownAsUTF8", "settings are written down as UTF-8 text, and this one would come back changed"),
		core.Says("recipe.TypeItAgainOrRename", "type it again, or rename the file or folder it came from"))
}

// unwritableDamage asks checkIn about every value of a target's damage list,
// its settings sorted for the reason properties are.
func unwritableDamage(checkIn func(spot, string, string), where spot, chain []DamageDraft) {
	for k, d := range chain {
		broken := where.entry(KeyDamage, k)
		checkIn(broken, KeyDamageType, d.Type)
		for _, name := range slices.Sorted(maps.Keys(d.Values)) {
			checkIn(broken, name, d.Values[name])
		}
	}
}

// composedName stands where a file name stands for a recipe read off the disk.
// A screen has no file, and the whole of this refusal is placed under the boxes
// it names, so this is what is left when something has to be called something.
const composedName = "the settings on screen"

// firstControl is the first character in a value that a document cannot carry.
//
// Runes rather than bytes, so a multi byte character is never mistaken for a
// control code by looking at one of its halves. DEL goes with the C0 block: it
// is equally invisible and equally never meant.
func firstControl(value string) (rune, bool) {
	for _, r := range value {
		if r < 0x20 || r == 0x7F {
			return r, true
		}
	}
	return 0, false
}

// The names of the settings a surface has to address, and the shape of an
// address itself.
//
// Exported for the window. A screen that edits a recipe draws a field per
// setting and has to register each under the name a refusal will arrive with, so
// without these it would hold fifteen string literals that agree with this
// package by coincidence - and the day one of them was misspelled, the refusal
// would land at the foot of the form with the box beside it unmarked. Silent,
// and green in every test that did not press that exact field.
//
// So the vocabulary lives here, where the reader that produces the addresses
// lives too. What that still cannot prove is that a screen registers the RIGHT
// name for a given box: both sides can agree and both be wrong. That is what
// TestEveryRefusalAboutABatchMarksThatBatchsBox is for, and the two together are
// what make the pairing safe rather than merely consistent.
//
// Eleven of these have no caller today and every one of them stays. This is a
// VOCABULARY rather than a list of things in use: it names the keys the recipe
// schema has, and half a vocabulary is the "format added halfway" shape that
// the exhaustive linter is switched on to catch one axis over. Five of the
// eleven - locale, policy, engine, extends, with - name settings this build
// refuses out loud with "not in this build yet", so a set holding only the keys
// that happen to have a consumer would be missing exactly the ones a refusal
// has to be able to name. Measured 2026-09-07 by tools/probes/guardonly, which
// is where the eleven came from, and written here so the next scan does not
// reach for the delete.
const (
	KeyTargets  = core.KeyTargets
	KeyVersion  = "version"
	KeySeed     = "seed"
	KeyLocale   = "locale"
	KeyPolicy   = "policy"
	KeyEngine   = "engine"
	KeyExtends  = "extends"
	KeyWith     = "with"
	KeyContains = core.KeyContains

	KeyID             = "id"
	KeyFormat         = "format"
	KeyCount          = "count"
	KeySize           = core.SettingSize
	KeySizeRange      = core.SettingSizeRange
	KeyBoundary       = "boundary"
	KeyName           = "name"
	KeyGroup          = "group"
	KeyPurpose        = "purpose"
	KeySendAs         = core.SettingSendAs
	KeyLabel          = "label"
	KeyFill           = "fill"
	KeyDamage         = core.KeyDamage
	KeyProperties     = core.KeyProperties
	KeyExpected       = "expected"
	KeyExpectedReason = "expected.reason"

	KeyOutputDir      = "output.dir"
	KeyOutputManifest = "output.manifest"
	KeyDefaultsLabel  = "defaults.label"
)

// TargetAddress and ContentAddress are core's, under the name the callers of a
// recipe screen already reach for.
//
// The shape of an address moved to internal/core on 2026-08-25, because the
// engine has to produce one too and this package is above it. These two stay
// as the name in the vocabulary a recipe caller thinks in, and they are one
// line each, so there is nothing here that can come to disagree with core -
// the compiler is the proof rather than a guard.
func TargetAddress(position int, setting string) string {
	return core.TargetAddress(position, setting)
}

func ContentAddress(target, entry int, setting string) string {
	return core.ContentAddress(target, entry, setting)
}
