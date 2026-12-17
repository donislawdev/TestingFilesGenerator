package guard

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/cli"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/damage"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	_ "github.com/donislawdev/TestingFilesGenerator/internal/format/all"
	pictures "github.com/donislawdev/TestingFilesGenerator/internal/format/picture"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/placeholder"
)

// What a placeholder promises somebody who sets it up (docs/PLACEHOLDER-2026-11-14.md):
// a setting it cannot draw is refused before any file exists, a setting that
// would change nothing is refused rather than ignored, the words of each file
// carry that file's numbers, and smallest is the smallest file there is. The
// pixels are pinned by placeholderglyphs_test.go, the bytes by the golden
// cases in generatorbytes_test.go.

// TestAPlaceholderSettingRefusesWhatItCannotDraw walks the settings one value
// at a time. Each refusal names the setting, so a window marks the right box.
//
// The canary is the accepted half of the table: a Read that refused every
// value would pass every refusal below, and it cannot pass those.
func TestAPlaceholderSettingRefusesWhatItCannotDraw(t *testing.T) {
	long := strings.Repeat("a", placeholder.MaxText)
	cases := []struct {
		props   map[string]string
		refused string // the setting refused, empty for accepted
	}{
		{map[string]string{}, ""},
		{map[string]string{"content": "placeholder", "background": "#ABC", "foreground": "123456", "guides": "true", "text": long}, ""},
		{map[string]string{"content": "test", "guides": "false"}, ""},
		{map[string]string{"content": "placeholder", "text": "{index}/{index:04} {width} \xc3\x97 {height} Zdj\xc4\x99cie \xd0\x96 \xce\xa9"}, ""},
		{map[string]string{"content": "test", "background": "ff0000"}, "background"},
		{map[string]string{"content": "test", "guides": "true"}, "guides"},
		{map[string]string{"text": "Hero"}, "text"},
		{map[string]string{"content": "Placeholder"}, "content"},
		{map[string]string{"content": "placeholder", "background": ""}, "background"},
		{map[string]string{"content": "placeholder", "foreground": "#12345"}, "foreground"},
		{map[string]string{"content": "placeholder", "background": "ggg"}, "background"},
		{map[string]string{"content": "placeholder", "text": "{idx}"}, "text"},
		{map[string]string{"content": "placeholder", "text": "open {width"}, "text"},
		{map[string]string{"content": "placeholder", "text": "a}b"}, "text"},
		{map[string]string{"content": "placeholder", "text": "{width{index}}"}, "text"},
		{map[string]string{"content": "placeholder", "text": "{{height}}"}, "text"},
		{map[string]string{"content": "placeholder", "text": "\xe4\xb8\xad"}, "text"},
		{map[string]string{"content": "placeholder", "text": "tab\there"}, "text"},
		{map[string]string{"content": "placeholder", "text": long + "a"}, "text"},
		{map[string]string{"content": "placeholder", "guides": "yes"}, "guides"},
	}
	// The declaration first and then Read, as the engine asks them: a setting
	// on the test pattern is the declaration's to refuse since 2026-12-01
	// (format.Condition), the rest is Read's.
	png, err := format.Get("png")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		err := png.CheckProperties(c.props)
		if err == nil {
			_, err = placeholder.Read("png", c.props)
		}
		var bad *format.PropertyValueError
		switch {
		case c.refused == "" && err != nil:
			t.Errorf("%v was refused and is a placeholder somebody can draw: %v", c.props, err)
		case c.refused != "" && !errors.As(err, &bad):
			t.Errorf("%v was not refused as a setting, it came back %v", c.props, err)
		case c.refused != "" && bad.Key != c.refused:
			t.Errorf("%v was refused about %s, and the setting at fault is %s", c.props, bad.Key, c.refused)
		}
	}
}

// TestEachPlaceholderSaysItsOwnNumber plans three files and reads the words
// each was given, as the manifest records them.
func TestEachPlaceholderSaysItsOwnNumber(t *testing.T) {
	for _, id := range []string{"png", "jpg", "svg"} {
		target := engine.Target{ID: "hero", Format: id, Sizes: engine.Uniform(3, 0), Smallest: true, Label: true,
			Properties: map[string]string{"content": "placeholder", "width": "320", "height": "180",
				"text": "{index}/{index:04} {width}x{height}", "background": "#ABC"}}
		planned, err := engine.Plan([]engine.Target{target}, engine.Options{OutDir: t.TempDir(), Seed: 1})
		if err != nil {
			t.Fatalf("%s: planning three placeholders: %v", id, err)
		}
		if len(planned) != 3 {
			t.Fatalf("%s: three files were asked for and %d planned", id, len(planned))
		}
		for i, f := range planned {
			want := fmt.Sprintf("%d/%04d 320x180", i+1, i+1)
			props := f.Plan.Properties
			if props["text"] != want || props["content"] != "placeholder" || props["background"] != "aabbcc" {
				t.Errorf("%s file %d says text %v, content %v, background %v - want %q, placeholder, aabbcc",
					id, i+1, props["text"], props["content"], props["background"], want)
			}
			if props["text_drawn"] != true || props[format.PropertyLabelEmbedded] != true {
				t.Errorf("%s file %d: a 320x180 placeholder has room for its words and its label, and says text_drawn %v, label %v",
					id, i+1, props["text_drawn"], props[format.PropertyLabelEmbedded])
			}
		}
	}
}

// TestSmallestIsTheSmallestFile asks every picture format for its smallest
// file at a size it can draw, with no label, and then for every size below
// it: the first has to be planned and none of the others, or smallest is a
// size somebody could have beaten by typing a number.
//
// 8x8 rather than a picture somebody would use, because the check plans every
// size below the answer and that costs about a millisecond a plan - at 48x32
// a BMP, a TIFF and a WebP are each near 4.7 KB and the guard took 21 s,
// measured 2026-11-16. The bands this has to see are a property of the
// format's padding and not of the picture: a PNG refuses the 11 bytes above
// its smallest file at both sizes, a GIF the 3.
//
// Two canaries. A size a hundred bytes larger is planned along with the
// sizes below it, so the check has to call it not the smallest. And the far
// side of the PNG band - planned, with the byte below it refused - has to be
// called not the smallest too, which a check of the one byte below would not
// do.
func TestSmallestIsTheSmallestFile(t *testing.T) {
	formats := pictures.Formats()
	if len(formats) < 10 {
		t.Fatalf("%d picture formats registered, %v - this would stop asking about the ones that left", len(formats), formats)
	}
	for _, id := range formats {
		size, err := smallestOf(t, id, smallestSide())
		if err != nil {
			t.Errorf("%s: smallest at 8x8 was refused: %v", id, err)
			continue
		}
		if !isSmallest(t, id, size) {
			t.Errorf("%s: smallest planned %d B and a smaller size is planned too", id, size)
		}
		if isSmallest(t, id, size+100) {
			t.Errorf("%s: canary - %d B is a hundred over the smallest and was called the smallest, so this check cannot fail", id, size+100)
		}
	}

	size, err := smallestOf(t, "png", smallestSide())
	if err != nil {
		t.Fatalf("png: smallest at 8x8 was refused: %v", err)
	}
	dir := t.TempDir()
	for far := size + 2; far <= size+64; far++ {
		if planAt(dir, "png", far) == nil && planAt(dir, "png", far-1) != nil {
			if isSmallest(t, "png", far) {
				t.Errorf("canary - png plans %d B, refuses %d B, and %d B was called the smallest, so a band above "+
					"the smallest file would hide a wrong answer", far, far-1, far)
			}
			return
		}
	}
	t.Fatalf("png plans every size within 64 B above its smallest file, so the second canary has no band to stand on - " +
		"find a format that still has one")
}

// TestSmallestWithTheLabelIsThePictureAlone asks the same of a picture large
// enough to have its label drawn in it: the smallest file is the picture and
// nothing added to reach a size.
//
// Not true until 2026-11-16 (O350). The label stated the size of the file, so
// the walk to the smallest size stopped at the first size it accepted, with up
// to about 900 B of padding in a PNG of 1200x630, because the numerals of each
// size compressed differently. The label no longer states the size
// (docs/SIZE-FIXES-2026-11-16.md section 3.1), and that is what this holds.
//
// Too large to walk every size below, so the question is the one that answers
// it for a picture that no longer changes with the size: a byte less is
// refused, and the refusal names the smallest file as its minimum. A file that
// still carried padding would have the byte below it planned, which the
// canary plants - a hundred bytes over the smallest has to fail.
func TestSmallestWithTheLabelIsThePictureAlone(t *testing.T) {
	props := map[string]string{"width": "160", "height": "120"}
	png, err := format.Get("png")
	if err != nil {
		t.Fatal(err)
	}
	canary := format.Request{Label: true, Seed: 1, Properties: props}
	p, err := png.PlanSmallest(t.Context(), canary)
	if err != nil {
		t.Fatalf("png: smallest at 160x120 with the label was refused: %v", err)
	}
	if aByteLessNamesIt(png, canary, p.Bytes+100) {
		t.Fatalf("canary - %d B is a hundred over the smallest png and was called the picture alone, so this check cannot fail", p.Bytes+100)
	}
	drawn := 0
	for _, id := range pictures.Formats() {
		d, err := format.Get(id)
		if err != nil {
			t.Fatal(err)
		}
		for seed := uint64(0); seed < 3; seed++ {
			r := format.Request{Label: true, Seed: seed, Properties: props}
			p, err := d.PlanSmallest(t.Context(), r)
			if err != nil {
				t.Errorf("%s seed %d: smallest at 160x120 with the label was refused: %v", id, seed, err)
				continue
			}
			if embedded, _ := p.Properties[format.PropertyLabelEmbedded].(bool); embedded {
				drawn++
			}
			if !aByteLessNamesIt(d, r, p.Bytes) {
				t.Errorf("%s seed %d: smallest is %d B, and a byte less is planned or refused with another minimum - the file carries more than its picture", id, seed, p.Bytes)
			}
		}
	}
	// Asserted rather than assumed: a ladder that stopped drawing the label at
	// 160x120 would leave this asking about pictures with none.
	if drawn == 0 {
		t.Fatal("no picture format drew its label at 160x120, so this guard asked about none")
	}
}

// aByteLessNamesIt says a request of r one byte under size is refused with
// size as its minimum.
func aByteLessNamesIt(d format.Descriptor, r format.Request, size int64) bool {
	r.Bytes = size - 1
	_, err := d.Generator.Plan(r)
	var below *format.BelowMinimumError
	return errors.As(err, &below) && below.Minimum == size
}

// smallestSide is the picture these checks ask about.
func smallestSide() map[string]string { return map[string]string{"width": "8", "height": "8"} }

// smallestOf is the size the engine plans for one file of id at smallest.
func smallestOf(t *testing.T, id string, props map[string]string) (int64, error) {
	t.Helper()
	target := engine.Target{ID: "s", Format: id, Sizes: engine.Uniform(1, 0), Smallest: true, Properties: props}
	planned, err := engine.Plan([]engine.Target{target}, engine.Options{OutDir: t.TempDir(), Seed: 1, Memory: core.MemoryOff()})
	if err != nil {
		return 0, err
	}
	return planned[0].Plan.Bytes, nil
}

// planAt plans one 8x8 picture of id at n bytes into dir and says why not,
// if not. One folder for every call: planning writes nothing, and a new
// folder a plan more than doubled the time this takes.
//
// Under memory off, here and in smallestOf, because a plan held to a memory
// setting first takes its reference point with a collection of the whole
// process (engine/planmemory.go), and TestSmallestIsTheSmallestFile plans
// about three thousand times. That cost grows with the heap the guards before
// it leave behind: 2.5 s alone and 63 s beside 400 MB of live objects on
// 2026-12-17, and 522 s and 547 s in a part of CI on ubuntu and windows (O384).
// Off, the same test took 0.8 s either way. The setting decides whether a plan
// is refused for the memory it takes, never the size of a file in it.
func planAt(dir, id string, n int64) error {
	target := engine.Target{ID: "s", Format: id, Sizes: engine.Uniform(1, n), Properties: smallestSide()}
	_, err := engine.Plan([]engine.Target{target}, engine.Options{OutDir: dir, Seed: 1, Memory: core.MemoryOff()})
	return err
}

// isSmallest says whether size is planned for an 8x8 picture of id and no
// size below it is. Every size below, not only the byte below: a format whose
// padding has a fixed cost refuses a band just above its smallest file - a
// PNG cannot grow by fewer bytes than one chunk takes - so a wrong answer at
// the far side of that band would pass a check of one byte.
func isSmallest(t *testing.T, id string, size int64) bool {
	t.Helper()
	dir := t.TempDir()
	if planAt(dir, id, size) != nil {
		return false
	}
	for n := size - 1; n >= 0; n-- {
		if planAt(dir, id, n) == nil {
			return false
		}
	}
	return true
}

// TestSmallestSaysWhyItCannotBeAnswered asks for it where there is no smallest
// picture: a format that is not a picture, a picture with no size, a damage
// that would make the file some other size than the smallest, and a damage
// larger than the smallest file - a 1x1 BMP is 58 B, and zero-head of 4096 B
// would blank all of it while the manifest promised 4096.
func TestSmallestSaysWhyItCannotBeAnswered(t *testing.T) {
	zeroHead := func(bytes string) damage.Chain {
		return damage.Chain{{ID: damage.ZeroHead, Values: damage.Values{damage.SettingBytes: bytes}}}
	}
	tiny := map[string]string{"width": "1", "height": "1"}
	cases := []struct {
		target engine.Target
		says   string
	}{
		{engine.Target{ID: "s", Format: "pdf", Sizes: engine.Uniform(1, 0), Smallest: true}, "smallest is for pictures"},
		{engine.Target{ID: "s", Format: "png", Sizes: engine.Uniform(1, 0), Smallest: true}, "does not say how large the picture is"},
		{engine.Target{ID: "s", Format: "png", Sizes: engine.Uniform(1, 0), Smallest: true,
			Properties: map[string]string{"width": "8", "height": "8"},
			Damage:     damage.Chain{{ID: damage.Truncate, Values: damage.Values{damage.SettingMissing: "50"}}}}, "asks for the smallest file"},
		{engine.Target{ID: "s", Format: "bmp", Sizes: engine.Uniform(3, 0), Smallest: true,
			Properties: tiny, Damage: zeroHead("4096")}, "needs at least 4"},
	}
	for _, c := range cases {
		_, err := engine.Plan([]engine.Target{c.target}, engine.Options{OutDir: t.TempDir(), Seed: 1})
		if err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s smallest with %v: want a refusal saying %q, got %v", c.target.Format, c.target.Properties, c.says, err)
		}
	}
	// The canary: the same picture with a size is planned, so the refusals
	// above are about smallest and not about the picture.
	if _, err := smallestOf(t, "png", map[string]string{"width": "8", "height": "8"}); err != nil {
		t.Errorf("canary - an 8x8 png at smallest was refused: %v", err)
	}
	// And a damage the smallest file can hold is planned, so the refusal
	// above is about the floor and not about damage on smallest.
	fits := engine.Target{ID: "s", Format: "bmp", Sizes: engine.Uniform(1, 0), Smallest: true,
		Properties: tiny, Damage: zeroHead("16")}
	if _, err := engine.Plan([]engine.Target{fits}, engine.Options{OutDir: t.TempDir(), Seed: 1}); err != nil {
		t.Errorf("canary - a 1x1 bmp at smallest with 16 B zeroed was refused: %v", err)
	}
}

// TestAColourAfterAHashInARecipeIsNotLostInSilence writes the recipe somebody
// writes first - background: #ff0000 - where YAML reads everything after the
// hash as a comment. The recipe has to be refused with the reason, not run
// with a grey picture.
func TestAColourAfterAHashInARecipeIsNotLostInSilence(t *testing.T) {
	dir := t.TempDir()
	recipe := func(colour string) string {
		path := filepath.Join(dir, "r"+colour[len(colour)-1:]+".yaml")
		body := "version: 1\nseed: 1\ntargets:\n  - id: hero\n    format: png\n    size: smallest\n" +
			"    properties:\n      content: placeholder\n      width: 64\n      height: 32\n      background: " + colour + "\n"
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	code, _, errOut := run(t, "generate", recipe("#ff0000"), "--dry-run", "--out", filepath.Join(dir, "a"))
	if code == cli.ExitOK || !strings.Contains(errOut, "background") || !strings.Contains(errOut, "# starts a comment") {
		t.Errorf("background: #ff0000 came back with exit %d and %q - it has to be refused with the reason", code, errOut)
	}
	// The canary: the same colour without the hash is a recipe that runs.
	if code, _, errOut := run(t, "generate", recipe("ff0000"), "--dry-run", "--out", filepath.Join(dir, "b")); code != cli.ExitOK {
		t.Errorf("canary - background: ff0000 was refused with exit %d: %s", code, errOut)
	}
}
