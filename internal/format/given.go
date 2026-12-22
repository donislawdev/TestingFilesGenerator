package format

import (
	"fmt"
	"strconv"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// What a generator reads out of the settings it was handed. The registry has
// refused a bad value before a generator sees one, on every surface, so what is
// refused here says that this build is broken - a generator called past the
// registry, by a test or by a change that left the registry out.

// WholeNumber is the setting under key as a number, or fallback when nobody
// stated it.
func WholeNumber(id string, props map[string]string, key string, fallback, lowest, highest int) (int, error) {
	raw, ok := props[key]
	if !ok || raw == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0, core.Defect(fmt.Errorf("%s: %s must be a whole number, got %q", id, key, raw))
	}
	if n < lowest || n > highest {
		return 0, core.Defect(fmt.Errorf("%s: %s must be between %d and %d, got %d", id, key, lowest, highest, n))
	}
	return n, nil
}

// ValueOf is one setting's value, or its default, refused in the declaration's
// own words when the declaration does not allow it.
func ValueOf(id string, props map[string]string, p Property) (string, error) {
	v, ok := props[p.Name]
	if !ok || v == "" {
		return p.Default, nil
	}
	if bad := p.Allows(v); !bad.IsZero() {
		return "", &PropertyValueError{Format: id, Key: p.Name, Value: v, Reason: bad, Remedy: p.Instead()}
	}
	return v, nil
}

// CheckJointLimits asks a format's own declaration about a pair of settings, so
// the refusal, the sentence tfg formats prints and the field a window draws all
// come from one line.
func CheckJointLimits(id string, of, by int) error {
	d, err := Get(id)
	if err != nil {
		return err
	}
	for _, j := range d.JointLimits {
		if refused := j.Refusal(id, int64(of), int64(by)); refused != nil {
			return refused
		}
	}
	return nil
}
