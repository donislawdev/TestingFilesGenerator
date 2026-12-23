"""Which jobs of ci.yml a change needs, and whether main has to be tested again.

    touched.py event          reads EVENT, REPO, BEFORE and AFTER from the environment
    touched.py files LIST     answers for the changed files LIST names, one to a line

Prints NAME=VALUE lines for $GITHUB_OUTPUT on standard output, and why on
standard error. A job asks for the kind of file it is about and runs unless the
answer is "false":

    go         Go source or what decides how it is compiled
    modules    a dependency, or what the binaries are built from
    formats    the engine and the formats, read back by reference tools
    packages   the Chocolatey packages and the Windows installer
    wrappers   the npm and Python packages, and what they run
    race       a file that may hold concurrent code, or how the race job runs
    near       the folders of those files, whose guards the race job picks
    macos      something only macOS runs
    weekly     the weekly run, or one started by hand: everything, everywhere
    tests      "false" only on main, for files a pull request already passed with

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
internal/format/nametype.go
internal/format/pdf/compress.go
internal/format/pdf/image.go
internal/format/pdf/scanband.go
internal/format/registry.go
internal/format/video/ahead.go
internal/gui/chooser/dialog_windows.go
internal/gui/chooser/inspect_windows.go
internal/gui/chooser/portal_linux.go
internal/gui/choosing.go
internal/gui/run_cgo.go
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
""".split()

# What decides how CI itself runs: a change here asks every job.
MACHINERY = re.compile(
    r"^\.github/(workflows/ci\.yml|build-tags|race-weights|scripts/(touched|race_parts|site_gate)\.py)$"
    r"|^internal/guard/guardpart_test\.go$")

KINDS = {
    "go": re.compile(r"\.go$|^go\.(mod|sum)$|^third_party/|^\.golangci\.yml$"),
    "modules": re.compile(
        r"^go\.(mod|sum)$|^third_party/|^cmd/tfg-gui/|^internal/legal/|^internal/gui/[^/]+\.go$"
        r"|^\.github/(gui-ldflags|scripts/sbom_gate\.py)$|^internal/guard/noimport_test\.go$"),
    "formats": re.compile(
        r"^go\.(mod|sum)$|^\.github/requirements-oracle|^internal/"
        r"(?!(assistants|cli|commandline|guard|gui|legal|mcp|shellquote|site|version)/)"),
    "packages": re.compile(r"^packaging/|^\.github/scripts/build_(packages|msi)\.py$"),
    "wrappers": re.compile(
        r"^(python|npm|examples)/|^testdata/wrappers/|^\.github/requirements-pypi|^cmd/tfg/"
        r"|^internal/(cli|commandline|manifest|recipe|fromrecipe)/"),
    "macos": re.compile(r"darwin|macos|make_app_bundle", re.IGNORECASE),
}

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


def kinds_of(files):
    """What the jobs are told about a change of these files."""
    machinery = sorted(f for f in files if MACHINERY.search(f))
    answer = {}
    for kind, pattern in KINDS.items():
        hits = sorted(f for f in files if pattern.search(f) or (kind == "formats" and reads_with_a_reference_tool(f)))
        if machinery and kind != "macos":
            hits = hits or machinery
        answer[kind] = "true" if hits else "false"
        say("%-9s %s" % (kind, "%d files, %s first" % (len(hits), hits[0]) if hits else "nothing"))
    near = sorted({f.rsplit("/", 1)[0] for f in files if f in CONCURRENT})
    answer["race"] = "true" if near or machinery else "false"
    answer["near"] = " ".join(near) or ("all" if machinery else "")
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


def why_main_is_tested_again(repo, before, after, files):
    """The reason main has to run its tests, or None when a pull request already
    passed with the very same files.

    The pull request's run is the one its head commit had, and it tested that
    head merged into main. The two trees are the same when the head already held
    everything main did, so that is asked as well as the trees themselves."""
    if any(CACHE_KEYS.search(f) for f in files):
        return "a change of modules needs its caches made on main"
    merged = [p for p in api("repos/%s/commits/%s/pulls" % (repo, after))
              if p.get("merged_at") and p.get("merge_commit_sha") == after]
    if len(merged) != 1:
        return "%d pull requests were merged as this commit, and one is needed" % len(merged)
    head = merged[0]["head"]
    if not head.get("repo") or head["repo"]["full_name"] != repo:
        return "the pull request came from another repository"
    if api("repos/%s/compare/%s...%s" % (repo, before, head["sha"]))["behind_by"] != 0:
        return "main had moved past the pull request"
    if api("repos/%s/git/commits/%s" % (repo, head["sha"]))["tree"]["sha"] != run("git", "rev-parse", after + "^{tree}").strip():
        return "the files are not the ones the pull request had"
    runs = api("repos/%s/actions/workflows/ci.yml/runs?event=pull_request&head_sha=%s" % (repo, head["sha"]))["workflow_runs"]
    if not runs:
        return "the pull request has no run of CI"
    newest = max(runs, key=lambda r: r["run_number"])
    if newest["status"] != "completed":
        return "the run of the pull request is not finished"
    jobs = []
    page = api("repos/%s/actions/runs/%d/jobs?filter=latest&per_page=100" % (repo, newest["id"]))
    if page["total_count"] > len(page["jobs"]):
        return "the run has more jobs than one page lists"
    for job in page["jobs"]:
        jobs.append((job["name"], job["conclusion"] or "none", ",".join(job["labels"])))
    reasons = site_gate.judge(jobs, after, after, say)
    return "; ".join(reasons) or None


def answer_for_event():
    event, repo = os.environ["EVENT"], os.environ["REPO"]
    before, after = os.environ["BEFORE"], os.environ["AFTER"]
    if event not in ("pull_request", "push"):
        say("%s: everything runs" % event)
        return EVERYTHING
    files = changed_between(before, after)
    if files is None:
        say("no earlier commit to compare with, so everything counts as changed")
        return {**EVERYTHING, "weekly": "false"}
    answer = kinds_of(files)
    if event == "push":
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
