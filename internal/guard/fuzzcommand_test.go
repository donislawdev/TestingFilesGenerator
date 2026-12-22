package guard

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/cli"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// FuzzCommandLine runs the program with any arguments, one a line, over a file
// called given that holds anything at all.
//
// The other targets each knock on one reader. This one asks what the person at a
// terminal sees when a flag is mistyped or a file is damaged, whichever command
// it was given to: an ending from the table of exit codes that is not "the tool
// itself broke", a sentence saying why, nothing on standard output for a program
// in a pipe to take for an answer, and no hidden character shown as it is.
//
// Every run has a folder and a home folder of its own. Arguments that could lead
// out of the folder are left alone, and generate only plans when what it was
// given could be large or name a place of its own - see dangerous.
func FuzzCommandLine(f *testing.F) {
	const (
		aRecipe = "version: 1\ntargets:\n  - id: a\n    format: txt\n    count: 2\n    size: 20\n"
		aRecord = `{"manifest_version":"1.0","files":[{"id":"a","path":"a.txt","name":"a.txt","bytes":3,"materialized":true,"hashes":{"sha256":"` + abcSHA256 + `"}}]}`
	)
	t := &testing.T{}
	anArchive := string(zipOf(t, zipPart{name: "a.txt", body: "abc"}, zipPart{name: "../b"}))
	for _, seed := range [][2]string{
		{"generate\ngiven", aRecipe}, {"generate\ngiven\n--json\n--out\nset\n--seed\n7", aRecipe}, {"generate\n--format\ntxt\n--size\n9\n--count\n2\n--name\nx{index}.txt", ""},
		{"generate\n--format\npng\n--set\nwidth=9\n--size\n1mb\n--expected\nreject\n--expected-reason\nwhy", ""}, {"generate\n--format\ntxt\n--boundary\n9\n--damage\ntruncate:missing=50", ""},
		{"generate\n--preset\nsize-boundaries\n--set\nlimit=9kb\n--dry-run", ""}, {"generate\n--format\ntxt\n--size-range\n1-9\n--clean\n--send-as\na\u202eb\n--number-if-taken", ""},
		{"validate\ngiven", aRecipe}, {"validate\ngiven", "version: 1\ntargets: ! "}, {"recipe\nfmt\ngiven", aRecipe}, {"recipe\nfmt\n-w\ngiven", "a: &a\nb: *a"}, {"recipe\nfmt\n--check\ngiven", "{"}, {"recipe\nfmt\nmissing", ""},
		{"verify\ngiven", aRecord}, {"verify\ngiven\n--json\n--against\n.", aRecord}, {"cleanup\ngiven", aRecord}, {"cleanup\ngiven\n--yes\n--force\n--with-manifest", aRecord}, {"cleanup\ngiven", aRecord[:60]},
		{"tool\narchive-scan\ngiven", anArchive}, {"tool\narchive-scan\ngiven\n--json", anArchive[:40]}, {"tool\nchecksum\ngiven", "abc"}, {"tool\nchecksum-verify\ngiven", abcSHA256 + "  a.txt\n"},
		{"tool\nchecksum-write\n.", ""}, {"tool\napi-requests\ngiven\n--set\nurl=x", aRecord}, {"tool\nlist", ""}, {"tool\nshow\nchecksum", ""},
		{"preset\nlist\n--json", ""}, {"preset\nshow\nsize-boundaries", ""}, {"preset\neject\nsize-boundaries\n-o\nmy.yaml", ""}, {"formats\npdf", ""}, {"damage\nlist", ""},
		{"mcp", ""}, {"mcp\nallow\nact\n--folder\n.", ""}, {"mcp\ndeny\n--folder\nx", ""}, {"mcp\nstatus\n--json", ""}, {"mcp\nconfig\nclaude-code", ""},
		{"version", ""}, {"license", ""}, {"--help", ""}, {"", ""}, {"generate\n--sise\n1", ""}, {"nothing", ""}, {"cleanup\ngiven\n--\u200byes", aRecord}, {"generate\n\u200b\n--preset\n\u200b", ""}, {"verify\n\x00", ""}, {"validate\n\u200b\xff", ""},
	} {
		f.Add(seed[0], []byte(seed[1]))
		// And with one argument more, which is where a sentence repeats it.
		f.Add(seed[0]+"\n\u200bx", []byte(seed[1]))
	}
	// The server for assistants reads what is typed until its end.
	nothing, err := os.Open(os.DevNull)
	if err != nil {
		f.Fatal(err)
	}
	typed := os.Stdin
	os.Stdin = nothing
	f.Cleanup(func() { os.Stdin = typed; _ = nothing.Close() })

	f.Fuzz(func(t *testing.T, line string, given []byte) {
		args := strings.Split(line, "\n")
		making := args[0] == "generate"
		if slices.ContainsFunc(args, leadsAway) || making && (endless.MatchString(line) || endless.Match(given)) {
			t.Skip()
		}
		if making && (dangerous.MatchString(line) || dangerous.Match(given)) {
			if strings.Contains(line, "dry-run") {
				t.Skip()
			}
			args = slices.Insert(args, 1, "--dry-run")
		}
		dir := t.TempDir()
		t.Chdir(dir)
		for _, home := range []string{"HOME", "USERPROFILE", "home"} {
			t.Setenv(home, filepath.Join(dir, "home"))
		}
		for name, content := range map[string][]byte{"given": given, "a.txt": []byte("abc")} {
			if err := os.WriteFile(name, content, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		var out, errOut bytes.Buffer
		code := cli.Run(t.Context(), args, &out, &errOut)
		said := errOut.String()
		switch code {
		case cli.ExitOK, cli.ExitVerify, cli.ExitPartial:
			return
		case cli.ExitUsage, cli.ExitRecipe, cli.ExitFormat, cli.ExitIO, cli.ExitSpace:
		default:
			t.Fatalf("tfg %q over %q ended with %d: %s", args, given, code, said)
		}
		if strings.TrimSpace(said) == "" || out.Len() != 0 {
			t.Fatalf("tfg %q over %q ended with %d and said %q, with %q on standard output", args, given, code, said, out.String())
		}
		if seen := strings.NewReplacer("\n", "", "\t", "").Replace(said); core.HoldsUnseen(seen) {
			t.Fatalf("tfg %q over %q shows a hidden character as it is: %q", args, given, said)
		}
	})
}

// TestAFlagTypedWithAHiddenCharacterIsShownWithIt types flags that do not exist
// with a character in them nobody can see, a tab and a line break among them. The
// flag package repeats such a flag as it was typed, and what comes under it - the
// help of the command - keeps the lines it is laid out in.
func TestAFlagTypedWithAHiddenCharacterIsShownWithIt(t *testing.T) {
	for typed, shown := range map[string]string{
		"--\u200byes": `-\u200byes`, "--ye\ts": `-ye\ts`, "--yes\nforce": `-yes\nforce`, "---\tx": `---\tx`,
	} {
		plain := flag.NewFlagSet("plain", flag.ContinueOnError)
		var raw bytes.Buffer
		plain.SetOutput(&raw)
		if err := plain.Parse([]string{typed}); err == nil || strings.Contains(raw.String(), shown) {
			t.Fatalf("the canary: the flag package shows %q escaped by itself: %q", typed, raw.String())
		}
		for _, command := range []string{"cleanup", "generate", "tool checksum"} {
			var out, errOut bytes.Buffer
			code := cli.Run(t.Context(), append(strings.Fields(command), typed), &out, &errOut)
			first, help, _ := strings.Cut(errOut.String(), "\n")
			if code != cli.ExitUsage || !strings.HasSuffix(first, shown) || strings.Count(help, "\n") < 5 {
				t.Errorf("tfg %s %q ended with %d and said %q, with %d line(s) of help under it", command, typed, code, first, strings.Count(help, "\n"))
			}
		}
	}
}

// dangerous is text that may ask generate for more than a search should make, or
// for a place of its own: three digits together, a unit of size, a number with an
// exponent, and anything a path is written with.
var dangerous = regexp.MustCompile(`[0-9]{3}|[0-9][ _.,]*[kKmMgGtTpP]|[0-9][eExX_]|[/\\~]|\.\.|!!|[A-Za-z]:[^ \n]`)

// endless is a number that even a plan would take minutes over when it is a
// count of files, which would leave a search no time for anything else.
var endless = regexp.MustCompile(`[0-9]{6}|[0-9][eExX_][0-9]`)

// leadsAway is whether an argument could name a place outside the folder the
// program runs in.
func leadsAway(arg string) bool {
	return strings.ContainsAny(arg, `/\:~`) || strings.Contains(arg, "..")
}
