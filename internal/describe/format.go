// Package describe is every registry of the program as data: what a format, a
// preset, a damage and a tool take, in the shape a script reads.
//
// One description for every reader. "tfg formats --json", "tfg preset show
// --json", "tfg damage --json" and "tfg tool list --json" print it, and the
// server for AI assistants (internal/mcp) answers with it, so a setting that
// arrives in a registry reaches all of them at once and none can say less than
// another. The field names are public: scripts read them.
package describe

import (
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// Format is what "tfg formats --json" returns. It carries the three
// things a user cannot guess and that decide whether their request makes
// sense at all - how faithful the file will be, whether it repeats to the
// byte, and how small it can go.
type Format struct {
	ID string `json:"id"`
	// Name is what the format is called, beside the identifier a recipe
	// uses. Added on 2026-09-24, which widens this output and changes the
	// meaning of no key already in it.
	Name        string `json:"name"`
	Extension   string `json:"extension"`
	Fidelity    string `json:"fidelity"`
	Determinism string `json:"determinism"`
	// MinBytes is the structural floor of the format: its skeleton, with no
	// label and every setting at its default. Kept under the name it has
	// always had, because a key in machine output is a public name.
	MinBytes int64 `json:"min_bytes"`
	// SmallestAccepted is the smallest --size this build will actually take
	// for an ordinary run, with the label on. For three formats out of twelve
	// that is not MinBytes, and asking for MinBytes was refused.
	SmallestAccepted int64      `json:"smallest_accepted"`
	Padding          string     `json:"padding_channel"`
	PaddingCap       int64      `json:"padding_capacity,omitempty"`
	Label            string     `json:"label_carrier"`
	Properties       []Property `json:"properties,omitempty"`
	// JointLimits are the rules binding two settings that neither can state on
	// its own, so a script or a window sees them without reading prose.
	JointLimits []JointLimit `json:"joint_limits,omitempty"`
	// Requirements are values a setting has to hold while others hold theirs
	// - XML in UTF-16 opens with a byte order mark. Added on 2026-12-01.
	Requirements []Requirement `json:"requirements,omitempty"`
	Oracle       string        `json:"oracle"`
	Version      string        `json:"generator_version"`
}

// JointLimit is a rule binding two settings, as a script sees it.
type JointLimit struct {
	Of     string `json:"of"`
	By     string `json:"by"`
	Max    int64  `json:"max"`
	Unit   string `json:"unit,omitempty"`
	Detail string `json:"detail"`
}

// Property is one setting as a script sees it. Everything a window would
// need to draw a field is here, which is the point of describing properties
// rather than only naming them.
type Property struct {
	Name    string   `json:"name"`
	Kind    string   `json:"kind"`
	Min     int64    `json:"min,omitempty"`
	Max     int64    `json:"max,omitempty"`
	Unit    string   `json:"unit,omitempty"`
	Choices []string `json:"choices,omitempty"`
	Default string   `json:"default,omitempty"`
	Detail  string   `json:"detail,omitempty"`
	Group   string   `json:"group,omitempty"`
	// Extensions are the values of this setting that change what a file's
	// name ends in, each with its ending, so a script knows the name before
	// the file is made. Absent for every setting that changes no name, which
	// is every one a preset, a damage or a tool takes. Added on 2026-11-11,
	// which widens this output and changes the meaning of no key in it.
	Extensions map[string]string `json:"extensions,omitempty"`
	// OnlyWhen is the setting, and its values, under which this one changes
	// anything - a placeholder's colours while content is placeholder. Absent
	// for a setting that always does. Added on 2026-11-17, widening this
	// output the way extensions did.
	//
	// It keeps the meaning it had then: one setting, which itself always
	// applies, and its values. A condition of any other shape leaves it out
	// rather than putting a part of itself here, because a script reading
	// only_when as it was written would take the part for the whole.
	OnlyWhen *Condition `json:"only_when,omitempty"`
	// AppliesWhen is the whole condition: any of the lists, each list
	// holding when every test in it does, a test of a setting that itself
	// changes nothing never holding. Present for every setting with a
	// condition, the simple ones too, so a script needs to read one key.
	// Added on 2026-12-01 (docs/USTAWIENIA-WARUNKOWE-2026-12-01.md).
	AppliesWhen [][]Condition `json:"applies_when,omitempty"`
	// DefaultBy is the default of a setting whose default a choice decides:
	// the choice, and the default for each of its values, with an empty
	// string for a value that gives no limit at all. Absent for every setting
	// with one default or none, and only a preset's parameters have it.
	// Added on 2026-12-17 (O383).
	DefaultBy *DefaultBy `json:"default_by,omitempty"`
}

// DefaultBy is a format.DefaultBy as --json writes it.
type DefaultBy struct {
	Setting  string            `json:"setting"`
	Defaults map[string]string `json:"defaults"`
}

// defaultByOf is p's DefaultBy for --json, or nothing when it has none.
func defaultByOf(p format.Property) *DefaultBy {
	if p.DefaultBy.IsZero() {
		return nil
	}
	return &DefaultBy{Setting: p.DefaultBy.Setting, Defaults: p.DefaultBy.Defaults}
}

// Condition is one test of a format.Condition as --json writes it: the
// values of a choice or a switch, the floor of a number, or that a text is
// given - exactly one of the three.
type Condition struct {
	Setting string   `json:"setting"`
	Values  []string `json:"values,omitempty"`
	AtLeast int64    `json:"at_least,omitempty"`
	Given   bool     `json:"given,omitempty"`
}

// Requirement is a format.Requirement as --json writes it.
type Requirement struct {
	When [][]Condition `json:"when"`
	Must Condition     `json:"must"`
}

// entryOf is one test for --json.
func entryOf(is format.Is) Condition {
	return Condition{Setting: is.Setting, Values: is.Values, AtLeast: is.AtLeast, Given: is.Given}
}

// conditionOf is a condition for only_when, or nothing - for a setting that
// has none, and for a condition only_when cannot say without saying less than
// it is. See OnlyWhen.
func conditionOf(p format.Property, declared []format.Property) *Condition {
	is, single := p.OnlyWhen.Single()
	if !single || len(is.Values) == 0 {
		return nil
	}
	for _, q := range declared {
		if q.Name == is.Setting && !q.OnlyWhen.IsZero() {
			return nil
		}
	}
	return &Condition{Setting: is.Setting, Values: is.Values}
}

// alternativesOf is a condition as applies_when writes it, or nothing for a
// setting that has none, so the key is absent rather than empty.
func alternativesOf(c format.Condition) [][]Condition {
	if c.IsZero() {
		return nil
	}
	out := make([][]Condition, len(c.Any))
	for i, all := range c.Any {
		for _, is := range all {
			out[i] = append(out[i], entryOf(is))
		}
	}
	return out
}

// requirementsOf is what a format requires, for --json.
func requirementsOf(d format.Descriptor) []Requirement {
	reqs := d.Requirements()
	if len(reqs) == 0 {
		return nil
	}
	out := make([]Requirement, len(reqs))
	for i, r := range reqs {
		out[i] = Requirement{When: alternativesOf(r.When), Must: entryOf(r.Must)}
	}
	return out
}

// SmallestAccepted is the number this command prints as the minimum.
//
// It is what an ordinary run will take, so the label is on and every property
// is at its default - which is what somebody reading that column is about to
// type. The registry's own MinBytes is the structural floor with no label, and
// for pdf, wav and zip the two are not the same number: asking for the floor
// was refused, measured on 2026-08-03.
func SmallestAccepted(d format.Descriptor) int64 {
	return d.SmallestAccepted(format.Request{Label: true})
}

// PropertiesOf is a list of declared settings as a script sees them, the
// same for a format, a preset, a damage and a tool.
func PropertiesOf(declared []format.Property) []Property {
	out := make([]Property, 0, len(declared))
	for _, p := range declared {
		out = append(out, Property{
			Name: p.Name, Kind: string(p.Kind), Min: p.Min, Max: p.Max, Extensions: p.Extensions,
			Unit: p.Unit, Choices: p.Choices, Default: p.Default, Detail: p.Detail,
			Group: p.Group, OnlyWhen: conditionOf(p, declared), AppliesWhen: alternativesOf(p.OnlyWhen),
			DefaultBy: defaultByOf(p),
		})
	}
	return out
}

func jointsOf(d format.Descriptor) []JointLimit {
	if len(d.JointLimits) == 0 {
		return nil
	}
	out := make([]JointLimit, 0, len(d.JointLimits))
	for _, j := range d.JointLimits {
		out = append(out, JointLimit{
			Of: j.Of, By: j.By, Max: j.Max, Unit: j.Unit, Detail: j.Describe(),
		})
	}
	return out
}

// FormatOf is one format as a script sees it.
func FormatOf(d format.Descriptor) Format {
	return Format{
		ID: d.ID, Extension: d.Extension,
		Name:     d.Name,
		Fidelity: string(d.Fidelity), Determinism: string(d.Determinism),
		MinBytes: d.MinBytes(), SmallestAccepted: SmallestAccepted(d),
		Padding: d.Padding.Name, PaddingCap: d.Padding.Capacity,
		Label: string(d.Label), Properties: PropertiesOf(d.Properties), JointLimits: jointsOf(d), Requirements: requirementsOf(d),
		Oracle: d.Oracle, Version: d.GeneratorVersion,
	}
}
