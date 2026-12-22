package guard

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/cli"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/damage"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/window"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// A damage chosen for a batch reaches the file the run writes.
//
// The screen with one file has had this guard since its menu, and the screen
// with batches takes another road to the engine: it writes a recipe, reads it
// back and turns every target of it into one of the engine's.
func TestARunOfBatchesFromTheWindowIsReallyDamaged(t *testing.T) {
	dir := t.TempDir()

	host := newFakeHost(t)
	screen := window.NewRecipe(host)
	content := screen.Object()
	t.Cleanup(func() { join(host) })

	fields := screen.Fields()
	chooserIn(t, fields, recipe.TargetAddress(1, recipe.KeyFormat)).SetSelected("png")
	setBox(t, fields, recipe.TargetAddress(1, recipe.KeySize), "20kb")
	chooserIn(t, fields, recipe.TargetAddress(1, recipe.KeyDamage)).SetSelected(damage.ZeroHead)
	setBox(t, fields, recipe.TargetAddress(1, core.DamageAddress(1, damage.SettingBytes)), "16")
	entryUnder(t, content, text.FieldOutputDir()).SetText(dir)
	press(t, content, text.ButtonGenerate())
	join(host)

	made, err := filepath.Glob(filepath.Join(dir, "*.png"))
	if err != nil || len(made) != 1 {
		t.Fatalf("the window wrote %v (err %v) and this guard needs exactly one file. The screen says %q", made, err, everythingSaid(content))
	}
	body, err := os.ReadFile(made[0])
	if err != nil {
		t.Fatal(err)
	}
	for i := range 16 {
		if body[i] != 0 {
			t.Errorf("byte %d is %#x, so the damage chosen for the batch never reached the engine", i, body[i])
			break
		}
	}
	f := damageManifest(t, filepath.Join(dir, engine.DefaultManifestName)).Files[0]
	if len(f.Damage) != 1 || f.Damage[0].Type != damage.ZeroHead {
		t.Errorf("the manifest records %v rather than the damage that was chosen", f.Damage)
	}
}

// A preset that damages some of its files writes the same files from the
// window as from the command line, byte for byte.
func TestAPresetThatDamagesFilesIsTheSameOnBothSurfaces(t *testing.T) {
	const id = "pdf-intake"
	fromCLI, fromWindow := t.TempDir(), t.TempDir()

	var out, errOut bytes.Buffer
	if code := cli.Run(context.Background(), []string{"generate", "--preset", id, "--out", fromCLI}, &out, &errOut); code != cli.ExitOK {
		t.Fatalf("the command line refused the preset: exit %d\n%s", code, errOut.String())
	}
	host, content := presetScreen(t)
	choosePreset(t, content, id)
	fill(t, content, text.FieldOutputDir(), fromWindow)
	press(t, content, text.ButtonGenerate())
	waitForManifest(t, host, fromWindow)
	join(host)

	damaged := 0
	for _, f := range damageManifest(t, filepath.Join(fromCLI, engine.DefaultManifestName)).Files {
		if len(f.Damage) == 0 {
			continue
		}
		damaged++
		want, err := os.ReadFile(filepath.Join(fromCLI, filepath.FromSlash(f.Path)))
		if err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(filepath.Join(fromWindow, filepath.FromSlash(f.Path)))
		if err != nil {
			t.Errorf("the window did not write %s: %v", f.Path, err)
			continue
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s is damaged with %s by the command line and is another file from the window", f.Path, f.Damage[0].Type)
		}
	}
	if damaged == 0 {
		t.Fatalf("%s damages no file any more, so this guard compared nothing", id)
	}
}
