package guard

import (
	"encoding/json"
	"fmt"
	"maps"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/donislawdev/TestingFilesGenerator/internal/cli"
	"github.com/donislawdev/TestingFilesGenerator/internal/damage"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/parts"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/window"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

// An empty limit box of server-limits says the default of the server chosen
// above it, and says the next one when the server changes (O383).
//
// Until 2026-12-17 the three boxes said "worked out from the size", the words
// every number with no default gets, true of a picture's width and untrue of
// a server's limit. Asked of the window with each server chosen in turn,
// against the default the preset declares for it, so a box that kept the
// first server's words after a change is red. The box is measured at every
// server as well, because one sized to the server it opened on cuts the next
// server's default mid-word.
func TestALimitBoxSaysTheDefaultOfTheServerChosenAboveIt(t *testing.T) {
	declared, err := preset.Get(serverLimits)
	if err != nil {
		t.Fatal(err)
	}
	var following []format.Property
	for _, p := range declared.Parameters {
		if !p.DefaultBy.IsZero() {
			following = append(following, p)
		}
	}
	if len(following) == 0 {
		t.Fatal("no setting of server-limits takes its default by the server, so this guard checked nothing")
	}
	stack := following[0].DefaultBy.Setting

	ourTheme(t)
	host := newFakeHost(t)
	window.Open(host)
	if host.content == nil {
		t.Fatal("opening the window put no screen in it")
	}
	t.Cleanup(func() { join(host) })
	w := test.NewWindow(host.content)
	t.Cleanup(w.Close)
	layOut := func() {
		w.Resize(fyne.NewSize(window.LargestOpening.Width, 1599))
		w.Resize(fyne.NewSize(window.LargestOpening.Width, 1600))
	}
	screen := selectTab(t, host.content, text.TabPresets())
	choosePreset(t, screen, serverLimits)
	layOut()
	picker, ok := controlUnder(screen, text.SettingLabel(stack)).(*parts.Chooser)
	if !ok {
		t.Fatalf("the %s setting of server-limits is %T rather than a menu", stack, controlUnder(screen, text.SettingLabel(stack)))
	}

	said := map[string]map[string]bool{}
	for _, server := range following[0].DefaultBy.Values() {
		picker.SetSelected(server)
		layOut()
		for _, p := range following {
			box := entryUnder(t, screen, text.SettingLabel(p.Name))
			want := saysByDefault(p, server)
			if box.PlaceHolder != want {
				t.Errorf("with %s chosen, the empty %s box says %q, and the run would use %q", server, p.Name, box.PlaceHolder, want)
			}
			if needs, got := boxNeededFor(want), box.Size().Width; got < needs {
				t.Errorf("with %s chosen, the %s box is %.0f px wide and %q needs %.0f px, so it is cut off",
					server, p.Name, got, want, needs)
			}
			if said[p.Name] == nil {
				said[p.Name] = map[string]bool{}
			}
			said[p.Name][box.PlaceHolder] = true
		}
	}
	// The state this guard is about: a box whose words differ by server. A
	// table where every server had one default would leave every comparison
	// above green whether the box followed the menu or not.
	for _, p := range following {
		if len(said[p.Name]) < 2 {
			t.Errorf("the %s box said %v for every server, so nothing here shows it follows the menu", p.Name, said[p.Name])
		}
	}

	// Canary: the box of the server chosen last, read against the default
	// of another server, has to be told apart - or the comparison above
	// would pass a box that never moved.
	last := following[0].DefaultBy.Values()[len(following[0].DefaultBy.Values())-1]
	box := entryUnder(t, screen, text.SettingLabel(following[0].Name))
	differs := false
	for _, other := range following[0].DefaultBy.Values() {
		if other != last && box.PlaceHolder != saysByDefault(following[0], other) {
			differs = true
		}
	}
	if !differs {
		t.Errorf("the %s box says %q, which is also the default of every other server, so a stale box would pass",
			following[0].Name, box.PlaceHolder)
	}
}

// saysByDefault is what an empty box of p says while the choice its default
// follows holds value, built from the declaration and the window's catalogue
// rather than asked of the form, which is what is under test.
func saysByDefault(p format.Property, value string) string {
	def, _ := p.DefaultBy.For(value)
	if def == "" {
		return text.PlaceholderLeftEmpty(text.PlaceholderNoLimit())
	}
	return text.PlaceholderLeftEmpty(def)
}

// A default by a choice is refused where nothing could keep it, the way a
// condition is: the window draws the box from the choice above it, so the
// choice has to be declared before it, has to be a choice with a default of
// its own, and has to have a default for every value it offers and none for a
// value it does not.
func TestADefaultByAChoiceIsRefusedWhereNothingCouldKeepIt(t *testing.T) {
	server := format.Property{Name: "server", Kind: format.PropertyChoice, Choices: []string{"a", "b"}, Default: "a"}
	limit := func(d format.DefaultBy) format.Property {
		return format.Property{Name: "limit", Kind: format.PropertySize, DefaultBy: d}
	}
	both := map[string]string{"a": "1mb", "b": ""}
	if why := format.DefaultByProblem([]format.Property{server, limit(format.DefaultBy{Setting: "server", Defaults: both})}); why != "" {
		t.Fatalf("a default for each value of a choice declared above is refused: %s", why)
	}
	withDefault := limit(format.DefaultBy{Setting: "server", Defaults: both})
	withDefault.Default = "2mb"
	notAChoice := server
	notAChoice.Kind, notAChoice.Choices = format.PropertyText, nil
	undecided := server
	undecided.Default = ""
	for _, c := range []struct {
		why      string
		declared []format.Property
	}{
		{"the choice is declared after the box", []format.Property{limit(format.DefaultBy{Setting: "server", Defaults: both}), server}},
		{"nothing of that name is declared", []format.Property{server, limit(format.DefaultBy{Setting: "servr", Defaults: both})}},
		{"the setting is not a choice", []format.Property{notAChoice, limit(format.DefaultBy{Setting: "server", Defaults: both})}},
		{"the choice has no default", []format.Property{undecided, limit(format.DefaultBy{Setting: "server", Defaults: both})}},
		{"a value has no default", []format.Property{server, limit(format.DefaultBy{Setting: "server", Defaults: map[string]string{"a": "1mb"}})}},
		{"a default names a value the choice lacks", []format.Property{server,
			limit(format.DefaultBy{Setting: "server", Defaults: map[string]string{"a": "1mb", "b": "", "c": "2mb"}})}},
		{"a default the box itself refuses", []format.Property{server,
			limit(format.DefaultBy{Setting: "server", Defaults: map[string]string{"a": "lots", "b": ""}})}},
		{"a Default beside it", []format.Property{server, withDefault}},
	} {
		if format.DefaultByProblem(c.declared) == "" {
			t.Errorf("%s, and the declaration is taken", c.why)
		}
	}
	if !format.AnyDefaultBy([]format.Property{server, withDefault}) || format.AnyDefaultBy([]format.Property{server}) {
		t.Error("AnyDefaultBy does not tell a list with a default by a choice from one without, so a format, a damage " +
			"and a tool would take one their engines never fill in")
	}
}

// Every registry asks the rule above of what it is handed. The rule on its own
// proves nothing about a declaration that never meets it, so each registry is
// handed a declaration that is whole but for its DefaultBy. One that keeps
// every rule is server-limits, which is registered when this binary starts.
func TestEveryRegistryRefusesADefaultByItCannotKeep(t *testing.T) {
	server := format.Property{Name: "server", Kind: format.PropertyChoice, Choices: []string{"a", "b"}, Default: "a"}
	limit := format.Property{Name: "limit", Kind: format.PropertySize,
		DefaultBy: format.DefaultBy{Setting: "server", Defaults: map[string]string{"a": "1mb", "b": ""}}}
	halved := limit
	halved.DefaultBy.Defaults = map[string]string{"a": "1mb"}

	txt, err := format.Get("txt")
	if err != nil {
		t.Fatal(err)
	}
	limits, err := preset.Get(serverLimits)
	if err != nil {
		t.Fatal(err)
	}
	broken, checker := damage.All()[0], tool.All()[0]
	const id = "guard-default-by"
	for _, c := range []struct {
		registry, says string
		register       func()
	}{
		{"preset", "server", func() {
			limits.ID, limits.Landing, limits.Parameters = id, false, []format.Property{server, halved}
			preset.Register(limits)
		}},
		{"format", "only a preset keeps", func() {
			format.Register(format.Descriptor{ID: id, Generator: txt.Generator, Properties: []format.Property{server, limit}})
		}},
		{"damage", "only a preset keeps", func() {
			broken.ID, broken.Parameters = id, []format.Property{server, limit}
			damage.Register(broken)
		}},
		{"tool", "only a preset keeps", func() {
			checker.ID, checker.Settings = id, []format.Property{server, limit}
			tool.Register(checker)
		}},
	} {
		refusal := func() (r any) {
			defer func() { r = recover() }()
			c.register()
			return nil
		}()
		if refusal == nil || !strings.Contains(fmt.Sprint(refusal), c.says) || strings.Contains(fmt.Sprint(refusal), "twice") {
			t.Errorf("the %s registry took a default by a choice it cannot keep, or refused it for something else: %v", c.registry, refusal)
		}
	}
}

// A script reads which setting decides a default, and the default for each of
// its values, from both listings of presets - and no such thing beside a
// setting with one default. A value with no limit is there with an empty text,
// because a value left out would read as one nobody thought of.
func TestTheListingsOfPresetsNameADefaultByAChoice(t *testing.T) {
	declared, err := preset.Get(serverLimits)
	if err != nil {
		t.Fatal(err)
	}
	type parameter struct {
		Name      string `json:"name"`
		DefaultBy *struct {
			Setting  string            `json:"setting"`
			Defaults map[string]string `json:"defaults"`
		} `json:"default_by"`
	}
	type entry struct {
		ID         string      `json:"id"`
		Parameters []parameter `json:"parameters"`
	}
	read := func(into any, args ...string) {
		code, stdout, errOut := run(t, args...)
		if code != cli.ExitOK {
			t.Fatalf("%v: exit %d: %s", args, code, errOut)
		}
		if err := json.Unmarshal([]byte(stdout), into); err != nil {
			t.Fatalf("%v is not JSON: %v", args, err)
		}
	}
	var listed []entry
	var shown entry
	read(&listed, "preset", "list", "--json")
	read(&shown, "preset", "show", serverLimits, "--json")
	printed := map[string][]parameter{"preset show": shown.Parameters}
	for _, e := range listed {
		if e.ID == serverLimits {
			printed["preset list"] = e.Parameters
		}
	}

	following, empty := 0, 0
	for _, command := range []string{"preset show", "preset list"} {
		got := printed[command]
		if len(got) != len(declared.Parameters) {
			t.Fatalf("%s --json gives %d settings of %s, which declares %d", command, len(got), serverLimits, len(declared.Parameters))
		}
		for i, p := range declared.Parameters {
			by := got[i].DefaultBy
			switch {
			case p.DefaultBy.IsZero():
				if by != nil {
					t.Errorf("%s --json says the default of %s follows %q, and it has one default", command, p.Name, by.Setting)
				}
			case by == nil || by.Setting != p.DefaultBy.Setting || !maps.Equal(by.Defaults, p.DefaultBy.Defaults):
				t.Errorf("%s --json says %+v decides the default of %s, and the preset declares %+v", command, by, p.Name, p.DefaultBy)
			default:
				following++
				for _, def := range by.Defaults {
					if def == "" {
						empty++
					}
				}
			}
		}
	}
	// The state this guard is about: settings of both kinds were read, and a
	// value with no limit among them.
	if following == 0 || empty == 0 || following == 2*len(declared.Parameters) {
		t.Errorf("of the settings read %d follow a choice and %d values have no limit, so a listing that dropped one kind would pass", following, empty)
	}
}
