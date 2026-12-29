package guard

import (
	"encoding/json"
	"fmt"
	"maps"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/cli"
	"github.com/donislawdev/TestingFilesGenerator/internal/damage"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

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
