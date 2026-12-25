"""Which guards one part of the race job runs, and whether the weights still hold.

    race_parts.py split NAMES WEIGHTS PART PARTS > mine.txt
    race_parts.py unlisted WEIGHTS LOG
    race_parts.py run --timeout 18m [--processes 3] [--cover] [--race]
                      [--part I --parts N] [--near FOLDERS --budget SECONDS]

split prints the names of NAMES (one per line, as go test -list gives them)
that part PART of PARTS runs. The tests WEIGHTS names are laid out by their
weight, the heaviest first, each into the part that is lightest so far. Every
other test goes where the checksum of its name sends it and counts as the
"unlisted" weight, so adding or removing a light test moves no other test, and
the heavy ones are laid over the light ones rather than beside them.

unlisted reads the log of a part (go test -v) and fails when a test WEIGHTS
does not name took UNLISTED_CEILING seconds or more. Such a test is laid out as
if it were light, and the parts stop being even without anything saying so.

run is what the jobs of ci.yml call. It compiles the guards once, lays them out
the same way and runs them in several processes at a time on one machine: a
runner has four processors, and one process of the guards kept it 35 to 42%
busy (2026-12-23), so two machines did what one can. It fails when a test
fails, when a test it handed out never started, and when there was none to run.
A panic ends a process early, and the tests it kept from starting run in another.
With --near it runs only the guards that use the folders named, the lightest
first, as many as the budget holds. The weekly run takes all of them.

They fail closed, with a sentence that names what to change: a weight for a
test the binary does not list (renamed or removed), a line that is not a
weight, a name given twice, no "unlisted" line, or a part outside the parts.
"""

import argparse
import concurrent.futures
import math
import os
import pathlib
import re
import subprocess
import sys
import threading
import time
import zlib

PACKAGE = "internal/guard"
MODULE = "github.com/donislawdev/TestingFilesGenerator"
WEIGHTS = ".github/race-weights"

# Everything run writes goes here, and git ignores it: the guards read every
# file git could commit, and their own logs carry paths of the machine.
WORK = pathlib.Path("guard-parts")

PRINTING = threading.Lock()

# How many processes one share may take when a panic keeps ending them. A share
# with a panic in it after this many has more wrong with it than one run tells.
PROCESSES_PER_SHARE = 4

# The weights list every test that took 10 s or more on the slowest processor
# measured, so an unlisted test is under 10 s there, and no test measured took
# more than 2.7 times as long on one processor as on another. Six times the
# listing threshold is a test that is new or has grown, not one the machine
# made slow.
UNLISTED_CEILING = 60.0

# A duration as go test writes it. A looser one let "1.2.3s" through to float(),
# which ended the script with a traceback instead of passing the line by.
TOP = re.compile(r"^--- (?:PASS|FAIL|SKIP): (\S+) \(([0-9]+(?:\.[0-9]+)?)s\)$")

STARTED = re.compile(r"^=== RUN {3}([^/\s]+)\s*$", re.MULTILINE)
FAILED = re.compile(r"^--- FAIL: (\S+)", re.MULTILINE)
TIMED_OUT = re.compile(r"^panic: test timed out after ", re.MULTILINE)
DECLARED = re.compile(r"^func ((?:Test|Fuzz|Example)\w*)\(", re.MULTILINE)
FUNCTION = re.compile(r"^(?=func )", re.MULTILINE)
CALLED = re.compile(r"\b([A-Za-z_]\w*)\(")


def refuse(message):
    print(message, file=sys.stderr)
    sys.exit(1)


def read_lines(path, what):
    try:
        with open(path, encoding="utf-8") as f:
            return f.read().splitlines()
    except UnicodeDecodeError:
        refuse("the %s %s is not UTF-8 text, so it is not one this job wrote." % (what, path))
    except OSError as err:
        refuse("cannot read the %s %s: %s." % (what, path, err.strerror or err))


def read_weights(path):
    unlisted = None
    weights = {}
    for number, line in enumerate(read_lines(path, "weights"), 1):
        text = line.strip()
        if not text or text.startswith("#"):
            continue
        fields = text.split()
        where = "%s line %d (%s)" % (path, number, text)
        if len(fields) != 2:
            refuse("%s is not a weight. Each line is seconds and a test name, or \"unlisted\" and seconds." % where)
        if fields[0] == "unlisted":
            if unlisted is not None:
                refuse("%s gives the unlisted weight a second time." % where)
            unlisted = seconds(fields[1], where)
            continue
        took, name = seconds(fields[0], where), fields[1]
        if name in weights:
            refuse("%s names %s a second time. Keep one line for it." % (where, name))
        weights[name] = took
    if unlisted is None:
        refuse("%s has no \"unlisted\" line, so the tests it does not name weigh nothing. "
               "Add one with the mean time of those tests." % path)
    return unlisted, weights


def seconds(text, where):
    try:
        value = float(text)
    except ValueError:
        value = math.nan
    if not math.isfinite(value) or value < 0:
        refuse("%s gives %s, and a weight is a number of seconds, nought or more." % (where, text))
    return value


def lay_out(names, unlisted, weights, parts):
    """Return the part of every name and the weight each part carries."""
    gone = [name for name in weights if name not in names]
    if gone:
        refuse("the weights name %s, which the test binary does not list - a test renamed or removed. "
               "Take the line out of the weights, or give it the test's new name." % ", ".join(sorted(gone)))
    part_of = {}
    load = [0.0] * parts
    for name in names:
        if name not in weights:
            part = zlib.crc32(name.encode("utf-8")) % parts
            part_of[name] = part
            load[part] += unlisted
    for name in sorted(weights, key=lambda n: (-weights[n], n)):
        part = min(range(parts), key=lambda p: (load[p], p))
        part_of[name] = part
        load[part] += weights[name]
    return part_of, load


def split(names_path, weights_path, part_text, parts_text):
    try:
        part, parts = int(part_text), int(parts_text)
    except ValueError:
        refuse("the part and the number of parts are whole numbers, and these are %s and %s." % (part_text, parts_text))
    if parts < 1 or not 0 <= part < parts:
        refuse("part %d of %d does not exist. Parts count from nought and stay below their number." % (part, parts))
    names = list(dict.fromkeys(n.strip() for n in read_lines(names_path, "test list") if n.strip()))
    unlisted, weights = read_weights(weights_path)
    part_of, load = lay_out(set(names), unlisted, weights, parts)
    mine = [name for name in names if part_of[name] == part]
    for name in mine:
        print(name)
    print("part %d of %d runs %d of %d tests, about %.0f s by the weights (the parts: %s s)" % (
          part, parts, len(mine), len(names), load[part], ", ".join("%.0f" % l for l in load)), file=sys.stderr)


def check_unlisted(weights_path, log_path):
    _, weights = read_weights(weights_path)
    long = []
    for line in read_lines(log_path, "log"):
        found = TOP.match(line)
        if found and found.group(1) not in weights and float(found.group(2)) >= UNLISTED_CEILING:
            long.append((found.group(1), float(found.group(2))))
    if long:
        lines = "\n".join("  %.1f %s" % (took, name) for name, took in long)
        refuse("these tests took %.0f s or more and the weights do not name them, so the parts are laid out "
               "as if they were light:\n%s\nAdd each line above to %s." % (UNLISTED_CEILING, lines, weights_path))


def functions(texts):
    """Every function of the guards that is not a method, with its text."""
    out = {}
    for text in texts:
        for piece in FUNCTION.split(text)[1:]:
            name = re.match(r"func (\w+)\(", piece)
            if name:
                out[name[1]] = out.get(name[1], "") + piece
    return out


def guards_using(folder, texts):
    """The tests that use a package: the ones of a file that imports it, and
    the ones of other files that reach it through a helper, however many calls
    away. Returned apart, because the first are surer to be about it."""
    imported = re.compile(r'^\s*(?:import\s+)?(?:(\w+)\s+)?"%s/%s"' % (re.escape(MODULE), re.escape(folder)), re.MULTILINE)
    direct, reached = set(), set()
    for text in texts:
        at = imported.search(text)
        if at:
            direct.update(DECLARED.findall(text))
            uses = re.compile(r"\b%s\." % (at[1] or folder.rsplit("/", 1)[1]))
            reached.update(name for name, body in functions([text]).items() if uses.search(body))
    calls = {name: set(CALLED.findall(body)) for name, body in functions(texts).items()}
    grew = True
    while grew:
        more = {name for name, called in calls.items() if name not in reached and called & reached}
        reached |= more
        grew = bool(more)
    return direct, {name for name in reached if re.match(r"Test|Fuzz|Example", name)} - direct


def near_tests(names, unlisted, weights, folders, budget):
    """The tests that use one of these packages, as many as fit in budget
    seconds of weight: the ones that import it before the ones that reach it
    through a helper, and the lightest first. A package no guard uses is asked
    about by the folder above it, and cmd/tfg, which nothing can import, by
    them all."""
    texts = [path.read_text(encoding="utf-8") for path in sorted(pathlib.Path(PACKAGE).glob("*_test.go"))]
    direct, further = set(), set()
    for folder in folders:
        found = (set(), set())
        while folder.count("/") and not any(found):
            found = [tests & set(names) for tests in guards_using(folder, texts)]
            folder = folder.rsplit("/", 1)[0]
        direct |= found[0] if any(found) else set(names)
        further |= found[1]
    chosen, spent = [], 0.0
    for name in sorted(direct | further, key=lambda n: (n not in direct, weights.get(n, unlisted), n)):
        cost = weights.get(name, unlisted)
        if spent + cost <= budget or not chosen:
            chosen.append(name)
            spent += cost
    print("near %s: %d of %d tests, the rest wait for the weekly run" % (" ".join(folders), len(chosen), len(direct | further)))
    return chosen


def build(tags, race, cover):
    """Compile the guards once and return the binary and the tests it lists."""
    flags = ["-race"] if race else []
    if cover:
        # set counts nothing but whether a line ran, which is all the percentage
        # needs, and it costs a third of atomic. Go takes only atomic beside
        # -race, and refuses to build with anything else.
        flags += ["-covermode=" + ("atomic" if race else "set"), "-coverpkg=./internal/...,./cmd/..."]
    exe = WORK.resolve() / ("guard.test.exe" if os.name == "nt" else "guard.test")
    subprocess.run(["go", "test", "-c", "-tags", tags, *flags, "-o", str(exe), "./" + PACKAGE + "/"], check=True)
    listed = subprocess.run([str(exe), "-test.list", ".*"], cwd=PACKAGE, check=True, capture_output=True, text=True, encoding="utf-8")
    names = [line for line in listed.stdout.split() if re.match(r"(Test|Fuzz|Example)", line)]
    if not names:
        refuse("the test binary listed no test. What it printed: " + listed.stdout)
    return exe, names


def run_process(exe, name, mine, timeout, cover):
    """Run these tests in one process. Returns what it printed and its exit
    code. name tells its files from those of every other process."""
    listed, log = WORK / ("tests-%s.txt" % name), WORK / ("log-%s.txt" % name)
    listed.write_text("\n".join(mine) + "\n", encoding="utf-8")
    command = [str(exe), "-test.v", "-test.paniconexit0", "-test.timeout", timeout]
    if cover:
        command += ["-test.coverprofile", str((WORK / ("coverage-%s.out" % name)).resolve())]
    with open(log, "wb") as out:
        code = subprocess.run(command, cwd=PACKAGE, stdout=out, stderr=subprocess.STDOUT,
                              env={**os.environ, "TFG_GUARD_PART": str(listed.resolve())}).returncode
    return log.read_text(encoding="utf-8", errors="replace"), code


def run_share(exe, number, mine, timeout, cover):
    """Run these tests in a process of their own. Returns what went wrong.

    A panic ends the process, and the tests after it never start. Another
    process runs those, so one red run names every red test of the share and
    not only the first. The share stays failed whatever they say.
    """
    wrong, left = [], mine
    for attempt in range(PROCESSES_PER_SHARE):
        began = time.monotonic()
        given = left
        text, code = run_process(exe, "%d-%d" % (number, attempt), given, timeout, cover)
        with PRINTING:
            print(text)
            print("share %d: %d tests, %.0f s, exit %d" % (number, len(given), time.monotonic() - began, code), flush=True)
        failed, started = FAILED.findall(text), STARTED.findall(text)
        wrong += ["%s failed" % name for name in failed]
        if code != 0 and not failed:
            wrong.append("share %d exited %d and no test in it says why, see its log above. The last test to start was %s"
                         % (number, code, started[-1] if started else "none"))
        left = [name for name in given if name not in set(started)]
        # A process that ran out of time would take as long again, and one that
        # started nothing would start nothing the next time either.
        if code == 0 or not left or len(left) == len(given) or TIMED_OUT.search(text):
            break
    if left:
        wrong.append("%d tests were given to share %d and never started: %s" % (len(left), number, " ".join(sorted(left)[:20])))
    return wrong


def run_guards(argv):
    """Build the guards once and run them on this machine, several processes at a time."""
    ap = argparse.ArgumentParser(prog="race_parts.py run")
    ap.add_argument("--timeout", required=True, help="how long one process may take, as go test writes it")
    ap.add_argument("--processes", type=int, default=3)
    ap.add_argument("--part", type=int, default=0)
    ap.add_argument("--parts", type=int, default=1)
    ap.add_argument("--race", action="store_true")
    ap.add_argument("--cover", action="store_true")
    ap.add_argument("--near", default="", help="only the guards that use these folders, or all")
    ap.add_argument("--budget", type=float, default=1800, help="seconds of weight --near may take")
    args = ap.parse_args(argv)
    # The tests print names in every script there is, and the console of a
    # Windows runner is not UTF-8, so printing their log would end this one.
    sys.stdout.reconfigure(encoding="utf-8", errors="replace")
    if args.processes < 1 or not 0 <= args.part < args.parts:
        refuse("part %d of %d with %d processes does not exist." % (args.part, args.parts, args.processes))
    WORK.mkdir(exist_ok=True)
    tags = pathlib.Path(".github/build-tags").read_text(encoding="utf-8").strip()
    exe, names = build(tags, args.race, args.cover)
    unlisted, weights = read_weights(WEIGHTS)
    lay_out(set(names), unlisted, weights, 1)
    if args.near:
        names = near_tests(names, unlisted, weights, args.near.split(), args.budget)
        weights = {name: w for name, w in weights.items() if name in names}
    # Three shares to a process, so the process that is done first takes the
    # next one and nothing waits for the slowest third of the tests.
    shares = args.parts * args.processes * 3
    part_of, _ = lay_out(set(names), unlisted, weights, shares)
    mine = {n: [name for name in names if part_of[name] == n] for n in range(args.part, shares, args.parts)}
    mine = {n: tests for n, tests in mine.items() if tests}
    if not mine:
        refuse("part %d of %d was given no test. Use fewer parts." % (args.part, args.parts))
    with concurrent.futures.ThreadPoolExecutor(max_workers=args.processes) as pool:
        wrong = [w for found in pool.map(lambda n: run_share(exe, n, mine[n], args.timeout, args.cover), mine) for w in found]
    print("%d of %d tests ran in %d shares" % (sum(map(len, mine.values())), len(names), len(mine)))
    if wrong:
        refuse("\n".join(wrong))
    if args.race:
        for log in sorted(WORK.glob("log-*.txt")):
            check_unlisted(WEIGHTS, log)


def main():
    args = sys.argv[1:]
    if len(args) == 5 and args[0] == "split":
        split(*args[1:])
    elif len(args) == 3 and args[0] == "unlisted":
        check_unlisted(*args[1:])
    elif args and args[0] == "run":
        run_guards(args[1:])
    else:
        refuse("usage: race_parts.py split NAMES WEIGHTS PART PARTS | race_parts.py unlisted WEIGHTS LOG"
               " | race_parts.py run --timeout 18m ...")


if __name__ == "__main__":
    main()
