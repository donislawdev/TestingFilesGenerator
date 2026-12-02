package guard

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/parts"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/window"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// A setting that changes a file only while another setting has some values
// (format.Condition) - a placeholder's colours, while the content is not the
// test pattern. The owner's decision of 2026-11-17 hides it in the window
// until it applies (docs/SIZE-FIXES-2026-11-16.md section 6.5). These hold the
// three things that decision rests on. The command line, which hides nothing,
// is told no in words rather than ignored. The window shows exactly the rows
// that apply. And a value left in a hidden box never reaches the run.

// TestASettingThatChangesNothingIsRefusedRatherThanIgnored asks every format
// that declares a condition to plan each such setting where the condition
// does not hold, through the engine - the path a recipe and the command line
// take. A recipe can say that, and a value read and then ignored is a colour
// somebody waits for in silence (rule 6), so each has to come back refused,
// about that setting.
//
// Where the condition does not hold is found rather than worked out from it:
// the defaults with one or two choices changed, the first such request the
// declaration says the setting changes nothing in. Since 2026-12-01 a
// condition can be a chain and an alternative, and working the inverse out of
// one is a second implementation of it.
func TestASettingThatChangesNothingIsRefusedRatherThanIgnored(t *testing.T) {
	dir := t.TempDir()
	viaTheEngine := func(d format.Descriptor, props map[string]string) error {
		_, err := engine.Plan([]engine.Target{{ID: "a", Format: d.ID, Sizes: engine.Uniform(1, 64<<10),
			Properties: props, Label: true}}, engine.Options{OutDir: dir, DryRun: true})
		return err
	}
	asked := 0
	for _, d := range format.All() {
		for _, p := range d.Properties {
			if p.OnlyWhen.IsZero() {
				continue
			}
			asked++
			if wrong := ignoredWhileItChangesNothing(d, p, viaTheEngine); wrong != "" {
				t.Error(wrong)
			}
		}
	}
	// Twelve placeholder settings in png, jpg and svg, sixteen of otlp and
	// five of log on 2026-12-01.
	if asked < 33 {
		t.Fatalf("%d settings declare a condition, where 33 were known on 2026-12-01 - the "+
			"declaration has moved, and this guard asks less than it did", asked)
	}

	// The canary: the same question asked of the generator alone, which since
	// 2026-12-01 leaves the refusal to the declaration, has to find the silence.
	png, err := format.Get("png")
	if err != nil {
		t.Fatal(err)
	}
	planOnly := func(d format.Descriptor, props map[string]string) error {
		_, err := d.Generator.Plan(format.Request{Bytes: 64 << 10, Seed: 1, Label: true, Properties: props})
		return err
	}
	for _, p := range png.Properties {
		if p.Name == "background" {
			if ignoredWhileItChangesNothing(png, p, planOnly) == "" {
				t.Fatal("canary: a png planned without its declaration took background on the test " +
					"pattern quietly and this passed, so the guard cannot tell a refusal from silence")
			}
			return
		}
	}
	t.Fatal("canary: png declares no background, so the canary never ran")
}

// ignoredWhileItChangesNothing asks plan for p beside settings under which p
// changes nothing, and says what is wrong when that is not refused about p.
func ignoredWhileItChangesNothing(d format.Descriptor, p format.Property,
	plan func(format.Descriptor, map[string]string) error) string {
	elsewhere, found := whereItChangesNothing(d, p)
	if !found {
		return fmt.Sprintf("%s: %s declares a condition and no change of one or two other "+
			"settings leaves it unmet", d.ID, p.Name)
	}
	// The same request without p is taken first, so the refusal below is about
	// p and not about anything else the request asks.
	if err := plan(d, elsewhere); err != nil {
		return fmt.Sprintf("%s: %v and nothing else was refused, so nothing here asks about %s: %v",
			d.ID, elsewhere, p.Name, err)
	}
	props := maps.Clone(elsewhere)
	props[p.Name] = askingFor(p)
	err := plan(d, props)
	var refused *format.PropertyValueError
	if !errors.As(err, &refused) || refused.Key != p.Name {
		return fmt.Sprintf("%s: %s=%s beside %v, where it changes nothing, came back %v - "+
			"not a refusal about %s", d.ID, p.Name, props[p.Name], elsewhere, err, p.Name)
	}
	return ""
}

// whereItChangesNothing is the first request of the defaults with one or two
// choices or switches changed under which the declaration says p changes
// nothing.
func whereItChangesNothing(d format.Descriptor, p format.Property) (map[string]string, bool) {
	type change struct{ name, value string }
	var singles []change
	for _, q := range d.Properties {
		if q.Name == p.Name || (q.Kind != format.PropertyChoice && q.Kind != format.PropertyBool) {
			continue
		}
		values := q.Choices
		if q.Kind == format.PropertyBool {
			values = []string{"true", "false"}
		}
		for _, v := range values {
			if v != q.Default {
				singles = append(singles, change{q.Name, v})
			}
		}
	}
	tries := []map[string]string{{}}
	for _, a := range singles {
		tries = append(tries, map[string]string{a.name: a.value})
	}
	for i, a := range singles {
		for _, b := range singles[i+1:] {
			if a.name != b.name {
				tries = append(tries, map[string]string{a.name: a.value, b.name: b.value})
			}
		}
	}
	for _, props := range tries {
		// A request the declaration itself refuses says nothing about p.
		if len(d.CheckEachProperty(props)) > 0 {
			continue
		}
		if !p.Applies(d.Properties, func(name string) string { return props[name] }) {
			return props, true
		}
	}
	return nil, false
}

// askingFor is a value of p that asks for something - one other than its
// default, since a default that arrives was not asked for (a window sends every
// field it draws): the other position of a switch, another value of a list, a
// number one above its default, and for a text the first of a few that the
// setting takes and that differ from its default.
func askingFor(p format.Property) string {
	if values := askedValues(p); len(values) > 0 {
		return values[0]
	}
	for _, v := range []string{"ccc", "x", "1", p.Default + "x"} {
		if v != p.Default && p.Allows(v).IsZero() {
			return v
		}
	}
	return "x"
}

// TestARegistryRefusesAConditionItCannotKeep asks the check every format's
// declaration passes through, with one declaration for each way a condition
// or a requirement can be one nothing could keep, and some it can.
func TestARegistryRefusesAConditionItCannotKeep(t *testing.T) {
	content := format.Property{Name: "content", Kind: format.PropertyChoice, Choices: []string{"placeholder", "test"}}
	guides := format.Property{Name: "guides", Kind: format.PropertyBool, Default: "false",
		OnlyWhen: format.When("content", "placeholder")}
	on := func(cond format.Condition) format.Property {
		return format.Property{Name: "background", Kind: format.PropertyText, OnlyWhen: cond}
	}
	cases := []struct {
		name  string
		props []format.Property
	}{
		{"declared after", []format.Property{on(format.When("content", "placeholder")), content}},
		{"not declared", []format.Property{content, on(format.When("contents", "placeholder"))}},
		{"not a choice", []format.Property{{Name: "content", Kind: format.PropertyText}, on(format.When("content", "placeholder"))}},
		{"no values", []format.Property{content, on(format.When("content"))}},
		{"every value", []format.Property{content, on(format.When("content", "placeholder", "test"))}},
		{"a value it cannot have", []format.Property{content, on(format.When("content", "picture"))}},
		{"a switch held to a word", []format.Property{content, guides, on(format.When("guides", "on"))}},
		{"an alternative with no test", []format.Property{content, on(format.Condition{Any: [][]format.Is{{}}})}},
		{"a bad test in a second alternative", []format.Property{content, guides,
			on(format.When("content", "placeholder").Or(format.When("guides", "maybe")))}},
	}
	for _, c := range cases {
		if format.ConditionProblem(c.props) == "" {
			t.Errorf("%s: the declaration was taken, and no window could keep its condition", c.name)
		}
	}
	// The canaries: ones it can keep are taken, or a check refusing everything
	// would pass every case above. A chain and a switch are among them since
	// 2026-12-01 - otlp needs both.
	for name, props := range map[string][]format.Property{
		"one test":     {content, on(format.When("content", "placeholder"))},
		"a chain":      {content, guides, on(format.When("guides", "true"))},
		"two settings": {content, guides, on(format.When("content", "placeholder").And(format.When("guides", "true")))},
		"an alternative": {content, guides,
			on(format.When("content", "test").Or(format.When("guides", "true")))},
	} {
		if problem := format.ConditionProblem(props); problem != "" {
			t.Errorf("%s: a condition a window can keep was refused: %s", name, problem)
		}
	}

	bom := format.Property{Name: "bom", Kind: format.PropertyBool, Default: "false"}
	encoding := format.Property{Name: "encoding", Kind: format.PropertyChoice, Choices: []string{"utf-16le", "utf-8"}}
	// The requirement rides on bom, the setting it is about, as Requiring
	// attaches it - except where the case is that it does not.
	carrying := func(reqs ...format.Requirement) []format.Property {
		b := bom
		b.Requires = reqs
		return []format.Property{encoding, b}
	}
	require := func(setting string, values []string, when format.Condition) format.Requirement {
		return format.Requirement{When: when, Must: format.Is{Setting: setting, Values: values}}
	}
	for name, req := range map[string]format.Requirement{
		"about another setting":   require("encoding", []string{"utf-8"}, format.When("bom", "true")),
		"every value":             require("bom", []string{"true", "false"}, format.When("encoding", "utf-16le")),
		"a value it cannot have":  require("bom", []string{"yes"}, format.When("encoding", "utf-16le")),
		"no condition":            require("bom", []string{"true"}, format.Condition{}),
		"a condition on itself":   require("bom", []string{"true"}, format.When("bom", "false")),
		"a condition it can't be": require("bom", []string{"true"}, format.When("encoding", "utf-32")),
		"two tests at once": {When: format.When("encoding", "utf-16le"),
			Must: format.Is{Setting: "bom", Values: []string{"true"}, Given: true}},
	} {
		if format.RequirementProblem(carrying(req)) == "" {
			t.Errorf("requirement %s: taken, and nothing could keep it", name)
		}
	}
	if problem := format.RequirementProblem(carrying(require("bom", []string{"true"}, format.When("encoding", "utf-16le")))); problem != "" {
		t.Errorf("a requirement a window can keep was refused: %s", problem)
	}

	// A block folded for half its settings would draw half a block as a fold,
	// and a fold with no block has nothing to name it by.
	grouped := func(name string, folded bool) format.Property {
		return format.Property{Name: name, Kind: format.PropertyText, Group: "Pitfalls", Folded: folded}
	}
	if format.FoldProblem([]format.Property{grouped("a", true), grouped("b", false)}) == "" {
		t.Error("a block folded for one of its two settings was taken")
	}
	if format.FoldProblem([]format.Property{{Name: "a", Kind: format.PropertyText, Folded: true}}) == "" {
		t.Error("a setting folded outside any block was taken")
	}
	if problem := format.FoldProblem(format.Folding([]format.Property{grouped("a", false), grouped("b", false)}, "Pitfalls")); problem != "" {
		t.Errorf("a block Folding folded whole was refused: %s", problem)
	}
}

// TestJoiningTheConditionThatAlwaysHoldsKeepsWhatItMeans joins the condition
// with no alternatives, which always holds, to one that does not: on either
// side of And it changes nothing, and on either side of Or it makes the whole
// always hold. And of it built a condition with no alternatives until
// 2026-12-02, a setting that always applies, and Or dropped it.
func TestJoiningTheConditionThatAlwaysHoldsKeepsWhatItMeans(t *testing.T) {
	content := format.Property{Name: "content", Kind: format.PropertyChoice,
		Choices: []string{"placeholder", "test"}, Default: "placeholder"}
	placeholder := format.When("content", "placeholder")
	applies := func(c format.Condition, value string) bool {
		p := format.Property{Name: "background", Kind: format.PropertyText, OnlyWhen: c}
		return p.Applies([]format.Property{content, p}, func(name string) string {
			if name == "content" {
				return value
			}
			return ""
		})
	}
	always := format.Condition{}
	for name, c := range map[string]struct {
		cond     format.Condition
		withTest bool
	}{
		"always and placeholder": {always.And(placeholder), false},
		"placeholder and always": {placeholder.And(always), false},
		"always or placeholder":  {always.Or(placeholder), true},
		"placeholder or always":  {placeholder.Or(always), true},
	} {
		if !applies(c.cond, "placeholder") {
			t.Errorf("%s: does not apply beside the placeholder", name)
		}
		if got := applies(c.cond, "test"); got != c.withTest {
			t.Errorf("%s: applies beside the test pattern is %v, and it should be %v", name, got, c.withTest)
		}
	}
	// A reason a format really gives, so no sentence is made up here for the
	// catalogue of sentences to find.
	otlp, err := format.Get("otlp")
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(otlp.Properties, func(p format.Property) bool { return p.Name == "depth" })
	if i < 0 || otlp.Properties[i].OnlyWhen.Because.IsZero() {
		t.Fatal("otlp has no depth with a reason, so there is no reason to carry")
	}
	why := otlp.Properties[i].OnlyWhen.Because
	if got := always.For(why).And(placeholder).Because; got.ID() != why.ID() {
		t.Errorf("the reason given on the condition that always holds was lost by And: %q", got.ID())
	}
}

// TestAPlaceholderSettingIsOnTheScreenExactlyWhileItApplies walks both
// screens through the content of a png and asks, after each step, which rows
// are on the screen - read off the declaration, not off a list of names - and
// what the run is told.
//
// One value in the background box all the way through, and a bad one: with
// the content on placeholder the run refuses it, which proves the refusal
// reaches the box, and with the content on the test pattern the same value
// has to reach nothing at all. Back on placeholder the box still holds it.
func TestAPlaceholderSettingIsOnTheScreenExactlyWhileItApplies(t *testing.T) {
	png, err := format.Get("png")
	if err != nil {
		t.Fatal(err)
	}
	heading := ""
	for _, p := range png.Properties {
		if p.Group != "" && !p.OnlyWhen.IsZero() {
			heading = text.SettingGroup(text.FormatOwner("png"), p.Group)
		}
	}
	if heading == "" {
		t.Fatal("png declares no block of settings with a condition, so this guard asks nothing")
	}

	single := window.NewGenerate(newFakeHost(t))
	several := window.NewRecipe(newFakeHost(t))
	for _, s := range []struct {
		name    string
		object  fyne.CanvasObject
		fields  *parts.Fields
		format  string
		at      func(string) string
		settled func()
	}{
		{"the single batch screen", single.Object(), single.Fields(), engine.SettingFormat,
			func(name string) string { return name }, single.Settled},
		{"the batch screen", several.Object(), several.Fields(), recipe.TargetAddress(1, recipe.KeyFormat),
			func(name string) string { return recipe.TargetAddress(1, core.KeyProperties+"."+name) }, several.Settled},
	} {
		chooserIn(t, s.fields, s.format).SetSelected("png")
		openFold(t, s.object, "", text.SettingsFor("png"))
		content := chooserIn(t, s.fields, s.at("content"))
		rows := func(step, value string) {
			t.Helper()
			for _, p := range png.Properties {
				want := p.Applies(png.Properties, func(name string) string {
					if name == "content" {
						return value
					}
					return ""
				})
				if got := s.fields.Lookup(s.at(p.Name)).Object().Visible(); got != want {
					t.Errorf("%s, %s: the row of %s is shown=%v, where %v was due", s.name, step, p.Name, got, want)
				}
			}
			// The heading stays since 2026-12-02, and with the rows hidden
			// the line under it names them and the change that shows them
			// (hiddenline_test.go) - a block simply gone was a block nobody
			// knew to look for.
			lines := strings.Split(shownText(s.object), "\n")
			if !slices.Contains(lines, heading) {
				t.Errorf("%s, %s: the heading %q is gone", s.name, step, heading)
			}
			named := namedInALine(lines, text.SettingLabel("background"))
			if want := value != "placeholder"; named != want {
				t.Errorf("%s, %s: a line names the hidden background=%v, where %v was due", s.name, step, named, want)
			}
		}
		preview := func() string {
			t.Helper()
			pressNamed(t, s.object, text.ButtonPreview())
			s.settled()
			return anyRefusal(s.object)
		}

		rows("the format just chosen", "test")
		content.SetSelected("placeholder")
		rows("the content on placeholder", "placeholder")
		setBox(t, s.fields, s.at("background"), "zzz")
		if saidBy(t, s.fields, s.at("background")) == "" && preview() == "" {
			t.Fatalf("%s: the background zzz on a placeholder was not refused, so nothing below can "+
				"tell a value sent from a value kept", s.name)
		}
		content.SetSelected("test")
		rows("the content back on the test pattern", "test")
		if said := preview(); said != "" {
			t.Errorf("%s: with the background box hidden the run was refused, so what it held was "+
				"sent:\n%s", s.name, said)
		}
		content.SetSelected("placeholder")
		rows("the content on placeholder again", "placeholder")
		if got := boxText(t, s.fields, s.at("background")); got != "zzz" {
			t.Errorf("%s: the background box came back holding %q - what was typed in it went with "+
				"the row", s.name, got)
		}
	}
}
