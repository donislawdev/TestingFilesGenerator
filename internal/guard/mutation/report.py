"""Put the parts of a mutation run together and say what they found.

Each job of a run writes its verdicts with mutate.py --json. This reads all of
them and writes one summary, and it is the only place that decides whether
the run as a whole went red.

A part that never answered is a failure, not a smaller run. The job can die on
its time limit, on the machine running out of memory, or on a network fetch
before the first entry, and every one of those leaves no file at all. Counting
only the files that arrived would turn a run that checked half the entries
into one that reads exactly like a whole one.

    python internal/guard/mutation/report.py --dir results --entries 717 --shards 7

A mutation nobody caught, or a part that did not answer, ends it with 1.
"""
import argparse
import collections
import json
import os
import statistics
import sys
from pathlib import Path

# What makes a run red. CAPPED and UNJUDGED are said out loud and are not
# failures: neither is a verdict about the guard.
FAILING = ("HOLE", "BROKEN", "SKIP", "DAMAGED")
NOT_JUDGED = ("CAPPED", "UNJUDGED")


def command_text(text: str) -> str:
    """Text made safe for a workflow command, which ends at the first newline."""
    return text.replace("%", "%25").replace("\r", "%0D").replace("\n", "%0A")


def load(directory: Path) -> list[dict]:
    reports = []
    for path in sorted(directory.rglob("result-*.json")):
        reports.append(json.loads(path.read_text(encoding="utf-8")))
    return reports


def problems_of_part(part: int, report: dict, shards: int) -> list[str]:
    """What is wrong with one part as a run, whatever its verdicts say."""
    found = []
    cut_for = report["shard"][1]
    if shards > 0 and cut_for != shards:
        found.append(f"part {part} was cut for {cut_for} parts, and the plan made {shards}")
    if report["stopped"]:
        found.append(f"part {part} stopped early - {report['stopped']}")
    if not report["canary"]:
        found.append(f"part {part}: the canary failed, so its BROKEN verdicts cannot be trusted")
    judged = len(report["verdicts"])
    if judged != report["entries"] and not report["stopped"]:
        found.append(f"part {part} chose {report['entries']} entries and judged {judged}")
    return found


def problems_of_run(by_part: dict[int, dict], entries: int, shards: int) -> list[str]:
    """What is wrong with the run: a part missing, one too many, or a sum that is off."""
    missing = [i for i in range(shards) if i not in by_part]
    found = [f"part {i} of {shards} did not report - its entries were not run" for i in missing]
    found += [f"a part numbered {i} reported, and the plan made {shards}"
              for i in by_part if not 0 <= i < shards]
    for part, report in sorted(by_part.items()):
        found += problems_of_part(part, report, shards)
    run = sum(r["entries"] for r in by_part.values())
    if not missing and run != entries:
        found.append(f"the parts chose {run} entries between them, and the plan chose {entries}")
    return found


def with_verdict(by_part: dict[int, dict], names: tuple[str, ...]) -> list[dict]:
    """The verdicts of these names over all parts, in the order of the list."""
    return sorted((v for r in by_part.values() for v in r["verdicts"] if v["verdict"] in names),
                  key=lambda v: v["index"])


def counted(by_part: dict[int, dict]) -> list[str]:
    counts = collections.Counter(v["verdict"] for r in by_part.values() for v in r["verdicts"])
    rows = [f"| {name} | {counts[name]} |" for name in ("ok", *FAILING, *NOT_JUDGED) if counts[name]]
    return ["| verdict | entries |", "|---|---|", *rows, ""]


def timing(by_part: dict[int, dict]) -> list[str]:
    seconds = [v["seconds"] for r in by_part.values() for v in r["verdicts"] if v["seconds"] > 0]
    walls = [r["wall"] for r in by_part.values() if r["wall"] > 0]
    if not seconds or not walls:
        return []
    return [f"Longest part {max(walls) / 60:.1f} min. Per entry median "
            f"{statistics.median(seconds):.2f} s, longest {max(seconds):.2f} s, "
            f"{max(r['workers'] for r in by_part.values())} worker(s) per part."]


def summary(by_part: dict[int, dict], problems: list[str], entries: int, shards: int) -> str:
    """The page a person reads."""
    failing = with_verdict(by_part, FAILING)
    aside = with_verdict(by_part, NOT_JUDGED)
    judged = sum(len(r["verdicts"]) for r in by_part.values())
    lines = ["## Mutation run", "",
             f"{entries} entries planned in {shards} part(s), {judged} judged.", "",
             *counted(by_part)]
    if problems:
        lines += ["### The run itself", *(f"- {p}" for p in problems), ""]
    if failing:
        lines += ["### Not caught",
                  *(f"- **{v['verdict']}** {v['label']} - `{v['guard']}` in `{v['file']}`"
                    + (f" ({v['detail']})" if v["detail"] else "") for v in failing), ""]
    if aside:
        lines += [f"<details><summary>Not judged here ({len(aside)})</summary>", "",
                  *(f"- {v['verdict']} {v['label']} - {v['detail']}" for v in aside),
                  "", "</details>", ""]
    lines += timing(by_part)
    if not failing and not problems:
        lines += ["", "Every judged mutation was caught."]
    return "\n".join(lines) + "\n"


def judge(reports: list[dict], entries: int, shards: int) -> tuple[int, list[str], str]:
    """How the run ends, the lines GitHub shows as errors, and the summary."""
    by_part = {r["shard"][0]: r for r in reports}
    problems = problems_of_run(by_part, entries, shards)
    failing = with_verdict(by_part, FAILING)
    errors = [f"::error title=mutation {v['verdict']}::"
              + command_text(f"{v['label']} - {v['guard']} in {v['file']}") for v in failing]
    errors += ["::error title=mutation run::" + command_text(p) for p in problems]
    return (1 if errors else 0), errors, summary(by_part, problems, entries, shards)


def canary() -> list[str]:
    """What is wrong with the judging, asked of runs whose answer is known.

    Asked before every report. This is the one place that turns a run red, so
    a fault in it would make every run after it green and nothing would say so.
    """
    def part(verdict: str, number: int = 0, of: int = 1) -> dict:
        said = {"index": number, "label": "a break", "file": "a.go", "guard": "TestA",
                "verdict": verdict, "detail": "", "seconds": 1.0}
        return {"shard": [number, of], "entries": 1, "verdicts": [said], "stopped": "",
                "canary": True, "wall": 1.0, "workers": 1}

    cases = [("a caught mutation", [part("ok")], 1, 1, 0),
             ("a part that did not report", [part("ok", 0, 2)], 2, 2, 1),
             ("no part at all", [], 1, 1, 1),
             ("a part that judged less than it chose", [{**part("ok"), "entries": 2}], 2, 1, 1),
             ("a part that stopped early", [{**part("ok"), "stopped": "out of time"}], 1, 1, 1)]
    cases += [(f"a mutation that came back {v}", [part(v)], 1, 1, 1)
              for v in ("HOLE", "BROKEN", "SKIP", "DAMAGED")]
    cases += [(f"a mutation that came back {v}", [part(v)], 1, 1, 0)
              for v in ("CAPPED", "UNJUDGED")]
    faults = []
    for what, reports, entries, shards, want in cases:
        code, errors, _ = judge(reports, entries, shards)
        if code != want or bool(errors) != bool(want):
            faults.append(f"{what} ended with {code} and {len(errors)} error(s), and {want} was due")
    return faults


def main() -> int:
    ask = argparse.ArgumentParser(description="Put the parts of a mutation run together.")
    ask.add_argument("--dir", type=Path, required=True, help="where the parts' JSON files are")
    ask.add_argument("--entries", type=int, required=True, help="how many entries the plan chose")
    ask.add_argument("--shards", type=int, required=True, help="how many parts the plan made")
    ask.add_argument("--summary", type=Path, default=os.environ.get("GITHUB_STEP_SUMMARY"),
                     help="where to write the summary (default: the step summary)")
    args = ask.parse_args()

    faults = canary()
    for fault in faults:
        print("::error title=mutation report::" + command_text(fault))
    if faults:
        return 1

    reports = load(args.dir) if args.dir.is_dir() else []
    code, errors, text = judge(reports, args.entries, args.shards)
    for error in errors:
        print(error)
    if args.summary:
        with open(args.summary, "a", encoding="utf-8") as out:
            out.write(text)
    else:
        print(text)
    return code


if __name__ == "__main__":
    sys.exit(main())
