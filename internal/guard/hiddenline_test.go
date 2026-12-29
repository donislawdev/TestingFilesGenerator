package guard

import (
	"slices"
	"strconv"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// A setting that changes nothing now is hidden, and the line at the end of its
// block names it and the change that brings it back - the owner's decision of
// 2026-12-02 (docs/USTAWIENIA-WARUNKOWE-2026-12-01.md section 10). Two halves:
// the change the line names really brings the setting back, for every format
// and every context requestsAround builds, and on the screen every hidden
// setting is named in a line somebody can read.

// TestTheChangeALineNamesBringsTheSettingBack asks ShownBy about every hidden
// setting of every format in every context, and tries each value it names: the
// setting has to apply after that one change, and every other value of the
// same setting has to leave it hidden - a line naming a value that shows
// nothing sends somebody round in circles, and one leaving a value out hides
// a way back.
func TestTheChangeALineNamesBringsTheSettingBack(t *testing.T) {
	asked := 0
	for _, d := range format.All() {
		if !format.AnyConditional(d.Properties) {
			continue
		}
		for _, context := range append([]map[string]string{{}}, requestsAround(d, plannedBy(d))...) {
			value := func(name string) string { return context[name] }
			for _, p := range d.Properties {
				if p.Applies(d.Properties, value) {
					continue
				}
				asked++
				shown, by := p.ShownBy(d.Properties, value)
				if len(by) == 0 {
					t.Errorf("%s %s is hidden beside %v and nothing is named as hiding it", d.ID, p.Name, context)
				}
				for _, is := range shown {
					if wrong := wrongShow(d.Properties, p, context, is); wrong != "" {
						t.Errorf("%s %s beside %v: %s", d.ID, p.Name, context, wrong)
					}
				}
			}
		}
	}
	if asked < 500 {
		t.Fatalf("%d hidden settings asked about, where more than 500 were on 2026-12-02 - the contexts "+
			"stopped being built, and a guard asking nothing is green", asked)
	}

	// The loop above tries the changes ShownBy names, so a ShownBy naming none
	// passes it, and the screen still names the setting under "other values"
	// (review of #276). Two settings one change brings back, and that change.
	for _, a := range []struct {
		format, setting string
		context         map[string]string
		on, value       string
	}{
		{"otlp", "depth", map[string]string{"signal": "metrics"}, "signal", "traces"},
		{"png", "background", map[string]string{"content": "test"}, "content", "placeholder"},
	} {
		d, err := format.Get(a.format)
		if err != nil {
			t.Fatal(err)
		}
		p := d.Properties[settingAt(t, d.Properties, a.setting)]
		shown, _ := p.ShownBy(d.Properties, func(name string) string { return a.context[name] })
		if !slices.ContainsFunc(shown, func(is format.Is) bool { return is.Setting == a.on && slices.Contains(is.Values, a.value) }) {
			t.Errorf("%s %s beside %v: ShownBy names %v, not %s %s", a.format, a.setting, a.context, shown, a.on, a.value)
		}
	}

	// The canary: depth of otlp is hidden beside logs, and a line claiming
	// that logs shows it has to be caught.
	otlp, err := format.Get("otlp")
	if err != nil {
		t.Fatal(err)
	}
	depth := otlp.Properties[settingAt(t, otlp.Properties, "depth")]
	if wrongShow(otlp.Properties, depth, map[string]string{"signal": "metrics"},
		format.Is{Setting: "signal", Values: []string{"logs"}}) == "" {
		t.Fatal("canary: a line saying depth appears when signal is logs passed")
	}
}

// wrongShow is what is wrong with is as the change that shows p beside
// context, or nothing.
func wrongShow(declared []format.Property, p format.Property, context map[string]string, is format.Is) string {
	with := func(v string) bool {
		return p.Applies(declared, func(name string) string {
			if name == is.Setting {
				return v
			}
			return context[name]
		})
	}
	q := declared[indexOfName(declared, is.Setting)]
	switch {
	case is.Given:
		if !with("given") {
			return is.Setting + " given leaves it hidden"
		}
	case len(is.Values) == 0:
		if !with(strconv.FormatInt(is.AtLeast, 10)) {
			return is.Setting + " at " + strconv.FormatInt(is.AtLeast, 10) + " leaves it hidden"
		}
		if is.AtLeast > 0 && with(strconv.FormatInt(is.AtLeast-1, 10)) {
			return is.Setting + " below " + strconv.FormatInt(is.AtLeast, 10) + " shows it too, so the floor named is not the floor"
		}
	default:
		values := q.Choices
		if q.Kind == format.PropertyBool {
			values = []string{"true", "false"}
		}
		named := map[string]bool{}
		for _, v := range is.Values {
			named[v] = true
			if !with(v) {
				return is.Setting + " " + v + " leaves it hidden"
			}
		}
		current := context[is.Setting]
		if current == "" {
			current = q.Default
		}
		for _, v := range values {
			if !named[v] && v != current && with(v) {
				return is.Setting + " " + v + " shows it too and the line leaves it out"
			}
		}
	}
	return ""
}

// indexOfName is where the setting name stands among declared, or -1.
func indexOfName(declared []format.Property, name string) int {
	for i, p := range declared {
		if p.Name == name {
			return i
		}
	}
	return -1
}

// settingAt is indexOfName that stops the test when the setting is not there.
func settingAt(t *testing.T, declared []format.Property, name string) int {
	t.Helper()
	at := indexOfName(declared, name)
	if at < 0 {
		t.Fatalf("no setting %s is declared", name)
	}
	return at
}
