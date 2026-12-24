package guard

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"github.com/donislawdev/TestingFilesGenerator/internal/gui/parts"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"

	"github.com/donislawdev/TestingFilesGenerator/internal/cli"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/window"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
)

// The preset screen, and the one question worth asking about it.
//
// A preset in a window is not "the same idea again" - it is the same run
// reached another way, and D1 says the two ways have to arrive at the same
// place. What makes that fragile here is concrete rather than theoretical:
// turning a parsed recipe into engine targets is written twice, once in
// internal/cli and once in internal/gui/window, because the two sit on the same
// layer and cannot share it. That exact conversion has drifted before. Measured
// 2026-08-04: validate and generate each had one, the one in validate had lost
// BoundaryLimit, and validate refused recipes generate accepted.
//
// So this does not compare the two lists of fields. It runs one preset from
// both surfaces and compares what lands on the disk.

// presetScreen opens the window and moves to the preset tab.
//
// It returns that tab rather than the window: since 2026-08-11 the window holds
// every screen at once, and both work screens have a field called "output
// directory", so a lookup across the whole thing finds whichever comes first.
// The preset screen builds the minimal set the command line builds, with the
// formats typed into the box.
//
// This is what the two parity entries for empty-and-minimal stand on. The
// screen draws the parameter from the same declaration the flag comes from, so
// "it appears on both surfaces" is nearly free - and nearly free is the problem.
// What is NOT free is that a list typed into a box reaches the engine as the
// same list the flag carries, in the same order, producing the same bytes.
//
// Three formats rather than the default, because the default is the one value
// that cannot tell a box that works from a box whose contents are dropped: with
// "all" standing in either way, a screen that sent nothing would pass.
func TestThePresetScreenBuildsTheMinimalSetTheCommandLineBuilds(t *testing.T) {
	root := t.TempDir()
	fromCLI := filepath.Join(root, "cli")
	fromWindow := filepath.Join(root, "window")

	const chosen = "png,txt,zip"

	var out, errOut bytes.Buffer
	if code := cli.Run(context.Background(), []string{
		"generate", "--preset", "empty-and-minimal", "--formats", chosen, "--out", fromCLI,
	}, &out, &errOut); code != cli.ExitOK {
		t.Fatalf("the command line refused the preset: exit %d\n%s", code, errOut.String())
	}

	host, content := presetScreen(t)
	choosePreset(t, content, "empty-and-minimal")
	fill(t, content, text.FieldOutputDir(), fromWindow)
	fill(t, content, text.SettingLabel("formats"), chosen)
	press(t, content, "Generate")
	waitForManifest(t, host, fromWindow)
	join(host)

	cliNames, windowNames := namesIn(t, fromCLI), namesIn(t, fromWindow)
	if strings.Join(cliNames, " ") != strings.Join(windowNames, " ") {
		t.Fatalf("the two surfaces produced different files.\n  command line: %v\n  window:       %v",
			cliNames, windowNames)
	}

	// png, txt and zip are three minimal files, and txt reaches nought bytes so
	// it brings an empty one as well. Asserted rather than logged, because an
	// equality between two empty sets proves nothing.
	const wanted = 4
	if len(cliNames) != wanted+2 {
		t.Fatalf("the preset produced %d thing(s) and %d files, a manifest and its instructions were expected: %v",
			len(cliNames), wanted, cliNames)
	}

	compared := 0
	for _, name := range cliNames {
		if name == "manifest.json" {
			continue
		}
		// The instructions are compared byte for byte like the files - both
		// surfaces write them through one function and from one manifest - but
		// counted apart, because wanted is the size of the set.
		if !isRecord(name) {
			compared++
		}
		a, err := os.ReadFile(filepath.Join(fromCLI, name))
		if err != nil {
			t.Fatalf("reading %s from the command line run: %v", name, err)
		}
		b, err := os.ReadFile(filepath.Join(fromWindow, name))
		if err != nil {
			t.Fatalf("reading %s from the window run: %v", name, err)
		}
		if !bytes.Equal(a, b) {
			t.Errorf("%s differs between the surfaces: %d B from the command line, %d B from the window",
				name, len(a), len(b))
		}
	}
	if compared != wanted {
		t.Fatalf("%d files were compared and %d were expected", compared, wanted)
	}

	// The record has to agree too, or two runs that produced the same bytes
	// would still be described differently to whoever reads the manifest.
	for _, want := range []string{`"id": "empty-and-minimal"`, `"formats": "` + chosen + `"`} {
		if !strings.Contains(manifestText(t, fromWindow), want) {
			t.Errorf("the window's manifest does not carry %s", want)
		}
		if !strings.Contains(manifestText(t, fromCLI), want) {
			t.Errorf("the command line's manifest does not carry %s", want)
		}
	}
}

// choosePreset picks one preset on the screen by name.
//
// Explicitly, rather than leaning on the choice the screen opens with. That
// choice is the first id in order, so it moved the day a preset sorting before
// size-boundaries arrived - and six guards went red at once, every one of them
// reporting that a field was not on the screen rather than that they had been
// looking at a different preset. A guard that names what it is about cannot be
// moved by the next preset to be written.
func choosePreset(t *testing.T, content fyne.CanvasObject, id string) {
	t.Helper()
	control := controlUnder(content, text.FieldPreset())
	picker, ok := control.(*parts.Chooser)
	if !ok {
		t.Fatalf("the preset field is %T rather than a list to choose from", control)
	}
	picker.SetSelected(id)
}

func presetScreen(t *testing.T) (*fakeHost, fyne.CanvasObject) {
	t.Helper()
	host := newFakeHost(t)
	window.Open(host)
	if host.content == nil {
		t.Fatal("opening the window put no screen in it")
	}
	// Same reason as screen(): nothing this window started may outlive the test
	// that started it.
	t.Cleanup(func() { join(host) })
	return host, selectTab(t, host.content, text.TabPresets())
}

// The window offers every preset this build registered.
func TestTheWindowOffersEveryPresetThereIs(t *testing.T) {
	_, content := presetScreen(t)

	control := controlUnder(content, text.FieldPreset())
	picker, ok := control.(*parts.Chooser)
	if !ok {
		t.Fatalf("the preset field is %T rather than a list to choose from", control)
	}
	if strings.Join(picker.Options, ",") != strings.Join(preset.IDs(), ",") {
		t.Errorf("the window offers %v and the registry has %v", picker.Options, preset.IDs())
	}
	if picker.Selected == "" {
		t.Error("no preset is chosen when the screen opens")
	}
	t.Logf("%d preset(s) offered, all from the registry", len(picker.Options))
}

// A field per declared parameter, drawn by the same code that draws a format's
// settings - because a preset parameter is a format.Property. One declaration
// type, one set of controls, one wording for a refusal.
func TestTheWindowDrawsAFieldForEveryPresetParameter(t *testing.T) {
	_, content := presetScreen(t)
	picker := controlUnder(content, text.FieldPreset()).(*parts.Chooser)

	checked := 0
	for _, p := range preset.All() {
		picker.SetSelected(p.ID)

		// The question is what somebody chooses by. A list of ids says nothing
		// about which one answers what they came to ask, and the question is the
		// whole reason a preset is not just a recipe with a name.
		if shown := everythingSaid(content); !strings.Contains(shown, p.Question) {
			t.Errorf("the screen does not show the question %s closes: %q", p.ID, p.Question)
		}

		for _, param := range p.Parameters {
			control := controlUnder(content, text.SettingLabel(param.Name))
			if control == nil {
				t.Errorf("%s declares the parameter %q and the window draws no field for it", p.ID, param.Name)
				continue
			}
			if bad := wrongKindOfControl(param, control); bad != "" {
				t.Errorf("%s.%s is %s", p.ID, param.Name, bad)
			}
			saysWhatItTakes(t, everythingSaid(content), text.PresetOwner(p.ID), param)
			checked++
		}
	}
	if checked == 0 {
		t.Fatal("no parameter was examined - this guard would pass without checking anything")
	}
	t.Logf("%d declared parameter(s), each with a field drawn from the declaration", checked)
}

// One preset, both surfaces, the same bytes and the same record.
//
// This is the guard the screen exists to earn. It compares three things that
// drift separately: the files, the recipe hash, and the preset block of the
// manifest - which says WHICH numbers were ours rather than only which preset
// this came from, and is untouchable rule 5 in the contract.
func TestThePresetScreenAndTheCommandLineProduceTheSameRun(t *testing.T) {
	fromCLI := t.TempDir()
	fromWindow := t.TempDir()

	// The format is stated on both sides, since 2026-08-27, and the reason is a
	// correction worth keeping.
	//
	// The menu on this screen used to open on "not stated - pdf" and send
	// nothing, so the command line matched it by not saying --format either.
	// Taking that entry off was justified by measuring the manifest's
	// DEFAULTED list, which never names format - true, and not the whole
	// answer: the PARAMETERS block does record it once it is given, so a window
	// that now states pdf writes a line the bare command line does not.
	//
	// Stated here rather than taken off the screen, because the screen is the
	// honest half. The menu shows the word "pdf" to whoever is looking at it,
	// so a manifest claiming nobody chose a format would be describing a
	// different screen. What this guard is for is unchanged: one preset, two
	// surfaces, the same bytes and the same record.
	var out, errOut bytes.Buffer
	if code := cli.Run(context.Background(), []string{
		"generate", "--preset", "size-boundaries", "--limit", "2mb", "--format", "pdf", "--out", fromCLI,
	}, &out, &errOut); code != cli.ExitOK {
		t.Fatalf("the command line refused the preset: exit %d\n%s", code, errOut.String())
	}

	host, content := presetScreen(t)
	choosePreset(t, content, "size-boundaries")
	fill(t, content, text.FieldOutputDir(), fromWindow)
	fill(t, content, text.SettingLabel("limit"), "2mb")
	press(t, content, "Generate")
	waitForManifest(t, host, fromWindow)
	join(host)

	cliNames, windowNames := namesIn(t, fromCLI), namesIn(t, fromWindow)
	if strings.Join(cliNames, " ") != strings.Join(windowNames, " ") {
		t.Fatalf("the two surfaces produced different files.\n  command line: %v\n  window:       %v",
			cliNames, windowNames)
	}

	// Two empty sets are equal, and an equality that can be satisfied by
	// emptiness is an equality that proves nothing. The comparison below walks
	// this list, so a run that produced nothing but a manifest would compare
	// zero files and pass - which is the shape that took another project's
	// guard from catching 30 injected faults out of 30 down to 13, with the
	// mutation report still looking clean.
	//
	// size-boundaries is seven files, the manifest and its instructions, and
	// asserting the count here rather than logging it is the whole difference.
	const wanted = 7
	if len(cliNames) != wanted+2 {
		t.Fatalf("the preset produced %d thing(s) and %d files, a manifest and its instructions were expected: %v",
			len(cliNames), wanted, cliNames)
	}

	// Byte for byte, because "the same set" and "the same files" are different
	// claims and only the second one is worth anything to somebody whose test
	// suite hashes them.
	compared := 0
	for _, name := range cliNames {
		if name == "manifest.json" {
			continue
		}
		// The instructions are compared byte for byte like the files - both
		// surfaces write them through one function and from one manifest - but
		// counted apart, because wanted is the size of the set.
		if !isRecord(name) {
			compared++
		}
		a, err := os.ReadFile(filepath.Join(fromCLI, name))
		if err != nil {
			t.Fatalf("reading %s from the command line run: %v", name, err)
		}
		b, err := os.ReadFile(filepath.Join(fromWindow, name))
		if err != nil {
			t.Fatalf("reading %s from the window run: %v", name, err)
		}
		if !bytes.Equal(a, b) {
			t.Errorf("%s differs between the surfaces: %d B from the command line, %d B from the window",
				name, len(a), len(b))
		}
	}

	cliManifest := manifestText(t, fromCLI)
	windowManifest := manifestText(t, fromWindow)

	for _, part := range []string{
		`"id": "size-boundaries"`,
		`"limit": "2mb"`,
		`"defaulted"`,
		`"spread"`,
	} {
		if !strings.Contains(windowManifest, part) {
			t.Errorf("the window's manifest is missing %s from its preset block", part)
		}
	}

	if a, b := presetBlock(cliManifest), presetBlock(windowManifest); a != b {
		t.Errorf("the preset blocks differ.\n  command line: %s\n  window:       %s", a, b)
	}
	if a, b := hashLine(cliManifest), hashLine(windowManifest); a != b {
		t.Errorf("the recipe hashes differ, so the two surfaces expanded the preset differently.\n"+
			"  command line: %s\n  window:       %s", a, b)
	}
	if compared != wanted {
		t.Errorf("%d file(s) were compared and %d were expected - an equality nothing was measured against",
			compared, wanted)
	}
	t.Logf("%d file(s) identical, one preset block, one recipe hash", compared)
}

// A parameter the caller left alone is recorded as ours rather than theirs.
//
// The reverse case, and the one that carries the rule: a limit somebody stated
// must NOT be marked as invented, or the sentence loses its meaning by being
// said about everything.
func TestThePresetScreenSaysWhichNumbersWereOurs(t *testing.T) {
	dir := t.TempDir()
	host, content := presetScreen(t)
	choosePreset(t, content, "size-boundaries")

	fill(t, content, text.FieldOutputDir(), dir)
	// limit left at its declared default, spread stated by hand.
	fill(t, content, text.SettingLabel("spread"), "1kb")
	press(t, content, "Generate")
	waitForManifest(t, host, dir)
	join(host)

	recorded := manifestText(t, dir)
	if !strings.Contains(recorded, `"limit"`) {
		t.Error("the manifest does not record the limit the run used")
	}
	block := presetBlock(recorded)
	if !strings.Contains(block, "limit") || strings.Contains(defaultedIn(block), "spread") {
		t.Errorf("the run marked the wrong parameters as ours. Its preset block:\n%s", block)
	}
	if shown := everythingSaid(content); !strings.Contains(shown, "placeholder") {
		t.Errorf("the window does not say out loud that the limit is a number we invented. It says:\n%s", shown)
	}
}

func manifestText(t *testing.T, dir string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		t.Fatalf("reading the manifest from %s: %v", dir, err)
	}
	return string(raw)
}

// presetBlock is the preset object of a manifest, as text. Compared as written
// rather than decoded, because that is what somebody's script reads.
func presetBlock(recorded string) string {
	i := strings.Index(recorded, `"preset"`)
	if i < 0 {
		return ""
	}
	depth := 0
	for j := i; j < len(recorded); j++ {
		switch recorded[j] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return strings.Join(strings.Fields(recorded[i:j+1]), " ")
			}
		}
	}
	return ""
}

func defaultedIn(block string) string {
	i := strings.Index(block, `"defaulted"`)
	if i < 0 {
		return ""
	}
	end := strings.Index(block[i:], "]")
	if end < 0 {
		return block[i:]
	}
	return block[i : i+end]
}

func hashLine(recorded string) string {
	for _, line := range strings.Split(recorded, "\n") {
		if strings.Contains(line, "recipe_hash") {
			return strings.TrimSpace(line)
		}
	}
	return ""
}

// Where the files will land is legible before the button is pressed.
//
// In a terminal a dot is the directory you typed your way into. A window
// started from a desktop has a working directory nobody chose and nobody can
// see, so the same dot means "somewhere" - and this is the one part of this
// tool that writes into other people's directories. The destination is
// unchanged, what changed is that it can be read.
func TestBothScreensSayWhereTheFilesWillGo(t *testing.T) {
	host, generate := screen(t)
	selectTab(t, host.content, text.TabPresets())

	for name, content := range map[string]fyne.CanvasObject{
		"the generate screen": generate,
		"the preset screen":   host.content,
	} {
		shown := entryUnder(t, content, text.FieldOutputDir()).Text
		if shown == "." || shown == "" {
			t.Errorf("%s offers %q as the output directory, which says nothing about where the files go",
				name, shown)
			continue
		}
		if !filepath.IsAbs(shown) {
			t.Errorf("%s offers %q, which is not a path somebody can read off the screen", name, shown)
		}
	}
}

// A text setting says what sort of text it takes.
//
// "text" was the whole of what a text setting could say about itself, and under
// a field that reads as no description at all - seen on screen on 2026-08-05 as
// "text, default 1B,1kb,1mb", where the value wanted is a list of sizes. The
// declaration knew that and had nowhere to put it.
func TestNoTextSettingDescribesItselfAsText(t *testing.T) {
	checked := 0
	for _, p := range preset.All() {
		for _, param := range p.Parameters {
			if param.Kind != format.PropertyText {
				continue
			}
			checked++
			if strings.HasPrefix(param.Allowed(), "text") {
				t.Errorf("%s.%s announces itself as %q, which is a word where a description should be",
					p.ID, param.Name, param.Allowed())
			}
			if param.Shape == "" {
				t.Errorf("%s.%s is free text and declares no shape, so nothing can say what it takes",
					p.ID, param.Name)
			}
		}
	}
	for _, d := range format.All() {
		for _, param := range d.Properties {
			if param.Kind == format.PropertyText && param.Shape == "" {
				t.Errorf("%s.%s is free text and declares no shape", d.ID, param.Name)
			}
		}
	}
	if checked == 0 {
		t.Skip("no text setting is declared in this build")
	}
	t.Logf("%d text setting(s), each declaring what it takes", checked)
}

// What a preset typically finds is a list, not a sentence.
//
// The entries have commas inside them, so run together they read as three times
// as many items as there are. Only visible by looking at the screen.
func TestWhatAPresetFindsIsShownAsSeparateLines(t *testing.T) {
	_, content := presetScreen(t)
	picker := controlUnder(content, text.FieldPreset()).(*parts.Chooser)

	for _, p := range preset.All() {
		if len(p.Catches) < 2 {
			continue
		}
		picker.SetSelected(p.ID)

		// Asked of the text nodes rather than of the joined text, changed on
		// 2026-08-12 when the marker stopped being part of the string. The old
		// version searched for "   - " in front of each item, which tied the
		// guard to one way of drawing a list - so redrawing it properly, with
		// the marker in a column of its own, failed a guard about whether the
		// items are separate at all.
		//
		// One label per item is what "separate lines" means underneath. It
		// holds however the list is drawn, and it is what breaks the moment
		// somebody joins them back into a sentence.
		labels := map[string]bool{}
		walk(content, func(obj fyne.CanvasObject) {
			if words, ok := wordsOf(obj); ok {
				labels[words] = true
			}
		})
		for _, catch := range p.Catches {
			if !labels[catch] {
				t.Errorf("%s: %q is not shown on its own, so the list is not a list", p.ID, catch)
			}
		}
		// Joined into one sentence they would share a line with each other.
		shown := textIn(content)
		if strings.Contains(shown, p.Catches[0]+" and "+p.Catches[1]) ||
			strings.Contains(shown, p.Catches[0]+", "+p.Catches[1]) {
			t.Errorf("%s runs its findings together into one sentence", p.ID)
		}
	}
}

// The browse button reaches the window and its answer lands in the field.
//
// A picker needs a real window, so what is provable here is the wiring rather
// than the dialog: that the button asks, and that what comes back is what the
// run will use. A button that asks and drops the answer looks exactly like one
// that works, which is the shape this project keeps meeting.
//
// The button is pressed on the screen's own tab, not found in the whole
// window. It was found in the whole window until 2026-09-30, and the Tools tab
// brought a second "Choose..." - the last one found, so this pressed the
// file picker of the Tools tab and failed for a reason that was not the
// directory at all. The twin below passed for the same reason and proved
// nothing (O118).
func TestBrowsingForADirectoryPutsItInTheField(t *testing.T) {
	host := newFakeHost(t)
	host.picked = filepath.Join(t.TempDir(), "chosen")
	window.Open(host)

	for _, screen := range []struct{ name, tab string }{
		{"generate", text.TabOneTarget()},
		{"preset", text.TabPresets()},
	} {
		content := selectTab(t, host.content, screen.tab)
		screenName := screen.name

		// Put something else in first, so this asks whether the button fills
		// the field rather than whether the field happens to differ. Since
		// 2026-08-11 the two screens carry one output directory between them,
		// so arriving here the box already holds what the other screen held -
		// and comparing against that measured the carrying, not the button.
		fill(t, content, text.FieldOutputDir(), "C:\\neither\\of\\them")
		before := entryUnder(t, content, text.FieldOutputDir()).Text
		asked := host.asked
		press(t, content, "Choose...")

		if host.asked == asked {
			t.Fatalf("the %s screen has a browse button that asks nobody", screenName)
		}
		// Where the picker opens is the folder nearest to this - see
		// TestThePickerStartsInTheFolderNearestToTheBox for the walk.
		if host.askedFrom != before {
			t.Errorf("the %s screen opened its picker beside %q and the box held %q",
				screenName, host.askedFrom, before)
		}
		after := entryUnder(t, content, text.FieldOutputDir()).Text
		if after == before {
			t.Errorf("the %s screen dropped the directory that was chosen, so the button does nothing",
				screenName)
		}
		if after != host.picked {
			t.Errorf("the %s screen holds %q and %q was chosen", screenName, after, host.picked)
		}
	}
}

// Changing your mind leaves the field alone.
//
// A picker that is cancelled answers with nothing, and a field emptied by
// cancelling would send the run at a directory nobody named.
func TestCancellingTheDirectoryPickerLeavesTheFieldAlone(t *testing.T) {
	host := newFakeHost(t) // picked is empty, so nothing is chosen
	window.Open(host)
	screen := selectTab(t, host.content, text.TabOneTarget())

	before := entryUnder(t, screen, text.FieldOutputDir()).Text
	press(t, screen, "Choose...")

	// Asserted rather than assumed: this guard passed while the press went to
	// another tab's button, which asked nothing of the directory picker.
	if host.asked == 0 {
		t.Fatal("the browse button asked nobody, so there was no picker to cancel")
	}
	if after := entryUnder(t, screen, text.FieldOutputDir()).Text; after != before {
		t.Errorf("cancelling the picker changed the field from %q to %q", before, after)
	}
}
