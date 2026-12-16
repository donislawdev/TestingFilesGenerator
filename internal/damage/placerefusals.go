package damage

import (
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// The two rules a damage aimed at a place brings, each asked by the recipe
// reader and by the engine before a byte is written, as Eaten and
// SizeConflict are (docs/PDF-PR2-2026-12-15.md section 13.2).

// PlaceConflict is the refusal a chain earns by aiming a damage at a place
// the format f does not mark, or nil.
func (c Chain) PlaceConflict(f format.Descriptor) *PlaceError {
	steps, err := c.steps()
	if err != nil {
		return nil
	}
	for _, s := range steps {
		if !s.d.Fits(f) {
			return &PlaceError{Damage: s.d.ID, Format: f.ID, Fits: s.d.Formats(), Any: anyFormat()}
		}
	}
	return nil
}

// anyFormat is every damage that fits any file.
func anyFormat() []string {
	var out []string
	for _, d := range All() {
		if d.Place == "" {
			out = append(out, d.ID)
		}
	}
	return out
}

// PlaceError is a damage made for the structure of some formats, on a file of
// another.
type PlaceError struct {
	Damage, Format string
	// Fits is every format the damage is made for, and Any every damage that
	// breaks any file.
	Fits, Any []string
}

// AboutSetting puts this on the damage, because choosing another one is the
// half a person changes without giving up the format.
func (e *PlaceError) AboutSetting() string { return core.KeyDamage }

func (e *PlaceError) What() string { return e.what().String() }

func (e *PlaceError) what() core.Said {
	return core.Says("damage.PlaceWhat", "%s is made for %s files, and this target makes %s files",
		core.A("Damage", e.Damage), core.A("Fits", listed(e.Fits, core.Conjoined{})), core.A("Format", e.Format))
}

func (e *PlaceError) Why() string { return e.why().String() }

func (e *PlaceError) why() core.Said {
	return core.Says("damage.PlaceWhy", "it breaks one part of their structure, and a %s file has no such part",
		core.A("Format", e.Format))
}

func (e *PlaceError) Instead() string { return e.instead().String() }

func (e *PlaceError) instead() core.Said {
	return core.Says("damage.PlaceInstead", "Choose a damage that breaks any file - %s - or make %s files.",
		core.A("Any", listed(e.Any, core.Disjoined{})), core.A("Fits", listed(e.Fits, core.Disjoined{})))
}

// Parts is what happened, why and what to do instead, for a reader that lays
// them out apart and in its own language.
func (e *PlaceError) Parts() (what, why, instead core.Said) {
	return e.what(), e.why(), e.instead()
}

func (e *PlaceError) Error() string { return e.Said().String() }

// Said is the whole refusal, for a window that says it in its own language.
func (e *PlaceError) Said() core.Said {
	return core.Says("damage.Place", "%s. %s", core.A("What", e.what()), core.A("Instead", e.instead()))
}

// listed is names as a list of the shape of into - joined with and, or with or.
func listed[L core.Conjoined | core.Disjoined](names []string, into L) L {
	for _, n := range names {
		into = append(into, core.Says("damage.Listed", "%s", core.A("Name", n)))
	}
	return into
}

// Overwritten is the refusal a chain earns by putting a damage aimed at a
// place in one list with a damage that cuts the tail or writes over the head,
// or nil. Either can take away or write over the place the first one broke,
// and the manifest would then list a damage the file no longer holds - the
// rule Eaten keeps for a tail.
//
// A damage aimed at a place listed twice is refused for the same reason: the
// second works on the bytes the first broke, and some of them come back -
// pdf-stream-length raises a digit, so nine of it give the length the file
// had, and pdf-xref-offsets moves 998 to 999 and back.
func (c Chain) Overwritten() *OverwrittenError {
	steps, err := c.steps()
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	for _, s := range steps {
		if s.d.Place == "" {
			continue
		}
		if seen[s.d.ID] {
			return &OverwrittenError{Aimed: s.d.ID, Twice: true}
		}
		seen[s.d.ID] = true
	}
	aimed, other := "", step{}
	for _, s := range steps {
		switch {
		case s.d.Place != "" && aimed == "":
			aimed = s.d.ID
		case (s.d.CutsTail || s.d.WritesOverHead) && other.d.ID == "":
			other = s
		}
	}
	if aimed == "" || other.d.ID == "" {
		return nil
	}
	return &OverwrittenError{Aimed: aimed, Other: other.d.ID, Cuts: other.d.CutsTail}
}

// OverwrittenError is a damage aimed at a place, in one list with a damage
// that can take the place away (Cuts) or write over it, or with itself
// (Twice, and then Other is empty).
type OverwrittenError struct {
	Aimed, Other string
	Cuts, Twice  bool
}

// AboutSetting puts this on the damage, because the list is the thing to
// change.
func (e *OverwrittenError) AboutSetting() string { return core.KeyDamage }

func (e *OverwrittenError) What() string { return e.what().String() }

func (e *OverwrittenError) what() core.Said {
	if e.Twice {
		return core.Says("damage.TwiceWhat", "%s is in the list twice, and the second can put back the bytes the first broke",
			core.A("Aimed", e.Aimed))
	}
	if e.Cuts {
		return core.Says("damage.OverwrittenCutWhat", "%s and %s are in one list, and %s can cut away the part %s breaks",
			core.A("Aimed", e.Aimed), core.A("Other", e.Other), core.A("Other2", e.Other), core.A("Aimed2", e.Aimed))
	}
	return core.Says("damage.OverwrittenWhat", "%s and %s are in one list, and %s can write over the part %s breaks",
		core.A("Aimed", e.Aimed), core.A("Other", e.Other), core.A("Other2", e.Other), core.A("Aimed2", e.Aimed))
}

func (e *OverwrittenError) Why() string { return e.why().String() }

func (e *OverwrittenError) why() core.Said {
	return core.Says("damage.OverwrittenWhy", "the manifest would list a damage whose bytes the file no longer holds")
}

func (e *OverwrittenError) Instead() string { return e.instead().String() }

func (e *OverwrittenError) instead() core.Said {
	if e.Twice {
		return core.Says("damage.TwiceInstead", "List %s once.", core.A("Aimed", e.Aimed))
	}
	return core.Says("damage.OverwrittenInstead", "Damage the file with one of them, or make two targets, one with each.")
}

// Parts is what happened, why and what to do instead, for a reader that lays
// them out apart and in its own language.
func (e *OverwrittenError) Parts() (what, why, instead core.Said) {
	return e.what(), e.why(), e.instead()
}

func (e *OverwrittenError) Error() string { return e.Said().String() }

// Said is the whole refusal, for a window that says it in its own language.
func (e *OverwrittenError) Said() core.Said {
	return core.Says("damage.Overwritten", "%s. %s", core.A("What", e.what()), core.A("Instead", e.instead()))
}
