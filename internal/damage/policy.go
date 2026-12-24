package damage

import (
	"slices"
	"strconv"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// Kind is the format of a file and every one of its settings, defaults filled
// in - what a chain is asked about when the manifest needs to know whether the
// result breaks its format's rules.
//
// Defaults filled in rather than the settings as stated, because a policy case
// narrowed to one value has to match a file that got that value by default as
// surely as one that asked for it.
type Kind struct {
	Format   string
	Settings map[string]string
}

// KindOf is a format with the settings stated for it, defaults filled in.
func KindOf(d format.Descriptor, stated map[string]string) Kind {
	settings := make(map[string]string, len(d.Properties))
	for _, p := range d.Properties {
		if p.Default != "" {
			settings[p.Name] = p.Default
		}
	}
	for name, value := range stated {
		if value != "" {
			settings[name] = value
		}
	}
	return Kind{Format: d.ID, Settings: settings}
}

// matches says whether this case covers a file of this kind, damaged with
// these values.
func (c PolicyCase) matches(k Kind, v Values) bool {
	return c.Format == k.Format && narrowedTo(c.When, k.Settings) && narrowedTo(c.With, v)
}

// narrowedTo says whether every setting named holds one of the values allowed.
// A number is compared as one, because a damage reads 04 and +4 as 4.
func narrowedTo(allowed map[string][]string, have map[string]string) bool {
	for name, values := range allowed {
		held := have[name]
		if n, err := strconv.ParseInt(held, 10, 64); err == nil {
			held = strconv.FormatInt(n, 10)
		}
		if !slices.Contains(values, held) {
			return false
		}
	}
	return true
}

// PolicyFor is the case covering this damage with these values on a file of
// this kind, or false when the damage breaks the format's rules there. A value
// left out is the one the damage has by default.
func (d Descriptor) PolicyFor(k Kind, v Values) (PolicyCase, bool) {
	v = withDefaults(d, v)
	for _, c := range d.Policy {
		if c.matches(k, v) {
			return c, true
		}
	}
	return PolicyCase{}, false
}

// Certain says whether the chain leaves a file of this kind that its format's
// rules forbid. When it does not, why is the sentence the manifest carries.
//
// Certain as soon as ONE damage is, because what it broke stays broken after
// the next: a file cut short after its head was zeroed still has no
// signature. Measured per pair rather than per chain - the witness guard runs
// each damage on its own - and that limit is written down in
// docs/DAMAGE-ETAP-2-2026-11-09.md section 12.9.
func (c Chain) Certain(k Kind) (certain bool, why string, err error) {
	steps, err := c.steps()
	if err != nil {
		return false, "", err
	}
	for _, s := range steps {
		pc, depends := s.d.PolicyFor(k, s.values)
		if !depends {
			return true, "", nil
		}
		if why == "" {
			why = pc.Why
		}
	}
	return false, why, nil
}
