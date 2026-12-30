// Package command writes what a screen would do as a command for a terminal, a
// script or a pipeline.
package command

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/commandline"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// OfSet is the recipe of a set and the command that makes its files. The command
// line takes a recipe as a file and has no flags for most of what a set holds,
// so the recipe is the one way to say all of it.
//
// The set was settled first, so what the program refuses to make is refused here
// too. The folder is written whole, because a terminal reads a relative one from
// wherever the person is.
func OfSet(doc recipe.Document, set state.Settled) (commandline.Command, error) {
	if set.Options.OutDir == "" {
		return nil, engine.NoOutDir()
	}
	doc.OutDir = Absolute(set.Options.OutDir)
	if doc.PresetAlone() {
		return ofPreset(doc, set.Options), nil
	}
	src, err := recipe.Compose(doc)
	if err != nil {
		return nil, err
	}
	hash, err := recipe.Hash(src)
	if err != nil {
		return nil, err
	}
	file := commandline.RecipeFile(hash)
	return commandline.FileThen(file, string(src), how(commandline.New(commandline.Generate).Argument(file, ""), set.Options)), nil
}

// how is what a command says about the run beside its files.
func how(line *commandline.Line, opt engine.Options) *commandline.Line {
	line.Switch(commandline.NumberIfTaken, opt.NumberIfTaken).Switch(commandline.ReplaceLast, opt.ReplaceLast)
	if opt.Memory != (core.Memory{}) {
		line.Flag(commandline.Memory, opt.Memory.String(), "")
	}
	return line
}

// ofPreset is a preset as the command line takes one, with what somebody set in it and
// nothing else. What they left alone stays the preset's, in the manifest as well.
func ofPreset(doc recipe.Document, opt engine.Options) commandline.Command {
	line := commandline.New(commandline.Generate).Flag(commandline.Preset, doc.Extends, "")
	for _, name := range slices.Sorted(maps.Keys(doc.With)) {
		line.Flag(commandline.Named(name), doc.With[name], recipe.KeyWith+"."+name)
	}
	return how(line.Flag(commandline.Seed, doc.Seed, recipe.KeySeed).Flag(commandline.Out, doc.OutDir, recipe.KeyOutputDir), opt)
}

// Ready is a command for the clipboard, and what a person has to know before
// they paste it.
type Ready struct{ Text, Says string }

// Write finds tfg on this computer and writes the command for it. It looks at
// every folder on PATH, and one on a network that does not answer takes many
// seconds, so it runs beside a screen.
func Write(c commandline.Command) (Ready, error) {
	shell := commandline.ShellFor(runtime.GOOS)
	written, err := c.Write(commandline.Locate(ThisSystem()), shell)
	if err != nil {
		return Ready{}, Unwritable(err)
	}
	says := []string{text.CommandCopiedTerminal()}
	if shell == commandline.PowerShell {
		says[0] = text.CommandCopiedPowerShell()
	}
	if written.File != "" {
		says = append(says, text.CommandSavesRecipe(written.File))
	}
	if len(written.OlderPowerShell) > 0 {
		says = append(says, text.CommandNeedsPowerShell7(written.OlderPowerShell))
	}
	if written.Program == commandline.Missing {
		says = append(says, text.CommandWithoutTfg())
	}
	return Ready{Text: written.Text, Says: strings.Join(says, " ")}, nil
}

// For is Write for the settings of a screen, which settle turns into a run first. It may
// take a while, so it runs beside a screen.
func For(doc recipe.Document, settle func() (state.Settled, error)) (Ready, error) {
	set, err := settle()
	if err != nil {
		return Ready{}, err
	}
	line, err := OfSet(doc, set)
	if err != nil {
		return Ready{}, err
	}
	return Write(line)
}

// refused is why a value cannot stand in a command, and which setting holds it.
type refused struct {
	setting string
	why     string
}

func (r *refused) Error() string        { return r.why }
func (r *refused) AboutSetting() string { return r.setting }

// Unwritable words a value that a command cannot carry, for the box it came from.
func Unwritable(err error) error {
	var u *commandline.Unwritable
	if !errors.As(err, &u) {
		return err
	}
	said := text.CommandControlCharacter()
	switch u.Reason {
	case commandline.ControlCharacter:
	case commandline.NotText:
		said = text.CommandNotText()
	case commandline.CommaInDamage:
		said = text.CommandCommaInDamage()
	case commandline.LeadingDash:
		said = text.CommandLeadingDash()
	case commandline.EndsText:
		said = text.CommandEndsText()
	}
	return &refused{setting: u.Setting, why: core.ShownText(said)}
}

// ThisSystem is what commandline.Locate reads of this computer.
//
// The path of the window with its links followed, because a window started
// through the link next to its bundle on macOS reports the link, and the folder
// that matters is the one the bundle is in.
func ThisSystem() commandline.System {
	exe, err := os.Executable()
	if err == nil {
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			exe = resolved
		}
	}
	return commandline.System{GOOS: runtime.GOOS, Getenv: os.Getenv, Executable: exe, Stat: os.Stat}
}

// Absolute is a folder or file as a path from the root.
//
// The window reads a relative path from the folder it was started in, and a
// terminal reads it from wherever the person is, so the same words would name
// two places. Written whole, the line names the one the window would use.
//
// Two dots stay as they were written where the folder above a link is not the one the link
// stands in. Windows takes them out itself before it looks.
func Absolute(path string) string {
	if path == "" {
		return ""
	}
	if runtime.GOOS != "windows" && slices.Contains(strings.Split(path, "/"), "..") {
		here, err := os.Getwd()
		if err != nil || filepath.IsAbs(path) {
			return path
		}
		return here + "/" + path
	}
	whole, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	return whole
}
