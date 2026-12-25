package text

import (
	"embed"
	"encoding/json"
	"errors"
	"io/fs"
	"path"
	"slices"
	"strings"
	// Window labels and tooltips, which are never HTML. The rule is about
	// rendering user content into a page, and this package renders neither.
	// nosemgrep: go.lang.security.audit.xss.import-text-template.import-text-template
	"text/template"

	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

// The catalogue this build carries, as files rather than as code.
//
// Every entry in this package states its English on the spot, beside the reason
// it is worded that way, and that stays the one place English is written. The
// catalogue is where the OTHER languages live, and en.json is that same English
// written out again by tools/gen-locale.py so a translator has a complete file
// to copy rather than a Go package to read. A guard holds the two together, so
// the copy cannot drift into a second opinion.
//
// Compiled in rather than read from beside the binary. This tool ships as one
// file somebody downloads, it does no input or output it was not asked for, and
// a missing language file is a failure mode worth not having.
//
//go:embed locale
var builtIn embed.FS

// The library rather than the toolkit's wrapper around the same library, and
// the reason is measured rather than architectural.
//
// fyne.io/fyne/v2/lang offers exactly this and is already linked into the window
// binary, so it was the obvious choice and was built first. Then it was run on
// this machine, which is set to pl-PL: the toolkit ships its own Polish, so
// Polish is a language it KNOWS, and every message of ours missing from it was
// written to the log as "Translation failure". Measured on 2026-08-25 -
// thirty three lines from building ONE screen, and English on the screen the
// whole time. A fallback that is loud is not a fallback, and this project has
// already written down what a warning nobody can act on does: it teaches people
// to ignore the log.
//
// go-i18n answers a missing message with the default it was handed and says
// nothing, which is the behaviour a fallback has to have. It is not a new
// module either - the toolkit requires it, so it was already in the graph and
// already in the window binary. This build pins the version the toolkit
// resolved rather than the newest, because moving it would move a dependency of
// the toolkit and that is a question about byte stability rather than about
// translations. See docs/STACK.md.
// WRITTEN ONCE, BEFORE ANY SCREEN EXISTS, AND NEVER AGAIN. That is what makes a
// plain variable enough here, and it is a constraint rather than an accident:
// Load writes it, say, sayf and sayN read it on every string the window draws,
// and there is no lock between them.
//
// LoadBuiltIn is called from one place, in run before the first screen is
// built, and a guard holds it there. The moment something calls Load a second
// time - a language switch is the obvious one, and LoadBuiltIn's own comment
// names it as its own piece of work - this becomes a write racing every read on
// the interface thread. The race detector will not necessarily say so either,
// because fyne.Do runs on the calling goroutine under the test driver, which is
// exactly the condition that hides threading defects in this tree.
//
// An atomic pointer would make the write safe and would be a defence nothing in
// this build can redden, which is a shape this project takes out rather than
// keeps - seven such pieces have gone. So the constraint is mechanical instead:
// the guard fails when a second caller appears, and whoever adds the language
// switch starts from this sentence rather than discovering it. Raised by an
// outside review on 2026-09-05.
var localiser *i18n.Localizer

// sayf is say for a sentence that has values in it.
//
// Named fields rather than the printf verbs the rest of this tool writes, and
// the reason is rule 6 rather than taste. A catalogue is DATA: it arrives as a
// file, nothing compiles it, and no test of ours stands between it and the
// window. A translator who writes %s where the code hands a number puts
// "%!d(string=...)" on somebody's screen at run time and nothing says a word. A
// named field cannot be the wrong type, and one that is missing renders as
// "<no value>" - wrong, but visible.
//
// Decided with the owner on 2026-08-26. The printf spelling was the cheaper of
// the two and was turned down: the generator already reads it, the call sites
// stay one line, and the failure it allows is silent and lands on a user.
//
// The fallback renders the English with the same template engine rather than
// returning it raw, because a sentence with {{.Directory}} still in it is not a
// fallback, it is a different defect.
func sayf(id, english string, data map[string]any) string {
	if pseudo {
		return fill(pseudoOf(english), data)
	}
	if localiser == nil {
		return fill(english, data)
	}
	out, err := localiser.Localize(&i18n.LocalizeConfig{
		MessageID:      id,
		DefaultMessage: &i18n.Message{ID: id, Other: english},
		TemplateData:   data,
	})
	if err != nil {
		return fill(english, data)
	}
	return out
}

// sayN is sayf where a count chooses the form of the sentence.
//
// English has two forms and Polish has three, and the library knows which rule
// belongs to which language - so this hands over both English forms and the
// number, and a translator's file may carry as many forms as their language
// needs. Writing "1 file" and "%d files" as two flat entries would have put a
// thing into the catalogue that is broken for Polish before anybody starts,
// with no way to fix it from a translation file.
//
// The count is always available to the sentence as Count, because a plural form
// that cannot say the number is not much use.
func sayN(id, one, other string, count int, data map[string]any) string {
	values := map[string]any{"Count": count}
	for k, v := range data {
		values[k] = v
	}
	if pseudo {
		if count == 1 {
			return fill(pseudoOf(one), values)
		}
		return fill(pseudoOf(other), values)
	}
	if localiser == nil {
		if count == 1 {
			return fill(one, values)
		}
		return fill(other, values)
	}
	out, err := localiser.Localize(&i18n.LocalizeConfig{
		MessageID:      id,
		DefaultMessage: &i18n.Message{ID: id, One: one, Other: other},
		PluralCount:    count,
		TemplateData:   values,
	})
	if err != nil {
		if count == 1 {
			return fill(one, values)
		}
		return fill(other, values)
	}
	return out
}

// fill puts the values into a sentence without the catalogue.
//
// Both failures return the layout untouched rather than an empty string: a
// sentence with its placeholders showing is readable and says something is
// wrong, and nothing at all says the window is broken.
func fill(layout string, data map[string]any) string {
	t, err := template.New("").Parse(layout)
	if err != nil {
		return layout
	}
	var out strings.Builder
	if err := t.Execute(&out, data); err != nil {
		return layout
	}
	return out.String()
}

// say is what every entry in this package asks, and what makes the English
// beside it a default rather than the answer.
//
// The English is handed over on every call rather than kept in a file of its
// own, so there is one place a sentence is written and no way for a catalogue
// to disagree with the code about what it says in English.
func say(id, english string) string { return localise(id, english) }

// localise is the one question both kinds of text ask: the entry under this
// key in the language the window speaks, or the English handed in when there
// is none. say asks it for the window's own sentences and lookup for the
// registries' - see registry.go.
func localise(id, english string) string {
	if pseudo {
		return pseudoOf(english)
	}
	if localiser == nil {
		return english
	}
	out, err := localiser.Localize(&i18n.LocalizeConfig{
		MessageID:      id,
		DefaultMessage: &i18n.Message{ID: id, Other: english},
	})
	if err != nil {
		return english
	}
	return out
}

// Load reads a catalogue and chooses the language to answer in.
//
// The filesystem is a parameter rather than the built in one, so a guard can
// put a language in and watch the window take it. A seam nothing has ever
// pushed a second language through is a seam that compiles.
//
// Languages are tried in the order given and English is always last, so a
// catalogue that carries half a language leaves English sentences rather than
// empty ones. Only the files of those languages are read: there are nineteen of
// them, nine megabytes together, and a window speaks one.
//
// The words of the registries are read from the folder beside the window's own,
// into the same language - see registry.go for why they are a file of their
// own. A catalogue without that folder is a window that has not translated
// them yet, and says their English.
func Load(fsys fs.FS, dir string, prefer ...string) error {
	bundle := i18n.NewBundle(language.English)
	bundle.RegisterUnmarshalFunc("json", json.Unmarshal)

	spoken := append(slices.Clone(prefer), English)
	if err := loadFiles(bundle, fsys, dir, spoken); err != nil {
		return err
	}
	// Not the English copy of the registries' words: it is written for a
	// translator, and the English on screen comes from the registries
	// themselves - a copy one commit behind them must not be able to answer
	// for them.
	//
	// The engine's sentences the same way, and for the same reason: their
	// English is in the code that refuses, and en.json beside them is a copy for
	// a translator - see said.go.
	translated := slices.DeleteFunc(slices.Clone(prefer), func(tag string) bool { return tag == English })
	for _, folder := range []string{RegistryFolder, SaidFolder} {
		err := loadFiles(bundle, fsys, path.Join(dir, folder), translated)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}

	localiser = i18n.NewLocalizer(bundle, spoken...)
	speaking = English
	for _, asked := range prefer {
		if carries(bundle, asked) {
			speaking = asked
			break
		}
	}
	return nil
}

// loadFiles puts the files of these languages from one folder into the bundle.
// A language with no file there is left out rather than refused, and answers in
// English. A folder that is not there is an error, which the caller weighs.
func loadFiles(bundle *i18n.Bundle, fsys fs.FS, dir string, tags []string) error {
	if _, err := fs.Stat(fsys, dir); err != nil {
		return err
	}
	for _, tag := range tags {
		_, err := bundle.LoadMessageFileFS(fsys, path.Join(dir, tag+".json"))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return nil
}

// carries says whether a catalogue was loaded for a language, so that Speaking
// names the language the window answers in rather than the one it was asked
// for - a file missing from the build is the difference.
func carries(bundle *i18n.Bundle, asked string) bool {
	want := language.Make(asked)
	for _, tag := range bundle.LanguageTags() {
		if tag == want {
			return true
		}
	}
	return false
}

// ToolkitFolder is where the words of the graphics toolkit are kept, inside
// the folder of the window's catalogue. Never loaded into the window's own
// catalogue - they are the toolkit's, and are handed to it.
const ToolkitFolder = "toolkit"

// ToolkitWords is the toolkit's words in the language this window speaks, as a
// catalogue file the toolkit reads: the language's own file, the English one
// for a language that has none, and the English disguised in Pseudo.
func ToolkitWords() ([]byte, error) {
	raw, err := fs.ReadFile(builtIn, path.Join("locale", ToolkitFolder, Speaking()+".json"))
	if err != nil {
		raw, err = fs.ReadFile(builtIn, path.Join("locale", ToolkitFolder, English+".json"))
	}
	if err != nil || !pseudo {
		return raw, err
	}
	var entries map[string]map[string]string
	if err := json.Unmarshal(raw, &entries); err != nil {
		return nil, err
	}
	disguised := map[string]map[string]string{}
	for key, entry := range entries {
		disguised[key] = map[string]string{"other": pseudoOf(entry["other"])}
	}
	return json.Marshal(disguised)
}

// LoadBuiltIn is Load over the catalogue compiled into this program.
//
// It is called once, where the window is built. Changing language after that
// needs the screens built again - they are built once on purpose, so that a run
// in flight and everything typed into a form survive moving between tabs, and
// docs/GUI.md section 6 names that as its own piece of work rather than as
// something a text package can do.
//
// The language is decided before this is called - see Resolve - and handed in
// as a tag this build carries. Empty, or English, answers in English. Pseudo
// is the language of whoever builds the window, and answers in no catalogue at
// all: every sentence is its English, disguised.
//
// Since 2026-09-29 the language is chosen on the Preferences screen and takes
// effect from the next start, which is what keeps this the one call it has
// always been. The switch without a restart remains its own piece of work, for
// the reasons in the paragraph above.
func LoadBuiltIn(lang string) error {
	if lang == Pseudo {
		pseudo = true
		lang = ""
	}
	if lang == "" {
		return Load(builtIn, "locale")
	}
	return Load(builtIn, "locale", lang)
}
