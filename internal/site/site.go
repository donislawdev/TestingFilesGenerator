// Package site renders the project website from content files and facts that
// come from the tool itself.
//
// It exists so the website cannot quietly disagree with the program. The
// numbers a visitor reads - how many formats there are, how small each one can
// be, what an exit code means, which systems have a binary - are not typed
// into a page. They arrive here as data and are rendered, and a guard compares
// what this produces against what is committed under web/public. A format
// added without the site being regenerated turns that guard red.
//
// The split between a number and the word beside it is the point of most of
// what follows. A range comes from the registry, because only the registry
// knows it. The noun after the range comes from the language file, because a
// Polish page saying "pixels" is a page that was translated halfway. Anything
// the registry names and no language explains is a failure here rather than a
// silently English phrase on a Polish page.
//
// This package imports nothing else from the project on purpose. The facts it
// needs live on four different layers, and reaching for them here would put a
// renderer above the command line in the layer map for no reason. The caller
// assembles them instead - see internal/guard/site_test.go, which is external
// to everything and already allowed to look anywhere.
//
// Design notes and the reasoning behind the site itself are in
// docs/WEBSITE-PLAN.md.
package site

import (
	"strings"
)

// Property is one setting a format understands.
//
// It carries the parts rather than a finished sentence, because the sentence
// differs by language and the parts do not.
type Property struct {
	Name    string
	Kind    string
	Min     int64
	Max     int64
	Unit    string
	Choices []string
	// Shape is what free text has to look like, as the registry words it.
	// It is looked up among the terms like a unit, because the registry
	// states it in English. Without it a text setting is described as "text",
	// which says nothing about the value it wants.
	Shape string
	// Default and Detail are the registry's own, in English, and only the
	// page of format settings shows them, which is written in English alone.
	Default string
	Detail  string
}

// Format is one entry of the registry, flattened for display.
//
// Smallest is the number the tool would accept, not the structural floor. They
// differ for formats whose smallest file moves with the seed, and the command
// line prints the accepted one - so the site prints the same, or the two
// surfaces would answer one question with two numbers.
type Format struct {
	ID string
	// Name is what the format is called, from the registry and in English on
	// every page. A proper name is not translated, which is why the registry
	// can own it - and the two that describe rather than name (plain text and
	// a log) are the known exception, decided on 2026-09-24.
	Name string
	// Extensions is every ending a file of the format can have, the usual
	// one first - otlp writes .jsonl, and .json in a layout that makes one
	// JSON document. Which setting gives which is said by tfg formats.
	Extensions  []string
	Fidelity    string
	Determinism string
	Smallest    int64
	Padding     string
	Oracle      string
	Container   bool
	Properties  []Property
}

// Ending is one row of the frozen exit code table, with the meaning filled in
// from the language being rendered.
type Ending struct {
	Code    int
	Meaning string
}

// Preset is one ready-made set of files, named by the question it answers,
// as a card that leads to its own page.
//
// The identifier comes from the registry and the words from the language
// file, for the same reason the units do: the registry states its question in
// English, and a Polish page carrying it would be a page translated halfway.
type Preset struct {
	ID       string
	Title    string
	Question string
	URL      string
}

// Command is one command the tool offers, described in the language being
// rendered.
//
// The name comes from the program and the summary from the language file, the
// same split as a preset and its question. It exists because the page listing
// the commands was a hand copy of what tfg --help prints: on 2026-09-09 the
// program had ten commands and the page had nine, and nothing could tell,
// because Facts carried no list to compare against.
//
// Pad is the spaces between the name and the summary, worked out from the
// longest name rather than written into the template. The block is inside a
// <pre>, so the alignment is content: a number in the template would be a
// fourth copy of "the longest command is ten characters" and would go stale
// the day an eleventh arrives.
type Command struct {
	Name    string
	Pad     string
	Summary string
}

// Damage is one way this build can break a file on purpose, as the page about
// corrupt files lists it.
//
// The identifier, the smallest file and the names of the settings come from
// the registry. What the damage does is a sentence, and a sentence belongs to a
// language, so it is looked up in the language file by the identifier - the
// same split as a command and its summary.
type Damage struct {
	ID       string
	Smallest int64
	Settings []string
}

// Download says which architectures a system actually gets.
//
// Both lists are here because they differ, and a page that flattened them into
// "Windows, macOS, Linux" would be untrue for anybody on an Intel Mac or on
// Windows for ARM who wants the window. An empty GUI list means no window
// binary ships for that system.
type Download struct {
	System string
	CLI    []string
	GUI    []string
}

// Facts is everything the pages may state about the program.
//
// Every field is filled from the program, never from prose. Adding a field
// here means finding the place in the code that owns that fact, not writing
// the value down.
type Facts struct {
	// Version is the build the pages were rendered from, which is what the
	// example manifest says made it. Released is the release a person can
	// install: the same while Version is stable, and the last stable release
	// while Version is a release candidate, because a candidate stays on
	// GitHub and never reaches the image, npm or PyPI. Commands that fetch a
	// release name Released.
	Version   string
	Released  string
	Formats   []Format
	ExitCodes []int
	Presets   []PresetFacts
	Downloads []Download

	// Damages is every way the program can break a file, in the order it
	// lists them. It exists so the page about corrupt files cannot go on
	// describing one when the program has two.
	Damages []Damage

	// Samples is every file of the sample files page, in the order the
	// recipe that makes them lists them (samples.go).
	Samples []Sample

	// Tools is every tool tfg tool list prints, in its order, so the page
	// about them cannot leave one out.
	Tools []string

	// WindowLanguages is how many languages the desktop window speaks.
	WindowLanguages int

	// Docs is what the documentation lists: every command tfg --help prints
	// and its own help, the keys of a recipe, the fields of a manifest, the
	// recipes of the gallery and what tfg mcp offers (reference.go).
	Docs DocsFacts

	// Year is fixed rather than taken from the clock. A footer that rendered
	// the current year would make the committed pages differ from freshly
	// rendered ones every first of January, and the guard would go red for a
	// reason nobody could find.
	Year int

	Links
}

// Links are the addresses the pages lead to. Origin is the site's own.
type Links struct {
	Repo     string
	Releases string
	Issues   string
	Support  string
	Origin   string
}

// FormatCount is how many formats this build has, for prose that needs it.
func (f Facts) FormatCount() int { return len(f.Formats) }

// SettingCount is how many settings the formats take, counted format by
// format: the width of a PNG and the width of a JPG are two.
func (f Facts) SettingCount() int {
	settings := 0
	for _, d := range f.Formats {
		settings += len(d.Properties)
	}
	return settings
}

// Containers lists the formats that can hold other files.
func (f Facts) Containers() []Format {
	var out []Format
	for _, d := range f.Formats {
		if d.Container {
			out = append(out, d)
		}
	}
	return out
}

// WithProperties lists the formats that take settings of their own.
func (f Facts) WithProperties() []Format {
	var out []Format
	for _, d := range f.Formats {
		if len(d.Properties) > 0 {
			out = append(out, d)
		}
	}
	return out
}

// QA is one question and its answer.
//
// The answer is plain text with no markup, and that is deliberate. The same
// pair is rendered twice - once for a reader and once as the structured data
// a search engine reads - and a single source is the only way the two cannot
// come to say different things. Code is an optional command shown under the
// answer, left out of the structured data because a search engine wants the
// sentence, not the shell line.
type QA struct {
	Q    string `json:"q"`
	A    string `json:"a"`
	Code string `json:"code,omitempty"`
}

// Page is one document, in one language.
//
// Key pairs a page with its translation. Two pages sharing a key are the same
// document in two languages, which is what the language switcher and the
// hreflang links are built from - so a missing translation is a missing key
// rather than a broken link.
type Page struct {
	Key         string `json:"key"`
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Nav         string `json:"nav"`

	// Parent is the key of the page this one sits under. A page with a parent
	// is left out of the header, and the parent is marked there while it is
	// open. The pages made from a list - one per preset - get one set in
	// code, and a page written by hand may name its own in site.json.
	Parent string `json:"parent,omitempty"`

	// Untranslated marks a page written in the root language alone, as the
	// pages of the documentation are (docs.go). It names no translation to a
	// search engine, and its language menu leads a reader of another language
	// to the closest page above it that their language has.
	Untranslated bool `json:"untranslated,omitempty"`

	// The two below are never written in site.json. They are set on the
	// pages made from a list, and say which content file holds their text and
	// which item of the list they are about.
	Template string `json:"-"`
	Item     string `json:"-"`
}

// Language is one whole version of the site.
//
// Code is the BCP 47 tag, and it is three things at once: the lang of every
// page, the hreflang other pages name it by, and the directory under
// web/content that holds its text. Locale is the same language the way Open
// Graph spells it, language and region with an underscore - sharing a link in
// German is og:locale de_DE, and a bare "de" is a value the specification does
// not define. Dir is the path prefix, which is a different thing again: lower
// case, so zh-Hans is served under /zh-hans/.
//
// Dir is empty for the language served at the root, which is the one search
// engines are pointed at by x-default. RTL says the language is written right
// to left, which puts dir="rtl" on every page of it.
//
// Endings, Terms, Presets, Commands, Outcomes, Damages and Tools are the places
// where a word has to exist for every value the program can produce, and a
// missing one is an error rather than a gap left in English. Endings is keyed
// by the exit code written out in decimal, Terms by the kind, unit or shape
// exactly as the registry spells it, Presets by the identifier, Commands by
// the name tfg --help prints, Outcomes by the reaction a manifest declares,
// Damages by the identifier of the damage and Tools by the identifier of the
// tool.
type Language struct {
	Identity
	Words    map[string]string     `json:"words"`
	Endings  map[string]string     `json:"endings"`
	Terms    map[string]string     `json:"terms"`
	Presets  map[string]PresetText `json:"presets"`
	Commands map[string]string     `json:"commands"`
	Outcomes map[string]string     `json:"outcomes"`
	Damages  map[string]string     `json:"damages"`
	Tools    map[string]string     `json:"tools"`
	Pages    []Page                `json:"pages"`
	Faq      []QA                  `json:"faq"`

	// Features is what the program does, for the home page (features.go).
	Features []Feature `json:"features"`

	// Docs is the text of the documentation in this language (reference.go).
	Docs *DocsText `json:"docs,omitempty"`
}

// Identity is which language it is and where its pages live.
type Identity struct {
	Code   string `json:"code"`
	Locale string `json:"locale"`
	Name   string `json:"name"`
	Dir    string `json:"dir"`
	RTL    bool   `json:"rtl,omitempty"`
}

// Site is everything needed to render.
type Site struct {
	Facts     Facts
	Languages []Language

	// ContentDir holds one directory per language code, each with one HTML
	// fragment per page key. TemplateDir holds the shell and the partials.
	// AssetDir is copied through untouched.
	ContentDir  string
	TemplateDir string
	AssetDir    string

	// Extra are files copied in from elsewhere in the repository, keyed by
	// their path under the published root. The window screenshot and the
	// application icon come this way rather than being duplicated, so the
	// picture on the site is the picture the project already keeps.
	Extra map[string]string
}

// Alternate is one hreflang entry.
type Alternate struct {
	Lang string
	URL  string
}

// NavItem is one link in the header.
//
// Current is the page being read. Section is the page it sits under, which is
// marked as well so a reader on the page of one preset can see where they
// are - but told apart, because a screen reader announces "current page" for
// the first and would be wrong about the second.
type NavItem struct {
	Label   string
	URL     string
	Current bool
	Section bool
}

// Switch is the link to this page in another language.
//
// Elsewhere says the link leads to another page, because this one is not
// translated. Such a link is no alternate of the page, so it carries no
// rel=alternate and no og:locale:alternate.
type Switch struct {
	Name      string
	URL       string
	Code      string
	Locale    string
	Elsewhere bool
}

// Origin is the address the site is served from, without a trailing slash.
func (s Site) Origin() string { return strings.TrimSuffix(s.Facts.Origin, "/") }

// Host is the name alone, which is what the CNAME file beside the pages holds.
//
// It is derived rather than written down a second time. That file is what
// tells the host which address these pages answer at, and an address that
// disagreed with the one in the sitemap would break the site quietly - every
// canonical link would point somewhere the pages are not served.
func (s Site) Host() string {
	host := s.Origin()
	if i := strings.Index(host, "://"); i >= 0 {
		host = host[i+3:]
	}
	return strings.TrimSuffix(host, "/")
}

// rootLanguage is the one served without a path prefix.
func (s Site) rootLanguage() (Language, bool) {
	for _, l := range s.Languages {
		if l.Dir == "" {
			return l, true
		}
	}
	return Language{}, false
}

// find looks up a page by the key that pairs translations.
func find(l Language, key string) (Page, bool) {
	for _, p := range l.Pages {
		if p.Key == key {
			return p, true
		}
	}
	return Page{}, false
}
