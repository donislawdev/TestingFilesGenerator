package guard

import (
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/window"
)

// TestARequirementStaysUnderItsBoxWhileAnyRuleAsksIt walks the pages of a pdf
// through the two rules that ask for two pages or more - one while page_size
// is mixed, one while orientation is - and asks after each step whether the
// box of pages says so. The window answered each rule on its own until
// 2026-12-02, so the second, not holding, took back what the first had said:
// mixed page sizes on one page left the box quiet and Generate refused.
func TestARequirementStaysUnderItsBoxWhileAnyRuleAsksIt(t *testing.T) {
	pdf, err := format.Get("pdf")
	if err != nil {
		t.Fatal(err)
	}
	// Asserted rather than assumed: with one rule on pages there is nothing
	// for a second to take back, and every step below passes for nothing.
	rules := 0
	for _, r := range pdf.Requirements() {
		if r.Must.Setting == "pages" {
			rules++
		}
	}
	if rules < 2 {
		t.Fatalf("pdf declares %d requirement(s) on pages, and this guard needs two", rules)
	}
	defaults := map[string]string{}
	for _, p := range pdf.Properties {
		defaults[p.Name] = p.Default
	}

	screen := window.NewGenerate(newFakeHost(t))
	chooserIn(t, screen.Fields(), engine.SettingFormat).SetSelected(pdf.ID)
	openFold(t, screen.Object(), "", text.SettingsFor(pdf.ID))
	size, orientation := chooserIn(t, screen.Fields(), "page_size"), chooserIn(t, screen.Fields(), "orientation")
	pages := entryIn(t, screen.Fields(), "pages")

	for _, step := range []struct {
		name, size, orientation, pages string
		asked                          bool
	}{
		{"page sizes mixed on one page", "mixed", defaults["orientation"], "1", true},
		{"page sizes mixed on two pages", "mixed", defaults["orientation"], "2", false},
		{"both mixed on one page", "mixed", "mixed", "1", true},
		{"orientation alone mixed on one page", defaults["page_size"], "mixed", "1", true},
		{"nothing mixed on one page", defaults["page_size"], defaults["orientation"], "1", false},
	} {
		size.SetSelected(step.size)
		orientation.SetSelected(step.orientation)
		pages.SetText(step.pages)
		said := findField(screen.Fields(), "pages").Saying()
		if step.asked && said == "" {
			t.Errorf("%s: the box of pages says nothing, and Generate refuses the run", step.name)
		}
		if !step.asked && said != "" {
			t.Errorf("%s: the box of pages still says %q, and nothing asks it for more", step.name, said)
		}
	}
}

// TestAFoldedBlockSaysOnlyWhatStillApplies chooses a spelling of ids in the
// pitfalls of an otlp file of traces, folds them, and turns the signal to
// metrics, where nothing spells an id. The folded line said what was chosen
// when the fold closed and nothing after until 2026-12-02, so it went on
// naming a setting the screen had hidden and the run no longer sends.
func TestAFoldedBlockSaysOnlyWhatStillApplies(t *testing.T) {
	otlp, err := format.Get("otlp")
	if err != nil {
		t.Fatal(err)
	}
	group := ""
	for _, p := range otlp.Properties {
		if p.Name == "id_encoding" {
			group = p.Group
			if !p.Folded {
				t.Fatal("the spelling of ids is not in a folded block, so there is no folded line to ask")
			}
		}
	}
	settings := text.SettingsFor(otlp.ID)
	pitfalls := text.SettingGroup(text.FormatOwner(otlp.ID), group)

	screen := window.NewGenerate(newFakeHost(t))
	chooserIn(t, screen.Fields(), engine.SettingFormat).SetSelected(otlp.ID)
	openFold(t, screen.Object(), "", settings)
	chooserIn(t, screen.Fields(), "signal").SetSelected("traces")
	openFold(t, screen.Object(), settings, pitfalls)
	chooserIn(t, screen.Fields(), "id_encoding").SetSelected("base64")
	foldTitled(t, screen.Object(), settings, pitfalls).Tapped(nil)

	said := text.SettingSaid(text.SettingLabel("id_encoding"), text.ChoiceName("id_encoding", "base64"))
	// Asserted rather than assumed: the line has to name it while it applies,
	// or its absence below proves nothing.
	if !strings.Contains(shownText(screen.Object()), said) {
		t.Fatalf("the folded pitfalls of traces do not say %q, so there is nothing to see go", said)
	}
	chooserIn(t, screen.Fields(), "signal").SetSelected("metrics")
	if shown := shownText(screen.Object()); strings.Contains(shown, said) {
		t.Errorf("with the signal on metrics the folded pitfalls still say %q, which no longer applies:\n%s", said, shown)
	}
}
