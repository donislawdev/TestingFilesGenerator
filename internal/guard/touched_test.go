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
		{"internal/gui/window/labels.go", []string{"go"}},
		{"internal/gui/run_cgo.go", []string{"go", "modules", "race"}},
		{"internal/engine/parallel.go", []string{"go", "formats", "race"}},
		{"internal/mcp/protocol/wire.go", []string{"go", "race"}},
		{"internal/cli/generate.go", []string{"go", "wrappers"}},
		{"internal/oracle/strictchecks/ach.py", []string{"formats"}},
		{"internal/guard/oracle_test.go", []string{"go", "formats"}},
		{"internal/guard/onerun_test.go", []string{"go"}},
		{"go.sum", []string{"go", "modules", "formats"}},
		{"packaging/chocolatey/gui.nuspec", []string{"packages"}},
		{".github/scripts/build_msi.py", []string{"packages"}},
		{"python/testing-files-generator/README.md", []string{"wrappers"}},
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
	for name := range printed {
		if !slices.Contains(answers, name) {
			t.Errorf("touched.py answers %s and ci.yml does not hand it on", name)
		}
	}
	if len(answers) != len(printed) || len(answers) < 5 {
		t.Errorf("ci.yml hands on %v and touched.py answers %d names", answers, len(printed))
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

R, AFTER, HEAD = "o/r", "a" * 40, "b" * 40
GOOD = {
    "tree": "same",
    "files": ["README.md"],
    "repos/o/r/commits/%s/pulls" % AFTER: [{"merged_at": "x", "merge_commit_sha": AFTER, "head": {"sha": HEAD, "repo": {"full_name": R}}}],
    "repos/o/r/compare/base...%s" % HEAD: {"behind_by": 0},
    "repos/o/r/git/commits/%s" % HEAD: {"tree": {"sha": "same"}},
    "repos/o/r/actions/workflows/ci.yml/runs?event=pull_request&head_sha=%s" % HEAD: {"workflow_runs": [
        {"run_number": 1, "id": 6, "status": "completed"}, {"run_number": 2, "id": 7, "status": "completed"}]},
    "repos/o/r/actions/runs/7/jobs?filter=latest&per_page=100": {"total_count": 3, "jobs": [
        {"name": "test on ubuntu-latest", "conclusion": "success", "labels": ["ubuntu-latest"]},
        {"name": "test on macos-latest", "conclusion": "cancelled", "labels": ["macos-latest"]},
        {"name": "linters", "conclusion": "skipped", "labels": []}]},
}
PULLS, COMPARE, TREE, RUNS, JOBS = list(GOOD)[2:]

def ask(change):
    world = copy.deepcopy(GOOD)
    change(world)
    touched.api = world.__getitem__
    touched.run = lambda *command: world["tree"] + "\n"
    touched.say = lambda message: None
    return touched.why_main_is_tested_again(R, "base", AFTER, world["files"])

def put(key, value):
    return lambda w: w.__setitem__(key, value)

cases = {
    "the same files": lambda w: None,
    "other files": put("tree", "other"),
    "modules changed": put("files", ["go.sum"]),
    "modules of a copy changed": put("files", ["third_party/go-gl-gl/go.mod"]),
    "no pull request": put(PULLS, []),
    "a fork": lambda w: w[PULLS][0]["head"]["repo"].__setitem__("full_name", "x/r"),
    "a deleted fork": lambda w: w[PULLS][0]["head"].__setitem__("repo", None),
    "main moved on": put(COMPARE, {"behind_by": 1}),
    "no run": put(RUNS, {"workflow_runs": []}),
    "the newest run is not finished": lambda w: w[RUNS]["workflow_runs"][1].__setitem__("status", "queued"),
    "a red job": lambda w: w[JOBS]["jobs"][2].__setitem__("conclusion", "failure"),
    "a cancelled Linux test": lambda w: w[JOBS]["jobs"][0].__setitem__("conclusion", "cancelled"),
    "more jobs than a page": lambda w: w[JOBS].__setitem__("total_count", 101),
}
for name, change in cases.items():
    print("%s\t%s" % (name, ask(change)))
`

// TestMainIsTestedAgainUnlessAPullRequestPassedWithTheSameFiles asks about a
// merge that needs no second run, and about the same merge with one thing
// changed, each of which does.
func TestMainIsTestedAgainUnlessAPullRequestPassedWithTheSameFiles(t *testing.T) {
	python := pythonForGate(t)
	driver := filepath.Join(t.TempDir(), "driver.py")
	if err := os.WriteFile(driver, []byte(mainAgain), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(python, "-B", driver, filepath.Join(repoRoot(t), ".github", "scripts")).CombinedOutput()
	if err != nil {
		t.Fatalf("asking touched.py about merges: %v\n%s", err, out)
	}
	lines := strings.Split(strings.TrimSpace(strings.ReplaceAll(string(out), "\r\n", "\n")), "\n")
	if len(lines) != 13 {
		t.Fatalf("%d merges were answered, and there are 13:\n%s", len(lines), out)
	}
	for _, line := range lines {
		name, why, _ := strings.Cut(line, "\t")
		if again := why != "None"; again == (name == "the same files") {
			t.Errorf("a merge with %s: main tested again is %v (%s)", name, again, why)
		}
	}
}
