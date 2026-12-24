package guard

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/cli"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool/checksum"
)

// TestAPatternNoShellTurnedIntoNamesIsRefusedWithAdvice holds every command
// that takes a path from the command line to one answer for a * or ? that
// reached it as typed (O375): the usage code, the pattern named, why it came
// in that way and what to type instead.
//
// Until 2026-12-01 "tfg tool checksum *.txt" in PowerShell and cmd ended with
// the code of a failed read and the system's "refused it (system error 123)",
// while the same line in bash, which turns the pattern into names, got the
// sentence about how many files the tool takes and the usage code. The tools
// are drawn from the registry, so a tool added later is asked too.
//
// A tool that takes several paths turns a pattern into names itself, the way
// bash does, so only a pattern nothing matches is left to refuse there.
func TestAPatternNoShellTurnedIntoNamesIsRefusedWithAdvice(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, name := range []string{"a.txt", "b.txt"} {
		if err := os.WriteFile(name, []byte(name), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const pattern = "*.txt"
	// Asserted rather than assumed: with a file of that name in the folder the
	// run would be about reading it, and nothing here would be a pattern.
	if _, err := os.Lstat(pattern); err == nil {
		t.Fatalf("a file called %s is in the folder, so nothing here is a pattern", pattern)
	}
	// The canary: the answer PowerShell got before 2026-12-01 has to fail.
	if patternAnswerFault(cli.ExitIO, "", "tfg: open *.txt: the system refused it (system error 123)", pattern) == "" {
		t.Fatal("the answer from before the fix passes this check, so the check asks nothing")
	}

	tools := tool.All()
	if len(tools) == 0 {
		t.Fatal("no tool is registered, so no tool is asked")
	}
	commands := [][]string{
		{"verify", pattern},
		{"cleanup", pattern, "--yes"},
		{"validate", pattern},
		{"recipe", "fmt", pattern},
		{"generate", pattern, "--out", "out"},
	}
	several := 0
	for _, d := range tools {
		if !slices.ContainsFunc(d.Inputs, func(in tool.Input) bool { return in.Many }) {
			commands = append(commands, []string{"tool", d.ID, pattern})
			continue
		}
		several++
		// Named in the answer, so the pattern was read as the files it matches,
		// and as all of them. A tool for folders stops at the first file.
		var out, errOut bytes.Buffer
		cli.Run(context.Background(), []string{"tool", d.ID, pattern}, &out, &errOut)
		last := "b.txt"
		if d.Inputs[len(d.Inputs)-1].Kind == tool.Folder {
			last = "a.txt"
		}
		if said := out.String() + errOut.String(); !strings.Contains(said, "a.txt") || !strings.Contains(said, last) || strings.Contains(said, pattern) {
			t.Errorf("tfg tool %s %s did not read the pattern as the files it matches: %s", d.ID, pattern, said)
		}
		out.Reset()
		errOut.Reset()
		code := cli.Run(context.Background(), []string{"tool", d.ID, "*.none"}, &out, &errOut)
		if said := errOut.String(); code != cli.ExitUsage || out.Len() > 0 || !strings.Contains(said, "*.none matches no file") {
			t.Errorf("tfg tool %s *.none ended with %d, wrote %q and said: %s", d.ID, code, out.String(), said)
		}
	}
	if several == 0 {
		t.Fatal("no tool takes several paths, so nothing asked whether a pattern is turned into names")
	}
	for _, args := range commands {
		var out, errOut bytes.Buffer
		code := cli.Run(context.Background(), args, &out, &errOut)
		if fault := patternAnswerFault(code, out.String(), errOut.String(), pattern); fault != "" {
			t.Errorf("tfg %s: %s", strings.Join(args, " "), fault)
		}
	}

	// cleanup was told --yes and generate was given a folder to write to. A
	// refusal touches neither.
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var left []string
	for _, e := range entries {
		left = append(left, e.Name())
	}
	if !slices.Equal(left, []string{"a.txt", "b.txt"}) {
		t.Errorf("the folder held a.txt and b.txt and after the refusals it holds %v", left)
	}
}

// TestAFolderThatCannotBeSearchedIsSaidAndNotCalledAPattern holds a refused
// lookup to the answer of a refused read. On Linux and macOS a folder without
// the right to search it answers EACCES for every name in it, a name with a *
// too, and a file of that name may be there. "The system refused permission",
// exit code 5, is true and says what to fix. The sentence about a pattern
// would not be (the review of #274).
func TestAFolderThatCannotBeSearchedIsSaidAndNotCalledAPattern(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a folder's permissions are asked on Linux and macOS - on Windows no name may hold a *, " +
			"and TestAPatternNoShellTurnedIntoNamesIsRefusedWithAdvice asks what that gets")
	}
	locked := filepath.Join(t.TempDir(), "locked")
	if err := os.Mkdir(locked, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(locked, "*.txt"), []byte("abc"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	path := filepath.Join(locked, "*.txt")
	// Asserted rather than assumed: as root the folder lets everybody in, the
	// file is read, and nothing here would be refused.
	if _, err := os.Lstat(path); !errors.Is(err, fs.ErrPermission) {
		t.Skipf("this user is let into a folder with no permissions (%v), so nothing here is refused - "+
			"asked on a machine that runs the tests as somebody other than root", err)
	}
	var out, errOut bytes.Buffer
	code := cli.Run(context.Background(), []string{"tool", checksum.ID, path}, &out, &errOut)
	if said := errOut.String(); code != cli.ExitIO || strings.Contains(said, "pattern") {
		t.Errorf("tfg tool checksum %s was refused permission and ended with %d, where a refused read ends with %d. It said: %s",
			path, code, cli.ExitIO, said)
	}
}

// patternAnswerFault is what is wrong with one answer to a pattern, or nothing.
func patternAnswerFault(code int, out, said, pattern string) string {
	switch {
	case code != cli.ExitUsage:
		return fmt.Sprintf("ended with %d, and a mistake in the command line ends with %d. It said: %s", code, cli.ExitUsage, said)
	case out != "":
		return "a refusal wrote to standard output: " + out
	case !strings.Contains(said, pattern+" is a pattern"):
		return "it does not say the path is a pattern: " + said
	case !strings.Contains(said, "PowerShell and cmd"):
		return "it does not say why the pattern came in as typed: " + said
	case !strings.Contains(said, "for example: tfg "):
		return "it does not say what to type instead: " + said
	}
	return ""
}

// TestAPathThatOnlyLooksLikeAPatternIsRead holds the paths with a ? or * that
// are no pattern to what any other path gets. On Windows a long path, whose
// \\?\ is how the system writes one. On Linux and macOS a file whose name holds
// a *, which those systems allow.
//
// The long path is asked twice, and the second is the one that can fail: a
// file that is there is read whatever the check says, because the check asks
// only of a path that is not there. A long path to nothing has to get what any
// path to nothing gets, not the sentence about a pattern.
func TestAPathThatOnlyLooksLikeAPatternIsRead(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "*.txt")
	if runtime.GOOS == "windows" {
		path = `\\?\` + filepath.Join(dir, "abc.txt")
		t.Logf("asking a long path, %s. A name holding * is asked on Linux and macOS, where it can exist", path)
	}
	if err := os.WriteFile(path, []byte("abc"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	code := cli.Run(context.Background(), []string{"tool", checksum.ID, path}, &out, &errOut)
	if want := publishedAnswer(t, "abc", "sha256"); code != cli.ExitOK || !strings.Contains(out.String(), want) {
		t.Errorf("tfg tool checksum %s ended with %d and did not give the checksum of the file. It said: %s%s",
			path, code, out.String(), errOut.String())
	}
	if runtime.GOOS != "windows" {
		return
	}

	missing := `\\?\` + filepath.Join(dir, "missing.txt")
	out.Reset()
	errOut.Reset()
	code = cli.Run(context.Background(), []string{"tool", checksum.ID, missing}, &out, &errOut)
	if said := errOut.String(); code != cli.ExitIO || strings.Contains(said, "pattern") {
		t.Errorf("tfg tool checksum %s names nothing and ended with %d, where any path to nothing ends with %d. It said: %s",
			missing, code, cli.ExitIO, said)
	}
}
