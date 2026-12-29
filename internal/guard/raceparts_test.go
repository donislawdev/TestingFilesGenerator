package guard

// The race job of ci.yml lays its guards out over its parts by what each
// weighs (O298, .github/race-weights, .github/scripts/race_parts.py).
//
// Measured before this existed: split by the checksum of each name, the four
// parts took about 1250, 1158, 795 and 526 s on the slowest processor a runner
// was given, and part 2 was killed at its twenty minutes in one run of three.
// The same part took 689 s on a faster processor, so the parts had to be even
// where the machine is slowest, not on average.

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// racePartsScript is the one place the script is named, so a move breaks one line.
func racePartsScript(t *testing.T) string {
	t.Helper()
	return filepath.Join(repoRoot(t), ".github", "scripts", "race_parts.py")
}

// raceWeights is the weights file the race job lays its parts out by.
func raceWeights(t *testing.T) string {
	t.Helper()
	return filepath.Join(repoRoot(t), ".github", "race-weights")
}

// runRaceParts runs the script and returns what it printed and its exit code.
func runRaceParts(t *testing.T, python string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	cmd := exec.Command(python, append([]string{racePartsScript(t)}, args...)...)
	var out, errOut strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	var exit *exec.ExitError
	switch {
	case err == nil:
	case errors.As(err, &exit):
		code = exit.ExitCode()
	default:
		t.Fatalf("running %s: %v", racePartsScript(t), err)
	}
	return out.String(), errOut.String(), code
}

// guardTestNames asks this test binary for its own tests, the way the race job
// asks with go test -list, so the layout is checked against the real list.
func guardTestNames(t *testing.T) []string {
	t.Helper()
	out, err := exec.Command(os.Args[0], "-test.list", ".*").Output()
	if err != nil {
		t.Fatalf("asking this test binary for its tests: %v", err)
	}
	var names []string
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Test") || strings.HasPrefix(line, "Fuzz") || strings.HasPrefix(line, "Example") {
			names = append(names, line)
		}
	}
	if len(names) < 100 {
		t.Fatalf("this test binary listed %d tests, and the guard package has well over a thousand. What it printed:\n%s", len(names), out)
	}
	return names
}

// raceJob reads what the weekly race job states: over how many shares its
// machines lay the guards out, and how long one share may take in seconds.
func raceJob(t *testing.T) (shares int, timeout float64) {
	t.Helper()
	ci, ok := ciJobs(readFile(t, filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml")))["race"]
	if !ok {
		t.Fatal("ci.yml has no job called race, so its parts cannot be read")
	}
	matrix := regexp.MustCompile(`'\[([0-9, ]+)\]'\) \}\}$`).FindStringSubmatch(findLine(ci, "        part: "))
	if matrix == nil {
		t.Fatal("the race job of ci.yml does not state its weekly parts last in strategy.matrix.part")
	}
	run := regexp.MustCompile(`race_parts\.py run --race --timeout ([0-9]+)m --part "\$PART" --parts "\$PARTS" `).FindAllStringSubmatch(ci, -1)
	if len(run) != 1 {
		t.Fatalf("the race job runs the guards under the race detector with a stated timeout %d times, and this reads exactly one", len(run))
	}
	minutes, err := strconv.Atoi(run[0][1])
	if err != nil {
		t.Fatalf("ci.yml states the guard timeout as %q, which is not a number of minutes: %v", run[0][1], err)
	}
	perMachine := regexp.MustCompile(`shares = args\.parts \* args\.processes \* ([0-9]+)`).FindStringSubmatch(readFile(t, racePartsScript(t)))
	processes := regexp.MustCompile(`"--processes", type=int, default=([0-9]+)`).FindStringSubmatch(readFile(t, racePartsScript(t)))
	if perMachine == nil || processes == nil {
		t.Fatal("race_parts.py does not state how many shares and processes a machine takes the way this reads them")
	}
	each, _ := strconv.Atoi(perMachine[1])
	beside, _ := strconv.Atoi(processes[1])
	return len(strings.Split(matrix[1], ",")) * each * beside, float64(minutes * 60)
}

// findLine is the first line of text that starts with prefix.
func findLine(text, prefix string) string {
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, prefix) {
			return line
		}
	}
	return ""
}

// writeLines writes lines to a new file and returns its path.
func writeLines(t *testing.T, name string, lines ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatalf("writing %s: %v", name, err)
	}
	return path
}

// splitInto returns the names each part of `parts` runs.
func splitInto(t *testing.T, python, names, weights string, parts int) [][]string {
	t.Helper()
	got := make([][]string, parts)
	for part := range parts {
		out, errOut, code := runRaceParts(t, python, "split", names, weights, strconv.Itoa(part), strconv.Itoa(parts))
		if code != 0 {
			t.Fatalf("part %d of %d was refused (exit %d):\n%s", part, parts, code, errOut)
		}
		got[part] = strings.Fields(out)
	}
	return got
}

// Every guard runs in exactly one part, whatever the number of parts.
//
// The job also compares the names it started with the names it was given, but
// only within a part. A test laid into no part, or into two, is invisible there.
func TestEveryGuardRunsInExactlyOneRacePart(t *testing.T) {
	python := pythonForGate(t)
	names := guardTestNames(t)
	list := writeLines(t, "names.txt", names...)
	matrix, _ := raceJob(t)
	for _, parts := range []int{1, matrix, matrix + 1} {
		seen := map[string]int{}
		for part, mine := range splitInto(t, python, list, raceWeights(t), parts) {
			for _, name := range mine {
				if prior, twice := seen[name]; twice {
					t.Fatalf("with %d parts, %s is laid into part %d and part %d, so it runs twice", parts, name, prior, part)
				}
				seen[name] = part
			}
		}
		for _, name := range names {
			if _, ok := seen[name]; !ok {
				t.Errorf("with %d parts, %s is laid into no part, so the race detector never runs it", parts, name)
			}
		}
		if len(seen) != len(names) {
			t.Errorf("with %d parts the parts hold %d names and the binary lists %d", parts, len(seen), len(names))
		}
	}
}

// The heaviest share leaves room inside its timeout.
//
// The weights are the longest time each test took, so this is the layout where
// the machine is slowest. A share past half of its timeout is too close: three
// run beside one another on a machine, and each is slower for it.
func TestTheRacePartsWeighAboutTheSame(t *testing.T) {
	python := pythonForGate(t)
	names := guardTestNames(t)
	shares, timeout := raceJob(t)
	unlisted, weights := readRaceWeights(t, raceWeights(t))
	weigh := func(tests []string) (load float64) {
		for _, name := range tests {
			w, ok := weights[name]
			if !ok {
				w = unlisted
			}
			load += w
		}
		return load
	}
	if weigh(names) <= 0.5*timeout {
		t.Fatalf("all the guards in one share weigh %.0f s and would fit, so this check cannot tell a share that is too heavy", weigh(names))
	}
	for share, mine := range splitInto(t, python, writeLines(t, "names.txt", names...), raceWeights(t), shares) {
		load := weigh(mine)
		if len(mine) == 0 {
			t.Errorf("share %d of %d holds no test, so there are more shares than the guards fill", share, shares)
		}
		if load > 0.5*timeout {
			t.Errorf("share %d of %d weighs %.0f s, past half of its %.0f s timeout.\n"+
				"Add a part to strategy.matrix.part in ci.yml rather than raising the timeout.", share, shares, load, timeout)
		}
	}
}

// readRaceWeights reads the weights file the way the script does, for the
// cases where this guard has to weigh a part itself.
func readRaceWeights(t *testing.T, path string) (unlisted float64, weights map[string]float64) {
	t.Helper()
	weights = map[string]float64{}
	unlisted = -1
	for _, line := range strings.Split(readFile(t, path), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 || strings.HasPrefix(fields[0], "#") {
			continue
		}
		if len(fields) != 2 {
			t.Fatalf("%s holds a line that is not a weight: %q", path, line)
		}
		if fields[0] == "unlisted" {
			var err error
			if unlisted, err = strconv.ParseFloat(fields[1], 64); err != nil {
				t.Fatalf("%s holds an unlisted weight that is not a number: %q", path, line)
			}
			continue
		}
		w, err := strconv.ParseFloat(fields[0], 64)
		if err != nil {
			t.Fatalf("%s holds a weight that is not a number: %q", path, line)
		}
		weights[fields[1]] = w
	}
	if unlisted < 0 || len(weights) == 0 {
		t.Fatalf("%s has no unlisted weight or no test named, so there is nothing to lay out by", path)
	}
	return unlisted, weights
}

// The script refuses weights it cannot trust, and says what to change.
//
// A weight for a test that was renamed is the way this list falls behind: the
// renamed test would be laid out as light and nothing would say so.
func TestTheRaceSplitRefusesWeightsItCannotTrust(t *testing.T) {
	python := pythonForGate(t)
	names := writeLines(t, "names.txt", "TestOne", "TestTwo", "TestThree")
	cases := []struct {
		name    string
		weights []string
		part    string
		says    string
	}{
		{"a test that is gone", []string{"unlisted 1", "30 TestGone"}, "0", "TestGone, which the test binary does not list"},
		{"a line that is not a weight", []string{"unlisted 1", "thirty TestOne"}, "0", "a weight is a number of seconds"},
		{"a weight below nought", []string{"unlisted 1", "-3 TestOne"}, "0", "a weight is a number of seconds"},
		{"a test named twice", []string{"unlisted 1", "30 TestOne", "20 TestOne"}, "0", "names TestOne a second time"},
		{"no unlisted weight", []string{"30 TestOne"}, "0", "has no \"unlisted\" line"},
		{"a part past the parts", []string{"unlisted 1", "30 TestOne"}, "4", "part 4 of 4 does not exist"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, errOut, code := runRaceParts(t, python, "split", names, writeLines(t, "weights", c.weights...), c.part, "4")
			if code == 0 {
				t.Fatalf("the split accepted weights with %s and laid out:\n%s", c.name, out)
			}
			if !strings.Contains(errOut, c.says) {
				t.Errorf("the split refused weights with %s without saying %q. It said:\n%s", c.name, c.says, errOut)
			}
		})
	}
	if _, errOut, code := runRaceParts(t, python, "split", names, writeLines(t, "weights", "unlisted 1", "30 TestOne"), "0", "4"); code != 0 {
		t.Fatalf("the split refused weights that are right, so the cases above prove nothing:\n%s", errOut)
	}
}

// A test the weights do not name fails its part once it runs a minute.
//
// Such a test is laid out as light, so the parts stop being even, and the
// timeout would say so only when the part is already lost.
func TestARaceTestMissingFromTheWeightsFailsItsPartWhenItRunsLong(t *testing.T) {
	python := pythonForGate(t)
	weights := writeLines(t, "weights", "unlisted 0.5", "300 TestHeavy")
	quiet := []string{
		"--- PASS: TestHeavy (500.00s)",
		"--- PASS: TestLight (59.90s)",
		"    --- PASS: TestLight/long_subtest (90.00s)",
		"--- SKIP: TestSkipped (0.00s)",
		"--- PASS: TestOdd (1.2.3s)",
	}
	if _, errOut, code := runRaceParts(t, python, "unlisted", weights, writeLines(t, "part.log", quiet...)); code != 0 {
		t.Fatalf("a part whose only long tests are weighted, or are subtests, or whose one odd line is not a duration go test writes, failed:\n%s", errOut)
	}
	long := append(quiet, "--- FAIL: TestNew (60.00s)")
	_, errOut, code := runRaceParts(t, python, "unlisted", weights, writeLines(t, "part.log", long...))
	if code == 0 {
		t.Fatal("a test the weights do not name ran 60 s and its part passed, so the weights can fall behind the tests without a word")
	}
	if !strings.Contains(errOut, "60.0 TestNew") {
		t.Errorf("the part failed without giving the line to add for TestNew. It said:\n%s", errOut)
	}
}

// TestTheGuardsAreBuiltWithACoverageGoTakes asks the script for the flags of a
// build with and without the race detector. Go refuses -race beside any coverage
// mode but atomic, before it starts a test, and set is what makes the build with
// coverage alone three times shorter.
func TestTheGuardsAreBuiltWithACoverageGoTakes(t *testing.T) {
	driver := writeLines(t, "flags.py",
		"import sys, types",
		"sys.path.insert(0, sys.argv[1])",
		"import race_parts",
		"def answer(command, **kw):",
		"    if 'test' in command:",
		"        print('ANSWER', *[f for f in command if f == '-race' or f.startswith('-covermode')])",
		"    return types.SimpleNamespace(stdout='TestOne')",
		"race_parts.subprocess.run = answer",
		"for race in (False, True):",
		"    for cover in (False, True):",
		"        race_parts.build('tag', race, cover)")
	out, err := exec.Command(pythonForGate(t), "-B", driver, filepath.Dir(racePartsScript(t))).CombinedOutput()
	if err != nil {
		t.Fatalf("driving race_parts.py: %v\n%s", err, out)
	}
	want := []string{"ANSWER", "ANSWER -covermode=set", "ANSWER -race", "ANSWER -race -covermode=atomic"}
	if got := strings.Split(strings.ReplaceAll(strings.TrimSpace(string(out)), "\r", ""), "\n"); !slices.Equal(got, want) {
		t.Errorf("the guards are built with %q, and Go takes and the time allows %q", got, want)
	}
}

// TestARunOfTheGuardsFailsWhenATestFailsOrNeverRuns drives the part of the
// script that runs a share, with a program of a few lines in place of the test
// binary. The first share has to pass, so the refusals are not the script
// refusing everything. In the last two the program panics in the first test it
// is given: the other test has to run and be named as well, a program that ran
// out of time is not started again, and one whose test only quotes those words
// is.
func TestARunOfTheGuardsFailsWhenATestFailsOrNeverRuns(t *testing.T) {
	python := pythonForGate(t)
	driver := writeLines(t, "driver.py",
		"import pathlib, sys, tempfile",
		"sys.path.insert(0, sys.argv[1])",
		"import race_parts",
		"race_parts.WORK = race_parts.PACKAGE = pathlib.Path(tempfile.mkdtemp(dir=sys.argv[2]))",
		"def share(said, code):",
		"    program = race_parts.WORK / 'program.py'",
		"    program.write_text('print(%r); raise SystemExit(%d)' % (said, code))",
		"    real = race_parts.subprocess.run",
		"    race_parts.subprocess.run = lambda command, **kw: real([sys.executable, str(program.resolve())], **kw)",
		"    wrong = race_parts.run_share(program, 0, ['TestOne', 'TestTwo'], '1m', False)",
		"    race_parts.subprocess.run = real",
		"    return wrong",
		`ran = "=== RUN   TestOne\n=== RUN   TestTwo\n=== RUN   TestTwo/sub\n"`,
		`for said, code in ((ran, 0), (ran + "--- FAIL: TestTwo (0.1s)", 1), ("=== RUN   TestOne", 0), (ran, 2), ("=== RUN   TestOne\n=== RUN   TestOne/TestTwo", 0)):`,
		"    print('ANSWER', bool(share(said, code)))",
		"def panics(why):",
		"    program, starts = race_parts.WORK / 'panics.py', []",
		`    lines = ["import os", "first = open(os.environ['TFG_GUARD_PART']).read().split()[0]", "print('=== RUN   ' + first)"]`,
		"    program.write_text(chr(10).join(lines + ['print(%s)' % why, 'raise SystemExit(2)']))",
		"    real = race_parts.subprocess.run",
		"    race_parts.subprocess.run = lambda command, **kw: starts.append(1) or real([sys.executable, str(program.resolve())], **kw)",
		"    wrong = race_parts.run_share(program, 0, ['TestOne', 'TestTwo'], '1m', False)",
		"    race_parts.subprocess.run = real",
		"    return len(starts), wrong",
		`print('ANSWER', panics("'--- FAIL: ' + first + ' (0.00s)'") == (2, ['TestOne failed', 'TestTwo failed']))`,
		`starts, wrong = panics("'panic: test timed out after 1m0s'")`,
		`print('ANSWER', starts == 1 and len(wrong) == 2 and 'exited 2' in wrong[0] and 'never started: TestTwo' in wrong[1])`,
		`print('ANSWER', panics("'    said: panic: test timed out after 1m0s' + chr(10) + 'panic: nil map'")[0] == 2)`)
	out, err := exec.Command(python, "-B", driver, filepath.Dir(racePartsScript(t)), t.TempDir()).CombinedOutput()
	if err != nil {
		t.Fatalf("driving race_parts.py: %v\n%s", err, out)
	}
	var wrong []string
	for _, line := range strings.Split(string(out), "\n") {
		if answer, ok := strings.CutPrefix(strings.TrimSpace(line), "ANSWER "); ok {
			wrong = append(wrong, answer)
		}
	}
	if want := []string{"False", "True", "True", "True", "True", "True", "True", "True"}; !slices.Equal(wrong, want) {
		t.Errorf("a share that passed, one with a red test, one that never started a test, one that died and one whose subtest has the name of the missing test were called wrong, then the test after a panic was run, a share out of time was not run again and stayed failed, and a test that only quotes the words of a timeout did not count as one: %v, and it is %v:\n%s", wrong, want, out)
	}
}

// TestAChangeOfAPackageRunsItsGuardsUnderTheRaceDetector asks the script which
// guards it picks for a change of a package. The one named for the MCP server
// is the guard that found a data race nothing else saw, and its file reaches
// the server through a helper in another file, so reading imports alone left
// it out. The last case is the canary: a budget of nothing picks one test.
func TestAChangeOfAPackageRunsItsGuardsUnderTheRaceDetector(t *testing.T) {
	python := pythonForGate(t)
	names := writeLines(t, "names.txt", guardTestNames(t)...)
	driver := writeLines(t, "driver.py",
		"import sys",
		"sys.path.insert(0, sys.argv[1])",
		"import race_parts",
		"names = open(sys.argv[2], encoding='utf-8').read().split()",
		"unlisted, weights = race_parts.read_weights(race_parts.WEIGHTS)",
		"print(*race_parts.near_tests(names, unlisted, weights, [sys.argv[3]], float(sys.argv[4])), sep=chr(10))")
	pick := func(folder, budget string) []string {
		cmd := exec.Command(python, "-B", driver, filepath.Dir(racePartsScript(t)), names, folder, budget)
		cmd.Dir = repoRoot(t)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("asking race_parts.py about %s: %v\n%s", folder, err, out)
		}
		return strings.Fields(string(out))
	}
	stated := regexp.MustCompile(`"--budget", type=float, default=([0-9]+)`).FindStringSubmatch(readFile(t, racePartsScript(t)))
	if stated == nil {
		t.Fatal("race_parts.py does not state the budget of --near the way this reads it")
	}
	budget := stated[1]
	for _, c := range []struct{ folder, budget, guard string }{
		{"internal/mcp", budget, "TestAFolderClosedIsClosedForWorkInHandAsWell"},
		{"internal/mcp/protocol", budget, "TestAFolderClosedIsClosedForWorkInHandAsWell"},
		{"internal/engine", budget, "TestAPlanIsTheSameHoweverManyFilesArePlannedAtOnce"},
		{"cmd/tfg", budget, "TestAFolderClosedIsClosedForWorkInHandAsWell"},
		// Through a helper that lives in another file, beside tests.
		{"internal/gui/screens", budget, "TestClosingIsAskedAboutOnce"},
	} {
		if !slices.Contains(pick(c.folder, c.budget), c.guard) {
			t.Errorf("a change of %s does not run %s under the race detector", c.folder, c.guard)
		}
	}
	if few := pick("internal/mcp", "0"); slices.Contains(few, "TestAFolderClosedIsClosedForWorkInHandAsWell") {
		t.Errorf("a budget of nothing still picks the guard asked about, so the cases above prove nothing: %v", few)
	}
}
