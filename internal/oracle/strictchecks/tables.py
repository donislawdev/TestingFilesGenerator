"""Structural checks of what is read line by line, log and csv."""

import re

from strictchecks.verdict import fail, ok


OCTET = r"(?:0|[1-9][0-9]{0,2})"
ADDR_V4 = OCTET + r"(?:\." + OCTET + r"){3}"
ADDR_V6 = r"[0-9a-f]{1,4}(?::[0-9a-f]{1,4}){7}"
ADDR = r"(?:" + ADDR_V4 + r"|" + ADDR_V6 + r")"
ISO_TIME = r"[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}\.[0-9]{6}[+-][0-9]{2}:[0-9]{2}"
REQUEST = (r" - - \[[^\]]+\] \"(?:GET|POST|PUT|DELETE|HEAD|PATCH) /\S* HTTP/1\.[01]\""
           r" [1-5][0-9]{2} [0-9]+")


# One pattern per shape this generator writes. Ordered most specific first,
# because nginx is combined plus one more quoted field and combined is common
# plus two, so a looser pattern tried first would claim a line it does not
# describe.
LOG_SHAPES = [
    ("nginx", re.compile(r"^" + ADDR + REQUEST + r" \"[^\"]*\" \"[^\"]*\" \"[^\"]*\"$")),
    ("apache-combined", re.compile(r"^" + ADDR + REQUEST + r" \"[^\"]*\" \"[^\"]*\"$")),
    ("apache-common", re.compile(r"^" + ADDR + REQUEST + r"$")),
    ("syslog", re.compile(r"^" + ISO_TIME + r" \S+ \S+\[[0-9]+\]: .*$")),
    ("plain", re.compile(r"^" + ISO_TIME + r" (?:DEBUG|INFO|WARN|ERROR) .*$")),
]


def check_log(data):
    """Every line is a whole entry, and every entry is the SAME shape.

    A log is read line by line, so a line that is not a whole entry is a broken
    file however right its length is. And "the last line is truncated" is what
    a real log looks like caught mid rotation, so the defect reads as realism
    unless something checks.

    Written to the format rather than to our output. The octet pattern refuses
    a leading zero: real logs write 93, not 093, and a leading zero is read as
    octal by some address parsers - where 069 is not even valid octal. Our
    generator produced padded octets until 2026-08-01, and a checker written to
    match it would have blessed that instead of catching it.

    Since 2026-08-31 the generator writes six shapes, and this checker is told
    which one only by the file - it is handed a format id and a path, never the
    recipe. So it takes the shape from the first entry and holds every other
    line to THAT one. Asking each line merely to be valid on its own would pass
    a file that changed shape half way down, which no reader could load.
    """
    try:
        text = data.decode("utf-8")
    except UnicodeDecodeError as exc:
        fail(f"not valid UTF-8: {exc}")

    if not text.endswith(("\n", "\r\n")):
        fail("the file does not end with a newline, so the last entry is unterminated")

    # Line endings have to be consistent. A file mixing them is the shape a
    # careless writer produces and a strict reader rejects.
    crlf = "\r\n" in text
    if crlf and re.search(r"(?<!\r)\n", text):
        fail("the file mixes CRLF and bare LF endings")
    lines = text.replace("\r\n", "\n").rstrip("\n").split("\n")

    entries, shape = 0, None
    for number, line in enumerate(lines, start=1):
        if line.startswith("# "):
            continue  # the label line, which says in words that it is not an entry
        if line.startswith('{"label":'):
            continue  # the same thing where a comment would not parse
        if shape is None:
            shape = detect_log_shape(line, number)
        check_log_line(line, number, shape)
        entries += 1

    if entries == 0:
        fail("the file holds no entries at all")
    ok(f"{entries} {shape} entries, all whole, {'crlf' if crlf else 'lf'} endings")


def detect_log_shape(line, number):
    if line.startswith("{"):
        return "json-lines"
    for name, pattern in LOG_SHAPES:
        if pattern.match(line):
            return name
    fail(f"line {number} is not a whole entry in any shape this tool writes: {line[:90]!r}")


def check_log_line(line, number, shape):
    if shape == "json-lines":
        # A real parser rather than a pattern, which is what makes this the one
        # shape here checked by somebody else's implementation.
        import json
        try:
            obj = json.loads(line)
        except ValueError as exc:
            fail(f"line {number} is not valid JSON: {exc}")
        if not isinstance(obj, dict):
            fail(f"line {number} is JSON but not an object: {line[:60]!r}")
        for key in ("time", "level", "msg"):
            if key not in obj:
                fail(f"line {number} has no {key!r} field")
        return

    pattern = dict(LOG_SHAPES)[shape]
    if not pattern.match(line):
        fail(f"line {number} is not a whole {shape} entry: {line[:90]!r}")

    if shape in ("nginx", "apache-combined", "apache-common"):
        # An octet above 255 parses as a number and is not an address.
        address = line.split(" ", 1)[0]
        if "." in address and any(int(part) > 255 for part in address.split(".")):
            fail(f"line {number} has an octet above 255: {address}")


CSV_DELIMITERS = {"comma": ",", "semicolon": ";", "tab": "\t", "pipe": "|"}
CSV_LINE_ENDINGS = {"lf": "\n", "crlf": "\r\n"}


class CsvReader:
    """The rows of a table, read to RFC 4180 in one dialect.

    Each field is kept with whether the RAW TEXT wrapped it in quotes, which is
    the only thing that survives parsing and the only thing quote_style is
    about. A parser that returned values alone could not tell the three styles
    apart at all.
    """

    def __init__(self, text, sep, line_ending):
        self.text, self.sep, self.line_ending = text, sep, line_ending
        self.eol = CSV_LINE_ENDINGS[line_ending]
        self.marks = re.compile(f"[\"\r\n{re.escape(sep)}]")
        self.rows, self.row, self.field = [], [], []
        self.quoted = self.wrapped = False

    def read(self):
        i = 0
        while i < len(self.text):
            i = self.inside_quotes(i) if self.quoted else self.outside_quotes(i)
        if self.quoted:
            fail("a quoted field is never closed")
        if self.field or self.row:
            fail("the file ends in the middle of a row")
        return self.rows

    def plain(self, i, stop):
        """Text from i to stop as it stands, and where to go on from."""
        self.field.append(self.text[i:stop])
        return stop

    def inside_quotes(self, i):
        stop = self.text.find('"', i)
        if stop != i:
            return self.plain(i, stop if stop > 0 else len(self.text))
        if self.text[i + 1:i + 2] == '"':
            self.field.append('"')
            return i + 2
        self.quoted = False
        return i + 1

    def outside_quotes(self, i):
        mark = self.marks.search(self.text, i)
        stop = mark.start() if mark else len(self.text)
        if stop != i:
            return self.plain(i, stop)
        ch = self.text[i]
        if ch == '"':
            if self.field:
                fail(f"row {len(self.rows) + 1} opens a quote in the middle of a field")
            self.quoted = self.wrapped = True
            return i + 1
        if ch == self.sep:
            self.field_ends()
            return i + 1
        if self.text.startswith(self.eol, i):
            self.field_ends()
            self.rows.append(self.row)
            self.row = []
            return i + len(self.eol)
        # A bare terminator where the dialect says there should be another
        # one. Caught here rather than swept into a field, because a lone CR
        # inside a CRLF file is the shape a half converted writer produces
        # and it splits rows for some readers and not others.
        return fail(f"row {len(self.rows) + 1} carries a bare "
                    f"{'CR' if ch == chr(13) else 'LF'} where the rows end with {self.line_ending}")

    def field_ends(self):
        self.row.append(("".join(self.field), self.wrapped))
        self.field, self.wrapped = [], False


# Python's own csv module refuses a field above this at its default settings,
# measured on 2026-08-01.
CSV_FIELD_CEILING = 131072


def csv_text(data, line_ending):
    """The table as text, with nothing in it no table may hold."""
    try:
        text = data.decode("utf-8")
    except UnicodeDecodeError as exc:
        fail(f"not valid UTF-8: {exc}")

    # RFC 4180 lets a field hold text, separators, quotes and line breaks, and
    # no control character below a space - a NUL least of all, which is what a
    # table whose bytes were overwritten holds, and where every reader handing
    # a field to C code stops. Asked before the shape, because a table of one
    # row has no other row to disagree with: measured 2026-11-10, zero-head on
    # a csv with header=false at its smallest size came back OK. A tab is let
    # through, because a field holding one is common and a tab is a separator
    # this format offers.
    control = re.search(r"[\x00-\x08\x0b\x0c\x0e-\x1f\x7f]", text)
    if control:
        fail(f"the table holds the control character {control.group()!r} at {control.start()}, "
             "which RFC 4180 does not allow in a field")

    if not text.endswith(CSV_LINE_ENDINGS[line_ending]):
        fail(f"the file does not end with {line_ending}, "
             "so the last row is unterminated")
    return text


def csv_fields(rows, columns, declares, style, sep):
    """How many fields stand in quotes, once every row has as many as the first
    and each is written the way the style writes it."""
    quoted_fields = 0
    for number, r in enumerate(rows, start=1):
        if len(r) != columns:
            fail(f"row {number} has {len(r)} fields and {declares} declares {columns}")
        for value, was_quoted in r:
            quoted_fields += was_quoted
            if len(value.encode("utf-8")) > CSV_FIELD_CEILING:
                fail(f"row {number} has a field of {len(value.encode('utf-8'))} B - "
                     f"the default Python reader refuses anything above {CSV_FIELD_CEILING} B")
            check_quoting(style, number, value, was_quoted, sep)
    return quoted_fields


def check_csv(data, settings=None):
    """Every row carries the same columns, written to RFC 4180 by hand.

    Not csv.reader. That module is the tolerant reader used as the reference
    tool beside this one, and it accepts a ragged row without a word - a row
    with a column missing is exactly the defect this has to catch, and the file
    would still be the right size and still parse.

    The field size ceiling is the measurement of 2026-08-01 turned into a
    rule: the Python csv module at its default settings refuses a field above
    131 072 B. Padding pushed into one field instead of through rows would sail
    past every size and determinism guard and break the reader a tester has
    nearest.

    The dialect is TOLD rather than worked out. A checker that sniffed the
    separator would agree with a file that used the wrong one - it would split
    on whatever it found and report a tidy table either way - and whether the
    file uses the separator that was ordered is a question for a guard reading
    the manifest, not for this. Told, it can still catch the defect that
    matters here: a header and its rows disagreeing about the separator.

    Quoting is judged as well as parsed, and that is a separate job from
    reading the table. Every one of the three styles parses - a file that
    quoted nothing and a file that quoted everything are both well formed RFC
    4180 - so the shape of the table says nothing at all about whether the
    style that was ordered is the style in the file.
    """
    settings = settings or {}
    delimiter, line_ending = settings.get("delimiter", "comma"), settings.get("line_ending", "lf")
    sep = CSV_DELIMITERS[delimiter]
    has_header = settings.get("header", "true") == "true"
    style = settings.get("quote_style", "minimal")
    if style not in ("minimal", "all", "none"):
        fail(f"quote_style {style!r} is not one of minimal, all, none")
    # How many columns there should be, when the caller knows. Told rather than
    # counted, because counting can only ask whether the rows AGREE with each
    # other - and a table that wrote five columns where six were ordered agrees
    # with itself perfectly, at exactly the right size.
    wanted = settings.get("columns")
    wanted = int(wanted) if wanted is not None else None

    rows = CsvReader(csv_text(data, line_ending), sep, line_ending).read()
    # With a header there has to be something under it. Without one, a single
    # row is the whole file and is legal - there is simply nothing to compare
    # it against, which is a limit of this check rather than a fault in it.
    if len(rows) < (2 if has_header else 1):
        fail(f"the table holds {len(rows)} row(s), so there is no data to check")

    columns = len(rows[0])
    if wanted is not None and columns != wanted:
        fail(f"the first row has {columns} column(s) and {wanted} were ordered")
    if columns < 2:
        fail(f"the first row has {columns} column(s), so nothing is separated by "
             f"the {delimiter} this file is meant to use")
    quoted_fields = csv_fields(rows, columns, "the header" if has_header else "the first row", style, sep)

    held = len(rows) - 1 if has_header else len(rows)
    ok(f"{held} data rows, {columns} columns each, {quoted_fields} quoted fields")


def check_quoting(style, number, value, was_quoted, sep):
    """One field against the quote_style the file was ordered in.

    Only one direction is checkable under minimal, and that is a property of
    CSV rather than a gap here: a field that carried a separator without quotes
    would have been SPLIT before it reached this, so it arrives as two fields
    of the wrong width and the check above catches it as a ragged row. What
    cannot be caught that way is the opposite - a quote around a value that
    never needed one - so that is what this asks.
    """
    needs = any(ch in value for ch in (sep, '"', chr(13), chr(10)))
    if style == "all" and not was_quoted:
        fail(f"row {number} has the bare field {value[:40]!r} and quote_style all "
             "means every field carries quotes")
    if style == "none" and was_quoted:
        fail(f"row {number} quotes the field {value[:40]!r} and quote_style none "
             "means no field does")
    if style == "minimal" and was_quoted and not needs:
        fail(f"row {number} quotes the field {value[:40]!r}, which holds no separator, "
             "no quote and no line break - quote_style minimal quotes only what needs it")
