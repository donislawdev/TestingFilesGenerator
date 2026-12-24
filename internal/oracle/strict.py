"""Structural checks written against the format specifications.

These exist because the real readers are tolerant on purpose. Measured:
ffprobe ignores a wrong size in the RIFF header, Pillow does not verify the
checksum of an ancillary PNG chunk, and a PDF reader rebuilds a cross
reference table whose offset is off by one. All three are genuine defects that
a tolerant reader hides.

So this is a second layer: an independent implementation, in another language,
written to the specification rather than to what a viewer will put up with. It
complements the tolerant readers rather than replacing them - a file has to
pass both.

The checks themselves are in strictchecks beside this file, a module to a
family of formats. What stands here is which format has which check, and the
two ways of asking.

Usage: python strict.py <format> <path> [key=value ...]
Prints "OK <detail>" or "FAIL <reason>".

Or: python strict.py --batch
Reads one JSON request per line, {"format": ..., "path": ..., "settings":
{...}}, and writes one JSON answer per line, {"path": ..., "verdict": ...,
"reason": ...}, in the order asked. The verdict is OK, FAIL, CRASH (the check
stopped on an exception instead of giving a verdict) or ERROR (a request
this script cannot act on).
"""

import os
import sys

# Said rather than left to the interpreter, which puts the folder of a script
# on the path only when the script is the thing being run - and this one is
# also loaded by path from a program that stands elsewhere.
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))

from strictchecks.archives import check_targz, check_zip  # noqa: E402
from strictchecks.bank import check_mt940  # noqa: E402
from strictchecks.bodies import check_json_base64, check_multipart  # noqa: E402
from strictchecks.cards import check_ics, check_vcf  # noqa: E402
from strictchecks.carried import PICTURES  # noqa: E402
from strictchecks.dicom import check_dicom  # noqa: E402
from strictchecks.entries import check_env, check_fastq, check_ini, check_srt  # noqa: E402
from strictchecks.film import check_mp4, check_wav, check_webm  # noqa: E402
from strictchecks.geojson import check_geojson  # noqa: E402
from strictchecks.mail import check_eml  # noqa: E402
from strictchecks.markup import check_xml  # noqa: E402
from strictchecks.ach import check_nacha  # noqa: E402
from strictchecks.orders import check_elixir0  # noqa: E402
from strictchecks.office import check_docx, check_pptx, check_xlsx  # noqa: E402
from strictchecks.otlp import check_otlp  # noqa: E402
from strictchecks.page import check_html  # noqa: E402
from strictchecks.parquet import check_parquet  # noqa: E402
from strictchecks.pdf import check_pdf  # noqa: E402
from strictchecks.records import check_json, check_toml, check_yaml  # noqa: E402
from strictchecks.rtf import check_rtf  # noqa: E402
from strictchecks.scripts import check_ps1  # noqa: E402
from strictchecks.tables import check_csv, check_log  # noqa: E402
from strictchecks.text import check_md, check_txt  # noqa: E402
from strictchecks.verdict import Verdict  # noqa: E402

CHECKS = {**PICTURES, "wav": check_wav, "webm": check_webm, "mp4": check_mp4, "pdf": check_pdf,
          "zip": check_zip, "targz": check_targz, "docx": check_docx, "xlsx": check_xlsx, "pptx": check_pptx,
          "log": check_log, "csv": check_csv, "json": check_json, "yaml": check_yaml, "toml": check_toml,
          "xml": check_xml, "html": check_html, "txt": check_txt, "md": check_md, "geojson": check_geojson,
          "eml": check_eml, "rtf": check_rtf, "otlp": check_otlp, "multipart": check_multipart,
          "json-base64": check_json_base64, "env": check_env, "ini": check_ini, "srt": check_srt, "ics": check_ics,
          "vcf": check_vcf, "fastq": check_fastq, "mt940": check_mt940, "elixir0": check_elixir0,
          "nacha": check_nacha, "parquet": check_parquet, "ps1": check_ps1, "dicom": check_dicom}


# Checks that take the shape of the file as well as its bytes. Everything else
# is handed the bytes alone, so adding a setting to one check cannot change how
# any other one is called.
TAKES_SETTINGS = {"csv", "txt", "md", "json", "xml", "html", "geojson", "eml", "rtf", "otlp", "multipart", "json-base64",
                  "env", "ini", "srt", "ics", "vcf", "fastq", "mt940",
                  "elixir0", "nacha", "parquet", "ps1", "dicom"}


def run_check(kind, body, settings):
    """Runs one check. It ends by raising its Verdict, or by an exception."""
    if kind in TAKES_SETTINGS:
        CHECKS[kind](body, settings)
    else:
        CHECKS[kind](body)


def judge(kind, body, settings):
    """One file judged: ("OK" | "FAIL" | "CRASH", what was said).

    CRASH is the check stopping on an exception instead of giving a verdict.
    It is kept apart from FAIL on purpose. A guard asking whether a damaged
    file is refused must not count the checker falling over as a refusal.
    """
    try:
        run_check(kind, body, settings)
    except Verdict as said:
        return said.word, said.reason
    except Exception as exc:  # noqa: BLE001 - every exception here is a fault in a check, named below
        return "CRASH", f"{type(exc).__name__}: {str(exc)[:200]}"
    return "CRASH", "the check returned without a verdict"


def batch_answer(line):
    """The answer to one --batch request line, as a dict."""
    import json

    try:
        ask = json.loads(line)
        kind, path = ask["format"], ask["path"]
        settings = ask.get("settings") or {}
        if not isinstance(kind, str) or not isinstance(path, str):
            # open() takes a number as a descriptor, which is not a file asked for.
            raise TypeError("format and path have to be strings")
    except (ValueError, KeyError, TypeError, AttributeError, RecursionError) as exc:
        # RecursionError is JSON nested deeper than the decoder goes. One bad
        # line is one ERROR, and the requests after it are still answered.
        return {"path": "", "verdict": "ERROR", "reason": f"the request {line[:80]!r} is not readable: {exc}"}
    answer = {"path": path, "verdict": "ERROR"}
    if kind not in CHECKS:
        answer["reason"] = f"there is no check for {kind!r}"
    elif not isinstance(settings, dict) or not all(isinstance(v, str) for v in settings.values()):
        answer["reason"] = "settings have to be an object of strings"
    elif settings and kind not in TAKES_SETTINGS:
        answer["reason"] = f"the {kind} check takes no settings, and was given {sorted(settings)}"
    else:
        # The whole file, with no limit, on purpose: every check walks offsets
        # and checksums across all of it, so a limit would turn a large healthy
        # file into a refusal. The files are ones the caller has just written.
        # ValueError is a path holding a NUL, which open() will not take.
        try:
            with open(path, "rb") as handle:
                body = handle.read()
        except (OSError, ValueError) as exc:
            answer["reason"] = f"the file cannot be read: {exc}"
        else:
            answer["verdict"], answer["reason"] = judge(kind, body, settings)
    return answer


def main_batch():
    """Many files in one process, so a guard judging every format against every
    damage does not start Python a few hundred times."""
    import json

    for raw in sys.stdin.buffer:
        line = raw.decode("utf-8", errors="replace").strip()
        if line:
            sys.stdout.write(json.dumps(batch_answer(line)) + "\n")
    sys.stdout.flush()


def main_one():
    if len(sys.argv) < 3 or sys.argv[1] not in CHECKS:
        print("FAIL usage: strict.py <" + "|".join(CHECKS) + "> <path> [key=value ...]")
        sys.exit(1)
    kind = sys.argv[1]
    extra = {}
    for word in sys.argv[3:]:
        if "=" not in word:
            print(f"FAIL setting {word!r} is not key=value")
            sys.exit(1)
        key, _, value = word.partition("=")
        extra[key] = value
    if extra and kind not in TAKES_SETTINGS:
        print(f"FAIL the {kind} check takes no settings, and was given {sorted(extra)}")
        sys.exit(1)
    with open(sys.argv[2], "rb") as handle:
        body = handle.read()
    # An exception is left to end the process with its traceback, which is
    # what a caller reading only OK and FAIL reports as a checker fault.
    try:
        run_check(kind, body, extra)
    except Verdict as said:
        print(said.word + " " + said.reason)
        sys.exit(said.code)


if __name__ == "__main__":
    if sys.argv[1:] == ["--batch"]:
        main_batch()
    else:
        main_one()
