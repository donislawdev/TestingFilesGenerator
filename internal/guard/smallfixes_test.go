package guard

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/goccy/go-yaml"

	"github.com/donislawdev/TestingFilesGenerator/internal/cli"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
)

// A size is written the way a person writes it, and nothing else.
//
// Measured on 2026-08-03: "--size 1e5" quietly meant 100000 bytes, while a
// recipe refuses "1_000" and "0x10" outright because guessing at a spelling is
// what that reader was written to stop doing. Two doors into one idea applying
// opposite rules, and the difference was nobody's decision - it fell out of
// ParseFloat being permissive about what counts as a number.
func TestASizeIsWrittenTheWayAPersonWritesIt(t *testing.T) {
	dir := t.TempDir()

	refused := []string{"1e5", "1E5", "0x10", "1_000", "Inf", "1e5kb"}
	for _, size := range refused {
		t.Run("refused "+size, func(t *testing.T) {
			code, _, errOut := run(t,
				"generate", "--format", "txt", "--size", size, "--dry-run", "--out", dir)
			if code == cli.ExitOK {
				t.Errorf("the size %q was accepted", size)
			}
			if strings.Contains(errOut, "goroutine") {
				t.Errorf("a stack trace reached the user:\n%s", errOut)
			}
		})
	}

	// The decimal point stays. 1.5gib is a real thing people write, and the
	// fix must not reach it.
	// Written out grouped, the way the command line prints them since
	// 2026-09-08, rather than asked of core.ExactBytes. This is a guard over
	// what a PERSON reads, so the spelling is half of what it pins - and a
	// guard built from the same function the program prints with cannot tell
	// the two apart.
	accepted := map[string]string{
		"1.5gib":  "1 610 612 736",
		"10mb":    "10 485 760",
		"1048576": "1 048 576",
		"700kB":   "716 800",
		"0":       "0",
	}
	for size, want := range accepted {
		t.Run("accepted "+size, func(t *testing.T) {
			code, _, errOut := run(t,
				"generate", "--format", "txt", "--size", size, "--dry-run", "--out", dir)
			if code != cli.ExitOK {
				t.Fatalf("the size %q was refused: exit %d\n%s", size, code, errOut)
			}
			if !strings.Contains(errOut, want+" B total") {
				t.Errorf("the size %q came to something other than %s B:\n%s", size, want, errOut)
			}
		})
	}
}

// The command recorded in the manifest exists to be run again. It was built by
// joining the arguments with spaces, so an argument holding one arrived as two
// - "--name my file.txt" reads as a name of "my" and a stray word - and the
// recorded command described a different run.
func TestTheRecordedCommandCanBeRunAgain(t *testing.T) {
	dir := t.TempDir()

	code, stdout, errOut := run(t,
		"generate", "--format", "txt", "--size", "1kb",
		"--name", "my file.txt", "--json", "--out", dir)
	if code != cli.ExitOK {
		t.Fatalf("exit %d:\n%s", code, errOut)
	}

	var m struct {
		Run struct {
			Command string `json:"command"`
		} `json:"run"`
	}
	if err := json.Unmarshal([]byte(stdout), &m); err != nil {
		t.Fatalf("the manifest did not parse: %v", err)
	}
	if !strings.Contains(m.Run.Command, `"my file.txt"`) {
		t.Errorf("the recorded command splits a name that holds a space, so running it again gives a different run:\n%s", m.Run.Command)
	}
}

// A file already sitting under the name a run writes through is not written
// over. The temporary file is created with os.Create, which truncates, and the
// collision check only ever looked at the name a file ends up with.
//
// The name carries this process's id, so the test can build the exact one the
// run is about to use. That is also why it is unlikely to be met by accident
// and easy to leave behind: a run killed outright leaves exactly this shape.
//
// The name is the SECOND file's, and the run is refused before the first file
// is written. Two things defend the file itself - the check before the run
// and the single door every file is created through - and until 2026-09-16
// this guard could not tell them apart: the full mutation run found it green
// with the check before the run gone, because the door still refused the
// name mid-run, the exit code was still not zero and the file was still
// whole. What the check before the run adds is that nothing is written at
// all, which is what a refusal about a collision the tool can see in advance
// owes the person - not a directory holding half a run and a refusal.
func TestAFileUnderTheTemporaryNameIsNotWrittenOver(t *testing.T) {
	dir := t.TempDir()
	name := fmt.Sprintf("files_0002.txt.tfg-partial-%d", os.Getpid())
	victim := filepath.Join(dir, name)
	if err := os.WriteFile(victim, []byte("somebody's own work\n"), 0o644); err != nil {
		t.Fatalf("writing: %v", err)
	}

	code, _, errOut := run(t, "generate", "--format", "txt", "--size", "1kb", "--count", "3", "--out", dir)
	if code == cli.ExitOK {
		t.Error("a run wrote through a name that was already taken")
	}

	body, err := os.ReadFile(victim)
	if err != nil {
		t.Fatalf("the file is gone: %v", err)
	}
	if string(body) != "somebody's own work\n" {
		t.Errorf("the file was written over:\n%q\n%s", body, errOut)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("listing: %v", err)
	}
	for _, e := range entries {
		if e.Name() != name {
			t.Errorf("the run was refused for a name it could see was taken before it started, and it "+
				"wrote %q anyway - the refusal has to come before the first file, not in the middle of the run:\n%s",
				e.Name(), errOut)
		}
	}
}

// failingWriter refuses everything, which is what a closed pipe looks like.
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("the pipe is closed") }

// A run that could not deliver what was asked for has not succeeded, whatever
// happened on the disk. "tfg generate --json | head" is the ordinary way this
// happens, and the error used to be dropped on the floor.
func TestAManifestThatCannotReachStandardOutputIsNotASuccess(t *testing.T) {
	dir := t.TempDir()
	var errOut strings.Builder
	code := cli.Run(t.Context(),
		[]string{"generate", "--format", "txt", "--size", "1kb", "--json", "--out", dir},
		failingWriter{}, &errOut)

	if code == cli.ExitOK {
		t.Error("the run reported success while the manifest never left the process")
	}
	if !strings.Contains(errOut.String(), "standard output") {
		t.Errorf("nothing says what could not be delivered:\n%s", errOut.String())
	}
}

// Every job in every workflow has a ceiling on how long it may run. Without one
// a hung job holds a runner until the GitHub default of six hours, and the
// fuzzing job is the one most able to hang.
//
// Read as YAML and asked of each job by name since 2026-10-15. The version
// before counted the lines that start with timeout-minutes against the lines
// that look like a job, and a step's own ceiling counts as one of those lines:
// ci.yml has one, so a job that lost its ceiling still left as many ceilings as
// jobs, and the mutation run scored it a HOLE. It also read ci.yml alone, and
// the workflows written since had no guard at all.
func TestEveryCIJobHasACeilingOnItsTime(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", ".github", "workflows", "*.yml"))
	if err != nil || len(files) == 0 {
		t.Skipf("the workflows are not here: %v", err)
	}

	jobs := 0
	for _, path := range files {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("reading %s: %v", path, err)
		}
		var workflow struct {
			Jobs map[string]map[string]any `yaml:"jobs"`
		}
		if err := yaml.Unmarshal(raw, &workflow); err != nil {
			t.Errorf("%s does not read as YAML: %v", filepath.Base(path), err)
			continue
		}
		for name, job := range workflow.Jobs {
			jobs++
			minutes, has := job["timeout-minutes"]
			if !has {
				t.Errorf("%s: the job %s has no timeout-minutes of its own, so it holds a runner for six hours when it hangs.\n"+
					"A step's timeout-minutes does not count - it ends that step, and the job waits on whatever comes next.",
					filepath.Base(path), name)
				continue
			}
			// A number of minutes, and more than none. The key with nothing
			// after it reads as null and passed the version that asked only
			// whether it was there (a review of #195).
			if !someMinutes(minutes) {
				t.Errorf("%s: the job %s has timeout-minutes: %v, which is not a number of minutes above none",
					filepath.Base(path), name, minutes)
			}
		}
	}
	if jobs == 0 {
		t.Fatal("no job was found in any workflow, so this guard would pass without checking anything")
	}
}

// someMinutes is whether a decoded timeout-minutes is a number above nought.
func someMinutes(v any) bool {
	switch n := v.(type) {
	case uint64:
		return n > 0
	case int64:
		return n > 0
	case int:
		return n > 0
	case float64:
		return n > 0
	}
	return false
}

// The window binary is built. Nothing built it, so it could stop compiling and
// no run would say so until somebody tried to make a release.
func TestTheWindowBinaryIsBuiltSomewhere(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Skipf("the workflow is not here: %v", err)
	}
	// Asked of the job that runs on every operating system, not of the file.
	//
	// It used to ask the file, and the full mutation run of 2026-09-01 called
	// that a HOLE. Removing both builds from the platform matrix left the guard
	// green, because a third build had appeared since - in the sbom job, which
	// runs on Linux alone. So the substring was still there and the protection
	// was gone: a window binary that stops compiling on Windows or macOS would
	// have passed CI in silence, which is the whole thing this watches for.
	//
	// That is the failure a guard asking "is this text in the file" always has,
	// and it arrives the day the text appears a second time. Nothing about the
	// text changed - the tree grew a second writer of it.
	const matrixJob = "\n  test:\n"
	at := strings.Index(string(raw), matrixJob)
	if at < 0 {
		t.Fatal("ci.yml has no job called test, so this guard is reading a file it does not understand")
	}
	// The job ends where the next one begins, at the next key on its own
	// indentation.
	block := string(raw)[at+1:]
	if end := nextJobAfter(block); end > 0 {
		block = block[:end]
	}
	if !strings.Contains(block, "./cmd/tfg-gui") {
		t.Error("the job that runs on every operating system does not build ./cmd/tfg-gui, " +
			"so the window can stop compiling on one of them without a red run.\n" +
			"  A build elsewhere is not the same promise - the sbom job runs on Linux alone.")
	}
}

// nextJobAfter is where the job starting at the top of block ends, which is the
// next key at the same indentation. Zero when it runs to the end of the file.
func nextJobAfter(block string) int {
	for i := 1; i < len(block); i++ {
		if block[i-1] != '\n' {
			continue
		}
		rest := block[i:]
		if len(rest) > 2 && rest[0] == ' ' && rest[1] == ' ' && rest[2] != ' ' && rest[2] != '#' {
			return i
		}
	}
	return 0
}

// The formatter leaves nothing beside the file it settled. It writes through a
// temporary name now, so that a process ending mid write does not leave a
// recipe at half its length - and the temporary name must not outlive the run.
func TestSettlingARecipeLeavesNothingBesideIt(t *testing.T) {
	dir := t.TempDir()
	path := writeRecipe(t, dir, "version: 1\ntargets:\n  - id: a\n    format: txt\n    size:   1kb\n")

	if code, _, errOut := run(t, "recipe", "fmt", path, "-w"); code != cli.ExitOK {
		t.Fatalf("exit %d:\n%s", code, errOut)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("reading: %v", err)
	}
	for _, e := range entries {
		if e.Name() != filepath.Base(path) {
			t.Errorf("settling left %s beside the recipe", e.Name())
		}
	}
	_ = engine.DefaultManifestName
}

// ciJobs cuts the workflow into its jobs, keyed by job name, with comments
// taken out of each. A job runs from its key to the next key at the same
// indentation, the way nextJobAfter reads it, and only keys under jobs: count -
// the same correction the timeout guard needed, because the triggers under on:
// sit at that indentation too. Cut before the comments go rather than after,
// because a comment line at a job's indentation is a line nextJobAfter knows to
// step over and a blank one is not.
func ciJobs(text string) map[string]string {
	_, after, found := strings.Cut(text, "\njobs:")
	if !found {
		return nil
	}
	jobs := map[string]string{}
	key := regexp.MustCompile(`^  ([A-Za-z_][A-Za-z0-9_-]*):`)
	for after != "" {
		nl := strings.Index(after, "\n")
		var line string
		if nl < 0 {
			line, after = after, ""
		} else {
			line, after = after[:nl], after[nl+1:]
		}
		m := key.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		block := line + "\n" + after
		end := nextJobAfter(block)
		if end > 0 {
			jobs[m[1]] = withoutYamlComments(block[:end])
			after = block[end:]
		} else {
			jobs[m[1]] = withoutYamlComments(block)
			after = ""
		}
	}
	return jobs
}
