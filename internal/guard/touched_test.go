package guard

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// What a change needs of CI is worked out by .github/scripts/touched.py, and
// every job of ci.yml reads its answer. A job left out by mistake is green:
// GitHub counts a skipped required check as passed. So the guards here ask the
// script about real paths and hold every job to the one condition that runs
// when there is no answer.

// touchedAnswer asks the script about a change of these files.
func touchedAnswer(t *testing.T, python string, files ...string) map[string]string {
	t.Helper()
	cmd := exec.Command(python, filepath.Join(".github", "scripts", "touched.py"), "files", writeLines(t, "changed.txt", files...))
	cmd.Dir = repoRoot(t)
	var errOut strings.Builder
	cmd.Stderr = &errOut
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("asking touched.py about %v: %v\n%s", files, err, errOut.String())
	}
	answer := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		name, value, found := strings.Cut(strings.TrimSpace(line), "=")
		if !found {
			t.Fatalf("touched.py printed %q, which is not a name and a value for $GITHUB_OUTPUT", line)
		}
		answer[name] = value
	}
	return answer
}

// TestAChangeRunsTheJobsItNeeds asks about changes of each kind, and names
// every kind of job that has to run for them. The kinds it does not name have
// to stay out, so a script that says yes to everything fails too.
func TestAChangeRunsTheJobsItNeeds(t *testing.T) {
	python := pythonForGate(t)
	kinds := []string{"go", "modules", "formats", "packages", "wrappers", "race", "macos"}
	cases := []struct {
		file string
		runs []string
	}{
		{"README.md", nil},
		{"web/public/index.html", nil},
		{"internal/format/png/png.go", []string{"go", "formats"}},
		{"internal/gui/kit/button.go", []string{"go"}},
		{"internal/front/catalog/catalog.go", []string{"go"}},
		{"internal/front/kept/keeper.go", []string{"go", "race"}},
		{"internal/ownfile/ownfile.go", []string{"go"}},
		{"internal/gui/kit/surface.go", []string{"go", "race"}},
		{"cmd/tfg-gui/main.go", []string{"go", "modules"}},
		{"internal/engine/parallel.go", []string{"go", "formats", "race"}},
		{"internal/mcp/protocol/wire.go", []string{"go", "race"}},
		{"internal/cli/generate.go", []string{"go", "wrappers"}},
		{"internal/oracle/strictchecks/ach.py", []string{"formats"}},
		{"internal/guard/oracle_test.go", []string{"go", "formats"}},
		{"internal/guard/onerun_test.go", []string{"go"}},
		{"staticcheck.conf", []string{"go"}},
		{"internal/guard/macosbash_test.go", []string{"go"}},
		{"internal/guard/wheel_darwin_test.go", []string{"go", "macos"}},
		{"internal/core/publish_darwin.go", []string{"go", "formats", "macos"}},
		{"go.sum", []string{"go", "modules", "formats"}},
		{"go.mod", []string{"go", "modules", "formats", "race"}},
		{".github/race-weights", []string{"race"}},
		{".github/build-gcflags", []string{"modules"}},
		{"packaging/chocolatey/gui.nuspec", []string{"packages"}},
		{".github/scripts/build_msi.py", []string{"packages"}},
		{"python/testing-files-generator/README.md", []string{"wrappers"}},
		{"server.json", []string{"wrappers"}},
		{".github/scripts/sign_macos.sh", []string{"macos"}},
		{".github/workflows/ci.yml", []string{"go", "modules", "formats", "packages", "wrappers", "race"}},
		{".github/scripts/touched.py", []string{"go", "modules", "formats", "packages", "wrappers", "race"}},
	}
	for _, c := range cases {
		answer := touchedAnswer(t, python, "CHANGELOG.md", c.file)
		var ran []string
		for _, kind := range kinds {
			if answer[kind] == "true" {
				ran = append(ran, kind)
			}
		}
		if !slices.Equal(ran, c.runs) {
			t.Errorf("a change of %s runs the jobs of %v, and it needs %v", c.file, ran, c.runs)
		}
		if answer["tests"] != "true" || answer["weekly"] != "false" {
			t.Errorf("a change of %s answers tests=%s and weekly=%s, and the tests run for every change while the weekly run is not one",
				c.file, answer["tests"], answer["weekly"])
		}
	}
}

// touchedCondition is the only shape a job may be left out by: no answer runs it.
var touchedCondition = regexp.MustCompile(`(?m)^    if: \$\{\{ (?:!cancelled\(\)|always\(\)) && needs\.touched\.outputs\.([a-z]+) != 'false' \}\}$`)

// leftOutWrongly says what is wrong with how one job waits for the answer.
func leftOutWrongly(block string, answers []string) string {
	needs := regexp.MustCompile(`(?m)^    needs: (?:touched|\[touched, [a-z]+\])$`)
	if !needs.MatchString(block) {
		return "does not wait for the job that says what changed (needs: touched)"
	}
	m := touchedCondition.FindStringSubmatch(block)
	if m == nil {
		return "is not left out the one safe way, `!cancelled() && needs.touched.outputs.X != 'false'`. " +
			"Any other condition skips the job when there is no answer, and a skipped required check counts as passed"
	}
	if !slices.Contains(answers, m[1]) {
		return "waits for the answer " + m[1] + ", which the job touched does not hand on, so it always runs"
	}
	return ""
}

// TestAJobIsLeftOutOnlyWhenItIsToldTo holds every job of ci.yml to that shape.
//
// Two jobs run only when they are told to, because their absence is not a pass
// of anything: the weekly fuzzing, and the job that stands for tests a pull
// request already passed. The canary is a job left out by == 'true'.
func TestAJobIsLeftOutOnlyWhenItIsToldTo(t *testing.T) {
	jobs := ciJobs(readFile(t, filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml")))
	var answers []string
	for _, m := range regexp.MustCompile(`(?m)^      ([a-z]+): \$\{\{ steps\.look\.outputs\.([a-z]+) \}\}$`).FindAllStringSubmatch(jobs["touched"], -1) {
		if m[1] != m[2] {
			t.Errorf("the job touched hands on %s under the name %s", m[2], m[1])
		}
		answers = append(answers, m[1])
	}
	printed := touchedAnswer(t, pythonForGate(t), "README.md")
	printed["mark"] = "printed for a pull request alone"
	if m := regexp.MustCompile(`(?m)^          name: \$\{\{ steps\.look\.outputs\.mark \}\}$`); !m.MatchString(jobs["touched"]) {
		t.Error("the job touched does not keep the mark of a pull request as the name of an artifact, so main never finds one and is always tested again")
	}
	for name := range printed {
		if name != "mark" && !slices.Contains(answers, name) {
			t.Errorf("touched.py answers %s and ci.yml does not hand it on", name)
		}
	}
	if len(answers) != len(printed)-1 || len(answers) < 5 {
		t.Errorf("ci.yml hands on %v and touched.py answers %d names", answers, len(printed))
	}
	// A machine is left out of a matrix the same way: only by the word false.
	for id, block := range jobs {
		if id != "fuzz" && strings.Contains(block, "== 'true'") {
			t.Errorf("the job %s of ci.yml asks whether an answer is 'true', so without an answer it does less. Ask for 'false'", id)
		}
	}
	told := map[string]string{"fuzz": "weekly == 'true'", "carried": "tests == 'false'"}
	asked := 0
	for id, block := range jobs {
		if id == "touched" {
			continue
		}
		if only, ok := told[id]; ok {
			if !strings.Contains(block, "    if: ${{ !cancelled() && needs.touched.outputs."+only+" }}\n") {
				t.Errorf("the job %s of ci.yml has to run only when %s", id, only)
			}
			continue
		}
		asked++
		if problem := leftOutWrongly(block, answers); problem != "" {
			t.Errorf("the job %s of ci.yml %s", id, problem)
		}
	}
	if asked < 10 {
		t.Errorf("only %d jobs of ci.yml were read, so this guard is not reading the file it thinks it is", asked)
	}
	canary := strings.Replace(jobs["lint"], "!= 'false'", "== 'true'", 1)
	if leftOutWrongly(canary, answers) == "" {
		t.Error("a job skipped when there is no answer was read as fine, so the check above proves nothing")
	}
}

// mainAgain drives why_main_is_tested_again with answers of its own instead of
// GitHub's and git's. Each case changes one thing of a merge that needs no
// second run.
const mainAgain = `
import copy, sys
sys.path.insert(0, sys.argv[1])
import touched

R, AFTER = "o/r", "a" * 40
MARKS = "repos/o/r/actions/artifacts?per_page=100&name=tested-same-on-base"
RUN, JOBS = "repos/o/r/actions/runs/7", "repos/o/r/actions/runs/7/jobs?filter=latest&per_page=100"
GOOD = {
    "tree": "same",
    "base": "base",
    "files": ["README.md"],
    MARKS: {"artifacts": [{"workflow_run": {"id": 6}}, {"workflow_run": {"id": 7}}]},
    RUN: {"id": 7, "event": "pull_request", "path": ".github/workflows/ci.yml", "status": "completed", "head_repository": {"full_name": R}},
    JOBS: {"total_count": 3, "jobs": [
        {"name": "test on ubuntu-latest", "conclusion": "success", "labels": ["ubuntu-latest"]},
        {"name": "test on macos-latest", "conclusion": "cancelled", "labels": ["macos-latest"]},
        {"name": "linters", "conclusion": "skipped", "labels": []}]},
}

def ask(change):
    world = copy.deepcopy(GOOD)
    change(world)
    touched.api = lambda path: world.get(path, {"artifacts": []})
    touched.run = lambda *command: world["tree"] + "\n"
    touched.say = lambda message: None
    return touched.why_main_is_tested_again(R, world["base"], AFTER, world["files"])

def put(where, key, value):
    return lambda w: (w[where] if where else w).__setitem__(key, value)

cases = {
    "the same files": lambda w: None,
    "other files": put(None, "tree", "other"),
    "the same files on another main": put(None, "base", "moved"),
    "modules changed": put(None, "files", ["go.sum"]),
    "a mark of another workflow": put(RUN, "path", ".github/workflows/x.yml"),
    "a mark of a run by hand": put(RUN, "event", "workflow_dispatch"),
    "a fork": put(RUN, "head_repository", {"full_name": "x/r"}),
    "a deleted fork": put(RUN, "head_repository", None),
    "a run that is not finished": put(RUN, "status", "queued"),
    "a red job": lambda w: w[JOBS]["jobs"][2].__setitem__("conclusion", "failure"),
    "a cancelled Linux test": lambda w: w[JOBS]["jobs"][0].__setitem__("conclusion", "cancelled"),
    "more jobs than a page": put(JOBS, "total_count", 101),
}
for name, change in cases.items():
    print("%s\t%s" % (name, ask(change)))

diffs = {
    "import +": '+\t"net/http"\n',
    "import -": '-\tcopied "example.com/library/v2/app"\n',
    "import alone": '+import _ "embed"\n',
    "import and a comment": '+\t"net/http" // for the probe\n',
    "text": '+\tfmt.Println("net/http")\n+\t"a line of a list",\n-// "net"\n',
}
for name, diff in diffs.items():
    touched.run = lambda *command: diff
    print("%s\t%s" % (name, touched.changes_an_import("a", "b")))
print("modules\t%s %s" % (touched.kinds_of(["internal/cli/run.go"], True)["modules"], touched.kinds_of(["internal/cli/run.go"])["modules"]))
`

// TestMainIsTestedAgainUnlessAPullRequestPassedWithTheSameFiles asks about a
// merge that needs no second run, and about the same merge with one thing
// changed, each of which does. The last lines ask which changes of Go code can
// link something new, and so need the jobs that look into the binaries.
func TestMainIsTestedAgainUnlessAPullRequestPassedWithTheSameFiles(t *testing.T) {
	python := pythonForGate(t)
	driver := filepath.Join(t.TempDir(), "driver.py")
	if err := os.WriteFile(driver, []byte(mainAgain), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(python, "-B", driver, filepath.Join(repoRoot(t), ".github", "scripts"))
	var errOut strings.Builder
	cmd.Stderr = &errOut
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("asking touched.py about merges: %v\n%s", err, errOut.String())
	}
	lines := strings.Split(strings.TrimSpace(strings.ReplaceAll(string(out), "\r\n", "\n")), "\n")
	if len(lines) != 18 {
		t.Fatalf("%d questions were answered, and there are 18:\n%s", len(lines), out)
	}
	for _, line := range lines[:12] {
		name, why, _ := strings.Cut(line, "\t")
		if again := why != "None"; again == (name == "the same files") {
			t.Errorf("a merge with %s: main tested again is %v (%s)", name, again, why)
		}
	}
	if got, want := strings.Join(lines[12:], ", "), "import +\tTrue, import -\tTrue, import alone\tTrue, import and a comment\tTrue, text\tFalse, modules\ttrue false"; got != want {
		t.Errorf("changes of imports were read as %q, and they are %q", got, want)
	}
}
