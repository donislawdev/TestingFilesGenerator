package format

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// Fidelity is how close to the real thing a generated file gets. Every format
// aims for the highest level it can reach, and dropping a level is a
// decision to write down, not a shortcut because it was easier.
type Fidelity string

const (
	// FidelityFull means the file opens correctly in its native application.
	FidelityFull Fidelity = "full"
	// FidelityStructural means parsers accept it and the native application
	// may still complain.
	FidelityStructural Fidelity = "structural"
	// FidelityStub means correct magic bytes and a minimal skeleton.
	FidelityStub Fidelity = "stub"
)

// Determinism is how far the repeatability promise reaches for a format.
type Determinism string

const (
	// DeterminismByte means the same recipe and seed give the same bytes.
	// This is the default and it holds everywhere until the user says
	// otherwise.
	DeterminismByte Determinism = "byte"
	// DeterminismSize means the exact size and the declared properties hold
	// but the bytes depend on the machine, because a system encoder produced
	// them. It needs explicit consent and it is marked per file.
	DeterminismSize Determinism = "size"
)

// Placement says where in the stream a format tolerates arbitrary bytes.
//
// This is not decoration. Four Tier 1 formats pad at the front - MP3 inside
// its ID3v2 tag, and BMP, ICO and TIFF in the gap before the image data. An
// interface built around "padding goes at the end" would have to be rewritten
// when the twelfth format arrives.
//
// TIFF used to be described here as padding "between its directories", which
// is what the documents said before anybody measured. It writes one directory,
// so there is no between - and the gap it does use is the one StripOffsets
// points past, the same shape as bfOffBits in BMP. Corrected 2026-08-29.
type Placement string

const (
	// PlacementEnd means the padding sits at or near the end of the stream,
	// so the writer can measure what came before and then emit it.
	PlacementEnd Placement = "end"
	// PlacementStart means the padding precedes the content, so its size has
	// to be known before the first byte is written.
	PlacementStart Placement = "start"
	// PlacementInside means the padding lives somewhere in the middle, at an
	// offset the format decides.
	PlacementInside Placement = "inside"
)

// LabelCarrier is where a format can carry the self describing label.
type LabelCarrier string

const (
	// LabelVisible means the label is burned into what a person sees.
	LabelVisible LabelCarrier = "visible"
	// LabelInternal means the label rides in metadata or a comment, out of
	// the way of the content.
	LabelInternal LabelCarrier = "internal"
	// LabelExternalOnly means the file never carries the label. Touching the
	// content would change the very data under test, which is the case for
	// CSV and JSON.
	LabelExternalOnly LabelCarrier = "external"
)

// OracleNone is the explicit statement that a format has no reference tool.
// An empty string is not accepted - saying nothing and saying none have to
// look different, otherwise a forgotten declaration passes as a decision.
const OracleNone = "none"

// PaddingChannel is the place a format tolerates arbitrary bytes.
type PaddingChannel struct {
	// Name is what this place is called, for people reading documentation.
	Name string
	// Where in the stream it sits.
	Where Placement
	// Capacity in bytes, or 0 when the channel has no limit of its own.
	// ZIP is the one Tier 1 format with a hard limit - 65 535 bytes of
	// archive comment, above which padding moves into the content.
	Capacity int64
}

// PropertyKind is what sort of value a setting takes.
//
// It exists so something other than the generator can answer the question. A
// window has to know whether to draw a number field, a list or a switch, and
// "tfg formats png" has to be able to say what png accepts - neither of which
// is possible when the only description is a name.
type PropertyKind string

const (
	// PropertyInt is a whole number, bounded by Min and Max.
	PropertyInt PropertyKind = "int"
	// PropertyChoice is one of a closed set of names.
	PropertyChoice PropertyKind = "choice"
	// PropertyBool is true or false.
	PropertyBool PropertyKind = "bool"
	// PropertySize is a size written the way --size accepts it, so 2mb or a
	// plain byte count. Its own kind rather than text, because a window draws
	// it differently and because the same syntax failing here while working
	// for --size is the kind of difference nobody would predict.
	PropertySize PropertyKind = "size"
	// PropertyDuration is a length of time written the way core.ParseDuration
	// reads it, so 10s, 1m30s or 500ms, and counted in whole milliseconds. Its
	// own kind for the reason size is one: a window draws it as a short box,
	// and a duration typed as text would be read differently by every format
	// that took one. The first to declare it is a video's length
	// (docs/WIDEO-2026-10-06.md section 12), and a sound's is meant to follow.
	PropertyDuration PropertyKind = "duration"
	// PropertyText is free text the format interprets itself.
	PropertyText PropertyKind = "text"
)

// Property is one setting a format understands, described well enough that
// something other than the format can act on it.
//
// Names alone used to be the whole of this, and the type and the range lived
// inside the generator that read them. That put the knowledge one import away
// from every consumer that needed it: tfg formats could not print it, a window
// had nothing to build a field from, and each format phrased the same refusal
// in its own words. Worse, a bad value surfaced as an ordinary error and came
// out with the exit code that means the tool itself broke.
//
// Two formats declare properties today and every format will eventually - a
// WAV its sample rate and channels, a ZIP its compression method, a JPG its
// quality. This is shaped for that rather than for the two.
type Property struct {
	Name string
	Kind PropertyKind

	// Min and Max bound an int, and a duration in milliseconds. Both zero means
	// unbounded.
	Min, Max int64
	// Unit is what an int counts, for the message and for a window's field.
	// Empty when the number counts itself, as a page count does.
	Unit string
	// Choices are the allowed values of a choice, lower case.
	Choices []string

	// Shape is what free text has to look like, in a few words, for a kind that
	// has no range and no closed set to describe itself with.
	//
	// It exists because "text" was the whole of what a text setting could say
	// about itself, and under a field that reads as no description at all -
	// seen on screen on 2026-08-05, where the spread of a boundary set was
	// announced as "text, default 1B,1kb,1mb". The value it wants is a list of
	// sizes separated by commas, the declaration knew that, and there was
	// nowhere to put it. Ignored by every other kind, which say what they take
	// from their own range or set.
	Shape string

	// Default is what the format uses when nothing says otherwise, written
	// the way a person would write it. Empty means the format works it out -
	// a picture size chosen to fit the requested bytes, for instance.
	Default string
	// DefaultBy is the default of a setting whose default a choice declared
	// before it decides - a server's limit, by the server. Zero for every
	// setting with one default or none. Only a preset declares one, see
	// DefaultBy.
	DefaultBy DefaultBy
	// Detail is one sentence for a person, and it is what tfg formats prints
	// and what a window shows beside the field.
	Detail string

	// Group names the block of settings this one opens or belongs to, for a
	// format that declares enough of them to need blocks. Empty for the
	// settings that come first and belong to no block.
	//
	// It exists because PDF went from two settings to twelve in one step, and
	// eight of them describe the document rather than its pages - a title, an
	// author, two dates. One column of twelve names read as a list nobody
	// sorted. The window draws the name as a heading above the first setting
	// of the block and tfg formats prints it the same way.
	//
	// A block is declared as consecutive settings. Register refuses a group
	// that comes back after another one, because both surfaces draw a heading
	// where a block starts and a split block would get two.
	Group string

	// OnlyWhen is the value another setting has to have for this one to
	// change anything. The zero value means always. See Condition.
	OnlyWhen Condition

	// Text is what a value of kind text is, where that changes how it is
	// handled: a credential (TextSecret) or a value long by nature
	// (TextLong). TextPlain for every other setting. One field rather than
	// two switches, since a value is one or the other - a password is not
	// long, and a checksum is no credential. Ignored by every kind but text.
	Text TextKind

	// Extensions are the values of a choice that change what the name of a
	// file ends in, each with the ending it gets - a layout that makes one
	// JSON document of a file that is JSON Lines by default. A value left out
	// keeps the format's Extension, and so does the default, which is never
	// listed: the default's ending has one place to live, and a guard refuses
	// a second.
	//
	// Declared rather than decided by the generator, so the name a file will
	// get is known before the file is made: tfg formats prints it, a script
	// reads it from --json, and a window shows it in the setting's sentence.
	// The engine names every file by Descriptor.ExtensionFor. Ignored by every
	// kind but choice. docs/ROZSZERZENIE-UKLADU-2026-11-11.md.
	Extensions map[string]string

	// Requires is what this setting has to hold while others hold theirs (see
	// Requirement) - on the setting rather than on the format, since a
	// requirement is always about one setting. A format attaches it with
	// Requiring, because shared declarations such as the text encodings are
	// the same for every format and only XML requires the mark.
	Requires []Requirement

	// Folded is a block of settings (Group) a window shows folded until
	// somebody opens it: settings most people never change, such as the
	// deliberately broken spellings of OTLP, rather than a list three screens
	// long where the four a person came for are lost (UX-GUI-002,
	// docs/UX-AUDIT-GUI-2026-12-01.md). Every setting of the block says the
	// same - see Folding, which sets it on all of them.
	Folded bool
}

// Descriptor is everything a format announces about itself. A format missing
// any of it fails the registry test rather than shipping half implemented.
type Descriptor struct {
	ID string

	// Name is what the format is called where it is known by a name - JPEG XL
	// for jxl, Portable Network Graphics for png - so that somebody who does
	// not recognise the identifier can still find the format. A proper name,
	// in English and never translated, which is why it can live here rather
	// than in a language file. It is shown beside the identifier and never
	// replaces it: the identifier is what a recipe and a manifest carry.
	//
	// Nothing written into a file, a manifest or a recipe reads it, so adding
	// or rewording one changes no byte a run produces (D11). The one place it
	// is a contract is the "name" key of "tfg formats --json", added on
	// 2026-09-24 as a widening. Recorded in docs/FORMAT-NAMES-2026-09-24.md.
	Name string

	Extension string

	// MediaType is what a message, an upload form or a server calls this kind
	// of file - application/pdf, image/png - written the way the IANA registry
	// spells it, or the WHATWG MIME Sniffing standard for the two formats the
	// registry does not list (wav and webm, checked 2026-10-07).
	//
	// It exists because a mail message carries its attachments under a type,
	// and a test that checks the type against the extension needs the one
	// the format really has. Nothing else writes it into a file today, so
	// declaring or correcting one changes no byte of any other format (D11).
	// The source of each value sits beside it in the format's own package.
	// docs/EML-2026-10-07.md section 10.3.
	MediaType string

	Fidelity         Fidelity
	Determinism      Determinism
	MinBytes         int64
	Padding          PaddingChannel
	Label            LabelCarrier
	Oracle           string
	GeneratorVersion string
	Generator        Generator

	// Properties are the settings this format understands. Anything else in a
	// recipe is a typo, and a typo accepted in silence gives a file with
	// default settings and an hour spent wondering why the test passes when
	// it should not. An empty list means the format takes no properties.
	Properties []Property

	// JointLimits are the rules binding two settings that neither can state on
	// its own. Empty for every format that has none.
	JointLimits []JointLimit

	// Unsupported are settings this format deliberately cannot take, each with
	// the reason. A key here is refused with that reason rather than with the
	// generic "no such property", which reads as a gap in this build.
	Unsupported []UnsupportedSetting

	// Container is how a container names the settings that say, for files of
	// one format, what it holds - how many, of which format, how big. Nil for a
	// format that holds no other files, so a recipe may declare contains only
	// for a format that sets it.
	//
	// Declared rather than inferred. A format that quietly ignored contains
	// would produce an archive with nothing in it and report success, and
	// that is the silence rule broken in the worst way - the file looks right
	// and the test suite believes it.
	//
	// The names are part of the declaration because containers name them
	// differently: an archive holds entries and a mail message attachments.
	// Until eml arrived on 2026-10-07 every container was an archive, a flag
	// said so, and the guards read "entries" by name. The flag and the names
	// became one field that day, when the descriptor reached the field count
	// the type shape guard watches.
	Container *Members
}

// TextKind is what a text value is - see Property.Text.
type TextKind int

const (
	// TextPlain is every text that is neither of the two below: a name, a
	// colour, a template.
	TextPlain TextKind = iota

	// TextSecret marks a value that is a credential rather than a description
	// of the file: the password an archive or a PDF is locked with.
	//
	// It does NOT mean the value is hidden. A locked fixture whose password is
	// not written down is worth nothing, so the manifest records it on purpose
	// and says so in that property's own Detail. What this decides is
	// everything AROUND that one deliberate place: the recorded command line
	// does not repeat it, and the manifest that carries it is written for its
	// owner rather than for everyone on the machine.
	//
	// Declared here rather than known by the places that care, because a
	// second secret property added later would otherwise have to find them.
	TextSecret

	// TextLong marks free text whose value is long by nature - a checksum of
	// 64 or 128 digits - so a window gives its box the whole row, as it gives a path.
	//
	// It says something about the value rather than about pixels, and a
	// terminal has nothing to do with it. Every other box of text is as wide
	// as a short name (the owner's report of 2026-09-21), which is right for a
	// name and showed about twenty of the sixty four digits a pasted sha256
	// has (docs/NARZEDZIA-SUMY-2026-09-29.md §14, the owner's decision of
	// 2026-09-30).
	TextLong
)

// Allows reports whether raw is a value this property accepts, and says what
// is wrong when it is not.
//
// The sentence is built from the declaration, so every format refuses in the
// same words and a new format gets the wording by declaring rather than by
// writing it again.
func (p Property) Allows(raw string) (bad core.Said) {
	switch p.Kind {
	case PropertyInt:
		return p.allowsInt(raw)
	case PropertyChoice:
		// Spelled the way it is declared, not merely close to it. This used to
		// fold with EqualFold, and the folding was invisible here and decisive
		// three layers down: a value the declaration does not contain reached
		// the generator, and each generator did something different with it.
		// Measured 2026-09-02 across the eight formats with a closed set, four
		// answers - a refusal in the generator's own words, a fold that
		// understood it, a swallow that made the DEFAULT file and reported
		// success, and a misread that demanded a password to lock an archive
		// with "NONE". O168. One place to say no is the whole point of
		// declaring the set here.
		for _, c := range p.Choices {
			if raw == c {
				return core.Said{}
			}
		}
		return core.Says("format.TakesOneOf", "it takes one of: %s", core.A("Values", strings.Join(p.Choices, ", ")))
	case PropertyBool:
		// Exact for the same reason, and it costs a user nothing: a recipe
		// writing `header: True` arrives as "true" already, because the reader
		// puts a YAML boolean through FormatBool. Only a hand quoted "TRUE"
		// changes, and it changes into a refusal that names the setting.
		switch raw {
		case "true", "false":
		default:
			return core.Says("format.TakesTrueOrFalse", "it takes true or false")
		}
	case PropertySize:
		if _, err := core.ParseSize(raw); err != nil {
			return core.Says("format.TakesSize", "it takes a size such as 2mb, or a plain byte count")
		}
	case PropertyDuration:
		return p.allowsDuration(raw)
	case PropertyText:
		// Named rather than left out. Free text has no shape to check, so
		// anything is allowed - and a kind added later reddens the linter
		// instead of arriving here and being accepted without a word.
	}
	return core.Said{}
}

// takesWholeNumber and takesRange are what a whole number setting takes, with
// what it counts when the declaration says.
func (p Property) takesWholeNumber() core.Said {
	if p.Unit == "" {
		return core.Says("format.TakesWholeNumber", "it takes a whole number")
	}
	return core.Says("format.TakesWholeNumberOf", "it takes a whole number of %s", core.A("Unit", core.UnitTerm(p.Unit)))
}

func (p Property) takesRange() core.Said {
	if p.Unit == "" {
		return core.Says("format.TakesRange", "it takes a whole number from %d to %d", core.A("Least", p.Min), core.A("Most", p.Max))
	}
	return core.Says("format.TakesRangeOf", "it takes a whole number of %s from %d to %d",
		core.A("Unit", core.UnitTerm(p.Unit)), core.A("Least", p.Min), core.A("Most", p.Max))
}

// allowsInt is Allows for a whole number. Its own function since the length of
// time arrived, because Allows with every kind inline reached the band the
// branching guard watches.
func (p Property) allowsInt(raw string) core.Said {
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return p.takesWholeNumber()
	}
	if p.Min != 0 || p.Max != 0 {
		if n < p.Min || n > p.Max {
			return p.takesRange()
		}
	}
	return core.Said{}
}

// allowsDuration is Allows for a length of time.
//
// One sentence for a spelling it cannot read and for a length outside the
// range, and it is the sentence Allowed puts under an empty field. The range
// and the examples together are what somebody needs to type the next value,
// whichever of the two was wrong.
func (p Property) allowsDuration(raw string) core.Said {
	ms, err := core.ParseDuration(raw)
	if err != nil {
		return p.takesDuration()
	}
	if p.Min == 0 && p.Max == 0 {
		return core.Said{}
	}
	if ms < p.Min || ms > p.Max {
		return p.takesDuration()
	}
	return core.Said{}
}

// takesDuration is what a duration setting takes, as a refusal.
func (p Property) takesDuration() core.Said {
	if p.Min == 0 && p.Max == 0 {
		return core.Says("format.TakesDuration", "it takes a length of time such as 10s, 1m30s or 500ms")
	}
	return core.Says("format.TakesDurationRange", "it takes a length of time from %s to %s, such as 10s, 1m30s or 500ms",
		core.A("Least", core.FormatDuration(p.Min)), core.A("Most", core.FormatDuration(p.Max)))
}

// SmallestAccepted is the smallest size this format will actually produce for
// a request shaped like r.
//
// MinBytes beside it is the structural floor: the skeleton of the format with
// no label and nothing else. That is a real thing to know and it is not what a
// person reading a column headed MINIMUM takes it to mean, because the label is
// on unless it is turned off and some formats size themselves from their
// settings. Measured on 2026-08-03, asking for exactly what the tool printed:
//
//	pdf   printed 3265   refused it, said 3286
//	wav   printed 44     refused it, said 98
//	zip   printed 156    refused it, said 4285
//
// The generator is asked rather than a second number being declared beside the
// first. A declaration would be one more thing to keep in step, and the
// generator already works this out - it has to, in order to refuse - and
// carries it in the refusal. So the answer here and the answer somebody gets
// when they ask for one byte less cannot disagree.
// It asks repeatedly rather than once, and that is not caution - it is
// arithmetic. The minimum a format reports depends on the size being asked
// for, because the self describing label states the byte count and a longer
// number is a longer label. So the answer is a fixed point: keep asking until
// a size is accepted, moving to whatever the refusal names next.
//
// Measured on 2026-08-03, which is how this was found rather than reasoned
// about. Asking once at nought gave pdf 3334 while 3286 was accepted, and wav
// 96 while 96 was refused and 98 was not. One question gives a number that is
// wrong in either direction.
//
// A format may also refuse a band above a size it accepts - PNG takes 73 and
// refuses 74 through 84, because the smallest chunk that could make up the
// difference costs twelve on its own - so this steps by one when a refusal
// names nothing higher, rather than assuming the answer only ever grows.
func (d Descriptor) SmallestAccepted(r Request) int64 {
	p, err := d.smallest(d.Generator.Plan, r)
	if err != nil {
		// Refused for a reason that is not about size - a property this
		// request cannot have, say - or never settled. The structural floor is
		// the honest answer left.
		return d.MinBytes
	}
	return p.Bytes
}

// PlanSmallest is the plan of the smallest file this format makes for a
// request shaped like r, which is what a size of core.SizeSmallest asks for.
//
// The same walk as SmallestAccepted, and the plan it ends on rather than the
// number, so the file is planned once rather than walked to and planned again.
// The walk plans it a round at a time, and a picture is encoded in the first
// round only (smallest).
// A refusal that is not about the size is handed back as it is - a colour the
// format cannot read is the answer somebody needs, not a floor.
func (d Descriptor) PlanSmallest(ctx context.Context, r Request) (Plan, error) {
	return d.smallest(func(r Request) (Plan, error) { return PlanWith(ctx, d.Generator, r) }, r)
}

// SmallestRounds is far more than any format needs: each round either settles
// or jumps to a number the format itself named. It is here so that a generator
// whose refusals ever cycle costs a refusal rather than a run that never ends.
const SmallestRounds = 64

// smallest walks plan from nought to the first size it accepts.
//
// Every round asks for the same file at another size, so what one round
// measures the next can take: a picture with its width and height set is
// encoded once rather than once a round (Measured).
func (d Descriptor) smallest(plan func(Request) (Plan, error), r Request) (Plan, error) {
	r.SizeFromContents = false
	r.Measured = &Measured{}
	size := int64(0)
	for round := 0; round < SmallestRounds; round++ {
		r.Bytes = size
		p, err := plan(r)
		if err == nil {
			return p, nil
		}
		var below *BelowMinimumError
		if !errors.As(err, &below) {
			return Plan{}, err
		}
		if below.Minimum > size {
			size = below.Minimum
			continue
		}
		// The refusal names nothing above where we already are, so this is a
		// size inside a band the format cannot reach. Step past it.
		size++
	}
	return Plan{}, core.Defect(fmt.Errorf("%s: the smallest file did not settle in %d rounds, the last at %d B", d.ID, SmallestRounds, size))
}

// IsPicture says this format's files are pictures, from the media type it
// declares rather than from a list kept anywhere.
//
// One rule for every place that asks: the engine takes smallest for a picture,
// a mail message or a page embeds one, and a preset of picture sizes is built
// from them. A preset offering a format the engine then refuses smallest for
// is what a second rule that disagreed with this one would look like.
func (d Descriptor) IsPicture() bool {
	return strings.HasPrefix(d.MediaType, "image/")
}

// PropertyNames is the declared keys, in the order the format listed them.
func (d Descriptor) PropertyNames() []string {
	out := make([]string, 0, len(d.Properties))
	for _, p := range d.Properties {
		out = append(out, p.Name)
	}
	return out
}

// CheckEachProperty is every problem with what was stated, in a stable order.
//
// All of them rather than the first, because a recipe is refused with every
// problem it has - RC7, on the grounds that fixing a file one error per run is
// the cheapest way to make somebody stop using the tool. The recipe reader asks
// this one so it can put each refusal on the box it belongs to. The engine asks
// CheckProperties below, which stops at the first, because by then the recipe
// has already been past this and what is left is the one-target path from the
// command line flags.
func (d Descriptor) CheckEachProperty(props map[string]string) []error {
	known := make(map[string]Property, len(d.Properties))
	for _, p := range d.Properties {
		known[p.Name] = p
	}
	// Sorted, so the same recipe always reports the same key first.
	keys := make([]string, 0, len(props))
	for k := range props {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var bad []error
	for _, k := range keys {
		p, ok := known[k]
		if !ok {
			if cannot, declared := d.cannotCarry(k); declared {
				bad = append(bad, cannot)
				continue
			}
			bad = append(bad, &UnknownPropertyError{Format: d.ID, Key: k, Known: d.PropertyNames()})
			continue
		}
		// An empty value means "not stated", the same as leaving the key out,
		// because that is what an unset flag and an empty recipe entry both
		// look like by the time they arrive here.
		if raw := props[k]; raw != "" {
			if why := p.Allows(raw); !why.IsZero() {
				bad = append(bad, &PropertyValueError{
					Format: d.ID, Key: k, Value: raw, Reason: why, Remedy: p.Instead(),
				})
			}
		}
	}
	// A value that cannot be read says nothing about the settings beside it,
	// so what the declaration makes of the whole is asked only of a request
	// whose every value can be.
	if len(bad) > 0 {
		return bad
	}
	return d.misapplied(props)
}

// Instead is what to do about a value this property will not take, built from
// the declaration rather than written per format.
//
// A declared default is a fact and is offered as one. Where there is none, the
// format works the value out for itself - which is what the window says in the
// same case, and what every one of the ten properties with no default does
// today. The wording stops at "works it out" rather than naming the size,
// because a property added tomorrow may work it out from something else and
// the sentence has to stay true without anybody checking it.
func (p Property) Instead() core.Said {
	if p.Default != "" {
		return core.Says("format.WriteAValueSuchAs", "write a value it takes, such as %s, or leave the line out", core.A("Default", p.Default))
	}
	return core.Says("format.WriteAValue", "write a value it takes, or leave the line out and the format works it out")
}

// Plan is what the format makes of a request: the declaration's answer about
// its settings first, then the generator's plan - the order the engine keeps.
//
// For a caller outside the engine that asks a format whether it would take
// some settings, as a preset does when it lays out a set. Since 2026-12-01 a
// rule between two settings is the declaration's to refuse (Condition,
// Requirement), and a generator asked on its own takes a request the run then
// refuses: the text-encoding preset offered XML in UTF-16 without a byte order
// mark that way, and its own recipe came back refused.
func (d Descriptor) Plan(r Request) (Plan, error) {
	if err := d.CheckProperties(r.Properties); err != nil {
		return Plan{}, err
	}
	return d.Generator.Plan(r)
}

// CheckProperties refuses any key the format does not declare, and any value
// the declaration does not allow, stopping at the first.
func (d Descriptor) CheckProperties(props map[string]string) error {
	if bad := d.CheckEachProperty(props); len(bad) > 0 {
		return bad[0]
	}
	return nil
}

// Content is one group of files a container holds.
//
// A group rather than a file, because "50 PDFs of 2 MB and 200 JPGs of 500 kB"
// is what somebody writes, and expanding that into 250 entries in the recipe
// would make the recipe unreadable and the diff useless.
type Content struct {
	// Format is the id of the format for these members, from the same
	// registry as any other format. A container holds real files.
	Format string
	// Count is how many members this group contributes.
	Count int
	// Bytes is the exact size of each member.
	Bytes int64
}

// Request is what the caller wants from a generator.
type Request struct {
	// Bytes is the exact size of the file, to the byte.
	//
	// It is meaningless when SizeFromContents is set - read that first.
	Bytes int64
	// SizeFromContents says the caller did not name a size and the generator
	// works it out from Contains, reporting it back in Plan.Bytes.
	//
	// A separate flag rather than a zero in Bytes, because zero is a real
	// size: a TXT file of nought bytes is legal and has a minimum of nought.
	// A sentinel that collides with a legal value is how a guard ends up
	// testing the wrong thing.
	SizeFromContents bool
	// Contains is what a container holds. Empty for every other format, and
	// a format that is not a container never receives it - the engine refuses
	// that before planning starts.
	Contains []Content
	// Seed determines the content. The same seed gives the same bytes.
	Seed uint64
	// Label asks for the self describing label. On by default, turned off
	// with --clean. A generator composes it with LabelText (label.go).
	Label bool
	// Damage is what the engine will break about this file once it is
	// written, as the label states it - "truncate:missing=50" - or empty for
	// a file nothing breaks. A generator does not apply it and reads it for
	// nothing but the label, through LabelText.
	Damage string
	// OnDisk is the size the file has on disk once its damage has changed the
	// length, where Bytes is the size of the whole file before it - a cut
	// asks the generator for more than it keeps. Zero means Bytes is the size
	// on disk. Read for the label alone, like Damage.
	OnDisk int64
	// CutAt is where a damage will cut the file this request writes, as the
	// number of its first bytes that stay, or zero when nothing cuts it.
	//
	// A format whose padding can stand on both sides of its content splits
	// the padding so that the cut keeps the same share of the content as of
	// the whole file, CutAt of Bytes. Otherwise a large file is mostly padding
	// after its content, and a cut of any share leaves the content whole.
	// Bytes is still the whole file and the plan still writes all of it, so
	// the bytes after the cut are the ones the generator never gets to. A
	// format that leaves this alone writes as it always did, and the cut the
	// manifest reports says so (docs/TRUNCATE-2026-11-11.md section 7.2).
	CutAt int64
	// Number is the file's place in its target, counted from one as its name
	// counts it - hero_0007.png is number 7. Zero for a file that is not one
	// of a target's own, such as a picture inside an archive. Read by a
	// placeholder that writes {index} into its picture, and by nothing else.
	Number int
	// Properties are format specific settings, straight from the recipe.
	Properties map[string]string
	// SendAs is the name the target's files are handed to the system under
	// test under (the send-as setting), or empty for their own names. Read by
	// a format that is itself the body of a request, which writes it as the
	// name of the file it carries, and by nothing else.
	SendAs string
	// Measured is what earlier rounds of a walk to the smallest file measured,
	// handed to the next round (Measure), or nil outside one. It changes how
	// long a plan takes and never what the plan says, so RequestKey leaves it
	// out.
	Measured *Measured
}

// Note is something that happened and has to stay visible.
//
// Silence is banned. A file that was skipped, a name the filesystem refused,
// a fidelity level lowered on the fly - every one of those has to show up in
// the manifest and in the output. A manifest that quietly dropped ten files
// looks complete and reaches the test suite as a false truth.
type Note struct {
	// Code is the machine readable reason, for the manifest.
	Code string
	// Detail is one sentence for a person. The manifest carries its English,
	// and a window says it in its own language.
	Detail core.Said
	// inside is what NotesInside gathered for this note, so a container
	// around the one that gathered it gathers it again from the counts
	// rather than from the sentence. Nil for a note a file says of itself.
	inside *gathered
}

// Plan is the answer to "what exactly will be produced", worked out without
// touching the disk.
//
// Splitting this from the writing is what makes --dry-run a matter of
// skipping the second half rather than a separate path that can drift away
// from the real one. It also means a size a format cannot deliver is refused
// before the first file exists.
type Plan struct {
	// Bytes is the exact size the file will have.
	Bytes int64
	// Exact says whether Bytes is measured or estimated. It is false only
	// for a container whose size comes from its contents through a
	// compressing method - and there --dry-run says so out loud rather than
	// showing a number that looks like all the others.
	Exact bool
	// Properties are the declared facts about the file, carried into the
	// manifest so a test can assert on them. Keys a reader outside this
	// program relies on are spelled once, below.
	Properties map[string]any
	// Determinism is the level this particular file reached.
	Determinism Determinism
	// Notes are things that must not be swallowed.
	Notes []Note
	// Memo is the generator's own scratch space, carried from planning to
	// writing. Nothing outside the generator reads it.
	Memo any
	// Work is what writing the file costs beyond writing its bytes, counted
	// as the bytes that would take as long to write - nought for every file
	// whose cost is its bytes. See work.go.
	Work int64
	// Holds is how much memory writing the file takes at once beyond the
	// stream every file is written through - a whole picture in memory, say.
	// Nought for a format that streams, which is most of them.
	//
	// Counted the way the memory setting is: what the process grew by when one
	// file of the shape was written, from the peak a probe measured, so the
	// collector's room is inside the number. Read by the writers alone
	// (engine/parallel.go), which hold the files written at once to what the
	// setting leaves them - docs/STABILITY-REVIEW-2026-10-26.md section 10.8.
	// Like Work, it is a cost only the format knows, and like Work it never
	// reaches the manifest.
	Holds int64
	// PlanHolds is how much memory planning the file took at once, counted
	// the way Holds is - nought for every format whose plan is arithmetic.
	// A picture coded while it plans holds its pixels and the encoder's work
	// then and only the coded bytes after, so its Holds is nought and this is
	// not. Read by the planner alone (engine/planstretch.go), which plans as
	// many files at once as the memory setting leaves room for, and takes the
	// larger of the two.
	PlanHolds int64
}

// PropertyLabelEmbedded is the key a generator sets to say whether the label
// it was asked for actually reached the file.
//
// It is written down once because twenty one places spell it and a typo in any
// of them is silent: the engine reads it with a type assertion that yields
// false rather than an error, so a misspelled key means "this file carries no
// label" in the manifest of a file that carries one.
//
// The spelling itself does not move. It reaches the manifest, which makes it a
// public name under untouchable rule 10 - somebody's test asserts on it - so
// what is centralised here is where it is written, not what it says.
const PropertyLabelEmbedded = "label_embedded"

// PropertyContentType is the property of a request body's plan that holds the
// Content-Type header the body is sent under - with the boundary of a form
// body, which differs from file to file. Spelled once for the reason
// PropertyLabelEmbedded is: the formats write it and the request kits read it.
const PropertyContentType = "content_type"

// RequestBody is a Generator whose file is the whole body of an HTTP request
// rather than a file a request carries, and whose plan says the header it is
// sent under in PropertyContentType. A kit sends such a file as it is, under
// that header, where it would put any other file inside a form of its own.
//
// Asked of the generator rather than declared on the Descriptor, for the
// reason ContextPlanner is: only the few formats it is true of say anything.
type RequestBody interface {
	IsRequestBody()
}

// Generator turns a request into bytes.
type Generator interface {
	// Plan works out what will be produced. It never touches the disk and it
	// never writes a byte.
	Plan(Request) (Plan, error)
	// Write emits exactly Plan.Bytes bytes.
	//
	// The context is carried into the generator rather than only wrapping
	// the loop above it. Without that, interrupting a run in the middle of a
	// two gigabyte file waits for that file to finish, and "stop starting new
	// files" means nothing when there is one enormous file.
	Write(ctx context.Context, w io.Writer, p Plan) error
}

// ContextPlanner is a Generator whose Plan can be stopped part of the way
// through, which is what a format that holds other files needs.
//
// A container plans every file inside it from inside its own Plan, and the
// engine asks for a stop only between one file and the next. Ten thousand
// small pngs in a page took 72 s to plan on 2026-10-14, the same in a mail
// message, a zip and a tar.gz, and a stopped run waited for all of it - under
// SIGTERM in CI long enough for SIGKILL to arrive (review of #178,
// docs/HTML-3-2026-10-14.md section 11).
type ContextPlanner interface {
	PlanContext(ctx context.Context, r Request) (Plan, error)
}

// PlanWith plans r with g, stoppable as far as g is: asked once before it
// starts, and between the files inside it when g is a ContextPlanner.
//
// A container plans its files through this too, so a container inside a
// container stops as soon as the outer one does.
func PlanWith(ctx context.Context, g Generator, r Request) (Plan, error) {
	if err := ctx.Err(); err != nil {
		return Plan{}, err
	}
	if c, ok := g.(ContextPlanner); ok {
		return c.PlanContext(ctx, r)
	}
	return g.Plan(r)
}

// StopOr is what a container returns when a file inside it could not be
// planned: the stop itself when the run was stopped, so it reaches the command
// line as a stop with its own exit code rather than as a file that cannot be
// made, and err otherwise.
func StopOr(ctx context.Context, err error) error {
	if stop := ctx.Err(); stop != nil {
		return stop
	}
	return err
}

// BelowMinimumError is refusing a size a format cannot deliver.
//
// It carries four things on purpose: which format, what its minimum is, why
// that minimum exists, and what to do instead. Rounding up quietly is the one
// thing never on the table - in a batch of ten thousand files a warning is
// lost and the user silently receives data they did not order.
type BelowMinimumError struct {
	Format    string
	Requested int64
	Minimum   int64
	Reason    core.Said
	Hint      core.Said

	// AtLeast says Minimum is a floor rather than the smallest size: what the
	// format can say without making every part, when making them is what is
	// slow. A size at or above it may still be refused, with the exact
	// minimum then. Whoever turns Minimum into a size to offer leaves it
	// alone - a button putting it in the box would lead to another refusal -
	// while a search for the smallest size jumps to it as to any minimum.
	// picture.BelowFloor, O376.
	AtLeast bool
}

// What happened, why the minimum exists, and what to do instead.
//
// The same three accessors UnknownPropertyError has carried since the recipe
// reader started reporting four parts, on the refusal every format can produce.
// Error stays exactly as it was and is still assembled by hand, because the
// order it reads best in is not the order the parts join in - the size asked
// for belongs beside the minimum rather than after the reason. A guard asks
// that the sentence still carries the why and the fix, so the two cannot drift.
func (e *BelowMinimumError) What() string {
	return core.Says("format.BelowMinimumWhat", "%s cannot be smaller than %d B. Requested: %d B",
		core.A("Format", e.Format), core.A("Minimum", e.Minimum), core.A("Requested", e.Requested)).String()
}

func (e *BelowMinimumError) Why() string { return e.Reason.String() }

func (e *BelowMinimumError) Instead() string { return e.Hint.String() }

func (e *BelowMinimumError) Error() string { return e.Said().String() }

// Said is the whole refusal, for a window that says it in its own language.
func (e *BelowMinimumError) Said() core.Said {
	return core.Says("format.BelowMinimum", "%s cannot be smaller than %d B - %s. Requested: %d B. %s",
		core.A("Format", e.Format), core.A("Minimum", e.Minimum), core.A("Why", e.Reason),
		core.A("Requested", e.Requested), core.A("Fix", e.Hint))
}

// SettingSize is the recipe key this refusal is about.
//
// Spelled as the recipe key rather than as either surface's label, for the
// reason engine.RecipeError gives about its own: the keys are the vocabulary
// both surfaces already share, and a third naming is a third thing to keep in
// step.
const SettingSize = core.SettingSize

// AboutSetting lets a window put this message beside the box that caused it.
//
// The one refusal every format can produce, and until 2026-08-12 the only one
// of the four fields on that row with nowhere to land - so a message about the
// size appeared at the foot of the form, 900 px under the box, while a message
// about the count appeared under the count. It answers the same question the
// engine and the preset package answer, and none of the three had to know
// about the others: the window asks an interface rather than switching on a
// type, which is what made this a method rather than a case.
func (e *BelowMinimumError) AboutSetting() string { return SettingSize }

// AboveMaximumError is refusing a size a format is too small to describe.
//
// The mirror of BelowMinimumError, and it exists because three formats were
// using that one for this. A BMP asked for 4294967296 B was told "BMP cannot
// be smaller than 4294967295 B", which is not merely unhelpful - it is the
// opposite of what happened, and the number it offers as a way out is the
// ceiling the request had just passed. ICO and PNG said the same shape of
// thing. Found on 2026-08-26 by asking every registered format what it does
// with a size that does not fit in a thirty two bit field.
//
// It carries the same four parts as every other refusal here - what happened,
// why the ceiling exists, and what to do instead - and answers AboutSetting
// with the same key, so a window marks the same box for either end of the
// range and neither surface had to learn a new type.
type AboveMaximumError struct {
	Format    string
	Requested int64
	Maximum   int64
	Reason    core.Said
	Hint      core.Said
}

func (e *AboveMaximumError) What() string {
	return core.Says("format.AboveMaximumWhat", "%s cannot be larger than %d B. Requested: %d B",
		core.A("Format", e.Format), core.A("Maximum", e.Maximum), core.A("Requested", e.Requested)).String()
}

func (e *AboveMaximumError) Why() string { return e.Reason.String() }

func (e *AboveMaximumError) Instead() string { return e.Hint.String() }

func (e *AboveMaximumError) Error() string { return e.Said().String() }

// Said is the whole refusal, for a window that says it in its own language.
func (e *AboveMaximumError) Said() core.Said {
	return core.Says("format.AboveMaximum", "%s cannot be larger than %d B - %s. Requested: %d B. %s",
		core.A("Format", e.Format), core.A("Maximum", e.Maximum), core.A("Why", e.Reason),
		core.A("Requested", e.Requested), core.A("Fix", e.Hint))
}

func (e *AboveMaximumError) AboutSetting() string { return SettingSize }

// UnknownFormatError is a request for a format nobody registered.
type UnknownFormatError struct {
	ID    string
	Known []string
}

func (e *UnknownFormatError) Error() string { return e.Said().String() }

// Said is the refusal, for a window that says it in its own language.
func (e *UnknownFormatError) Said() core.Said {
	return core.Says("format.Unknown", "unknown format %q. Known formats: %v", core.A("Format", e.ID), core.A("Known", e.Known))
}
