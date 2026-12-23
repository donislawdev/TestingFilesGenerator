package describe

import (
	"github.com/donislawdev/TestingFilesGenerator/internal/damage"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
)

// Damage is what "tfg damage --json" returns.
//
// The parameters ride in the same Property the format and the preset lists
// use, under the same key the preset list gives them. That is not tidiness: a
// damage parameter IS a format.Property, so a script that already knows how to
// draw a field from "tfg preset show --json" draws this one with no new code.
type Damage struct {
	ID     string `json:"id"`
	Detail string `json:"detail"`
	// SmallestFileBytes is the smallest file this damage can be given, with
	// its settings left at their defaults. For a damage made for some formats
	// (Formats), the smallest file of those formats it can break.
	//
	// At the defaults on purpose, because that is the number somebody reading
	// this column is about to ask a run for. The floor is a function of the
	// settings - zero-head's floor IS its bytes value - so a person who raises
	// the setting raises this, and the refusal names the new number rather
	// than this one. tfg formats made the other choice once and printed a
	// floor that runs refused: measured 2026-08-03, pdf announced 3265 and
	// took 3286.
	SmallestFileBytes int64      `json:"smallest_file_bytes"`
	Parameters        []Property `json:"parameters,omitempty"`
	// PolicyDependent is every format where the manifest says the outcome
	// of this damage depends on the reader, with why.
	//
	// Always present, empty for a damage that breaks the rules of every
	// format, so a script reads one key for every damage rather than asking
	// whether it is there. Owner's call on 2026-11-10: every pair makes a
	// file, and this is how a script learns before generating which files the
	// manifest will be certain about.
	PolicyDependent []Policy `json:"policy_dependent"`
	// Formats is every format this damage can be given, for a damage aimed
	// at one place of a format's structure - a PDF's cross reference table.
	// Absent for a damage that breaks a file of any format, which is every
	// damage written before these, so a script that never asked keeps
	// reading the list the same way.
	Formats []string `json:"formats,omitempty"`
}

// Policy is one format where a damage leaves the outcome to the reader.
type Policy struct {
	Format string `json:"format"`
	// Settings narrows the entry to files whose setting holds one of these
	// values. Absent when it covers every file of the format.
	Settings map[string][]string `json:"settings,omitempty"`
	// DamageSettings narrows it the same way to some values of the damage's
	// own settings. Absent when it holds whatever they are.
	DamageSettings map[string][]string `json:"damage_settings,omitempty"`
	Reason         string              `json:"reason"`
}

// DamageOf is one damage as a script sees it.
func DamageOf(d damage.Descriptor) Damage {
	policy := make([]Policy, 0, len(d.Policy))
	for _, c := range d.Policy {
		policy = append(policy, Policy{Format: c.Format, Settings: c.When, DamageSettings: c.With, Reason: c.Why})
	}
	return Damage{
		ID: d.ID, Detail: d.Detail,
		SmallestFileBytes: engine.DamageFloor(d), Parameters: PropertiesOf(d.Parameters), PolicyDependent: policy,
		Formats: d.Formats(),
	}
}
