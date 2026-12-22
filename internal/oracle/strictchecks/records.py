"""Structural checks of the record formats: json, yaml and toml."""

import re

from strictchecks.verdict import fail, ok


def check_json(data, settings=None):
    """The document is an array of records, laid out the way it was ordered.

    Parsing is CPython's json here and V8's parser in the reference tool beside
    it, which are two implementations in two languages. What this adds is the
    shape: that the file is records rather than one enormous value, and that it
    is laid out the way the manifest says it is.

    The layout is TOLD rather than worked out, for the reason the CSV dialect
    is told. Until 2026-09-07 there was only one layout and this checked it by
    name - "the manifest says one record per line" - which would have called a
    minified document broken the moment minified became something a person can
    ask for. A checker that guessed instead would agree with any layout it was
    handed, including the one nobody ordered.

    The value types come from the format document, not from what the generator
    happens to emit. A generator that quietly stopped writing booleans would be
    the right size and would still parse.
    """
    import json

    try:
        text = data.decode("utf-8")
    except UnicodeDecodeError as exc:
        fail(f"not valid UTF-8: {exc}")

    try:
        doc = json.loads(text)
    except ValueError as exc:
        fail(f"not valid JSON: {exc}")

    if not isinstance(doc, list):
        fail(f"the root is {type(doc).__name__} rather than an array")
    if not doc:
        fail("the array is empty")

    # Each layout has its own arithmetic of lines, and every one of them is
    # something a truncated or mis-indented record breaks.
    layout = (settings or {}).get("formatting", "record-per-line")
    newlines = text.count("\n")
    if layout == "minified":
        if newlines:
            fail(f"minified was ordered and the document holds {newlines} newline(s)")
        if text.endswith("\n"):
            fail("minified was ordered and the document ends with a newline")
    elif layout == "indented":
        body = newlines - 2
        if body <= 0 or body % len(doc):
            fail(f"{len(doc)} indented records over {newlines} lines, "
                 f"which is not a whole number of lines each")
        per = body // len(doc)
        if per < 5:
            fail(f"an indented record takes {per} line(s), which is not opened out at all")
    elif layout == "record-per-line":
        if newlines != len(doc) + 2:
            fail(f"{len(doc)} records over {newlines} lines - one record per line was ordered")
    else:
        fail(f"the json check was told formatting={layout!r}, which is not a layout this tool writes")

    kinds = set()
    keys = None
    for number, record in enumerate(doc, start=1):
        if not isinstance(record, dict):
            fail(f"record {number} is {type(record).__name__} rather than an object")
        if keys is None:
            keys = set(record)
        elif set(record) != keys:
            fail(f"record {number} has the keys {sorted(record)} and record 1 has {sorted(keys)}")
        for value in record.values():
            if value is None:
                kinds.add("null")
            elif isinstance(value, bool):
                kinds.add("bool")
            elif isinstance(value, (int, float)):
                kinds.add("number")
            elif isinstance(value, str):
                kinds.add("string")
            elif isinstance(value, list):
                kinds.add("array")
            elif isinstance(value, dict):
                kinds.add("object")

    wanted = {"null", "bool", "number", "string", "array", "object"}
    missing = wanted - kinds
    if missing:
        fail(f"no record carries a value of type {', '.join(sorted(missing))} - "
             "the point of a JSON fixture is that a parser meets every type")

    ok(f"{len(doc)} records, keys {sorted(keys)}")


# The eight fields a record carries, in the order both generators write them.
# Order is part of the check rather than decoration: a field that moved would
# still parse, still be the right size and still hash the same way twice.
RECORD_FIELDS = ("id", "name", "email", "amount", "active", "tags", "address", "note")
WORD = r"[a-z]+"
AMOUNT = r"[0-9]{6}\.[0-9]{2}"
BOOL = r"true|false"


def scan_records(lines, start, opener, field_line):
    """Walk record blocks and return how many there were.

    Shared by the two configuration formats because they differ in punctuation
    and in nothing else. opener is the patterns the lines opening a record have
    to match, exactly one of which captures the record number, and
    field_line(name) gives the patterns for one field.
    """
    count = 0
    i = start
    while i < len(lines):
        count += 1
        for pattern in opener:
            if i >= len(lines):
                fail(f"record {count} ends while it is still opening")
            m = re.fullmatch(pattern, lines[i])
            if not m:
                fail(f"line {i + 1} is {lines[i]!r} and a record opens with {pattern!r}")
            if m.groups() and int(m.group(1)) != count:
                fail(f"record {count} carries the number {m.group(1)} - the numbering skips")
            i += 1
        for name in RECORD_FIELDS[1:]:
            for pattern in field_line(name):
                if i >= len(lines):
                    fail(f"record {count} ends before its {name} field")
                if not re.fullmatch(pattern, lines[i]):
                    fail(f"record {count}: line {i + 1} is {lines[i]!r} and the {name} "
                         f"field should read {pattern!r}")
                i += 1
    if count < 1:
        fail("the document carries no records")
    return count


def check_yaml(data):
    """Block YAML, hand read rather than parsed.

    Written to the specification instead of calling a parser, and here that is
    worth more than usual: measured on 2026-09-22, PyYAML - the reader beside
    this one - ACCEPTS a duplicate key. So does no other implementation tried,
    and this layer is what stands in for them.

    The two things it looks at that no parser would report are indentation by
    tabs, which YAML forbids outright, and the field ORDER, which a parser
    throws away before anybody could ask.
    """
    try:
        text = data.decode("utf-8")
    except UnicodeDecodeError as exc:
        fail(f"the document is not valid UTF-8: {exc}")
    if "\t" in text:
        fail("the document indents with a tab, which YAML does not allow")
    if not text.endswith("\n"):
        fail("the document does not end with a newline")
    if "\r" in text:
        fail("the document carries a carriage return, and it is written with LF endings")

    lines = text.split("\n")[:-1]
    at = 0
    if lines and lines[at].startswith("# "):
        if not lines[at].startswith("# tfg - yaml - "):
            fail(f"the opening comment is {lines[at]!r} and it should carry the label")
        at += 1
    if at >= len(lines) or lines[at] != "records:":
        fail("the document does not open with the records key")
    at += 1

    def field(name):
        return {
            "name": (rf"    name: {WORD}",),
            "email": (rf"    email: {WORD}@example\.com",),
            "amount": (rf"    amount: {AMOUNT}",),
            "active": (rf"    active: (?:{BOOL})",),
            "tags": (r"    tags:", rf"      - {WORD}", rf"      - {WORD}"),
            "address": (r"    address:", rf"      city: {WORD}", r"      zip: [0-9]{5}"),
            "note": (r'    note: "[^"\\]*"',),
        }[name]

    count = scan_records(lines, at, (r"  - id: ([0-9]+)",), field)
    ok(f"{count} records, fields in order, no tabs, ids without a gap")


def check_toml(data):
    """An array of tables, hand read rather than parsed.

    The byte order mark is the check worth naming. TOML says a document is
    UTF-8 and measured on 2026-09-22 both readers refuse one that opens with a
    mark - so a mark here is a file no TOML reader would take, and it is
    exactly the kind of thing a size guard and a hash call correct.
    """
    if data.startswith(b"\xef\xbb\xbf"):
        fail("the document opens with a byte order mark, which no TOML reader accepts")
    try:
        text = data.decode("utf-8")
    except UnicodeDecodeError as exc:
        fail(f"the document is not valid UTF-8: {exc}")
    if not text.endswith("\n"):
        fail("the document does not end with a newline")
    if "\r" in text:
        fail("the document carries a carriage return, and it is written with LF endings")

    lines = text.split("\n")[:-1]
    at = 0
    if lines and lines[at].startswith("# "):
        if not lines[at].startswith("# tfg - toml - "):
            fail(f"the opening comment is {lines[at]!r} and it should carry the label")
        at += 1

    def field(name):
        return {
            "name": (rf'name = "{WORD}"',),
            "email": (rf'email = "{WORD}@example\.com"',),
            "amount": (rf"amount = {AMOUNT}",),
            "active": (rf"active = (?:{BOOL})",),
            "tags": (rf'tags = \["{WORD}", "{WORD}"\]',),
            "address": (rf'address = {{ city = "{WORD}", zip = [0-9]{{5}} }}',),
            "note": (r'note = "[^"\\]*"',),
        }[name]

    # The table header sits on its own line, so a record opens with two lines
    # here where YAML opens with one.
    count = scan_records(lines, at, (r"\[\[records\]\]", r"id = ([0-9]+)"), field)
    ok(f"{count} records, fields in order, no byte order mark")
