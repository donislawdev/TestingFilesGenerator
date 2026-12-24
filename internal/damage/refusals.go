package damage

import (
	"errors"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// The refusals this package produces, each in the four parts D6 asks for: what
// happened, why, what is allowed, and what to do instead. Kept apart from
// Error() so a report can lay them out without printing the same list twice,
// which is the shape internal/format/refusals.go settled and internal/cli
// reads through What/Why/Instead.

// UnknownError is a damage this build does not know.
type UnknownError struct {
	ID    string
	Known []string
}

// What happened, without the list of names.
func (e *UnknownError) What() string { return e.what().String() }

func (e *UnknownError) what() core.Said {
	return core.Says("damage.UnknownWhat", "there is no damage called %q", core.A("Damage", e.ID))
}

// Why this is refused rather than skipped.
//
// Silently ignoring it would produce an intact file whose manifest says it is
// broken, which is untouchable rule 6 read backwards: the silence is not a
// missing file but a missing hole in one.
func (e *UnknownError) Why() string { return e.why().String() }

func (e *UnknownError) why() core.Said {
	return core.Says("damage.UnknownWhy", "a damage has to be one this build knows, and one it does not would leave the file intact while the manifest called it broken")
}

// Instead names what there is, from the registry rather than from a list.
func (e *UnknownError) Instead() string { return e.instead().String() }

func (e *UnknownError) instead() core.Said {
	if len(e.Known) == 0 {
		return core.Says("damage.UnknownInsteadRemove", "remove the damage line")
	}
	return core.Says("damage.UnknownInstead", "use one of: %s", core.A("Known", strings.Join(e.Known, ", ")))
}

func (e *UnknownError) Error() string { return e.Said().String() }

// Parts is what happened, why and what to do instead, for a reader that lays
// them out apart and in its own language.
func (e *UnknownError) Parts() (what, why, instead core.Said) {
	return e.what(), e.why(), e.instead()
}

// Said is the whole refusal, for a window that says it in its own language.
func (e *UnknownError) Said() core.Said {
	if len(e.Known) == 0 {
		return e.what()
	}
	return core.Says("damage.Unknown", "%s. This build has: %s",
		core.A("What", e.what()), core.A("Known", strings.Join(e.Known, ", ")))
}

// SettingError is one entry of a chain stating a setting its damage does not
// take, or a value the declaration of that setting does not allow.
//
// A wrapper around the declaration's own refusal rather than that refusal on
// its own, for two things the refusal underneath cannot know. Which entry of
// the list it is about, so a form marks the right box and the engine names the
// address the recipe reader gives for the same mistake. And its class: a value
// a damage does not allow is wrong whatever format and size are asked for, so
// the command line ends with the code a mistyped flag gets, not the code for a
// request no format can deliver - the call O199 made for an expectation.
//
// The words are the declaration's (format.Property.Allows and Instead), reached
// through Unwrap, so a damage setting and a format setting refuse alike.
type SettingError struct {
	// Position is the entry's place in the chain, counted from one.
	Position int
	// Err is *format.PropertyValueError or *format.UnknownPropertyError.
	Err error
}

func (e *SettingError) Error() string { return e.Err.Error() }

func (e *SettingError) Unwrap() error { return e.Err }

// AboutSetting is the setting inside its entry - damage[1].missing. The
// engine puts the target in front, and a window showing one target keeps the
// last part, which is the name its box is registered under.
func (e *SettingError) AboutSetting() string {
	var about interface{ AboutSetting() string }
	if !errors.As(e.Err, &about) || about.AboutSetting() == "" {
		return core.KeyDamage
	}
	return core.DamageAddress(e.Position, about.AboutSetting())
}

// TooSmallError is a file smaller than the damage it was given.
//
// It is a refusal in the plan rather than a failure part way through, because
// the fault is in the recipe and is visible before the first byte. Measured on
// 2026-09-09: txt declares a minimum of 0 B and a zero byte file really is
// written, so this is reachable rather than theoretical.
type TooSmallError struct {
	Damage    string
	Requested int64
	Floor     int64
}

// AboutSetting puts this on the size box rather than at the foot of the form,
// because the size is the half a person can change without giving up the
// damage.
func (e *TooSmallError) AboutSetting() string { return "size" }

func (e *TooSmallError) What() string { return e.what().String() }

func (e *TooSmallError) what() core.Said {
	return core.Says("damage.TooSmallWhat", "%s needs at least %s and the file is %s",
		core.A("Damage", e.Damage), core.A("Floor", core.ExactBytes(e.Floor)),
		core.A("Requested", core.ExactBytes(e.Requested)))
}

func (e *TooSmallError) Why() string {
	return core.Says("damage.TooSmallWhy", "a file smaller than the damage would come out unchanged, and an unchanged file described as broken is the one thing this tool must not write").String()
}

func (e *TooSmallError) Instead() string { return e.instead().String() }

func (e *TooSmallError) instead() core.Said {
	return core.Says("damage.TooSmallInstead", "Ask for %s or more, or take the damage off this target.",
		core.A("Floor", core.ExactBytes(e.Floor)))
}

func (e *TooSmallError) Error() string { return e.Said().String() }

// Said is the whole refusal, for a window that says it in its own language.
func (e *TooSmallError) Said() core.Said {
	return core.Says("damage.TooSmall", "%s. %s", core.A("What", e.what()), core.A("Instead", e.instead()))
}

// NoChangeError is a damage that ran and moved nothing.
//
// Not a warning. The file would be well formed, every reader would accept it,
// and the manifest would say expected: reject about it - the tool lying in the
// exact place its value lives. It ends the run.
//
// It is per damage rather than per file on purpose. Damages compose, and two
// of them can cancel out - a second zeroing of a band already zeroed does
// nothing - so the question has to be asked after EACH step rather than once
// at the end, which would pass a list whose second entry was idle.
type NoChangeError struct {
	Damage string
	File   string
}

func (e *NoChangeError) What() string { return e.what().String() }

func (e *NoChangeError) what() core.Said {
	return core.Says("damage.NoChangeWhat", "%s changed nothing in %s", core.A("Damage", e.Damage), core.A("File", e.File))
}

func (e *NoChangeError) Why() string { return e.why().String() }

func (e *NoChangeError) why() core.Said {
	return core.Says("damage.NoChangeWhy", "the file would be accepted by every reader while the manifest called it broken, so the run stops rather than writing it")
}

func (e *NoChangeError) Instead() string {
	return core.Says("damage.NoChangeInstead", "give the damage a larger file, different settings, or take it off this target").String()
}

func (e *NoChangeError) Error() string { return e.Said().String() }

// Said is the whole refusal, for a window that says it in its own language.
func (e *NoChangeError) Said() core.Said {
	return core.Says("damage.NoChange", "%s. %s", core.A("What", e.what()), core.A("Why", e.why()))
}

// RuledOutExpectation is the one declared outcome a damaged file cannot have.
//
// It is spelled here rather than imported because internal/manifest sits
// beside this package rather than under it, so the two cannot see each other.
// TestTheOutcomeDamageRulesOutIsTheOneTheManifestKnows compares this against
// manifest.OutcomeAccept and against the list a recipe accepts, which is what
// stops three spellings of one word from drifting apart.
const RuledOutExpectation = "accept"

// ConflictsWithExpectation is the refusal a target earns by damaging its files
// and declaring they will be accepted, or nil when there is no conflict.
//
// It lives here, on the chain, because it is a fact about damage rather than
// about either surface - and both surfaces ask it. Measured on 2026-09-09 with
// the check living in the recipe reader alone: a recipe was refused with code
// 3 while the identical run off the command line ended with code 0 and wrote a
// manifest saying a deliberately broken file should be accepted. The recipe
// reader still asks first, so it keeps reporting this beside every other
// problem of that recipe and with the address of the target - what changed is
// that the engine asks too, so no surface can get past it. See O199.
// Two shapes of one rule, and the pair is deliberate. The engine wants an
// error to hand upwards, while the recipe reader wants the parts - What, Why
// and Instead - to lay out beside the other problems of that recipe.
//
// Written as two functions rather than one returning the concrete type,
// because that one would be the typed nil trap: a nil *ExpectationConflictError
// placed in an error interface is NOT a nil error. Measured 2026-09-09 on a
// four case program - "reject", "sanitize", "" and "accept" all came back
// err != nil - so the engine would have refused EVERY target, damaged or not,
// and the guard beside this one asserts exactly that it does not.
//
// Only where the chain breaks the rules of this kind of file. Where the
// manifest says the outcome depends on the reader - a text cut short, bytes
// after a PNG's end - accepting the file is one of the two answers it offers,
// so a recipe stating it is writing down its own policy. Owner's call on
// 2026-11-10, by the rule of 2026-09-09: refuse only what cannot be true.
func (c Chain) ConflictsWithExpectation(expected string, k Kind) error {
	if bad := c.ExpectationConflict(expected, k); bad != nil {
		return bad
	}
	return nil
}

// ExpectationConflict is the same question answered with the refusal itself,
// or nil. For a caller that needs the parts rather than an error.
func (c Chain) ExpectationConflict(expected string, k Kind) *ExpectationConflictError {
	if len(c) == 0 || expected != RuledOutExpectation {
		return nil
	}
	// An error here is a damage the registry does not know, and that is
	// refused on its own in both surfaces, in its own words.
	if certain, _, err := c.Certain(k); err != nil || !certain {
		return nil
	}
	return &ExpectationConflictError{Outcome: expected}
}

// Eaten is the refusal a chain earns by cutting the tail after a damage that
// added one, or nil.
//
// Asked in the plan because nothing later can see it. Each damage did move
// bytes - the junk was written, and the cut dropped some - so the check that a
// damage changed something passes both, and the manifest would list a damage
// whose bytes the file no longer holds. Order is significant on purpose
// (Chain), so the same two the other way round are allowed: cut, then append.
func (c Chain) Eaten() *EatenError {
	steps, err := c.steps()
	if err != nil {
		return nil
	}
	added := ""
	for _, s := range steps {
		if s.d.AddsTail && added == "" {
			added = s.d.ID
		}
		if s.d.CutsTail && added != "" {
			return &EatenError{Cut: s.d.ID, Added: added}
		}
	}
	return nil
}

// EatenError is a damage that cuts the tail placed after one that added it.
type EatenError struct {
	Cut   string
	Added string
}

// AboutSetting puts this on the damage, because the order of the list is the
// thing to change.
func (e *EatenError) AboutSetting() string { return core.KeyDamage }

func (e *EatenError) What() string { return e.what().String() }

func (e *EatenError) what() core.Said {
	return core.Says("damage.EatenWhat", "%s comes after %s and cuts away what it added",
		core.A("Cut", e.Cut), core.A("Added", e.Added))
}

func (e *EatenError) Why() string { return e.why().String() }

func (e *EatenError) why() core.Said {
	return core.Says("damage.EatenWhy", "the manifest would list a damage whose bytes the file no longer holds")
}

func (e *EatenError) Instead() string { return e.instead().String() }

func (e *EatenError) instead() core.Said {
	return core.Says("damage.EatenInstead", "Put %s before %s.", core.A("Cut", e.Cut), core.A("Added", e.Added))
}

// Parts is what happened, why and what to do instead, for a reader that lays
// them out apart and in its own language.
func (e *EatenError) Parts() (what, why, instead core.Said) {
	return e.what(), e.why(), e.instead()
}

func (e *EatenError) Error() string { return e.Said().String() }

// Said is the whole refusal, for a window that says it in its own language.
func (e *EatenError) Said() core.Said {
	return core.Says("damage.Eaten", "%s. %s", core.A("What", e.what()), core.A("Instead", e.instead()))
}

// SizeConflict is the refusal a chain earns by changing the length of a file
// whose size comes from what it holds, or that is the smallest its format
// makes, or nil.
func (c Chain) SizeConflict(sizeFromContents, smallest bool) *NeedsSizeError {
	if !sizeFromContents && !smallest {
		return nil
	}
	steps, err := c.steps()
	if err != nil {
		return nil
	}
	for _, s := range steps {
		if s.d.Length != nil {
			return &NeedsSizeError{Damage: s.d.ID, Smallest: smallest}
		}
	}
	return nil
}

// NeedsSizeError is a damage that changes the length, on a container whose
// size comes from what it holds.
//
// The two are two definitions of one number. The size of such an archive is
// only known once it is written, so there is no length to cut to, and the
// damage would have to choose one the person never stated (docs/DAMAGE-ETAP-2-2026-11-09.md
// section 4.8).
type NeedsSizeError struct {
	Damage string
	// Smallest says the target asked for the smallest file rather than for
	// what it holds. The size is known there, so the reason is a different
	// one: a cut or a tail makes the file something smallest does not say.
	Smallest bool
}

// AboutSetting puts this on the size box, because naming a size is the half
// a person can change without giving up the damage.
func (e *NeedsSizeError) AboutSetting() string { return "size" }

func (e *NeedsSizeError) What() string { return e.what().String() }

func (e *NeedsSizeError) what() core.Said {
	if e.Smallest {
		return core.Says("damage.NeedsSizeSmallestWhat", "%s changes the length of the file, and this target asks for the smallest file its format makes",
			core.A("Damage", e.Damage))
	}
	return core.Says("damage.NeedsSizeWhat", "%s changes the length of the file, and this target takes its size from what it holds",
		core.A("Damage", e.Damage))
}

func (e *NeedsSizeError) Why() string { return e.why().String() }

func (e *NeedsSizeError) why() core.Said {
	if e.Smallest {
		return core.Says("damage.NeedsSizeSmallestWhy", "a file cut short or carrying more bytes is no longer the smallest one, so the two say different things about its size")
	}
	return core.Says("damage.NeedsSizeWhy", "that size is only known once the file is written, so there is no length to work from")
}

func (e *NeedsSizeError) Instead() string { return e.instead().String() }

func (e *NeedsSizeError) instead() core.Said {
	return core.Says("damage.NeedsSizeInstead", "Give the target a size, or use a damage that keeps the length, such as zero-head.")
}

// Parts is what happened, why and what to do instead, for a reader that lays
// them out apart and in its own language.
func (e *NeedsSizeError) Parts() (what, why, instead core.Said) {
	return e.what(), e.why(), e.instead()
}

func (e *NeedsSizeError) Error() string { return e.Said().String() }

// Said is the whole refusal, for a window that says it in its own language.
func (e *NeedsSizeError) Said() core.Said {
	return core.Says("damage.NeedsSize", "%s. %s", core.A("What", e.what()), core.A("Instead", e.instead()))
}

// ExpectationConflictError is a target that damages a file and expects it to
// be accepted.
//
// Only accept. reject is what damage implies and is the default, while
// sanitize and unspecified are both sensible questions to ask about a broken
// file - a system under test may well be expected to repair it, or the answer
// may be the point of the test. Owner's call on 2026-09-09: refuse the one
// that cannot be true, and leave the two that can.
type ExpectationConflictError struct {
	Outcome string
}

// AboutSetting puts this on the expectation rather than on the damage, because
// the damage is what the target is FOR and the expectation is the line that
// disagrees with it.
func (e *ExpectationConflictError) AboutSetting() string { return "expected" }

func (e *ExpectationConflictError) What() string { return e.what().String() }

func (e *ExpectationConflictError) what() core.Said {
	return core.Says("damage.ConflictWhat", "this target damages the file and expects %q", core.A("Outcome", core.Choice{Of: "expected", Value: e.Outcome}))
}

func (e *ExpectationConflictError) Why() string { return e.why().String() }

func (e *ExpectationConflictError) why() core.Said {
	return core.Says("damage.ConflictWhy", "a damaged file is one that programs reading its format refuse, so expecting it to be accepted is an expectation nothing could meet")
}

// Parts is what happened, why and what to do instead, for a reader that lays
// them out apart and in its own language.
func (e *ExpectationConflictError) Parts() (what, why, instead core.Said) {
	return e.what(), e.why(), e.instead()
}

func (e *ExpectationConflictError) Instead() string { return e.instead().String() }

func (e *ExpectationConflictError) instead() core.Said {
	return core.Says("damage.ConflictInstead", "leave expected out and get reject, or write sanitize if the system you test is meant to repair the file, or unspecified if that is the question")
}

func (e *ExpectationConflictError) Error() string { return e.Said().String() }

// Said is the whole refusal, for a window that says it in its own language.
func (e *ExpectationConflictError) Said() core.Said {
	return core.Says("damage.Conflict", "%s. %s", core.A("What", e.what()), core.A("Instead", e.instead()))
}
