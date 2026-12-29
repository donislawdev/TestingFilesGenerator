package guard

import (
	"bytes"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	_ "github.com/donislawdev/TestingFilesGenerator/internal/format/all"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
)

// Exactly one preset declares itself the one a surface opens on.
//
// Before 2026-09-22 both screens opened on the first id in order, which is
// alphabetical - so what somebody saw when they opened the Presets tab was
// decided by whoever wrote a preset next. It changed on the day
// empty-and-minimal arrived, and nine window guards went red at once, none of
// them reporting anything more useful than a field being nil. The catalogue in
// docs/PRESETS.md has fourteen entries, so that was going to keep happening.
//
// Two presets claiming it is a panic at registration rather than a failure
// here, the same way two presets of one id are. What this catches is the other
// end: nobody claiming it, which is silent - preset.Landing falls back to the
// first id, and the fallback exists so that a window still opens rather than so
// that anybody relies on it.
func TestExactlyOnePresetOpensTheWindow(t *testing.T) {
	all := preset.All()
	if len(all) == 0 {
		t.Fatal("no preset is registered, so this guard checked nothing")
	}

	claimed := make([]string, 0, 1)
	for _, p := range all {
		if p.Landing {
			claimed = append(claimed, p.ID)
		}
	}
	switch len(claimed) {
	case 1:
	case 0:
		t.Errorf("no preset says it is the one to open on, so the window falls back to %q - "+
			"the first id in alphabetical order, which is whichever preset gets written next",
			preset.Landing())
	default:
		t.Errorf("%v all say they are the one to open on, and only one can", claimed)
	}

	if got := preset.Landing(); len(claimed) == 1 && got != claimed[0] {
		t.Errorf("%s declares itself the one to open on and the window is told to open on %q",
			claimed[0], got)
	}
}

// TestAFlagAPresetReadsStandsInWithTheValueItDeclares makes each preset with a flag
// it reads left out and with the flag at the value the preset declares for it. A
// screen fills its menu from the declaration and the command line leaves the flag
// out, so two different sets here are one preset that means two things.
//
// The canary is another value, which has to make another set: a preset that
// ignored the flag would pass the comparison above it.
func TestAFlagAPresetReadsStandsInWithTheValueItDeclares(t *testing.T) {
	checked := 0
	for _, p := range preset.All() {
		for _, name := range p.Reads {
			declared := p.ReadDefaults[name]
			bare, err := preset.Expand(p.ID, preset.Args{})
			if err != nil {
				t.Fatalf("%s refused its own defaults: %v", p.ID, err)
			}
			stated, err := preset.Expand(p.ID, preset.Args{name: declared})
			if err != nil {
				t.Fatalf("%s refused --%s %s: %v", p.ID, name, declared, err)
			}
			if !bytes.Equal(bare.Source, stated.Source) {
				t.Errorf("%s declares --%s %s, and leaving the flag out makes a different set", p.ID, name, declared)
			}
			if !anotherValueChangesTheSet(p, name, declared, bare.Source) {
				t.Errorf("%s makes the same set whatever --%s says", p.ID, name)
			}
			checked++
		}
	}
	if checked == 0 {
		t.Fatal("no preset reads a flag, so this guard checked nothing")
	}
}

// anotherValueChangesTheSet is whether some other format makes a different set -
// the first one the preset accepts.
func anotherValueChangesTheSet(p preset.Preset, name, declared string, bare []byte) bool {
	for _, id := range format.IDs() {
		if id == declared {
			continue
		}
		if other, err := preset.Expand(p.ID, preset.Args{name: id}); err == nil {
			return !bytes.Equal(other.Source, bare)
		}
	}
	return false
}
