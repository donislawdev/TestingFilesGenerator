package guard

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// TestEveryRuleBetweenSettingsIsDeclared asks every format whether it refuses
// a request its declaration takes - a setting refused because of the value of
// another, written into the generator where no window, no tfg formats and no
// other guard can see it.
//
// That was the state of otlp, log and xml until 2026-12-01: 45 values a window
// offered and the run refused after Generate, measured by
// tools/probes/pairconflicts, which this is (docs/USTAWIENIA-WARUNKOWE-
// 2026-12-01.md). Declared, a rule is a format.Condition, a format.Requirement
// or a format.JointLimit, and the format package refuses from it. A format
// added tomorrow with a rule of its own written into Plan turns this red with
// the settings and the sentence.
//
// The requests are the defaults with zero, one or two choices or switches
// changed, and each setting asked for at one value that is not its default in
// each of them. Two deep is what reaches a chain - a setting that needs a
// metric kind which itself needs a signal. A number is asked one above its
// default rather than at its top: inline at its top plans ten thousand
// pictures before it finds the size too small (O376), and a value refused
// because of another setting is refused at any value but the default. A
// refusal about the size is the size being too small for the value, not two
// settings disagreeing, and is passed over.
func TestEveryRuleBetweenSettingsIsDeclared(t *testing.T) {
	t.Parallel()
	asked := 0
	for _, d := range format.All() {
		plan := plannedBy(d)
		found, n := undeclaredRules(d, requestsAround(d, plan), plan)
		asked += n
		// The floor below is the sum of every format, which one format asked
		// nothing of does not move: its generator refusing every context
		// would leave each of its rules unchecked and this guard green.
		if n == 0 && slices.ContainsFunc(d.Properties, func(p format.Property) bool { return len(askedValues(p)) > 0 }) {
			t.Errorf("%s: no request was asked - the generator refused every context or the declaration every "+
				"value, so no rule between its settings was checked", d.ID)
		}
		for _, f := range found {
			t.Error(f)
		}
	}
	// 2273 for otlp alone on 2026-12-01, and every format adds its own.
	if asked < 5000 {
		t.Fatalf("%d requests asked, where more than 5000 were on 2026-12-01 - the contexts stopped "+
			"being built, and a guard asking nothing is green", asked)
	}

	// The canary: an xml whose generator refuses a byte order mark beside
	// UTF-8, which nothing declares, has to be found.
	xml, err := format.Get("xml")
	if err != nil {
		t.Fatal(err)
	}
	taken := plannedBy(xml)
	hidden := func(props map[string]string) error {
		if (props["encoding"] == "" || props["encoding"] == "utf-8") && props["bom"] == "true" {
			return &format.PropertyValueError{Format: "xml", Key: "bom", Value: "true"}
		}
		return taken(props)
	}
	if found, _ := undeclaredRules(xml, requestsAround(xml, taken), hidden); len(found) == 0 {
		t.Fatal("canary: an xml refusing bom beside utf-8 in its generator passed, so this guard " +
			"cannot tell a declared rule from a hidden one")
	}
}

// plannedBy is what the engine does with a request the declaration took: plan
// it. Settings already planned are answered from before, because three choices
// changed together are met three times, once with each of them as the last, and
// the generator says the same each time (75 s of the tests on Linux went on
// asking, 2026-12-25).
func plannedBy(d format.Descriptor) func(map[string]string) error {
	size := int64(1 << 20)
	if 4*d.MinBytes() > size {
		size = 4 * d.MinBytes()
	}
	answers := map[string]error{}
	return func(props map[string]string) error {
		// Maps print in the order of their keys.
		asked := fmt.Sprintf("%q", props)
		err, known := answers[asked]
		if !known {
			_, err = d.Generator.Plan(format.Request{Bytes: size, Seed: 1, Label: true, Number: 1, Properties: props})
			answers[asked] = err
		}
		return err
	}
}

// undeclaredRules is each request of d, one setting beside each of contexts,
// the declaration takes and plan refuses, and how many requests were asked.
func undeclaredRules(d format.Descriptor, contexts []map[string]string, plan func(map[string]string) error) ([]string, int) {
	asked := 0
	var found []string
	for _, p := range d.Properties {
		for _, v := range askedValues(p) {
			for _, c := range contexts {
				if _, set := c[p.Name]; set {
					continue
				}
				props := map[string]string{p.Name: v}
				for k, val := range c {
					props[k] = val
				}
				if len(d.CheckEachProperty(props)) > 0 {
					continue
				}
				asked++
				err := plan(props)
				var about interface{ AboutSetting() string }
				if err == nil || (errors.As(err, &about) && about.AboutSetting() == format.SettingSize) {
					continue
				}
				found = append(found, fmt.Sprintf("%s: %v is taken by the declaration and refused by the "+
					"generator - a rule between settings nothing declares, so a window offers it: %v", d.ID, props, err))
				break
			}
		}
	}
	return found, asked
}

// requestsAround is the defaults with zero, one or two choices or switches
// changed, each one the declaration and the generator, asked by plan, both take.
func requestsAround(d format.Descriptor, plan func(map[string]string) error) []map[string]string {
	type change struct{ name, value string }
	var singles []change
	for _, p := range d.Properties {
		if p.Kind != format.PropertyChoice && p.Kind != format.PropertyBool {
			continue
		}
		for _, v := range askedValues(p) {
			singles = append(singles, change{p.Name, v})
		}
	}
	all := []map[string]string{{}}
	for i, a := range singles {
		all = append(all, map[string]string{a.name: a.value})
		for _, b := range singles[i+1:] {
			if a.name != b.name {
				all = append(all, map[string]string{a.name: a.value, b.name: b.value})
			}
		}
	}
	return slices.DeleteFunc(all, func(props map[string]string) bool {
		return len(d.CheckEachProperty(props)) > 0 || plan(props) != nil
	})
}

// askedValues is each value of p that asks for something: every choice but
// the default, the other position of a switch, and a number one above its
// default or at the bottom of its range. Text is left out, its values are open.
func askedValues(p format.Property) []string {
	switch p.Kind {
	case format.PropertyChoice:
		return slices.DeleteFunc(slices.Clone(p.Choices), func(v string) bool { return v == p.Default })
	case format.PropertyBool:
		if strings.EqualFold(p.Default, "true") {
			return []string{"false"}
		}
		return []string{"true"}
	case format.PropertyInt:
		if def, err := strconv.ParseInt(p.Default, 10, 64); err == nil && (p.Max == 0 || def+1 <= p.Max) {
			return []string{strconv.FormatInt(def+1, 10)}
		}
		if p.Min != 0 || p.Max != 0 {
			return []string{strconv.FormatInt(p.Min, 10)}
		}
	default:
		// A size, a duration or a text: values too open to pick one that
		// asks for something without asking for the size as well.
	}
	return nil
}
