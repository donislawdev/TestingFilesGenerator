package guard

import (
	"flag"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/cli"
)

// TestAFlagThatCannotBeReadIsRefusedInPlainWords types values no flag takes and
// asks for one sentence of this tool: its name in front, the flag with two dashes,
// and none of the words the flag package uses. Nothing is written, neither to
// standard output nor to the disk.
//
// The canary is the flag package itself, asked about the same number: its answer
// has to hold the words this test looks for, or the test would pass on a version
// of the package that says something else.
func TestAFlagThatCannotBeReadIsRefusedInPlainWords(t *testing.T) {
	library := []string{"invalid value", "invalid boolean", "for flag -", "parse error", "out of range", "provided but not defined", "needs an argument", "bad flag syntax"}
	plain := flag.NewFlagSet("plain", flag.ContinueOnError)
	plain.SetOutput(io.Discard)
	plain.Int("count", 1, "")
	if err := plain.Parse([]string{"--count", "1,5"}); err == nil || !strings.Contains(err.Error(), library[0]) || !strings.Contains(err.Error(), library[3]) {
		t.Fatalf("the canary: the flag package answers %v, and this test looks for other words", err)
	}

	generate := []string{"generate", "--format", "txt", "--size", "1kb"}
	for _, c := range []struct {
		args []string
		says string
	}{
		{append(generate, "--count", "1,5"), `--count takes a whole number, for example --count 5, and was given "1,5"`},
		{append(generate, "--count", "\" for flag -seed: x"), `--count takes a whole number`},
		{append(generate, "--seed", "99999999999999999999999"), `--seed was given "99999999999999999999999", which has more digits`},
		{append(generate, "--set", "width"), `--set was not understood: expected key=value, got "width"`},
		{append(generate, "--damage", ":"), `--damage was not understood: expected the name of a damage`},
		{append(generate, "--clean=maybe"), `--clean takes true or false, and was given "maybe"`},
		{append(generate, "--cuont", "5"), `there is no flag --cuont`},
		{append(generate, "--count"), `--count needs a value after it`},
		{append(generate, "---count"), `this is neither a flag nor a file: ---count`},
		{append(generate, "--expected", ""), `--expected was given an empty value`},
		{append(generate, "--name="), `--name was given an empty value`},
		{[]string{"generate", "--preset", "size-boundaries", "--limit="}, `--limit was given an empty value`},
		{[]string{"cleanup", "manifest.json", "--against", ""}, `--against was given an empty value`},
		{[]string{"tool", "checksum", "a.txt", "--expected="}, `--expected was given an empty value`},
	} {
		t.Run(strings.Join(c.args, " "), func(t *testing.T) {
			dir := t.TempDir()
			t.Chdir(dir)
			if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o600); err != nil {
				t.Fatal(err)
			}
			code, out, errOut := run(t, c.args...)
			first, _, _ := strings.Cut(errOut, "\n")
			if code != cli.ExitUsage || out != "" || !strings.HasPrefix(first, "tfg: ") || !strings.Contains(first, c.says) {
				t.Errorf("ended with %d, wrote %q and said %q, expected %d and %q", code, out, first, cli.ExitUsage, c.says)
			}
			for _, words := range library {
				if strings.Contains(first, words) && !strings.Contains(strings.Join(c.args, " "), words) {
					t.Errorf("the refusal holds the words of the flag package, %q: %q", words, first)
				}
			}
			if made := everyFile(t, dir); len(made) != 1 {
				t.Errorf("a refused run left %d files where one was", len(made))
			}
		})
	}
}
