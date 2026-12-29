"""Which jobs of ci.yml a change needs, and whether main has to be tested again.

    touched.py event          reads EVENT, REPO, BEFORE and AFTER from the environment
    touched.py files LIST     answers for the changed files LIST names, one to a line

Prints NAME=VALUE lines for $GITHUB_OUTPUT on standard output, and why on
standard error. A job asks for the kind of file it is about and runs unless the
answer is "false":

    go         Go source or what decides how it is compiled
    modules    a dependency, an import, or what the binaries are built from
    formats    the engine and the formats, read back by reference tools
    packages   the Chocolatey packages and the Windows installer
    wrappers   the npm and Python packages, and what they run
    race       a file that may hold concurrent code, or how the race job runs
    near       the folders of those files, whose guards the race job picks
    macos      something only macOS runs
    weekly     the weekly run, or one started by hand: everything, everywhere
    tests      "false" only on main, for files a pull request already passed with

A pull request also gets a mark, the name of the tree it tests and of the main
it is merged into. ci.yml keeps it as the name of an artifact, and main looks
for the mark of its own tree there.

Why it exists. One run used to take 35 jobs and three hours of machines, and
one account has 20 jobs at a time for all of its repositories (2026-12-23). The
weekly run asks every job about everything, so a kind left out here is a week
late at the most.

Anything unclear answers "true": no earlier commit to compare with, an event it
does not know, an API that does not answer. A script that fails prints nothing,
and a job that finds no answer runs too.
"""

import json
import os
import re
import subprocess
import sys

import site_gate

# Every file that may start something beside itself. internal/guard/concurrency_test.go
# holds the reasons, and a guard there asks this script about each of them.
CONCURRENT = """
cmd/tfg/main.go
internal/audit/parallel.go
internal/core/registry.go
internal/engine/parallel.go
internal/format/htmlfile/indent.go
internal/format/htmlfile/markup.go
internal/format/nametype.go
internal/format/pdf/compress.go
internal/format/pdf/image.go
internal/format/pdf/scanband.go
internal/format/placeholder/glyphs/glyphs.go
internal/format/registry.go
internal/format/targz/framing.go
internal/format/video/ahead.go
internal/front/jobs/latest.go
internal/front/jobs/queue.go
internal/gui/chooser/dialog_windows.go
internal/gui/chooser/inspect_windows.go
internal/gui/chooser/portal_linux.go
internal/gui/choosing.go
internal/gui/host/desk.go
internal/gui/host/host.go
internal/gui/host/look.go
internal/gui/kit/surface.go
internal/gui/run_cgo.go
internal/gui/screens/app.go
internal/gui/screens/gallery.go
internal/gui/window/closing.go
internal/gui/window/copycommand.go
internal/gui/window/dropping.go
internal/gui/window/prefassistantssetup.go
internal/gui/window/prefassistantswrite.go
internal/gui/window/recipeopen.go
internal/gui/window/run.go
internal/gui/window/tidy.go
internal/gui/window/tools.go
internal/gui/window/work.go
internal/mcp/jobs.go
internal/mcp/plan.go
internal/mcp/protocol/calls.go
internal/mcp/protocol/log.go
internal/mcp/protocol/server.go
internal/mcp/protocol/wire.go
internal/mcp/session.go
internal/mcp/tidy.go
internal/tool/photofit/room.go
internal/tool/photofit/work.go
""".split()

# What decides how CI itself runs: a change here asks every job.
MACHINERY = re.compile(
    r"^\.github/(workflows/ci\.yml|build-tags|scripts/(touched|race_parts|site_gate)\.py)$"
    r"|^internal/guard/guardpart_test\.go$")

# What the race detector is asked about beside a file that may be concurrent:
# another toolchain or dependency, and the weights its guards are picked by.
RACE_TOO = re.compile(r"^go\.mod$|^third_party/|^\.github/race-weights$")

KINDS = {
    "go": re.compile(r"\.go$|^go\.(mod|sum)$|^third_party/|^\.golangci\.yml$|^staticcheck\.conf$"),
    "modules": re.compile(
        r"^go\.(mod|sum)$|^third_party/|^cmd/tfg-gui/|^internal/legal/|^internal/gui/[^/]+\.go$"
        r"|^\.github/(gui-ldflags|build-gcflags|scripts/sbom_gate\.py)$|^internal/guard/noimport_test\.go$"),
    "formats": re.compile(
        r"^go\.(mod|sum)$|^\.github/requirements-oracle|^internal/"
        r"(?!(assistants|cli|commandline|guard|gui|legal|mcp|shellquote|site|version)/)"),
    "packages": re.compile(r"^packaging/|^\.github/scripts/build_(packages|msi)\.py$"),
    "wrappers": re.compile(
        r"^(python|npm|examples)/|^server\.json$|^testdata/wrappers/|^\.github/requirements-pypi|^cmd/tfg/"
        r"|^internal/(cli|commandline|manifest|recipe|fromrecipe)/"),
    # The guards about macOS read scripts and run anywhere. Only the ones built
    # for it need the machine.
    "macos": re.compile(r"(?:^(?!internal/guard/).*(?:darwin|macos|make_app_bundle))|(?:_darwin(?:_test)?\.go$)", re.IGNORECASE),
}

# A line of Go that is an import and nothing else but a comment, taken out or
# put in. It can link a package the binaries did not carry with go.mod left as
# it was.
IMPORT = re.compile(r'^[+-]\s*(?:import\s+)?(?:[\w.]+\s+)?"[\w./~-]+"\s*(?:/[/*].*)?$', re.MULTILINE)

# The caches of the Go jobs are keyed by these. Main has to run once after a
# change to one, or no later pull request finds a cache to start from.
CACHE_KEYS = re.compile(r"(^|/)go\.(mod|sum)$")

EVERYTHING = {**{kind: "true" for kind in KINDS}, "race": "true", "near": "all", "weekly": "true", "tests": "true"}


def say(message):
    print(message, file=sys.stderr)


def reads_with_a_reference_tool(path):
    """A guard file whose tests the job of the reference tools runs."""
    if not re.match(r"internal/guard/[^/]+\.go$", path):
        return False
    try:
        with open(path, encoding="utf-8") as f:
            return "ReferenceTool" in f.read()
    except OSError:
        return False


def files_about(kind, files):
    return sorted(f for f in files if KINDS[kind].search(f) or (kind == "formats" and reads_with_a_reference_tool(f)))


def near_which(files, machinery):
    """The folders whose guards the race detector runs, or all of them."""
    near = sorted({f.rsplit("/", 1)[0] for f in files if f in CONCURRENT})
    if not near and (machinery or any(RACE_TOO.search(f) for f in files)):
        return ["all"]
    return near


def kinds_of(files, imports=False):
    """What the jobs are told about a change of these files. imports says that
    an import changed in one of them."""
    machinery = sorted(f for f in files if MACHINERY.search(f))
    answer = {}
    for kind in KINDS:
        hits = files_about(kind, files) or (machinery if kind != "macos" else [])
        if kind == "modules" and imports:
            hits = hits or ["an import"]
        answer[kind] = "true" if hits else "false"
        say("%-9s %s" % (kind, "%d files, %s first" % (len(hits), hits[0]) if hits else "nothing"))
    near = near_which(files, machinery)
    answer["race"] = "true" if near else "false"
    answer["near"] = " ".join(near)
    say("race      %s" % (answer["near"] or "nothing"))
    answer["weekly"], answer["tests"] = "false", "true"
    return answer


def run(*command):
    return subprocess.run(command, capture_output=True, text=True, encoding="utf-8", check=True).stdout


def api(path):
    return json.loads(run("gh", "api", path))


def changed_between(before, after):
    """The files that differ, or None when there is nothing to compare with."""
    if not before or not before.strip("0"):
        return None
    try:
        return [f for f in run("git", "diff", "--name-only", "--no-renames", "-z", before, after).split("\0") if f]
    except subprocess.CalledProcessError as err:
        say("cannot compare %s with %s: %s" % (before, after, err.stderr.strip()))
        return None


def changes_an_import(before, after):
    return bool(IMPORT.search(run("git", "diff", "-U0", "--no-renames", before, after, "--", "*.go", ":!*_test.go", ":!third_party")))


def mark_of(tree_of, base):
    """The name of what a run tests: the files, and the main they were compared
    with to say which jobs they need."""
    return "tested-%s-on-%s" % (run("git", "rev-parse", tree_of + "^{tree}").strip(), base)


def why_main_is_tested_again(repo, before, after, files):
    """The reason main has to run its tests, or None when a pull request already
    passed with the very same files on the very same main.

    The mark is made by the run itself, of the merge it checked out. A commit
    of a pull request would not do: the same one is tested again after its base
    changes, and those are other files."""
    if any(CACHE_KEYS.search(f) for f in files):
        return "a change of modules needs its caches made on main"
    marks = api("repos/%s/actions/artifacts?per_page=100&name=%s" % (repo, mark_of(after, before)))["artifacts"]
    if not marks:
        return "no pull request was tested with these files on this main"
    tested = api("repos/%s/actions/runs/%d" % (repo, max(m["workflow_run"]["id"] for m in marks)))
    if tested["event"] != "pull_request" or tested["path"] != ".github/workflows/ci.yml":
        return "the mark was not left by the CI of a pull request"
    if (tested["head_repository"] or {}).get("full_name") != repo:
        return "the pull request came from another repository"
    if tested["status"] != "completed":
        return "the run of the pull request is not finished"
    page = api("repos/%s/actions/runs/%d/jobs?filter=latest&per_page=100" % (repo, tested["id"]))
    if page["total_count"] > len(page["jobs"]):
        return "the run has more jobs than one page lists"
    jobs = [(job["name"], job["conclusion"] or "none", ",".join(job["labels"])) for job in page["jobs"]]
    return "; ".join(site_gate.judge(jobs, after, after, say)) or None


def answer_for_event():
    event, repo = os.environ["EVENT"], os.environ["REPO"]
    before, after = os.environ["BEFORE"], os.environ["AFTER"]
    if event not in ("pull_request", "push"):
        say("%s: everything runs" % event)
        return EVERYTHING
    if event == "pull_request":
        # The commit under test is the merge, and its first parent is the main
        # it was made on. The base the event names can be an older one.
        before = run("git", "rev-parse", after + "^1").strip()
    files = changed_between(before, after)
    if files is None:
        say("no earlier commit to compare with, so everything counts as changed")
        return {**EVERYTHING, "weekly": "false"}
    answer = kinds_of(files, changes_an_import(before, after))
    if event == "pull_request":
        return {**answer, "mark": mark_of(after, before)}
    try:
        why = why_main_is_tested_again(repo, before, after, files)
    except (subprocess.CalledProcessError, KeyError, ValueError) as err:
        why = "GitHub did not say how the pull request went: %s" % err
    if why is None:
        say("a pull request passed with these very files, so nothing runs again")
        return {**{name: "false" for name in answer}, "near": ""}
    say("main is tested: " + why)
    return answer


def main():
    args = sys.argv[1:]
    if args == ["event"]:
        answer = answer_for_event()
    elif len(args) == 2 and args[0] == "files":
        with open(args[1], encoding="utf-8") as f:
            answer = kinds_of([line.strip() for line in f if line.strip()])
    else:
        sys.exit("usage: touched.py event | touched.py files LIST")
    for name, value in answer.items():
        print("%s=%s" % (name, value))


if __name__ == "__main__":
    main()
