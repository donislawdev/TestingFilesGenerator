package guard

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
)

// Values to type, marked with backticks in the description of a setting and
// drawn as code (core.Pieces, docs/SIZE-FIXES-2026-11-16.md section 3.9). The
// owner's report of 2026-11-18: in the explanation of the groups of the
// picture sizes preset, nothing told the names to type from the words round
// them. These hold the marks to two promises - a value is the same in every
// language, and every surface that shows one shows it as a value.

// TestAValueToTypeIsTheSameInEveryLanguage reads every catalogue of the window
// and every word list of the site, and asks each translation of a text to
// carry exactly the values its English carries.
//
// A value is what somebody types, so it is the same in every language - a
// translator who put `all` into their own language would send the reader to
// type a word the program refuses. Both ways: a value the translation lost or
// changed, and a value it marked that the English does not have.
func TestAValueToTypeIsTheSameInEveryLanguage(t *testing.T) {
	if got := literalDisagreements(map[string]string{"x": "Leave it at `all`."},
		map[string]string{"x": "Leave it at `every`."}); len(got) == 0 {
		t.Fatal("canary: a translation that changed `all` into `every` agreed with the English, so this compares nothing")
	}

	root := repoRoot(t)
	marked := 0
	for _, dir := range []string{"", "registry", "said"} {
		base := filepath.Join(root, "internal", "gui", "text", "locale", dir)
		english := catalogueTexts(t, filepath.Join(base, "en.json"))
		marked += countMarked(english)
		entries, err := os.ReadDir(base)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if e.IsDir() || e.Name() == "en.json" || !strings.HasSuffix(e.Name(), ".json") {
				continue
			}
			other := catalogueTexts(t, filepath.Join(base, e.Name()))
			for _, wrong := range literalDisagreements(english, other) {
				t.Errorf("internal/gui/text/locale/%s %s: %s", dir, e.Name(), wrong)
			}
		}
	}
	site := filepath.Join(root, "web", "content")
	english := siteTexts(t, filepath.Join(site, "en", "site.json"))
	siteMarked := countMarked(english)
	languages, err := os.ReadDir(site)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range languages {
		if !l.IsDir() || l.Name() == "en" {
			continue
		}
		other := siteTexts(t, filepath.Join(site, l.Name(), "site.json"))
		for _, wrong := range literalDisagreements(english, other) {
			t.Errorf("web/content/%s/site.json: %s", l.Name(), wrong)
		}
	}
	// Reached, not assumed: catalogues with no marked text at all would leave
	// this green while comparing nothing.
	if marked < 10 || siteMarked < 2 {
		t.Fatalf("the window's English names values to type in %d texts and the site's in %d - fewer than were marked "+
			"on 2026-11-18, so the files read are not the ones that carry them", marked, siteMarked)
	}
}

// literalDisagreements is every text of a translation whose values differ from
// its English, by key. A text the translation has not got is the business of
// the guards of missing translations, not this one.
func literalDisagreements(english, other map[string]string) []string {
	var out []string
	for key, said := range other {
		want, ok := english[key]
		if !ok {
			continue
		}
		if a, b := sortedLiterals(want), sortedLiterals(said); !slices.Equal(a, b) {
			out = append(out, fmt.Sprintf("%s names %q to type where the English names %q", key, b, a))
		}
	}
	slices.Sort(out)
	return out
}

// TestAMarkedValueOfAListIsInAList reads the description of every setting
// picked from a list and asks each value it marks to be one of that list, or of
// another list of the same format, preset, damage or tool.
//
// The window says a marked value by the name its list shows
// (text.SettingDetail), so a value that is in no list - renamed, or mistyped -
// would stand on the screen as a word nobody can pick.
func TestAMarkedValueOfAListIsInAList(t *testing.T) {
	canary := []format.Property{{Name: "x", Kind: format.PropertyChoice, Choices: []string{"mixed"}, Detail: "With `mixde` they take turns."}}
	if got := unlistedValues(canary); len(got) != 1 {
		t.Fatalf("canary: a description marking `mixde` beside a list of mixed gave %q", got)
	}
	marked := 0
	for _, d := range declarations() {
		for _, p := range d.props {
			if p.Kind == format.PropertyChoice {
				marked += len(core.Literals(p.Detail))
			}
		}
		for _, wrong := range unlistedValues(d.props) {
			t.Errorf("%s: %s", d.owner, wrong)
		}
	}
	t.Logf("%d marked values read in the descriptions of lists", marked)
	if marked < 200 {
		t.Fatalf("%d marked values read in the descriptions of lists - 306 stood there on 2026-12-24", marked)
	}
}

// unlistedValues is every value a description of a list marks that no list of
// these settings holds.
func unlistedValues(props []format.Property) []string {
	var listed, out []string
	for _, p := range props {
		listed = append(listed, p.Choices...)
	}
	for _, p := range props {
		if p.Kind != format.PropertyChoice {
			continue
		}
		for _, v := range core.Literals(p.Detail) {
			if !slices.Contains(listed, v) {
				out = append(out, fmt.Sprintf("%s marks %q, which is in no list", p.Name, v))
			}
		}
	}
	return out
}

// TestThePagesOfPresetsShowAValueToTypeAsAValue asks every published page of a
// preset whose settings name values to type for those values in <code>, and for no
// backtick left on it. The site splits the marks itself, since it imports nothing
// of ours, so it is held to the values core.Literals reads out of the same words.
func TestThePagesOfPresetsShowAValueToTypeAsAValue(t *testing.T) {
	wanted := map[string][]string{}
	for _, p := range preset.All() {
		for _, param := range p.Parameters {
			wanted[p.ID] = append(append(wanted[p.ID], core.Literals(param.Detail)...), siteTakes(param)...)
		}
	}
	published := map[string]int{}
	root := filepath.Join(repoRoot(t), "web", "public")
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		id := filepath.Base(filepath.Dir(path))
		if err != nil || d.IsDir() || filepath.Base(path) != "index.html" || len(wanted[id]) == 0 {
			return err
		}
		page, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		published[id]++
		for _, wrong := range shownAsWords(string(page), wanted[id]) {
			t.Errorf("%s: %s", filepath.ToSlash(strings.TrimPrefix(path, root)), wrong)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for id, values := range wanted {
		if len(values) > 0 && published[id] == 0 {
			t.Errorf("no published page of the %s preset was read, so the site was not asked about %q", id, values)
		}
	}
	// The canary: a value in plain words and a mark left on the page are both seen.
	if wrong := shownAsWords("<p>Leave it at `all`.</p>", []string{"all"}); len(wrong) != 2 || len(published) < 2 {
		t.Fatalf("a page that shows a value as words is wrong in %q, and pages of %d preset(s) were read", wrong, len(published))
	}
}

// shownAsWords is every value a page does not show in <code>, and the marks left on it.
func shownAsWords(page string, values []string) (wrong []string) {
	if strings.Contains(page, core.Backtick) {
		wrong = append(wrong, "a backtick is published on the page")
	}
	for _, v := range values {
		if !strings.Contains(page, "<code>"+v+"</code>") {
			wrong = append(wrong, fmt.Sprintf("%q is not published as a value, in <code>", v))
		}
	}
	return wrong
}

// siteTakes is the values the settings table of the site shows as code for p:
// each choice, the default, the values its shape marks, and 2mb for a size.
func siteTakes(p format.Property) []string {
	out := slices.Clone(p.Choices)
	if p.Default != "" {
		out = append(out, p.Default)
	}
	out = append(out, core.Literals(p.Shape)...)
	if p.Kind == format.PropertySize {
		out = append(out, "2mb")
	}
	return out
}

func sortedLiterals(s string) []string {
	l := core.Literals(s)
	slices.Sort(l)
	return l
}

func countMarked(texts map[string]string) int {
	n := 0
	for _, s := range texts {
		if len(core.Literals(s)) > 0 {
			n++
		}
	}
	return n
}

// catalogueTexts is every text of one catalogue of the window, by key and form.
func catalogueTexts(t *testing.T, path string) map[string]string {
	t.Helper()
	var raw map[string]map[string]any
	readJSON(t, path, &raw)
	out := map[string]string{}
	for key, entry := range raw {
		for form, v := range entry {
			if s, ok := v.(string); ok && form != "hash" && form != "description" {
				out[key+"/"+form] = s
			}
		}
	}
	return out
}

// siteTexts is every string of one word list of the site, by its path.
func siteTexts(t *testing.T, path string) map[string]string {
	t.Helper()
	var raw any
	readJSON(t, path, &raw)
	out := map[string]string{}
	var walk func(at string, v any)
	walk = func(at string, v any) {
		switch it := v.(type) {
		case map[string]any:
			for k, x := range it {
				walk(at+"/"+k, x)
			}
		case []any:
			for i, x := range it {
				walk(fmt.Sprintf("%s/%d", at, i), x)
			}
		case string:
			out[at] = it
		}
	}
	walk("", raw)
	return out
}

func readJSON(t *testing.T, path string, into any) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, into); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}
