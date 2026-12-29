package guard

import (
	"errors"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/commandline"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/command"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// TestTheCopiedCommandSaysTheWholeSet copies a set as a command and reads it back
// the way a terminal would: the recipe it saves, and the line that runs it.
func TestTheCopiedCommandSaysTheWholeSet(t *testing.T) {
	// A folder is written whole, because a terminal reads a short one from where the
	// person is, and it may hold everything a shell gives a meaning to.
	const folder = "my files $HOME `x` & 'quoted' ;"
	set := state.NewSet(folder)
	set.Add("txt")
	set.Put(core.TargetAddress(1, recipe.KeyCount), "3")
	set.Put(core.TargetAddress(1, recipe.KeyName), "50% off $(echo x) {n}")
	set.Add("zip")
	for _, earlier := range []string{state.EarlierKeep, state.EarlierReplace, state.EarlierStop} {
		number, replace := earlier != state.EarlierStop, earlier == state.EarlierReplace
		set.Put(state.KeyEarlier, earlier)
		by := maker
		if number {
			// A limit somebody chose holds for the command as well, and the usual one
			// is not written out.
			by.Memory = core.MemoryOf(256 << 20)
		}
		saved, line, ready := copied(t, set, by)
		whole, err := filepath.Abs(folder)
		if err != nil {
			t.Fatal(err)
		}
		if saved.Output.Dir != whole {
			t.Errorf("the command writes to %q and the screen to %q", saved.Output.Dir, whole)
		}
		if len(saved.Targets) != 2 || len(saved.Targets[0].Sizes) != 3 || saved.Targets[0].Name != "50% off $(echo x) {index:04}.txt" {
			t.Errorf("the recipe that is saved holds other files: %+v", saved.Targets)
		}
		if slices.Contains(line, commandline.NumberIfTaken) != number {
			t.Errorf("with a used folder allowed: %v the line is %q", number, line)
		}
		if slices.Contains(line, commandline.ReplaceLast) != replace {
			t.Errorf("with the last run replaced: %v the line is %q", replace, line)
		}
		if at := slices.Index(line, commandline.Memory); (at > 0 && line[at+1] == "256mb") != number || !number && at >= 0 {
			t.Errorf("with a limit of 256 MB: %v the line is %q", number, line)
		}
		if len(line) < 2 || line[0] != commandline.Generate || !strings.HasPrefix(line[1], "tfg-recipe-") {
			t.Errorf("the line does not run the recipe it saved: %q", line)
		}
		for _, said := range []string{text.CommandSavesRecipe(line[1])} {
			if !strings.Contains(ready.Says, said) {
				t.Errorf("%q does not say %q", ready.Says, said)
			}
		}
	}
	// The canary: with no folder there is nothing to write to, so no command.
	if _, err := command.OfSet(set.Document(), state.Settled{}); err == nil {
		t.Error("a set with no folder is copied as a command")
	}
}

// copied is a set as the clipboard gets it: the recipe, the words of the line
// after the program, and what the person is told.
func copied(t *testing.T, set *state.Set, by state.Maker) (*recipe.Recipe, []string, command.Ready) {
	t.Helper()
	settled, err := set.Settle(by)
	if err != nil {
		t.Fatal(err)
	}
	c, err := command.OfSet(set.Document(), settled)
	if err != nil {
		t.Fatal(err)
	}
	ready, err := command.Write(c)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(ready.Text, "\n")
	// The first line opens the text and the last two close it and run the program.
	saved, err := recipe.Parse([]byte(strings.Join(lines[1:len(lines)-2], "\n")+"\n"), "copied")
	if err != nil {
		t.Fatalf("the recipe in the command cannot be read: %v\n%s", err, ready.Text)
	}
	words, err := readLine(lines[len(lines)-1], commandline.ShellFor(runtime.GOOS))
	if err != nil {
		t.Fatalf("the line cannot be read: %v", err)
	}
	return saved, withoutProgram(words), ready
}

// unwritable is a command no terminal can take.
type unwritable struct{ err error }

func (u unwritable) Write(commandline.Program, commandline.Shell) (commandline.Written, error) {
	return commandline.Written{}, u.err
}

// TestACommandThatCannotBeWrittenSaysWhichBox refuses a command for each reason
// there is. The refusal has to name the setting it came from and say what to do,
// in the words of the screen.
func TestACommandThatCannotBeWrittenSaysWhichBox(t *testing.T) {
	said := map[string]bool{}
	for why := commandline.ControlCharacter; why <= commandline.EndsText; why++ {
		raw := &commandline.Unwritable{Setting: "targets[1].name", Reason: why}
		_, err := command.Write(unwritable{raw})
		var at interface{ AboutSetting() string }
		if !errors.As(err, &at) || at.AboutSetting() != raw.Setting {
			t.Errorf("reason %d is said at no box: %v", why, err)
			continue
		}
		if err.Error() == raw.Error() || said[err.Error()] {
			t.Errorf("reason %d is not said in words of its own: %v", why, err)
		}
		said[err.Error()] = true
	}
	// The canary: something else that went wrong is handed on as it is.
	other := errors.New("the disk is gone")
	if _, err := command.Write(unwritable{other}); !errors.Is(err, other) || len(said) < 2 {
		t.Errorf("another error came out as %v, after %d reasons", err, len(said))
	}
}
