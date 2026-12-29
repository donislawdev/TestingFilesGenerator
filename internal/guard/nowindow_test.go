package guard

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
)

// A window that has no desktop to stand on says so, says what it needs and what
// works without it, fails, and leaves standard output empty.
//
// Asked on Linux, the one system where a program can be started with no desktop
// at all: over ssh, in a container, in CI. Left to itself the library ends the
// program there with "Failed to open display" and no word about what to do
// (2026-12-29).
//
// A program and not a call, because the promise is what a person and a script
// see: the text, the exit code, and nothing on standard output, where a script
// could not tell an empty report from a broken one.
//
// The canary: the same question to a program that has a sentence of its own to
// say, the command line asked for a command that does not exist.
func TestAWindowWithNoDesktopSaysWhatItNeeds(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skipf("a program is always started from a desktop on %s", runtime.GOOS)
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skipf("no Go toolchain here, so no program can be built to start: %v", err)
	}
	built := filepath.Join(t.TempDir(), "tfg-gui")
	build := exec.Command("go", "build", "-tags", buildTags(), "-o", built, "./cmd/tfg-gui")
	build.Dir = filepath.Join("..", "..")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("building the window: %v\n%s", err, out)
	}

	wanted := words.DidNotStart(words.NoDesktop, words.NeedsOnLinux)
	for _, args := range [][]string{nil, {"--catalogue"}} {
		if wrong := withoutADesktop(t, wanted, built, args...); wrong != "" {
			t.Errorf("the window started with %q %s", args, wrong)
		}
	}
	if withoutADesktop(t, wanted, buildCommandLine(t), "no-such-command") == "" {
		t.Fatal("a program that says something else passes, so this cannot tell")
	}
}

// withoutADesktop starts a program where there is no desktop and says what is
// wrong with its answer.
func withoutADesktop(t *testing.T, wanted, program string, args ...string) string {
	t.Helper()
	run := exec.Command(program, args...)
	run.Env = slices.DeleteFunc(os.Environ(), func(set string) bool {
		name, _, _ := strings.Cut(set, "=")
		return name == "DISPLAY" || strings.HasPrefix(name, "WAYLAND_") || name == "XDG_RUNTIME_DIR"
	})
	var out, said bytes.Buffer
	run.Stdout, run.Stderr = &out, &said
	err := run.Run()
	exit := (*exec.ExitError)(nil)
	switch {
	case !errors.As(err, &exit):
		return "did not fail: " + said.String()
	case exit.ExitCode() != 1:
		return "failed with another code than 1: " + exit.Error()
	case out.Len() > 0:
		return "wrote to standard output: " + out.String()
	case !strings.Contains(said.String(), wanted):
		return "does not say " + wanted + "\nIt says: " + said.String()
	}
	return ""
}
