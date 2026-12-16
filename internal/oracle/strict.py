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

Usage: python strict.py <format> <path> [key=value ...]
Prints "OK <detail>" or "FAIL <reason>".

Or: python strict.py --batch
Reads one JSON request per line, {"format": ..., "path": ..., "settings":
{...}}, and writes one JSON answer per line, {"path": ..., "verdict": ...,
"reason": ...}, in the order asked. The verdict is OK, FAIL, CRASH (the check
stopped on an exception instead of giving a verdict) or ERROR (a request
this script cannot act on).
"""

import re
import struct
import sys
import unicodedata
import zlib
from html.parser import HTMLParser


class Verdict(SystemExit):
    """The answer a check gives, raised so that it stops the check where it is.

    It is a SystemExit, so a check's own `except Exception` cannot catch a
    verdict given inside it and carry on as if nothing had been said. The word
    and the reason travel with it instead of being printed, so one process can
    judge many files (--batch) and a check can ask another one in process
    (html_picture_verdict) without capturing what it printed.
    """

    def __init__(self, word, reason):
        super().__init__(0 if word == "OK" else 1)
        self.word = word
        self.reason = reason


def fail(msg):
    raise Verdict("FAIL", msg)


def ok(msg):
    raise Verdict("OK", msg)


def check_png(data):
    if data[:8] != b"\x89PNG\r\n\x1a\n":
        fail("the signature is not a PNG signature")

    pos, seen, chunks = 8, [], 0
    while pos < len(data):
        if pos + 8 > len(data):
            fail(f"a chunk header runs past the end of the file at offset {pos}")
        length = struct.unpack(">I", data[pos:pos + 4])[0]
        kind = data[pos + 4:pos + 8]
        body = data[pos + 8:pos + 8 + length]
        if len(body) != length:
            fail(f"chunk {kind!r} declares {length} B and the file holds {len(body)}")
        if pos + 12 + length > len(data):
            fail(f"chunk {kind!r} ends at {len(data)} B, before its 4 B checksum")
        want = struct.unpack(">I", data[pos + 8 + length:pos + 12 + length])[0]
        got = zlib.crc32(kind + body) & 0xFFFFFFFF
        if want != got:
            fail(f"chunk {kind.decode('latin1')} has checksum {want:08x} and its bytes give {got:08x}")
        seen.append(kind)
        chunks += 1
        pos += 12 + length

    if not seen:
        fail("the signature is followed by no chunk at all")
    if seen[0] != b"IHDR":
        fail("the first chunk is not IHDR")
    if seen[-1] != b"IEND":
        fail("the last chunk is not IEND")
    if b"IDAT" not in seen:
        fail("there is no image data")
    ok(f"{chunks} chunks, every checksum matches")


def check_wav(data):
    if data[:4] != b"RIFF" or data[8:12] != b"WAVE":
        fail("this is not a RIFF WAVE file")

    declared = struct.unpack("<I", data[4:8])[0]
    actual = len(data) - 8
    if declared != actual:
        fail(f"the RIFF header declares {declared} B after itself and the file holds {actual}")

    pos, seen, total = 12, [], 0
    while pos + 8 <= len(data):
        kind = data[pos:pos + 4]
        length = struct.unpack("<I", data[pos + 4:pos + 8])[0]
        body_end = pos + 8 + length
        if body_end > len(data):
            fail(f"chunk {kind!r} declares {length} B and runs past the end")
        seen.append(kind.decode("latin1").strip())
        total += 1
        pos = body_end
        # A chunk of odd length is padded to an even boundary, except when it
        # is the last one in the file.
        if length % 2 and pos < len(data):
            if data[pos:pos + 1] != b"\x00":
                fail(f"chunk {kind!r} has an odd length and is not followed by an alignment byte")
            pos += 1

    if pos != len(data):
        fail(f"the chunks end at {pos} and the file is {len(data)} B")
    if "fmt" not in seen:
        fail("there is no format chunk")
    if "data" not in seen:
        fail("there is no data chunk")
    ok(f"{total} chunks: {', '.join(seen)}")


def check_pdf(data):
    if not data.startswith(b"%PDF-"):
        fail("the file does not start with a PDF header")
    if b"%%EOF" not in data[-64:]:
        fail("the end of file marker is not near the end")

    idx = data.rfind(b"startxref")
    if idx < 0:
        fail("there is no startxref keyword")
    tail = data[idx + len(b"startxref"):].strip().split()[0]
    try:
        offset = int(tail)
    except ValueError:
        fail(f"startxref is followed by {tail!r} rather than a number")

    if offset >= len(data):
        fail(f"startxref points at {offset} and the file is {len(data)} B")
    if data[offset:offset + 4] != b"xref":
        near = data[max(0, offset - 8):offset + 12]
        fail(f"startxref points at {offset}, where the file holds {near!r} rather than the xref table")

    # Every offset in the table has to land on the object it claims.
    body = data[offset:]
    lines = body.split(b"\n")
    if len(lines) < 2:
        fail("the xref table has no entries")
    try:
        first, count = lines[1].split()
        count = int(count)
    except Exception:
        fail(f"the xref header is {lines[1]!r}")

    objects = {}
    for i in range(1, count):
        entry = lines[1 + i + 1] if 1 + i + 1 < len(lines) else b""
        parts = entry.split()
        if len(parts) < 3 or parts[2] != b"n":
            continue
        if not parts[0].isdigit():
            fail(f"the xref table gives object {i} the offset {parts[0]!r}, which is not a number")
        obj_at = int(parts[0])
        expected = str(i).encode() + b" 0 obj"
        if data[obj_at:obj_at + len(expected)] != expected:
            fail(f"the xref table sends object {i} to offset {obj_at}, "
                 f"where the file holds {data[obj_at:obj_at + 16]!r}")
        objects[i] = obj_at
    streams = pdf_stream_lengths(data, objects, offset)
    pdf_page_tree(data, objects, offset)
    ok(f"{len(objects)} object offsets all land on their object, {streams} streams end where they say, "
       f"and the catalog leads to the page tree")


def pdf_object_spans(objects, xref_at):
    """Each object's number with where it starts and where the next one, or
    the cross reference table, does."""
    starts = sorted(objects.items(), key=lambda kv: kv[1])
    ends = [at for _, at in starts[1:]] + [xref_at]
    return [(number, at, end) for (number, at), end in zip(starts, ends)]


def pdf_stream_lengths(data, objects, xref_at):
    """Every stream holds the bytes its /Length says, then an end of line and
    endstream (ISO 32000-1 section 7.3.8.1). Only the dictionary before the
    stream keyword is read for its length, so no byte of a stream's data is
    taken for a key."""
    found = 0
    for number, at, end in pdf_object_spans(objects, xref_at):
        head = re.search(rb">>\s*stream(\r\n|\n)", data[at:end])
        if head is None:
            continue
        length = re.search(rb"/Length (\d+)(?!\d)(?! \d+ R)", data[at:at + head.start()])
        if length is None:
            continue
        start = at + head.end()
        after = start + int(length.group(1))
        rest = data[after:after + 11]
        if not (rest.startswith(b"endstream") or rest.startswith(b"\nendstream")
                or rest.startswith(b"\r\nendstream")):
            fail(f"object {number} declares a stream of {int(length.group(1))} B, "
                 f"and what follows that many bytes is {rest!r} rather than endstream")
        found += 1
    return found


def pdf_page_tree(data, objects, xref_at):
    """The trailer's /Root is the catalog, and the catalog's /Pages is an
    object of the file that is the root of the page tree - both required
    (ISO 32000-1 sections 7.5.5 and 7.7.2). A reference to an object the file
    does not have reads as null, so a catalog pointing at one has no pages."""
    spans = {number: (at, end) for number, at, end in pdf_object_spans(objects, xref_at)}
    trailer = data[xref_at:]
    root = re.search(rb"/Root (\d+) (\d+) R", trailer)
    if root is None:
        fail("the trailer names no /Root catalog")
    catalog = int(root.group(1))
    if catalog not in spans:
        fail(f"the trailer's /Root is object {catalog}, which the file does not have")
    at, end = spans[catalog]
    if b"/Type/Catalog" not in data[at:end] and b"/Type /Catalog" not in data[at:end]:
        fail(f"the trailer's /Root is object {catalog}, which is not a catalog")
    pages = re.search(rb"/Pages (\d+) (\d+) R", data[at:end])
    if pages is None:
        fail("the catalog has no /Pages page tree")
    tree = int(pages.group(1))
    if tree not in spans:
        fail(f"the catalog's /Pages is object {tree}, which the file does not have")
    at, end = spans[tree]
    if b"/Type/Pages" not in data[at:end] and b"/Type /Pages" not in data[at:end]:
        fail(f"the catalog's /Pages is object {tree}, which is not a page tree")


def check_zip(data):
    entries, comment_len = zip_structure(data)
    ok(f"{entries} entries, comment {comment_len} B")


def zip_structure(data):
    """The archive as the specification lays it out, walked from its end.

    The end of central directory record says where the central directory is
    and how many entries it holds. Every entry there says where its local
    header is, and that has to be a local header carrying the same name, with
    its data ending before the central directory starts. Reading the end alone
    took an archive whose first bytes were zeroed (measured 2026-11-09): every
    record read from the end was intact, and the local header a reader needs
    to reach the data was gone.

    Shared with the Office packages, which are ZIP archives first.
    Returns the number of entries and the length of the archive comment.
    """
    end = data.rfind(b"PK\x05\x06")
    if end < 0 or end + 22 > len(data):
        fail("there is no end of central directory record")
    comment_len = struct.unpack("<H", data[end + 20:end + 22])[0]
    if end + 22 + comment_len != len(data):
        fail(f"the comment declares {comment_len} B and {len(data) - end - 22} follow the record")
    entries = struct.unpack("<H", data[end + 10:end + 12])[0]
    cd_size, cd_at = struct.unpack("<II", data[end + 12:end + 20])
    if data[cd_at:cd_at + 4] != b"PK\x01\x02":
        fail(f"the central directory should start at {cd_at} and does not")
    if cd_at + cd_size != end:
        fail(f"the central directory is {cd_size} B from {cd_at}, so it ends at "
             f"{cd_at + cd_size}, and the end record is at {end}")

    pos = cd_at
    for number in range(1, entries + 1):
        if pos + 46 > end or data[pos:pos + 4] != b"PK\x01\x02":
            fail(f"central directory entry {number} of {entries} should start at {pos} and does not")
        packed = struct.unpack("<I", data[pos + 20:pos + 24])[0]
        name_len, extra_len, note_len = struct.unpack("<HHH", data[pos + 28:pos + 34])
        local = struct.unpack("<I", data[pos + 42:pos + 46])[0]
        name = data[pos + 46:pos + 46 + name_len]
        pos += 46 + name_len + extra_len + note_len
        if pos > end:
            fail(f"central directory entry {number} of {entries} runs past the end record at {end}")

        if local + 30 > cd_at or data[local:local + 4] != b"PK\x03\x04":
            fail(f"the central directory sends {name!r} to offset {local}, "
                 f"where there is no local file header")
        local_name_len, local_extra_len = struct.unpack("<HH", data[local + 26:local + 30])
        local_name = data[local + 30:local + 30 + local_name_len]
        if local_name != name:
            fail(f"the local header at {local} names {local_name!r} "
                 f"and the central directory names {name!r}")
        data_end = local + 30 + local_name_len + local_extra_len + packed
        if data_end > cd_at:
            fail(f"the data of {name!r} runs from {local} to {data_end}, "
                 f"past the start of the central directory at {cd_at}")

    if pos != end:
        fail(f"the {entries} central directory entries end at {pos} and the end record is at {end}")
    return entries, comment_len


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


def check_csv(data, settings=None):
    """Every row carries the same columns, written to RFC 4180 by hand.

    Not csv.reader. That module is the tolerant reader used as the reference
    tool beside this one, and it accepts a ragged row without a word - a row
    with a column missing is exactly the defect this has to catch, and the file
    would still be the right size and still parse.

    The field size ceiling below is the measurement of 2026-08-01 turned into a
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
    FIELD_CEILING = 131072

    settings = settings or {}
    sep = CSV_DELIMITERS[settings.get("delimiter", "comma")]
    eol = CSV_LINE_ENDINGS[settings.get("line_ending", "lf")]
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

    if not text.endswith(eol):
        fail(f"the file does not end with {settings.get('line_ending', 'lf')}, "
             "so the last row is unterminated")

    # Each field is kept with whether the RAW TEXT wrapped it in quotes, which
    # is the only thing that survives parsing and the only thing quote_style is
    # about. A parser that returned values alone could not tell the three
    # styles apart at all.
    rows, field, row, quoted, wrapped, i = [], [], [], False, False, 0
    while i < len(text):
        ch = text[i]
        if quoted:
            if ch == '"':
                if i + 1 < len(text) and text[i + 1] == '"':
                    field.append('"')
                    i += 2
                    continue
                quoted = False
            else:
                field.append(ch)
            i += 1
            continue
        if ch == '"':
            if field:
                fail(f"row {len(rows) + 1} opens a quote in the middle of a field")
            quoted, wrapped = True, True
        elif ch == sep:
            row.append(("".join(field), wrapped))
            field, wrapped = [], False
        elif text.startswith(eol, i):
            row.append(("".join(field), wrapped))
            field, wrapped = [], False
            rows.append(row)
            row = []
            i += len(eol)
            continue
        elif ch in "\r\n":
            # A bare terminator where the dialect says there should be another
            # one. Caught here rather than swept into a field, because a lone CR
            # inside a CRLF file is the shape a half converted writer produces
            # and it splits rows for some readers and not others.
            fail(f"row {len(rows) + 1} carries a bare "
                 f"{'CR' if ch == chr(13) else 'LF'} where the rows end with "
                 f"{settings.get('line_ending', 'lf')}")
        else:
            field.append(ch)
        i += 1

    if quoted:
        fail("a quoted field is never closed")
    if field or row:
        fail("the file ends in the middle of a row")
    # With a header there has to be something under it. Without one, a single
    # row is the whole file and is legal - there is simply nothing to compare
    # it against, which is a limit of this check rather than a fault in it.
    least = 2 if has_header else 1
    if len(rows) < least:
        fail(f"the table holds {len(rows)} row(s), so there is no data to check")

    columns = len(rows[0])
    if wanted is not None and columns != wanted:
        fail(f"the first row has {columns} column(s) and {wanted} were ordered")
    if columns < 2:
        fail(f"the first row has {columns} column(s), so nothing is separated by "
             f"the {settings.get('delimiter', 'comma')} this file is meant to use")
    declares = "the header" if has_header else "the first row"
    quoted_fields = 0
    for number, r in enumerate(rows, start=1):
        if len(r) != columns:
            fail(f"row {number} has {len(r)} fields and {declares} declares {columns}")
        for value, was_quoted in r:
            quoted_fields += was_quoted
            if len(value.encode("utf-8")) > FIELD_CEILING:
                fail(f"row {number} has a field of {len(value.encode('utf-8'))} B - "
                     f"the default Python reader refuses anything above {FIELD_CEILING} B")
            check_quoting(style, number, value, was_quoted, sep)

    data = len(rows) - 1 if has_header else len(rows)
    ok(f"{data} data rows, {columns} columns each, {quoted_fields} quoted fields")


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


def scan_xml(text):
    """Well formed, checked by hand against the XML specification.

    Deliberately not expat. That is the reference tool beside this one, so
    calling it here would run the same C parser twice and prove nothing the
    first run did not.

    What a hand scanner adds: tags balanced and correctly nested, a comment that
    never contains a double hyphen, and text where every ampersand starts a real
    entity reference. A raw ampersand is the classic way a generated document
    stops being well formed while staying exactly the right size.

    Takes text rather than bytes since XML gained an encoding on 2026-09-08. A
    scanner that decoded as UTF-8 itself would refuse every UTF-16 document, and
    the caller is the one that knows which encoding was ordered.
    """
    if not text.startswith("<?xml "):
        fail("the document does not open with an XML declaration")

    entity = re.compile(r"&(?:amp|lt|gt|quot|apos|#[0-9]+|#x[0-9a-fA-F]+);")
    stack, elements, i, seen = [], 0, 0, {}

    while i < len(text):
        nxt = text.find("<", i)
        if nxt < 0:
            nxt = len(text)

        # Character data between two tags.
        chunk = text[i:nxt]
        for pos, ch in enumerate(chunk):
            if ch == "&" and not entity.match(chunk, pos):
                fail(f"a bare ampersand at offset {i + pos} - text has to escape it as &amp;")
        if chunk.strip() and not stack:
            fail(f"text outside the root element at offset {i}: {chunk.strip()[:40]!r}")
        if nxt == len(text):
            break

        if text.startswith("<!--", nxt):
            end = text.find("-->", nxt + 4)
            if end < 0:
                fail("a comment is never closed")
            if "--" in text[nxt + 4:end]:
                fail("a comment contains a double hyphen, which XML does not allow")
            i = end + 3
            continue

        if text.startswith("<?", nxt):
            end = text.find("?>", nxt + 2)
            if end < 0:
                fail("a processing instruction is never closed")
            i = end + 2
            continue

        end = text.find(">", nxt)
        if end < 0:
            fail(f"a tag opened at offset {nxt} is never closed")
        tag = text[nxt + 1:end]

        if tag.startswith("/"):
            name = tag[1:].strip()
            if not stack:
                fail(f"</{name}> closes an element that was never opened")
            opened = stack.pop()
            if opened != name:
                fail(f"</{name}> closes while <{opened}> is open")
        else:
            selfClosing = tag.endswith("/")
            body = tag[:-1] if selfClosing else tag
            name = body.split()[0] if body.split() else ""
            if not name:
                fail(f"an empty tag at offset {nxt}")
            # Every attribute value has to be quoted.
            for attr in re.finditer(r"(\w+)\s*=\s*(.?)", body[len(name):]):
                if attr.group(2) not in ('"', "'"):
                    fail(f"attribute {attr.group(1)} of <{name}> is not quoted")
            elements += 1
            seen[name] = seen.get(name, 0) + 1
            if not selfClosing:
                stack.append(name)
        i = end + 1

    if stack:
        fail(f"the document ends with {', '.join('<' + s + '>' for s in stack)} still open")
    return elements, seen


def check_xml(data, settings):
    """Well formed, and the declaration agrees with the bytes.

    The second half arrived with the encoding setting on 2026-09-08 and it is
    the one thing that change can get wrong: a document announcing UTF-8 while
    holding UTF-16 is the classic parser trap. Expat refuses it - measured in
    both directions - but expat is told nothing, so it can only compare a file
    with itself. This layer is TOLD what was ordered, which is the difference
    between "the file is self consistent" and "the file is what was asked for".
    """
    settings = settings or {}
    ordered = settings.get("encoding", "utf-8")
    text = decode_declared("xml", data, settings)

    want = "UTF-16" if ordered.startswith("utf-16") else "UTF-8"
    opening = re.match(r'<\?xml version="1\.0" encoding="([^"]*)"\?>', text)
    if not opening:
        fail("the document does not open with an XML declaration naming an encoding")
    if opening.group(1) != want:
        fail(f"the bytes are {ordered} and the declaration says {opening.group(1)!r}, "
             f"so a reader is told one thing and handed another")

    elements, _ = scan_xml(text)
    if elements < 2:
        fail(f"the document holds {elements} element(s), so there is nothing below the root")
    ok(f"{elements} elements, all balanced, declaration agrees with the bytes")


def check_svg(data):
    """An SVG that parses can still draw nothing.

    Inkscape stands beside this one and answers whether the file renders. What
    this adds is the shape of the document: the root really is an svg with a
    viewBox, and it holds drawable elements rather than only metadata. Written
    to the format, not to our output - the list below is what SVG calls a basic
    shape, and a generator that quietly stopped emitting them would be the right
    size and would still open.
    """
    try:
        text = data.decode("utf-8")
    except UnicodeDecodeError as exc:
        fail(f"not valid UTF-8: {exc}")
    elements, seen = scan_xml(text)

    if "<svg" not in text:
        fail("there is no svg root element")
    if 'xmlns="http://www.w3.org/2000/svg"' not in text:
        fail("the root carries no SVG namespace, so a renderer has no reason to draw it")
    if "viewBox=" not in text:
        fail("the root declares no viewBox")

    drawable = {"rect", "circle", "ellipse", "line", "polyline", "polygon", "path", "text"}
    shapes = sum(count for name, count in seen.items() if name in drawable)
    if shapes == 0:
        fail(f"the drawing holds {elements} element(s) and not one of them draws anything")
    ok(f"{shapes} drawable shapes out of {elements} elements")


# The elements of the HTML standard, read from its index "List of elements" on
# 2026-10-14 - 115 names (docs/HTML-2-2026-10-14.md section 11.1). Written here
# from the standard and not imported from the generator, so the two cannot
# agree on a list that lost a name.
HTML_ELEMENTS = """a abbr address area article aside audio b base bdi bdo blockquote
body br button canvas caption cite code col colgroup data datalist dd del details
dfn dialog div dl dt em embed fieldset figcaption figure footer form h1 h2 h3 h4
h5 h6 head header hgroup hr html i iframe img input ins kbd label legend li link
main map mark math menu meta meter nav noscript object ol optgroup option output
p picture pre progress q rp rt ruby s samp script search section select
selectedcontent slot small source span strong style sub summary sup svg table
tbody td template textarea tfoot th thead time title tr track u ul var video
wbr""".split()
# script is the one the catalogue leaves out on purpose (decision D3), and a
# fragment has no head or skeleton to hold these eight.
HTML_LEFT_OUT = {"script"}
HTML_PAGE_ONLY = {"base", "body", "head", "html", "link", "meta", "style", "title"}
HTML_INPUT_TYPES = """hidden text search tel url email password date month week
time datetime-local number range color checkbox radio file submit image reset
button""".split()

# What characters=international has to carry, each written here on its own.
HTML_INTERNATIONAL = [
    '<p lang="pl">Zażółć gęślą jaźń.</p>',
    '<p lang="ru">Это текст на русском языке.</p>',
    '<p lang="ja">これは日本語のテキストです。</p>',
    '<p lang="ar" dir="rtl">هذا نص باللغة العربية.</p>',
    chr(0x1F600),
    chr(0x1F469) + chr(0x200D) + chr(0x1F4BB),
    "e" + chr(0x301),
    "&nbsp; &copy; &euro; &#8364; &#x1F600;",
]


def html_settings(text, shape, settings, nl):
    """What nesting, characters and elements ordered is in the file.

    Read from the TEXT rather than from a tree, for the reason the shape check
    gives: a tolerant parser builds a tree out of anything, and the two readers
    measured with the deepest pages either flatten the levels (Chromium) or
    drop them (libxml2), so a tree would report something other than the file.
    nl is what ends a line of the page, nothing when it is one line.
    """
    # ASCII digits and the declared range, checked before int(): str.isdigit
    # also says yes to "²", which int() then refuses with a traceback instead
    # of a verdict (review of #177).
    nesting = settings.get("nesting", "0")
    if not re.fullmatch(r"[0-9]{1,6}", nesting) or int(nesting) > 100000:
        fail(f"the html check was told nesting={nesting!r}, which is not a whole number from 0 to 100000")
    want = int(nesting)
    body = text
    if shape == "document":
        start = text.find("<body>" + nl)
        if start < 0:
            fail("the page has no body to look for the levels in")
        body = text[start + len("<body>" + nl):text.rfind("</body>")]
    elif settings.get("styles") == "embedded":
        # A fragment opens with its style sheet, in front of the label.
        end = body.find("</style>" + nl)
        if end < 0:
            fail("styles=embedded was ordered and the fragment has no style sheet to read past")
        body = body[end + len("</style>" + nl):]
    if re.match(r"<h1[ >]", body):
        # The label sits outside the levels, so a reader that drops the deep
        # ones still shows which file it read.
        label_end = body.find("</h1>" + nl)
        if label_end < 0:
            fail("the label heading is opened and never closed on its line")
        body = body[label_end + len("</h1>" + nl):]
    div_open, div_close = "<div>" + nl, "</div>" + nl
    opened = 0
    while body.startswith(div_open, opened * len(div_open)):
        opened += 1
    closed, end = 0, len(body)
    while end >= len(div_close) and body[end - len(div_close):end] == div_close:
        closed, end = closed + 1, end - len(div_close)
    if opened != want or closed != want:
        fail(f"nesting={want} was ordered and the content opens {opened} levels and closes {closed}")

    # The paragraphs and the pictures are looked for as written, so the style
    # attributes come off first. That they are there at all is html_styles'
    # question, asked before this one.
    bare = re.sub(r' style="[^"]*"', "", text) if settings.get("styles") == "inline" else text
    chars = settings.get("characters", "ascii")
    if chars == "international":
        for piece in HTML_INTERNATIONAL:
            if piece not in bare:
                fail(f"characters=international was ordered and the page does not carry {ascii(piece)}")
    elif chars == "ascii":
        stray = sorted({c for c in text if c != "\n" and not (" " <= c <= "~")})
        if stray:
            fail(f"characters=ascii was ordered and the page holds {[hex(ord(c)) for c in stray[:6]]}")
    else:
        fail(f"the html check was told characters={chars!r}, which is not one this tool writes")

    elements = settings.get("elements", "basic")
    names = {m.lower() for m in re.findall(r"<([a-zA-Z][a-zA-Z0-9-]*)", text)}
    if elements == "every":
        wanted = [e for e in HTML_ELEMENTS if e not in HTML_LEFT_OUT]
        if shape == "fragment":
            wanted = [e for e in wanted if e not in HTML_PAGE_ONLY]
        missing = [e for e in wanted if e not in names]
        if missing:
            fail(f"elements=every was ordered and the page has no {missing[:8]}")
        types = set(re.findall(r'<input[^>]*\btype="([a-z-]+)"', text))
        if any(t not in types for t in HTML_INPUT_TYPES):
            fail(f"elements=every was ordered and these kinds of input are missing: "
                 f"{[t for t in HTML_INPUT_TYPES if t not in types]}")
    elif elements == "basic":
        if "main" in names or "form" in names:
            fail("elements=basic was ordered and the page carries the catalogue of every element")
    else:
        fail(f"the html check was told elements={elements!r}, which is not one this tool writes")
    if "script" in names:
        fail("the page carries a script, which no setting of this format writes")
    html_links(bare, settings, nl)
    html_pictures(bare, settings, nl)


# The picture formats a page may carry and what each is called inside it - its
# extension in the alt text and its media type in the data: URL - written here
# from the formats' own declarations on 2026-10-14 rather than imported.
HTML_PICTURE_TYPES = {
    "avif": (".avif", "image/avif"), "bmp": (".bmp", "image/bmp"), "gif": (".gif", "image/gif"),
    "ico": (".ico", "image/vnd.microsoft.icon"), "jpg": (".jpg", "image/jpeg"), "jxl": (".jxl", "image/jxl"),
    "png": (".png", "image/png"), "svg": (".svg", "image/svg+xml"), "tiff": (".tiff", "image/tiff"),
    "webp": (".webp", "image/webp"),
}
# One picture's line, as the generator writes it: the base64 on one line,
# because the Nu HTML Checker calls a line break inside src an error
# (docs/HTML-3-2026-10-14.md section 1). What ends the line is added where it
# is known - a line break, or nothing on a page of one line.
HTML_PICTURE = r'<p><img alt="inline_([0-9]{4,5})(\.[a-z]+)" src="data:([a-z0-9.+/-]+);base64,([A-Za-z0-9+/=]*)"></p>'


def html_size(word):
    """A size as a recipe writes it, in units of 1024 or as a byte count."""
    match = re.fullmatch(r"([0-9]{1,15})(b|kb|mb|gb)?", word.lower())
    if not match:
        fail(f"the html check was told inline_size={word!r}, which is not a size this tool takes")
    return int(match.group(1)) * {None: 1, "b": 1, "kb": 1024, "mb": 1024 ** 2, "gb": 1024 ** 3}[match.group(2)]


def html_pictures(text, settings, nl):
    """The pictures inline ordered: as many as were asked, numbered in order,
    each of the format and size asked and each a file its own check accepts.

    TOLD, never counted from the page and believed, for the reason the shape
    check gives. The catalogue of every element carries pictures of its own,
    and they are told apart by their alt text.
    """
    count = settings.get("inline", "0")
    if not re.fullmatch(r"[0-9]{1,5}", count) or int(count) > 10000:
        fail(f"the html check was told inline={count!r}, which is not a whole number from 0 to 10000")
    kind = settings.get("inline_format", "png")
    if kind not in HTML_PICTURE_TYPES:
        fail(f"the html check was told inline_format={kind!r}, which is not a picture format")
    size = html_size(settings.get("inline_size", "8kb"))
    ext, media = HTML_PICTURE_TYPES[kind]
    found = re.findall(HTML_PICTURE + re.escape(nl), text)
    if len(found) != int(count):
        fail(f"inline={count} was ordered and the page carries {len(found)} pictures")
    if "base64," in text and text.count('<img alt="inline_') != len(found):
        fail("a picture of the page is not in a paragraph of its own in the shape this tool writes")
    import base64
    import binascii

    for n, (number, got_ext, got_media, b64) in enumerate(found, start=1):
        if int(number) != n or got_ext != ext or got_media != media:
            fail(f"picture {n} is inline_{number}{got_ext} in {got_media}, and inline_{n:04d}{ext} in {media} was ordered")
        try:
            raw = base64.b64decode(b64, validate=True)
        except binascii.Error as exc:
            fail(f"picture {n} is not base64: {exc}")
        if len(raw) != size:
            fail(f"picture {n} is {len(raw)} B, and inline_size={size} B was ordered")
        html_picture_verdict(kind, n, raw)


def html_picture_verdict(kind, n, raw):
    """One picture judged by its own format's check, and only a failure passed on.

    A check that stops on an exception is not caught here. Until 2026-11-09 it
    was, and given as a verdict about the picture (review of #178, a PNG whose
    last chunk ran to the very end). That check now refuses such a PNG itself,
    and an exception left anywhere is a fault in the checker. It has to show
    as one (CRASH in --batch), because a crash counted as a refusal is how a
    broken checker passes for a working one."""
    try:
        CHECKS[kind](raw)
    except Verdict as said:
        if said.word != "OK":
            fail(f"picture {n} is not a good {kind} file: {said.reason}")
        return
    fail(f"the {kind} check gave no verdict on picture {n}")


def html_layout(text, settings):
    """The layout formatting ordered, and what ends a line of it: a page of
    lines ends every one of them, the last included, and a page of one line
    has no line break anywhere and no newline at the end. An indented page is a
    page of lines with two spaces in front of each for every element it sits
    in - checked here line by line, and given back without them, so every check
    after this one reads the page it would read written in lines."""
    layout = settings.get("formatting", "lines")
    if layout == "minified":
        breaks = text.count("\n") + text.count("\r")
        if breaks:
            fail(f"formatting=minified was ordered and the page has {breaks} line breaks")
        return "", text
    if layout not in ("lines", "indented"):
        fail(f"the html check was told formatting={layout!r}, which is not one this tool writes")
    # Asked here and not left to the ASCII check, which sees a carriage return
    # only on a page of ASCII - one in a page of other scripts went through, and
    # a fragment of CRLF lines ended in a traceback further down (review of #179).
    if "\r" in text:
        fail(f"formatting={layout} was ordered and the page has {text.count(chr(13))} carriage returns, where its lines end in LF")
    if not text.endswith("\n") or text.count("\n") < 2:
        fail(f"formatting={layout} was ordered and the page is not lines ending in a line break")
    return "\n", html_indentation(text, layout == "indented")


HTML_VOID = {"area", "base", "br", "col", "embed", "hr", "img", "input", "link", "meta", "source", "track", "wbr"}


def html_indentation(text, indented):
    """Every line indented by the elements open where it starts - two spaces a
    level, one level fewer for a line that starts by closing one - or, on a
    page of lines, by nothing. The text of pre is text and takes none. Given
    back without the indentation.

    The depth is counted here from the tags themselves, written from the
    standard's list of void elements rather than from the generator, so the two
    cannot agree on a wrong one."""
    out, depth, in_pre = [], 0, False
    tag = re.compile(r"<(/?)([a-zA-Z][a-zA-Z0-9-]*)([^>]*)>")
    for number, line in enumerate(text[:-1].split("\n"), start=1):
        if in_pre:
            out.append(line)
        else:
            body = line.lstrip(" ")
            lead = depth - 1 if body.startswith("</") else depth
            want = 2 * max(lead, 0) if indented else 0
            if len(line) - len(body) != want:
                fail(f"line {number} is indented {len(line) - len(body)} spaces where the elements around it make {want}: {body[:40]!r}")
            out.append(body)
        for m in tag.finditer(line):
            closing, name, rest = m.group(1) == "/", m.group(2).lower(), m.group(3)
            if name in HTML_VOID or rest.endswith("/"):
                continue
            if name == "pre":
                in_pre = not closing
            depth += -1 if closing else 1
    return "\n".join(out) + "\n"


# The links links= orders, in the order a page carries them, written here from
# the setting's meaning rather than imported. Every address is relative, on a
# domain RFC 2606 keeps for examples, or one of mailto:, tel: and data:.
HTML_LINKS = [
    "#tfg-links", "page-2.html", "../folder/page-3.html", "/root/page-4.html", "?page=5",
    "https://example.com/path/page.html?a=1&amp;b=2#part", "http://example.org/",
    "//example.net/scheme-relative", "https://example.com/caf%C3%A9?q=two%20words",
    "https://xn--bcher-kva.example/", "https://example.com:8443/port",
    "mailto:someone@example.com?subject=Hello%20there", "tel:+1-555-0100", "ftp://example.com/file.txt",
    "https://example.com/files/report.pdf", "https://example.org/new", "https://example.net/sponsored",
    "data:text/plain,hello",
]
HTML_LINK_HOST = re.compile(r"^(?:[a-z]+:)?//([^/:?#]+)")
HTML_LINK_HOSTS = {"example.com", "example.net", "example.org"}


def html_links(text, settings, nl):
    """The links links= ordered: a list of them where the list is, the kinds in
    turn, and not one address that could reach a real host.

    TOLD, never counted and believed. The catalogue of every element carries
    links of its own, outside the list, which is found by its id."""
    count = settings.get("links", "0")
    if not re.fullmatch(r"[0-9]{1,7}", count) or int(count) > 1000000:
        fail(f"the html check was told links={count!r}, which is not a whole number from 0 to 1000000")
    want = int(count)
    head = '<ul id="tfg-links">' + nl
    start = text.find(head)
    if want == 0:
        if start >= 0:
            fail("links=0 was ordered and the page carries a list of links")
        return
    if start < 0:
        fail(f"links={want} was ordered and the page has no list of links")
    end = text.find("</ul>" + nl, start)
    if end < 0:
        fail(f"links={want} was ordered and the list of links is never closed")
    # The list is its links and nothing else. Read item by item, a list closed
    # only at the end of the page carried every block inside it and still
    # counted right, in the two layouts no indentation is checked in (review of
    # #185). Matches that do not overlap and add up to the whole list are the
    # whole list.
    inside = text[start + len(head):end]
    items, covered = [], 0
    for m in re.finditer(r'<li><a href="([^"]*)"[^>]*>[^<]+</a></li>' + re.escape(nl), inside):
        items.append(m.group(1))
        covered += m.end() - m.start()
    if covered != len(inside):
        fail(f"links={want} was ordered and the list of links holds something other than links")
    if len(items) != want:
        fail(f"links={want} was ordered and the list carries {len(items)} links")
    for n, href in enumerate(items):
        if href != HTML_LINKS[n % len(HTML_LINKS)]:
            fail(f"link {n + 1} goes to {href!r}, and the kinds in turn make {HTML_LINKS[n % len(HTML_LINKS)]!r}")
        host = HTML_LINK_HOST.match(href)
        if host and not (host.group(1) in HTML_LINK_HOSTS or host.group(1).endswith(".example")):
            fail(f"link {n + 1} goes to {host.group(1)}, which is not a domain kept for examples")


# The elements the style rules are for, written here from the setting's
# meaning rather than imported, and what an embedded sheet and an attribute
# must never carry: anything that names an address, which a page would fetch
# when it is opened (decision D16).
HTML_STYLED = ["h1", "h2", "p", "ul", "li", "table", "th", "td", "blockquote"]
HTML_FETCHING_CSS = re.compile(r"url\(|@import|@font-face", re.IGNORECASE)
# One declaration, a property and a value. A rule or an attribute without one
# styles nothing - "p {}", style="" and style=";;" all name an element and say
# nothing about it (review of #179).
HTML_DECLARATION = re.compile(r"[a-z-]+\s*:\s*[^;\s]")


def html_styles(text, shape, settings):
    """Where styles ordered the rules, and nowhere else.

    The catalogue of every element carries a sheet of its own in the head of a
    page and no attribute, so it is counted out rather than mistaken for what
    the setting wrote."""
    styles = settings.get("styles", "none")
    if styles not in ("none", "embedded", "inline"):
        fail(f"the html check was told styles={styles!r}, which is not one this tool writes")
    every = settings.get("elements") == "every"
    own_sheets = text.count("<style") - (1 if every and shape == "document" else 0)
    attributes = text.count(' style="')
    for css in re.findall(r"<style>(.*?)</style>", text, re.DOTALL) + re.findall(r' style="([^"]*)"', text):
        if HTML_FETCHING_CSS.search(css):
            fail(f"the styles of the page name something to fetch: {css[:80]!r}")

    if styles == "none":
        if own_sheets or attributes:
            fail(f"styles=none was ordered and the page carries {own_sheets} style sheets and {attributes} style attributes")
        return
    if styles == "embedded":
        if own_sheets != 1 or attributes:
            fail(f"styles=embedded was ordered and the page carries {own_sheets} style sheets of its own and {attributes} style attributes")
        at = text.rfind("<style>") if shape == "document" else text.find("<style>")
        sheet = text[at:text.find("</style>", at)]
        declared = {}
        # A lookbehind and not a group: on one line the brace that ends a rule
        # is all that stands before the next, and a group would eat it and
        # skip every other rule.
        for name, body in re.findall(r"(?<![a-z0-9-])([a-z0-9]+)\s*\{([^}]*)\}", sheet):
            declared[name] = declared.get(name, False) or bool(HTML_DECLARATION.search(body))
        missing = [e for e in HTML_STYLED if not declared.get(e)]
        if missing:
            fail(f"styles=embedded was ordered and the sheet has no rule that declares anything for {missing}")
        if shape == "fragment" and at != 0:
            fail("styles=embedded was ordered and the sheet is not where a fragment opens")
        if shape == "document" and not at < text.find("</head>"):
            fail("styles=embedded was ordered and the sheet is not in the head of the page")
        return
    if own_sheets:
        fail(f"styles=inline was ordered and the page carries {own_sheets} style sheets of its own")
    outside = text
    if every:
        outside = text[:text.find("<header>")] + text[text.rfind("</footer>"):]
    # The attributes are optional in the pattern, so a bare <p> is found and
    # counted as bare - and the name has to end where they start, so p does
    # not find pre nor th find thead.
    tags = re.findall(r"<(" + "|".join(HTML_STYLED) + r")(\s[^>]*)?>", outside)
    bare = [name for name, rest in tags
            if not (rest.startswith(' style="') and HTML_DECLARATION.search(rest[len(' style="'):rest.find('"', 8)]))]
    if not tags or bare:
        fail(f"styles=inline was ordered and {len(bare)} of {len(tags)} elements it is for carry no style that declares anything: {bare[:6]}")


def check_html(data, settings):
    """Balanced, the shape that was ordered, and with real blocks in it.

    HTML is the weakest format in this project for checking, and that is a
    property of the format rather than of this machine. A parser is required to
    recover from almost anything, so the tolerant reader beside this one accepts
    documents nobody would want - "it parsed" is close to no information. This
    check is written to the specification instead: the void elements below are
    the HTML5 list, everything else has to close, and an ampersand has to start
    a real entity reference.
    """
    VOID = {"area", "base", "br", "col", "embed", "hr", "img", "input",
            "link", "meta", "param", "source", "track", "wbr"}
    BLOCKS = {"p", "h1", "h2", "h3", "ul", "ol", "table", "blockquote"}

    settings = settings or {}
    # Every setting is TOLD, for the reason the shape below gives: a checker that
    # worked out what was ordered from the file would agree with whatever the
    # file turned out to be.
    if settings.get("bom", "false") not in ("true", "false"):
        fail(f"the html check was told bom={settings.get('bom')!r}, which is not true or false")
    mark = b"\xef\xbb\xbf"
    if settings.get("bom") == "true":
        if not data.startswith(mark):
            fail("a byte order mark was ordered and the file does not open with one")
        data = data[len(mark):]
    elif data.startswith(mark):
        fail("no byte order mark was ordered and the file opens with one")

    try:
        text = data.decode("utf-8")
    except UnicodeDecodeError as exc:
        fail(f"not valid UTF-8: {exc}")

    # TOLD which shape to expect, never sniffed, and this is the same lesson the
    # JSON layouts taught: a checker that worked it out from the file would
    # agree with a fragment produced where a page was ordered, and with a page
    # produced where a fragment was. Those are the two defects this setting is
    # able to cause, so guessing here would leave nothing to catch them.
    shape = settings.get("structure", "document")
    if shape not in ("document", "fragment"):
        fail(f"the html check was told structure={shape!r}, which is not one this tool writes")
    nl, flat = html_layout(text, settings)
    html_styles(flat, shape, settings)
    html_settings(flat, shape, settings, nl)

    opens = text.lower().startswith("<!doctype html>")
    closes = text.rstrip().endswith("</html>")
    if shape == "document":
        if not opens:
            fail("the document does not open with an HTML5 doctype")
        if not closes:
            fail("the document does not end with a closing html tag")
        # A title with text in it. The standard asks a title for text, and the
        # Nu HTML Checker calls an empty one an error - which every page with no
        # label had until 2026-10-15, the smallest and every --clean one (O277).
        # Found rather than matched: a lazy pattern over a page of many
        # unclosed <title> tags reads the rest of the page from each of them,
        # the quadratic shape eml_head left behind (review of #190).
        start = text.find("<title>")
        end = text.find("</title>", start) if start >= 0 else -1
        if end < 0 or not text[start + len("<title>"):end].strip():
            fail("the document has no title with text in it, which the HTML standard asks of every document")
    else:
        # A fragment is what a content field or the body of an email holds. The
        # skeleton being ABSENT is the whole of what was ordered, so its
        # presence is the failure rather than a curiosity.
        if opens:
            fail("a fragment was ordered and the file opens with a doctype, so it is a whole page")
        if closes:
            fail("a fragment was ordered and the file ends with a closing html tag")
        # By the whole name: "<head" is also the start of <header>, which the
        # catalogue of every element carries in a fragment as well.
        skeleton = re.search(r"<(html|head|body)[\s>]", text, re.IGNORECASE)
        if skeleton:
            fail(f"a fragment was ordered and the file holds <{skeleton.group(1).lower()}>, which belongs to a whole page")

    entity = re.compile(r"&(?:[a-zA-Z][a-zA-Z0-9]{1,31}|#[0-9]+|#x[0-9a-fA-F]+);")
    # A hyphen belongs to a name since the catalogue carries a custom element,
    # and a name cut at it would still balance - <tfg> opened and closed - so
    # the cut would never show.
    tag = re.compile(r"<(/?)([a-zA-Z][a-zA-Z0-9-]*)([^>]*)>")

    stack, blocks, i = [], 0, 0
    for m in tag.finditer(text):
        # Character data between the previous tag and this one.
        chunk = text[i:m.start()]
        for pos, ch in enumerate(chunk):
            if ch == "&" and not entity.match(chunk, pos):
                fail(f"a bare ampersand at offset {i + pos} - text has to escape it as &amp;")
        i = m.end()

        closing, name, rest = m.group(1) == "/", m.group(2).lower(), m.group(3)
        if name in VOID or rest.rstrip().endswith("/"):
            continue
        if closing:
            if not stack:
                fail(f"</{name}> closes an element that was never opened")
            opened = stack.pop()
            if opened != name:
                fail(f"</{name}> closes while <{opened}> is open")
        else:
            stack.append(name)
            if name in BLOCKS:
                blocks += 1

    if stack:
        fail(f"the document ends with {', '.join('<' + s + '>' for s in stack)} still open")
    if blocks == 0:
        fail("there are no block elements, so this renders as nothing")
    ok(f"{blocks} blocks, all tags balanced, shape is {shape}")


def gzip_header_end(data):
    """Where the deflate stream starts, per RFC 1952 section 2.3.

    Walked by hand rather than handed to the gzip module, because the module
    skips these fields without checking that they are terminated inside the
    file - which is exactly the class of defect this layer exists to catch.
    Returns the offset and the header comment.
    """
    if data[:2] != b"\x1f\x8b":
        fail("there is no gzip magic at the start of the file")
    if data[2] != 8:
        fail(f"the compression method is {data[2]} and deflate is 8")
    flg = data[3]
    if flg & 0xE0:
        fail(f"reserved bits are set in the flag byte ({flg:#04x})")

    at = 10
    if flg & 0x04:
        if at + 2 > len(data):
            fail("the extra field length runs past the end of the file")
        xlen = struct.unpack("<H", data[at:at + 2])[0]
        at += 2 + xlen
    if flg & 0x08:
        end = data.find(b"\x00", at)
        if end < 0:
            fail("the original name field is not terminated")
        at = end + 1
    comment = b""
    if flg & 0x10:
        end = data.find(b"\x00", at)
        if end < 0:
            fail("the header comment is not terminated")
        comment = data[at:end]
        at = end + 1
    if flg & 0x02:
        at += 2
    if at > len(data):
        fail("the gzip header runs past the end of the file")
    return at, comment


def tar_entries(tar):
    """Every ustar header, with its stored checksum verified.

    The checksum is the reason this is here. Readers accept a header whose
    checksum is wrong - GNU tar warns and carries on - so a header corrupted in
    a way that leaves the sizes intact passes a listing and fails here.
    """
    if len(tar) % 512:
        fail(f"the tar stream is {len(tar)} B, which is not whole 512 B blocks")
    if len(tar) < 1024 or tar[-1024:] != b"\x00" * 1024:
        fail("the tar stream does not end with two zero blocks")

    entries = []
    at = 0
    limit = len(tar) - 1024
    while at < limit:
        head = tar[at:at + 512]
        if head[257:263] != b"ustar\x00":
            fail(f"the header at {at} does not carry the ustar magic")

        stored = head[148:156].split(b"\x00")[0].split(b" ")[0]
        try:
            claimed = int(stored, 8)
        except ValueError:
            fail(f"the header at {at} has an unreadable checksum field")
        # The checksum is computed with its own eight bytes read as spaces.
        actual = sum(head[:148]) + sum(head[156:]) + 8 * 32
        if claimed != actual:
            fail(f"the header at {at} claims checksum {claimed} and its bytes add up to {actual}")

        name = head[:100].split(b"\x00")[0].decode("ascii", "replace")
        raw = head[124:136].split(b"\x00")[0].strip()
        try:
            size = int(raw, 8) if raw else 0
        except ValueError:
            fail(f"the entry {name} has an unreadable size field")
        entries.append((name, size))
        at += 512 + (size + 511) // 512 * 512

    if at != limit:
        fail(f"the entries end at {at} and the end of archive marker starts at {limit}")
    return entries


def check_targz(data):
    at, comment = gzip_header_end(data)

    stream = zlib.decompressobj(-zlib.MAX_WBITS)
    try:
        tar = stream.decompress(data[at:]) + stream.flush()
    except zlib.error as exc:
        fail(f"the deflate stream does not decompress: {exc}")

    # Measured 2026-08-04: four readers out of five refuse a file with anything
    # after the stream, so the trailer has to be the last eight bytes and there
    # has to be nothing behind it.
    trailer = stream.unused_data
    if len(trailer) != 8:
        fail(f"exactly 8 B of trailer should follow the stream and {len(trailer)} B do")
    crc, isize = struct.unpack("<II", trailer)
    if crc != zlib.crc32(tar) & 0xFFFFFFFF:
        fail("the CRC32 in the trailer does not match the data it covers")
    if isize != len(tar) & 0xFFFFFFFF:
        fail(f"the trailer says {isize} B uncompressed and the stream holds {len(tar)}")

    entries = tar_entries(tar)
    if b"\x00" in comment:
        fail("the header comment holds a zero byte, which ends the field early")
    ok(f"{len(entries)} entries, comment {len(comment)} B, tar {len(tar)} B")


def check_bmp(data):
    if data[:2] != b"BM":
        fail("the signature is not a BMP signature")
    if len(data) < 54:
        fail(f"the file is {len(data)} B and the two headers alone are 54 B")

    declared, offbits = struct.unpack("<I", data[2:6])[0], struct.unpack("<I", data[10:14])[0]
    # A tolerant reader never looks at this. A wrong size here is exactly the
    # kind of defect that passes every viewer and breaks a parser.
    if declared != len(data):
        fail(f"the header says the file is {declared} B and it is {len(data)} B")

    header = struct.unpack("<I", data[14:18])[0]
    if header != 40:
        fail(f"the info header is {header} B, and this generator writes the 40 B form")

    width, height = struct.unpack("<ii", data[18:26])
    planes, depth = struct.unpack("<HH", data[26:30])
    compression, image_bytes = struct.unpack("<II", data[30:38])

    if width < 1:
        fail(f"the width is {width}")
    if height == 0:
        fail("the height is zero")
    if planes != 1:
        fail(f"the header declares {planes} colour planes and a BMP has one")
    if depth not in (1, 4, 8, 16, 24, 32):
        fail(f"the header declares {depth} bits per pixel")
    if compression != 0:
        fail(f"the header declares compression {compression} and this generator writes none")

    rows = abs(height)
    stride = (width * depth + 31) // 32 * 4
    if image_bytes not in (0, stride * rows):
        fail(f"the header says the pixels are {image_bytes} B and the geometry gives {stride * rows} B")
    if offbits < 54:
        fail(f"the pixels are said to start at {offbits}, inside the headers")
    if offbits + stride * rows > len(data):
        fail(f"the pixels run to {offbits + stride * rows} and the file ends at {len(data)}")

    # The padding stands in front of the pixels, in the gap bfOffBits points
    # past, and in a file laid out for a cut partly behind them, where no field
    # points (internal/format/bmp/cut.go).
    gap = offbits - 54
    behind = len(data) - offbits - stride * rows
    ok(f"{width}x{rows}, {depth} bit, stride {stride} B, gap {gap} B, {behind} B behind the pixels, size field agrees")


def gif_blocks(data, pos):
    """Walk a chain of sub blocks and return where it ends."""
    while True:
        if pos >= len(data):
            fail("a chain of sub blocks runs off the end of the file")
        size = data[pos]
        pos += 1
        if size == 0:
            return pos
        if pos + size > len(data):
            fail(f"a sub block of {size} B runs past the end of the file")
        pos += size


def check_gif(data):
    if data[:6] not in (b"GIF87a", b"GIF89a"):
        fail("the signature is not a GIF signature")
    if len(data) < 14:
        fail(f"the file is {len(data)} B and the screen descriptor alone needs 13 B")

    width, height, packed = struct.unpack("<HHB", data[6:11])
    pos = 13
    table = 0
    if packed & 0x80:
        table = 3 * (1 << ((packed & 0x07) + 1))
        pos += table
        if pos > len(data):
            fail(f"the colour table of {table} B runs past the end of the file")

    images, extensions, comment = 0, 0, 0
    while True:
        if pos >= len(data):
            fail("the file ends with no trailer")
        marker = data[pos]
        pos += 1
        if marker == 0x3B:
            break
        if marker == 0x21:
            if pos >= len(data):
                fail("an extension has no label")
            label = data[pos]
            pos += 1
            if label == 0xFE:
                start = pos
                pos = gif_blocks(data, pos)
                comment += pos - start - 1
            else:
                pos = gif_blocks(data, pos)
            extensions += 1
            continue
        if marker == 0x2C:
            if pos + 9 > len(data):
                fail("an image descriptor runs past the end of the file")
            local = data[pos + 8]
            pos += 9
            if local & 0x80:
                pos += 3 * (1 << ((local & 0x07) + 1))
            if pos >= len(data):
                fail("an image has no code size")
            pos += 1
            pos = gif_blocks(data, pos)
            images += 1
            continue
        fail(f"the byte {marker:#04x} at offset {pos - 1} is not a block marker")

    # A tolerant reader stops at the trailer and never looks further. Bytes
    # after it are outside the data stream, so a file carrying them is not the
    # file it claims to be.
    if pos != len(data):
        fail(f"the trailer is at {pos - 1} and the file holds {len(data) - pos} B after it")
    if images < 1:
        fail("there is no image block")
    ok(f"{width}x{height}, table {table} B, {images} image(s), "
       f"{extensions} extension(s), {comment} B of comment")


def check_ico(data):
    if len(data) < 6:
        fail(f"the file is {len(data)} B and the directory header alone is 6 B")
    reserved, kind, count = struct.unpack("<HHH", data[:6])
    if reserved != 0:
        fail(f"the reserved field is {reserved} and it has to be zero")
    if kind != 1:
        fail(f"the type is {kind} and an icon is 1")
    if count < 1:
        fail("the directory says it holds no images")
    if 6 + 16 * count > len(data):
        fail(f"the directory of {count} entries runs past the end of the file")

    described = []
    for i in range(count):
        at = 6 + 16 * i
        side_w, side_h = data[at], data[at + 1]
        length, offset = struct.unpack("<II", data[at + 8:at + 16])
        want_w = side_w if side_w else 256
        want_h = side_h if side_h else 256
        if offset < 6 + 16 * count:
            fail(f"image {i} starts at {offset}, inside the directory")
        if offset + length > len(data):
            fail(f"image {i} runs to {offset + length} and the file ends at {len(data)}")
        blob = data[offset:offset + length]
        described.append((want_w, want_h, len(blob), inside_icon(i, blob, want_w, want_h)))

    shapes = ", ".join(f"{w}x{h} {kindname} {n} B" for w, h, n, kindname in described)
    ok(f"{count} image(s): {shapes}")


def inside_icon(index, blob, want_w, want_h):
    """Say what sits inside one directory entry, and check it against the entry."""
    if blob[:8] == b"\x89PNG\r\n\x1a\n":
        if len(blob) < 24 or blob[12:16] != b"IHDR":
            fail(f"image {index} starts like a PNG and has no IHDR")
        w, h = struct.unpack(">II", blob[16:24])
        if (w, h) != (want_w, want_h):
            fail(f"the directory says image {index} is {want_w}x{want_h} and the PNG inside is {w}x{h}")
        return "png"

    if len(blob) < 40:
        fail(f"image {index} is {len(blob)} B, too small for a bitmap header")
    header = struct.unpack("<I", blob[:4])[0]
    if header != 40:
        fail(f"image {index} has a {header} B bitmap header, and 40 B is the form icons use")
    w, h = struct.unpack("<ii", blob[4:12])
    depth = struct.unpack("<H", blob[14:16])[0]
    # The height of an embedded bitmap counts the colour rows and the mask
    # rows together, so it is twice the height the directory states. Getting
    # this wrong gives an icon that draws upside down or half transparent, and
    # no reader complains about the header itself.
    if w != want_w:
        fail(f"the directory says image {index} is {want_w} wide and the bitmap says {w}")
    if h != want_h * 2:
        fail(f"the bitmap for image {index} declares height {h} and it has to be twice {want_h}")
    colour = (w * depth + 31) // 32 * 4 * want_h
    mask = (w + 31) // 32 * 4 * want_h
    if 40 + colour + mask != len(blob):
        fail(f"image {index} needs {40 + colour + mask} B for header, pixels and mask and holds {len(blob)}")
    return f"{depth} bit bitmap"


OPC_NS_CT = "{http://schemas.openxmlformats.org/package/2006/content-types}"
OPC_NS_REL = "{http://schemas.openxmlformats.org/package/2006/relationships}"

# Measured 2026-08-19: a reader stops accepting the package above this.
OPC_COMMENT_LIMIT = 512


def opc_open(data):
    import io as _io
    import zipfile
    try:
        return zipfile.ZipFile(_io.BytesIO(data))
    except Exception as exc:
        fail("the package is not a readable ZIP: %s" % exc)


def opc_check(data, roots, kind, key):
    """Checks every OOXML package has to pass, whatever is inside it.

    Written to the packaging specification rather than to what a viewer will
    put up with. Two of these were found the hard way and neither is visible to
    a ZIP tool: an entry carrying its sizes after the data instead of in the
    header, which LibreOffice's Writer and Impress filters refuse while its Calc
    filter accepts, and an archive comment above 512 B, which every ZIP reader
    accepts and no OOXML reader does.
    """
    import xml.etree.ElementTree as ET

    # The ZIP layer first, the same walk a plain archive gets. Python's own
    # reader finds the central directory by searching back from the end, so
    # bytes after the comment and a local header that is not there both reach
    # the checks below unnoticed, or stop them with an exception instead of a
    # verdict (measured 2026-11-09).
    zip_structure(data)
    z = opc_open(data)
    names = [i.filename for i in z.infolist()]

    if len(z.comment) > OPC_COMMENT_LIMIT:
        fail("the archive comment is %d B and a reader stops at %d B"
             % (len(z.comment), OPC_COMMENT_LIMIT))

    for info in z.infolist():
        if info.flag_bits & 0x08:
            fail("the entry %s carries its sizes after the data instead of in "
                 "the header, which an Office reader refuses" % info.filename)

    if "[Content_Types].xml" not in names:
        fail("there is no [Content_Types].xml, so nothing says what the parts are")
    if "_rels/.rels" not in names:
        fail("there is no _rels/.rels, so nothing points at the document")

    try:
        types = ET.fromstring(opc_part(z, "[Content_Types].xml"))
    except ET.ParseError as exc:
        fail("[Content_Types].xml is not well formed: %s" % exc)

    defaults = {e.get("Extension", "").lower(): e.get("ContentType")
                for e in types.findall(OPC_NS_CT + "Default")}
    overrides = {e.get("PartName"): e.get("ContentType")
                 for e in types.findall(OPC_NS_CT + "Override")}

    for part, ct in overrides.items():
        if part.lstrip("/") not in names:
            fail("the content types name %s and the package does not hold it" % part)
        if not ct:
            fail("the content types give %s no type" % part)

    # Every part needs a type, from an override or from its extension. The
    # reader measured here does not check this - the specification does.
    for name in names:
        if name.endswith("/"):
            continue
        ext = name.rsplit(".", 1)[-1].lower() if "." in name else ""
        if ("/" + name) in overrides:
            continue
        if ext in defaults:
            continue
        fail("the part %s has no content type, by override or by extension" % name)

    roots_found = []
    for name in names:
        if not name.endswith(".xml") and not name.endswith(".rels"):
            continue
        try:
            root = ET.fromstring(opc_part(z, name))
        except ET.ParseError as exc:
            fail("the part %s is not well formed XML: %s" % (name, exc))
        roots_found.append((name, root.tag))

    # Relationship targets have to exist, or a reader follows a link to nothing.
    for name in names:
        if not name.endswith(".rels"):
            continue
        base = name.rsplit("_rels/", 1)[0]
        rels = ET.fromstring(opc_part(z, name))
        for rel in rels.findall(OPC_NS_REL + "Relationship"):
            if rel.get("TargetMode") == "External":
                continue
            target = rel.get("Target", "")
            resolved = opc_resolve(base, target)
            if resolved not in names:
                fail("%s points at %s and the package does not hold it"
                     % (name, resolved))

    for want in roots:
        if want not in names:
            fail("a %s needs %s and the package does not hold it" % (kind, want))

    padding = [i for i in z.infolist() if i.filename.startswith("tfg/")]
    pad = padding[0].file_size if padding else 0
    try:
        read = opc_readback(data, key)
    except SystemExit:
        raise
    except Exception as exc:
        # A reader refusing the package is a verdict about the package, and it
        # has to read as one. Letting the exception out gave a stack trace and
        # "the checker said nothing useful", which names the wrong culprit.
        fail("an independent reader would not read the package: %s: %s"
             % (type(exc).__name__, str(exc)[:120]))
    ok("%s, %d parts, %d B of padding, comment %d B, %s"
       % (kind, len(names), pad, len(z.comment), read))


def opc_part(z, name):
    """The bytes of one part, or a verdict when the archive will not give them.

    A part whose checksum does not match, whose compressed data ends early, or
    whose compression method no reader knows is a defect in the package, and
    it has to read as one rather than as a stack trace from the ZIP reader.
    Office packages are written with deflate or stored entries only.

    Any other method is named here rather than left to the ZIP reader, whose
    words for it differ between versions: 3.14 says the method is not
    supported, 3.15 that the central directory and the local header disagree
    (measured on 2026-12-15).
    """
    import zipfile
    method = z.getinfo(name).compress_type
    if method not in (zipfile.ZIP_STORED, zipfile.ZIP_DEFLATED):
        fail("the part %s cannot be read from the archive: its compression method is %d, "
             "and an Office package uses 0 (stored) or 8 (deflate)" % (name, method))
    try:
        return z.read(name)
    except (zipfile.BadZipFile, zlib.error, EOFError, NotImplementedError) as exc:
        fail("the part %s cannot be read from the archive: %s" % (name, exc))


def opc_resolve(base, target):
    """Turns a relationship target into a path inside the package."""
    import posixpath
    if target.startswith("/"):
        return target.lstrip("/")
    return posixpath.normpath(posixpath.join(base, target)).replace("\\", "/")



def opc_readback(data, key):
    """Czyta pakiet NIEZALEZNA implementacja OPC i sprawdza, ze cos w nim jest.

    Do 2026-08-19 czytnik OOXML na tej maszynie byl jeden - LibreOffice - i to
    bylo zapisane jako najslabszy pomiar w projekcie. Wlasciciel doinstalowal
    python-docx, openpyxl i python-pptx, czyli trzy osobne implementacje, zadna
    nie dzielaca kodu z LibreOffice ani ze soba.

    Stoi to tutaj, a nie wsrod wyrocznie, z powodu, ktory warto znac: format
    deklaruje JEDNA wyrocznie (`Descriptor.Oracle`), a to pole wychodzi do
    `tfg formats --json`, wiec poszerzenie go jest zmiana nosna. Warstwa
    strukturalna juz biegnie per format i pyta „czy plik jest naprawde dobrze
    zbudowany" - a biblioteka odmawiajaca odczytu odpowiada dokladnie na to.

    Brak biblioteki NIE jest porazka. Zostaje wtedy nazwany w wyniku, zeby
    przebieg, ktory sprawdzil mniej, nie wygladal jak ten, ktory sprawdzil
    wszystko.
    """
    import io as _io

    if key == "docx":
        try:
            from docx import Document
        except ImportError:
            return "no reader: python-docx"
        texts = [p.text for p in Document(_io.BytesIO(data)).paragraphs]
        if not texts:
            fail("python-docx otworzyl dokument i nie znalazl w nim ani jednego akapitu")
        return "python-docx odczytal %d akapit(ow)" % len(texts)

    if key == "xlsx":
        try:
            from openpyxl import load_workbook
        except ImportError:
            return "no reader: openpyxl"
        book = load_workbook(_io.BytesIO(data), read_only=True)
        sheet = book[book.sheetnames[0]]
        rows = sum(1 for _ in sheet.iter_rows(values_only=True))
        book.close()
        if rows < 1:
            fail("openpyxl otworzyl skoroszyt i nie znalazl w nim ani jednego wiersza")
        return "openpyxl odczytal %d wiersz(y)" % rows

    if key == "pptx":
        try:
            from pptx import Presentation
        except ImportError:
            return "no reader: python-pptx"
        deck = Presentation(_io.BytesIO(data))
        # Chodzimy po KSZTALTACH kazdego slajdu, nie po ich liczbie. Zmierzone
        # 2026-08-19: python-pptx liczy slajdy z `presentation.xml` i nigdy nie
        # zaglada do samej czesci slajdu, wiec slajd podmieniony na `<nonsense/>`
        # przechodzil. To ta sama klasa co „otwarcie to nie odczyt" przy
        # obrazach, gdzie dopiero porownanie pikseli nazwalo tolerancyjnych.
        slides, shapes = 0, 0
        for slide in deck.slides:
            slides += 1
            for shape in slide.shapes:
                shapes += 1
        if slides < 1:
            fail("python-pptx otworzyl prezentacje i nie znalazl w niej ani jednego slajdu")
        if shapes < 1:
            fail("python-pptx przeszedl po %d slajdzie(ach) i nie znalazl na nich ani jednego ksztaltu" % slides)
        return "python-pptx odczytal %d slajd(ow) i %d ksztalt(ow)" % (slides, shapes)

    return "brak niezaleznego czytnika"

def check_jpg(data):
    """JPEG walked segment by segment, against the specification.

    The tolerant readers are worth very little here and that is measured, not
    assumed (MVP-FORMATS.md 2.10). Of six deliberately broken files, GDI+ and
    exiftool called four of them fine - a flipped byte in the scan, bytes
    injected into the scan, a missing end marker and a file cut in half - and
    ffprobe accepted one whose signature was not even a JPEG signature. So
    this layer carries most of the weight for this format.

    What it asks that no reader here does: every segment length has to be
    consistent with where the next marker actually is, and nothing may follow
    the end of image marker.
    """
    if data[:2] != b"\xFF\xD8":
        fail("the file does not start with the start of image marker")
    if data[-2:] != b"\xFF\xD9":
        fail("the file does not end with the end of image marker")

    pos, segments, comments, comment_bytes = 2, 0, 0, 0
    scans, width, height = 0, None, None

    while pos + 1 < len(data):
        if data[pos] != 0xFF:
            fail(f"a marker was expected at offset {pos} and the file holds {data[pos]:#04x}")
        marker = data[pos + 1]

        if marker == 0xD8:
            fail(f"a second start of image marker at offset {pos}")
        if marker == 0xD9:
            pos += 2
            break
        if marker == 0x01 or 0xD0 <= marker <= 0xD7:
            # Markers that carry no payload at all.
            pos += 2
            continue

        if pos + 4 > len(data):
            fail(f"the segment at offset {pos} has no room for its length")
        length = struct.unpack(">H", data[pos + 2:pos + 4])[0]
        if length < 2:
            fail(f"the segment at offset {pos} declares a length of {length}, and the field counts itself")
        end = pos + 2 + length
        if end > len(data):
            fail(f"the segment at offset {pos} declares {length} B and the file ends after {len(data) - pos - 2}")

        segments += 1
        if marker == 0xFE:
            comments += 1
            comment_bytes += length - 2
        if marker in (0xC0, 0xC1, 0xC2, 0xC3) and length >= 7:
            height, width = struct.unpack(">HH", data[pos + 5:pos + 9])

        pos = end

        if marker == 0xDA:
            scans += 1
            # The entropy coded data has no length of its own. It ends at the
            # first marker that is neither a stuffed FF00 nor a restart.
            scan = pos
            while scan + 1 < len(data):
                if data[scan] != 0xFF:
                    scan += 1
                    continue
                nxt = data[scan + 1]
                if nxt == 0x00 or 0xD0 <= nxt <= 0xD7 or nxt == 0xFF:
                    scan += 2 if nxt != 0xFF else 1
                    continue
                break
            if scan + 1 >= len(data):
                fail("the scan runs to the end of the file without a closing marker")
            pos = scan

    if pos != len(data):
        fail(f"the end of image marker is at {pos} and {len(data) - pos} B follow it")
    if scans < 1:
        fail("there is no scan, so the file carries no image data")
    if width is None:
        fail("there is no frame header, so nothing says how large the picture is")
    ok(f"{width}x{height}, {segments} segments, {scans} scan(s), "
       f"{comments} comment(s) carrying {comment_bytes} B")


def check_tiff(data):
    # This layer earns more at TIFF than anywhere else, and that is measured
    # rather than assumed. On 2026-08-29 six deliberately broken files went
    # through five readers: a StripByteCounts announcing half the pixel data
    # was accepted by FOUR of them - Pillow, exiftool, WIC and GDI+ - and
    # caught only by x/image. A reader that decodes the image it can find does
    # not have to care that the directory lied about how much there was.
    if data[:2] != b"II":
        fail("the byte order mark is not II, and this generator writes little-endian only")
    if len(data) < 8:
        fail(f"the file is {len(data)} B and the header alone is 8 B")

    magic = struct.unpack("<H", data[2:4])[0]
    if magic != 42:
        fail(f"the magic number is {magic} and a TIFF says 42")

    ifd_at = struct.unpack("<I", data[4:8])[0]
    # TIFF 6.0: the directory "must begin on a word boundary", and a value
    # outside its entry "is expected to begin on a word boundary". Readers take
    # an odd one, so only a check written to the specification sees it (O342).
    if ifd_at % 2:
        fail(f"the directory starts on byte {ifd_at}, and TIFF 6.0 starts it on a word boundary")
    if ifd_at + 2 > len(data):
        fail(f"the directory is said to start at {ifd_at} and the file ends at {len(data)}")

    count = struct.unpack("<H", data[ifd_at:ifd_at + 2])[0]
    if count < 1:
        fail("the directory holds no entries")
    end = ifd_at + 2 + 12 * count + 4
    if end > len(data):
        fail(f"a directory of {count} entries runs to {end} and the file ends at {len(data)}")

    sizes = {1: 1, 2: 1, 3: 2, 4: 4, 5: 8, 7: 1}
    tags, previous, values_end = {}, -1, end
    for i in range(count):
        at = ifd_at + 2 + 12 * i
        tag, kind, n = struct.unpack("<HHI", data[at:at + 8])
        raw = data[at + 8:at + 12]
        # The specification requires ascending tag order and readers rely on
        # it. Nothing that merely decodes the picture would notice.
        if tag <= previous:
            fail(f"entry {i} has tag {tag} after tag {previous}, and a directory is in ascending order")
        previous = tag
        width = sizes.get(kind)
        if width is None:
            fail(f"entry {i} declares data type {kind}, which is not one this generator writes")
        total = width * n
        if total > 4:
            off = struct.unpack("<I", raw)[0]
            if off % 2:
                fail(f"the value of tag {tag} starts on byte {off}, and TIFF 6.0 starts it on a word boundary")
            if off + total > len(data):
                fail(f"the value of tag {tag} runs to {off + total} and the file ends at {len(data)}")
            value = data[off:off + total]
            values_end = max(values_end, off + total)
        else:
            value = raw[:total]
        tags[tag] = (kind, n, value)

    nxt = struct.unpack("<I", data[ifd_at + 2 + 12 * count:end])[0]
    if nxt != 0:
        fail(f"the directory points at another one at {nxt}, and this generator writes a single page")

    def one(tag, name):
        if tag not in tags:
            fail(f"the directory has no {name}")
        kind, n, value = tags[tag]
        if n != 1:
            fail(f"{name} has {n} values and it should have one")
        return struct.unpack("<H", value)[0] if kind == 3 else struct.unpack("<I", value)[0]

    width = one(256, "ImageWidth")
    height = one(257, "ImageLength")
    compression = one(259, "Compression")
    photometric = one(262, "PhotometricInterpretation")
    offset = one(273, "StripOffsets")
    samples = one(277, "SamplesPerPixel")
    counts = one(279, "StripByteCounts")

    if width < 1 or height < 1:
        fail(f"the picture is {width}x{height}")
    if compression != 1:
        fail(f"the directory declares compression {compression} and this generator writes none")
    if photometric != 2:
        fail(f"the directory declares photometric {photometric} and this generator writes RGB")
    if samples != 3:
        fail(f"the directory declares {samples} samples per pixel and this generator writes three")

    if 258 not in tags:
        fail("the directory has no BitsPerSample")
    bits = tags[258][2]
    if len(bits) != samples * 2:
        fail(f"BitsPerSample carries {len(bits)} B for {samples} samples")
    for i in range(samples):
        depth = struct.unpack("<H", bits[i * 2:i * 2 + 2])[0]
        if depth != 8:
            fail(f"sample {i} is {depth} bits and this generator writes eight")

    # The defect four readers of five let through: the directory saying the
    # pixels are one length while the geometry says another.
    expected = width * height * samples
    if counts != expected:
        fail(f"the directory says the pixels are {counts} B and {width}x{height} at {samples} bytes is {expected} B")
    if offset < 8:
        fail(f"the pixels are said to start at {offset}, inside the header")
    if offset + counts > len(data):
        fail(f"the pixels run to {offset + counts} and the file ends at {len(data)}")
    # The generator writes one of two layouts. A file nothing cuts has its
    # padding in front of the pixels and the directory right behind them, so
    # the pixels end where the directory begins. A file a damage will cut has
    # the directory and its values right behind the header, and the padding
    # split around the pixels (internal/format/tiff/cut.go). Anything else is a
    # file this generator does not write.
    if ifd_at == 8:
        if offset < values_end:
            fail(f"the pixels start at {offset}, inside the directory and its values, which run to {values_end}")
        layout = (f"the directory first, {offset - values_end} B in front of the pixels and "
                  f"{len(data) - offset - counts} B behind them")
    elif offset + counts == ifd_at:
        layout = f"gap {offset - 8} B"
    else:
        fail(f"the pixels end at {offset + counts} and the directory begins at {ifd_at}")

    ok(f"{width}x{height}, {samples * 8} bit, uncompressed, {layout}, "
       f"{count} entries in one directory, byte counts agree with the geometry")


def check_docx(data):
    opc_check(data, ["word/document.xml"], "Word document", "docx")


def check_xlsx(data):
    opc_check(data, ["xl/workbook.xml"], "Excel workbook", "xlsx")


def check_pptx(data):
    opc_check(data, ["ppt/presentation.xml",
                     "ppt/slideMasters/slideMaster1.xml",
                     "ppt/slideLayouts/slideLayout1.xml",
                     "ppt/theme/theme1.xml"], "PowerPoint presentation", "pptx")


def check_webp(data):
    if data[:4] != b"RIFF" or data[8:12] != b"WEBP":
        fail("the signature is not a WebP signature")
    if len(data) < 20:
        fail(f"the file is {len(data)} B and the container alone needs 20 B")

    declared = struct.unpack("<I", data[4:8])[0]
    # Everything the RIFF size covers, plus whatever sits after it. This
    # generator puts one to seven bytes there on purpose, because a chunk
    # block always costs an even number and half of every size would
    # otherwise be unreachable. More than seven means the padding went to the
    # wrong place, which no viewer would ever complain about.
    payload_end = 8 + declared
    if payload_end > len(data):
        fail(f"the header says the payload runs to {payload_end} and the file is {len(data)} B")
    trailing = len(data) - payload_end
    if trailing > 7:
        fail(f"{trailing} B sit after the RIFF payload, and only the odd byte belongs there - "
             "the bulk of the padding belongs in a chunk")

    pos, chunks = 12, []
    while pos + 8 <= payload_end:
        tag = data[pos:pos + 4]
        size = struct.unpack("<I", data[pos + 4:pos + 8])[0]
        end = pos + 8 + size
        if end > payload_end:
            fail(f"the chunk {tag.decode('latin1')!r} says {size} B and only "
                 f"{payload_end - pos - 8} B are left")
        chunks.append((tag, pos + 8, size))
        pos = end + (size & 1)

    if pos != payload_end:
        fail(f"the chunks end at {pos} and the payload ends at {payload_end}")
    tags = [t for t, _, _ in chunks]
    seen = [t.decode("latin1") for t in tags]
    if tags.count(b"VP8L") != 1 or b"VP8 " in tags:
        fail(f"the file carries the chunks {seen}, and a still lossless WebP has one VP8L chunk")
    picture = tags.index(b"VP8L")
    _, at, size = chunks[picture]
    # The signature byte and the four that carry the picture's size come
    # first. A chunk shorter than that has no header to read, and reading it
    # anyway would take the next chunk's bytes, or none, for it.
    if size < 5:
        fail(f"the VP8L chunk carries {size} B and its header alone is 5 B")
    if data[at] != 0x2F:
        fail("the lossless stream does not start with its signature byte")
    bits = struct.unpack("<I", data[at + 1:at + 5])[0]
    width, height = (bits & 0x3FFF) + 1, ((bits >> 14) & 0x3FFF) + 1

    # RFC 9649 has the simple format carry the VP8L chunk and nothing in front
    # of it (section 2.6), and lets unknown chunks of the extended one, which
    # opens with a VP8X chunk, appear out of order (section 2.7). The generator
    # writes the extended format only for a file a damage will cut, with
    # padding in front of the picture (internal/format/webp/cut.go). Eight
    # decoders of ten refuse a chunk in front of the picture without the VP8X
    # (docs/TRUNCATE-2026-11-11.md section 15.3).
    if b"VP8X" in tags:
        if tags.index(b"VP8X") != 0 or tags.count(b"VP8X") != 1:
            fail(f"the chunks are {seen}, and the VP8X chunk stands first and once")
        _, at, size = chunks[0]
        if size != 10:
            fail(f"the VP8X chunk is {size} B and it carries 10")
        if data[at:at + 4] != bytes(4):
            fail("the VP8X chunk claims a colour profile, alpha, metadata or animation the file does not carry")
        canvas = (int.from_bytes(data[at + 4:at + 7], "little") + 1, int.from_bytes(data[at + 7:at + 10], "little") + 1)
        if canvas != (width, height):
            fail(f"the VP8X canvas is {canvas[0]}x{canvas[1]} and the picture is {width}x{height}")
        form, private = "extended", len(tags) - 2
    else:
        if picture != 0:
            fail(f"the chunks are {seen}: something stands in front of the picture without a VP8X chunk first")
        form, private = "simple", len(tags) - 1

    ok(f"riff {declared} B, {form} format, chunks {seen}, {private} private, {trailing} B after the payload")


def iso_boxes(data, start, end, depth=0):
    """Walks one level of the box tree and yields (name, payload start, payload end).

    Shared by AVIF and JPEG XL, which both sit in ISO base media boxes.
    """
    pos = start
    while pos + 8 <= end:
        size = struct.unpack(">I", data[pos:pos + 4])[0]
        name = data[pos + 4:pos + 8]
        body = pos + 8
        if size == 1:
            if pos + 16 > end:
                fail("a box says its length is written in 64 bits and the file ends first")
            size = struct.unpack(">Q", data[pos + 8:pos + 16])[0]
            body = pos + 16
        elif size == 0:
            size = end - pos
        if size < body - pos:
            fail(f"the box {name.decode('latin1')!r} declares {size} B, which is shorter than its own header")
        stop = pos + size
        if stop > end:
            fail(f"the box {name.decode('latin1')!r} runs to {stop} and its parent ends at {end}")
        yield name, body, stop
        pos = stop
    if pos != end:
        fail(f"the boxes end at {pos} and the area they sit in ends at {end}")


def check_avif(data):
    if len(data) < 16:
        fail(f"the file is {len(data)} B and the smallest container needs more than that")

    top = list(iso_boxes(data, 0, len(data)))
    if not top:
        fail("the file carries no boxes at all")

    names = [n.decode("latin1") for n, _, _ in top]
    if names[0] != "ftyp":
        fail(f"the first box is {names[0]!r} and every ISO base media file starts with ftyp")

    _, ftyp_start, ftyp_end = top[0]
    if ftyp_end - ftyp_start < 8:
        fail("the ftyp box is too short to carry a brand")
    brands = [data[ftyp_start:ftyp_start + 4]]
    for at in range(ftyp_start + 8, ftyp_end, 4):
        brands.append(data[at:at + 4])
    if b"avif" not in brands:
        fail("no box says this file is an AVIF - the brand avif is in neither the major brand nor the compatible ones")

    if names.count("meta") != 1:
        fail(f"the file carries {names.count('meta')} meta boxes and an AVIF has one")
    if names.count("mdat") < 1:
        fail("the file carries no mdat box, so there is nothing for the picture to be stored in")

    # The metadata has to say what the item is and where it lives. Without
    # these a reader has a container and no picture, which is exactly the
    # shape a padding channel written to the wrong place would produce.
    meta_start, meta_end = next((s, e) for n, s, e in top if n == b"meta")
    inner = [n.decode("latin1") for n, _, _ in iso_boxes(data, meta_start + 4, meta_end)]
    for needed in ("hdlr", "pitm", "iloc", "iinf", "iprp"):
        if needed not in inner:
            fail(f"the meta box has no {needed} box, so it does not say {AVIF_MEANING[needed]}")

    # Padding stands after the picture data, and a file laid out for a cut puts
    # part of it right in front of the picture data too
    # (docs/TRUNCATE-2026-11-11.md section 13) - nowhere else.
    free_bytes = 0
    mdat_at = names.index("mdat")
    for i, (name, start, stop) in enumerate(top):
        if name == b"free":
            free_bytes += stop - start + 8
            if i < mdat_at and any(n != b"free" for n, _, _ in top[i + 1:mdat_at]):
                fail("a free box sits in front of the picture data with other boxes between them, and this generator "
                     "puts padding right in front of the picture data or after it")

    # The item locations give the picture's place in bytes from the start of
    # the file, so padding in front of it moves them. Each has to land inside
    # the media data.
    iloc = next((s, e) for n, s, e in iso_boxes(data, meta_start + 4, meta_end) if n == b"iloc")
    media = [(s, e) for n, s, e in top if n == b"mdat"]
    for at, length in iloc_extents(data, *iloc):
        if not any(s <= at and at + length <= e for s, e in media):
            fail(f"an item location gives {length} B at {at}, which is not inside the media data at {media}")

    ok(f"boxes {names}, brands {[b.decode('latin1') for b in brands]}, {free_bytes} B of free")


def iloc_extents(data, start, stop):
    """The places in this file an item location box's payload between start and
    stop gives, as (offset, length) - ISO 14496-12 section 8.11.3, versions 0
    to 2. Places in other files or in idat are left out."""
    b = data[start:stop]
    if len(b) < 8 or b[0] > 2:
        fail("the item location box is too short or in a version this does not read")
    version = b[0]
    off_size, len_size, base_size = b[4] >> 4, b[4] & 15, b[5] >> 4
    index_size = b[5] & 15 if version in (1, 2) else 0
    at = 6

    def field(n):
        nonlocal at
        if at + n > len(b):
            fail("the item location box ends inside a field")
        v = int.from_bytes(b[at:at + n], "big")
        at += n
        return v

    places = []
    for _ in range(field(4 if version == 2 else 2)):
        field(4 if version == 2 else 2)
        method = field(2) & 15 if version in (1, 2) else 0
        field(2)
        base = field(base_size)
        for _ in range(field(2)):
            field(index_size)
            offset, length = field(off_size), field(len_size)
            if method == 0:
                places.append((base + offset, length))
    if at != len(b):
        fail("the item location box carries bytes its fields do not account for")
    return places


JXL_SIGNATURE = b"\x00\x00\x00\x0cJXL \x0d\x0a\x87\x0a"


def check_jxl(data):
    """A JPEG XL in the container form this generator writes.

    Two shapes are legal for the format - a bare codestream starting FF 0A, and
    the container. This tool always writes the container, because that is where
    a free box can live, so a bare codestream here means the writer changed and
    the padding went somewhere undefined.
    """
    if len(data) < len(JXL_SIGNATURE) + 8:
        fail(f"the file is {len(data)} B and the smallest container needs more than that")

    if data[:2] == b"\xff\x0a":
        fail("the file is a bare codestream, and this generator writes the container form")
    if data[:len(JXL_SIGNATURE)] != JXL_SIGNATURE:
        fail("the file does not open with the JPEG XL signature box")

    top = list(iso_boxes(data, 0, len(data)))
    names = [n.decode("latin1") for n, _, _ in top]
    if names[0] != "JXL ":
        fail(f"the first box is {names[0]!r} and a JPEG XL container starts with the signature box")
    if len(names) < 2 or names[1] != "ftyp":
        fail("the signature box is not followed by ftyp, so nothing says what this file is")

    _, ftyp_start, ftyp_end = top[1]
    if ftyp_end - ftyp_start < 8:
        fail("the ftyp box is too short to carry a brand")
    brands = [data[ftyp_start:ftyp_start + 4]]
    for at in range(ftyp_start + 8, ftyp_end, 4):
        brands.append(data[at:at + 4])
    if brands[0] != b"jxl ":
        fail(f"the major brand is {brands[0]!r} and a JPEG XL says jxl ")
    # Measured 2026-08-31: libjxl refuses the file when the compatible brand is
    # missing, while the pure Go decoder accepts it. The stricter reader is the
    # one worth writing for, so this checker asks for it too.
    if b"jxl " not in brands[1:]:
        fail("ftyp names no compatible brand jxl , which libjxl refuses")

    if names.count("jxlc") != 1:
        fail(f"the file carries {names.count('jxlc')} jxlc boxes and this generator writes one")

    _, code_start, code_end = next((n, s, e) for n, s, e in top if n == b"jxlc")
    if data[code_start:code_start + 2] != b"\xff\x0a":
        fail("the jxlc box does not start with the codestream signature FF 0A")

    # Padding stands in skip boxes right in front of the codestream, and a file
    # laid out for a cut puts part of it behind the codestream, past the cut
    # (docs/TRUNCATE-2026-11-11.md section 13) - nowhere else. Never a free
    # box: ffmpeg takes a JPEG XL with one in its first two kilobytes for a
    # movie (O341).
    free_bytes = 0
    code_at = names.index("jxlc")
    for i, (name, start, stop) in enumerate(top):
        if name == b"free":
            fail("the file carries a free box, and this generator pads a JPEG XL with skip boxes, which ffmpeg "
                 "does not take for a movie")
        if name == b"skip":
            free_bytes += stop - start + 8
            if i < code_at and any(n != b"skip" for n, _, _ in top[i + 1:code_at]):
                fail("a skip box sits in front of the codestream with other boxes between them, and this generator "
                     "puts padding right in front of the codestream or after it")

    tail = len(data) - top[-1][2]
    if tail:
        fail(f"{tail} B sit after the last box, outside any box at all")

    ok(f"boxes {names}, brands {[b.decode('latin1') for b in brands]}, "
       f"codestream {code_end - code_start} B, {free_bytes} B of free")


AVIF_MEANING = {
    "hdlr": "what kind of thing it holds",
    "pitm": "which item is the picture",
    "iloc": "where the picture data is",
    "iinf": "what the item is",
    "iprp": "how wide and tall the picture is",
}


def decode_declared(kind, data, settings):
    """Decode the file in the encoding it was TOLD the file claims.

    Told rather than sniffed, for the reason the CSV dialect is told: a checker
    that guessed would decode a UTF-16 file as UTF-16 whatever was ordered and
    agree with a file written in the wrong one. Sniffing is genuinely ambiguous
    here as well - a UTF-16 file with no mark in front of it is a legal file
    that looks like nothing in particular.

    Python's own codecs do the decoding, and that is the point: the bytes are
    judged by an implementation that is neither our code nor our language.
    Strict on purpose. Measured on three readers on 2026-09-07, every lenient
    path replaces a broken character with U+FFFD and reports success, so a
    lenient decode here would bless the one defect worth catching.
    """
    settings = settings or {}
    name = settings.get("encoding", "utf-8")
    marks = {"utf-8": b"\xef\xbb\xbf", "utf-16le": b"\xff\xfe", "utf-16be": b"\xfe\xff"}
    names = {"utf-8": "utf-8", "utf-16le": "utf-16-le", "utf-16be": "utf-16-be"}
    if name not in names:
        fail(f"the {kind} check was told encoding={name!r}, which is not one this tool writes")

    wants_mark = settings.get("bom", "false") == "true"
    mark = marks[name]
    has_mark = data.startswith(mark)
    if wants_mark and not has_mark:
        fail(f"a {name} byte order mark was ordered and the file does not open with one")
    if not wants_mark and has_mark:
        fail(f"no byte order mark was ordered and the file opens with one")
    body = data[len(mark):] if wants_mark else data

    if name != "utf-8" and len(body) % 2:
        fail(f"{name} stores two bytes for every character and the file holds "
             f"{len(body)} of them, so the last character is cut in half")
    try:
        text = body.decode(names[name])
    except UnicodeDecodeError as exc:
        fail(f"the file does not decode as {name}: {exc}")

    # Decoding is not enough, and this is the half that says why. Read a
    # UTF-16BE file as little endian and every pair of bytes is still a valid
    # character - 0x74 0x00 becomes U+7400 rather than "t" - so a strict decode
    # blesses a file with its byte order the wrong way round. The prose these
    # formats write is words, spaces and newlines, so anything outside that
    # means the bytes were read in an order nobody ordered, or landed somewhere
    # they were never meant to.
    stray = sorted({c for c in text if c != "\n" and not (" " <= c <= "~")})
    if stray:
        shown = [hex(ord(c)) for c in stray[:6]]
        fail(f"the text holds {len(stray)} character(s) that are not printable ASCII: {shown}")
    return text


def check_txt(data, settings=None):
    """Text, in the encoding it claims, and nothing in it that is not text.

    There was nothing here to check against until a text file could declare an
    encoding, which is why TXT and MD carried one layer where every other
    format carries two. A file saying it is UTF-16LE with a mark in front is a
    claim somebody else's decoder can settle, so from 2026-09-07 they carry two.

    The character check is the second half and it is not about encoding at all:
    this prose is words, spaces and newlines, so a control character in the
    decoded text means bytes landed somewhere they were never meant to - and
    both the size check and the determinism check would call that file correct.
    """
    text = decode_declared("txt", data, settings)
    ok(f"{len(text)} characters, decoded strictly")


def check_md(data, settings=None):
    """The document decodes, and every fenced block is closed.

    The fence count is the structural half. This generator writes code fences
    in pairs and takes a block whole or not at all, so an odd number of them
    means a block was cut in half - which renders as one enormous code block
    swallowing the rest of the document, at exactly the size that was ordered
    and with a stable hash. Nothing else here would see it.
    """
    text = decode_declared("md", data, settings)
    fences = text.count("```")
    if fences % 2:
        fail(f"the document holds {fences} code fences, so one block is never closed")
    ok(f"{len(text)} characters, {fences // 2} fenced block(s), decoded strictly")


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


def ebml_vint(data, at, keep_marker):
    """A Matroska variable length number: an element ID with its marker, or a
    size without it. RFC 9559 section 4."""
    if at >= len(data):
        fail(f"the file ends at {at} where an element should start")
    first = data[at]
    length = 1
    mask = 0x80
    while length <= 8 and not first & mask:
        length += 1
        mask >>= 1
    if length > 8 or at + length > len(data):
        fail(f"a variable length number at {at} runs past the end")
    value = first if keep_marker else first & (0xFF >> length)
    for b in data[at + 1:at + length]:
        value = value << 8 | b
    return value, length


def ebml_elements(data, start, stop):
    """Every element between start and stop, each one ending where the next
    starts and the last one ending exactly at stop."""
    at = start
    while at < stop:
        ident, n = ebml_vint(data, at, True)
        size, m = ebml_vint(data, at + n, False)
        body = at + n + m
        if body + size > stop:
            fail(f"element {ident:#x} at {at} says {size} B and {stop - body} remain inside its parent")
        yield ident, at, body, body + size
        at = body + size


def av1_frames(sample):
    """The frame headers of one sample, under the sequence header this
    generator writes: no frame ids, no order hint, screen content off."""
    frames = []
    at = 0
    while at < len(sample):
        header = sample[at]
        if header & 0x80 or header & 0x04 or not header & 0x02:
            fail(f"an OBU header {header:#04x} with the forbidden bit, an extension or no size")
        kind = header >> 3 & 0xF
        size = shift = 0
        used = 0
        for i in range(1, 9):
            if at + i >= len(sample):
                fail("an OBU size runs past its sample")
            size |= (sample[at + i] & 0x7F) << shift
            shift += 7
            if not sample[at + i] & 0x80:
                used = i
                break
        if not used:
            fail("an OBU size longer than the eight bytes AV1 allows")
        payload = sample[at + 1 + used:at + 1 + used + size]
        if len(payload) != size:
            fail(f"an OBU of type {kind} says {size} B and its sample has {len(payload)}")
        at += 1 + used + size
        if kind == 2:
            fail("a temporal delimiter inside a sample, which the AV1 mappings of Matroska and of ISO base media both leave out")
        if kind in (3, 6):
            # Every field read here sits in the first three bytes.
            bits = int.from_bytes(payload[:3].ljust(3, b"\0"), "big")
            left = 24

            def take(n):
                nonlocal left
                left -= n
                return bits >> left & ((1 << n) - 1)

            if take(1):
                frames.append(("show", take(3)))
                continue
            frame_type, shown = take(2), take(1)
            showable = frame_type != 0 if shown else take(1)
            if frame_type == 0 and shown:
                frames.append(("fill", 0xFF, False))
                continue
            take(3)  # error_resilient_mode, disable_cdf_update, frame_size_override_flag
            frames.append(("fill", take(8), bool(showable)))
        elif kind != 1:
            fail(f"an OBU of type {kind} in a block")
    return frames


def check_webm(data):
    """A WebM film as this generator writes it, read without its code.

    The questions are the ones a film can get wrong while every frame still
    plays: the segment ends where the file does, with the Cues last and its
    padding in a Void right before them (docs/WIDEO-2026-10-06.md section
    15), right before the first cluster - a film laid out for a cut
    (docs/TRUNCATE-2026-11-11.md section 14) - or in both, the SeekHead points
    at what it names, every block is whole AV1 with no temporal delimiter,
    nothing shows a picture that may not be shown again (section 9.2), and the
    Cues point at the key frames and nothing else.
    """
    top = list(ebml_elements(data, 0, len(data)))
    if len(top) != 2 or top[0][0] != 0x1A45DFA3 or top[1][0] != 0x18538067:
        fail("the file is not an EBML header followed by one segment reaching its end")
    header_ids = {i: data[b:e] for i, _, b, e in ebml_elements(data, top[0][2], top[0][3])}
    if header_ids.get(0x4282) != b"webm":
        fail(f"the DocType is {header_ids.get(0x4282)!r} and a WebM says webm")

    seg_start, seg_end = top[1][2], top[1][3]
    children = list(ebml_elements(data, seg_start, seg_end))
    ids = [c[0] for c in children]
    first_cluster = ids.index(0x1F43B675) if 0x1F43B675 in ids else len(ids)
    padded = [i for i, ident in enumerate(ids) if ident == 0xEC]
    if not ids or ids[-1] != 0x1C53BB6B or not padded or \
            any(i != first_cluster - 1 and i != len(ids) - 2 for i in padded):
        fail("the segment does not end in the Cues with a Void right before them, right before the first cluster "
             "or both, which is where this generator pads")
    at_offset = {at - seg_start: ident for ident, at, _, _ in children}

    blocks, cues, seeks = [], [], 0
    for ident, at, body, stop in children:
        if ident == 0x114D9B74:
            for _, _, sb, se in ebml_elements(data, body, stop):
                fields = {i: data[b:e] for i, _, b, e in ebml_elements(data, sb, se)}
                if 0x53AB not in fields or 0x53AC not in fields:
                    fail("a Seek without the ID or the position it names")
                target = int.from_bytes(fields[0x53AB], "big")
                where = int.from_bytes(fields[0x53AC], "big")
                if at_offset.get(where) != target:
                    fail(f"the SeekHead points at {where} for {target:#x} and finds {at_offset.get(where)}")
                seeks += 1
        elif ident == 0x1F43B675:
            cluster_ts = None
            for ci, _, cb, ce in ebml_elements(data, body, stop):
                if ci == 0xE7:
                    cluster_ts = int.from_bytes(data[cb:ce], "big")
                elif ci == 0xA3:
                    if cluster_ts is None:
                        fail("a block before its cluster's Timestamp, which this generator writes first")
                    if ce - cb < 4:
                        fail(f"a SimpleBlock of {ce - cb} B, shorter than its track, time and flags")
                    if data[cb] != 0x81:
                        fail("a block on a track other than 1")
                    rel = int.from_bytes(data[cb + 1:cb + 3], "big", signed=True)
                    blocks.append((cluster_ts + rel, bool(data[cb + 3] & 0x80), data[cb + 4:ce], at - seg_start))
                else:
                    fail(f"a cluster holds element {ci:#x}")
        elif ident == 0x1C53BB6B:
            for _, _, pb, pe in ebml_elements(data, body, stop):
                point = {i: (b, e) for i, _, b, e in ebml_elements(data, pb, pe)}
                if 0xB3 not in point or 0xB7 not in point:
                    fail("a cue point without its time or its track position")
                when = int.from_bytes(data[point[0xB3][0]:point[0xB3][1]], "big")
                where = {i: data[b:e] for i, _, b, e in ebml_elements(data, *point[0xB7])}
                cues.append((when, int.from_bytes(where.get(0xF1, b""), "big")))
    if seeks != 3:
        fail(f"the SeekHead names {seeks} elements and this generator writes three")
    if not blocks:
        fail("the film holds no frames")

    showable = [False] * 8
    for number, (_, _, sample, _) in enumerate(blocks):
        for frame in av1_frames(sample):
            if frame[0] == "show":
                if not showable[frame[1]]:
                    fail(f"frame {number} shows slot {frame[1]}, which holds nothing that may be shown again")
            else:
                for slot in range(8):
                    if frame[1] >> slot & 1:
                        showable[slot] = frame[2]

    keys = [(ts, cluster) for ts, key, _, cluster in blocks if key]
    if [ts for ts, _ in keys] != [ts for ts, _ in cues] or [c for _, c in keys] != [p for _, p in cues]:
        fail(f"the Cues name {len(cues)} points and the film has {len(keys)} key frames, not at the same places")
    ok(f"{len(blocks)} frames, {len(keys)} key frames, every one in the Cues, padding in {len(padded)} Void")


def iso_child(data, start, end, name, depth="the movie box"):
    """The one box called name between start and end."""
    found = [(b, e) for n, b, e in iso_boxes(data, start, end) if n == name]
    if len(found) != 1:
        fail(f"{depth} holds {len(found)} {name.decode('latin1')!r} boxes and a film has one")
    return found[0]


def u32(data, at):
    return struct.unpack(">I", data[at:at + 4])[0]


def mp4_entries(data, tables, name, head, size):
    """The entries of one sample table, each size bytes, after head bytes that
    end in their count - refused unless the box is exactly that long, so no
    count a file states is read past the box that states it."""
    b, e = tables[name]
    if e - b < head:
        fail(f"{name.decode()} is {e - b} B, shorter than its own header")
    count = u32(data, b + head - 4)
    if e - b != head + size * count:
        fail(f"{name.decode()} says {count} entries and is {e - b} B long")
    return [data[b + head + size * i:b + head + size * (i + 1)] for i in range(count)]


def mp4_tables(data, stbl):
    """The sample tables, read into the length, the place and the dependency
    of every sample, and the sync samples."""
    tables = {n: (b, e) for n, b, e in iso_boxes(data, *stbl)}
    for name in (b"stsd", b"stts", b"stss", b"sdtp", b"stsc", b"stsz"):
        if name not in tables:
            fail(f"the sample tables have no {name.decode()!r}, which this generator always writes")
    b, e = tables[b"stsz"]
    if e - b < 12 or u32(data, b + 4) != 0:
        fail("stsz gives every sample one length, and this generator lists each")
    lengths = [int.from_bytes(x, "big") for x in mp4_entries(data, tables, b"stsz", 12, 4)]
    count = len(lengths)

    runs = [(int.from_bytes(x[:4], "big"), int.from_bytes(x[4:], "big")) for x in mp4_entries(data, tables, b"stts", 8, 8)]
    if sum(n for n, _ in runs) != count or any(d != 1 for _, d in runs):
        fail(f"stts covers {sum(n for n, _ in runs)} samples, not each of the {count} one tick long")

    wide = b"co64" in tables
    if wide == (b"stco" in tables):
        fail("the sample tables carry both stco and co64, or neither")
    places = [int.from_bytes(x, "big") for x in mp4_entries(data, tables, b"co64" if wide else b"stco", 8, 8 if wide else 4)]

    chunk_runs = [(int.from_bytes(x[:4], "big"), int.from_bytes(x[4:8], "big")) for x in mp4_entries(data, tables, b"stsc", 8, 12)]
    if not chunk_runs or chunk_runs[0][0] != 1:
        fail("stsc does not start at the first chunk")
    if any(a[0] >= b_[0] for a, b_ in zip(chunk_runs, chunk_runs[1:])):
        fail("stsc lists its runs out of order")
    # One forward walk over the runs, not a search of them for every chunk -
    # a film of irregular intervals has nearly a run per chunk.
    starts, run = [], 0
    for c, at in enumerate(places):
        while run + 1 < len(chunk_runs) and chunk_runs[run + 1][0] <= c + 1:
            run += 1
        for _ in range(chunk_runs[run][1]):
            if len(starts) == count:
                fail(f"the chunks hold more samples than the {count} stsz lists")
            starts.append(at)
            at += lengths[len(starts) - 1]
    if len(starts) != count:
        fail(f"the chunks hold {len(starts)} samples and stsz lists {count}")

    b, e = tables[b"sdtp"]
    if e - b != 4 + count:
        fail(f"sdtp is {e - b - 4} B for {count} samples")
    depends = [data[b + 4 + i] >> 4 & 3 for i in range(count)]
    syncs = [int.from_bytes(x, "big") for x in mp4_entries(data, tables, b"stss", 8, 4)]
    return lengths, starts, depends, syncs


def check_mp4(data):
    """An MP4 film as this generator writes it, read without its code.

    The questions a film can get wrong while every frame still plays
    (docs/MP4-2026-10-07.md): the boxes cover the file with the free boxes
    last, right in front of the media data - a film laid out for a cut
    (docs/TRUNCATE-2026-11-11.md section 14) - or both, and with at least
    one, the sample tables agree with the media data byte for byte - the
    samples follow one another from its first byte to its last - every sync
    sample opens with the sequence header and a shown key frame and every key
    frame is a sync sample (AV1 binding section 2.4), sdtp says which samples
    depend on none, and nothing shows a picture that may not be shown again
    (docs/WIDEO-2026-10-06.md section 9.2).
    """
    top = list(iso_boxes(data, 0, len(data)))
    names = [n for n, _, _ in top]
    media = names.index(b"mdat") if b"mdat" in names else -1
    if names[:2] != [b"ftyp", b"moov"] or media < 2 or b"free" not in names or \
            any(n != b"free" for i, n in enumerate(names[2:], 2) if i != media):
        fail(f"the file is {[n.decode('latin1') for n in names]} and this generator writes ftyp, moov and mdat with "
             "free boxes in front of mdat, behind it or both")
    _, fb, fe = top[0]
    brands = [data[at:at + 4] for at in range(fb + 8, fe, 4)]
    if b"av01" not in brands:
        fail("av01 is not among the compatible brands, which the AV1 binding requires (section 2.1)")
    _, mb, me = top[media]

    trak = iso_child(data, top[1][1], top[1][2], b"trak")
    mdia = iso_child(data, *trak, b"mdia", "the track")
    minf = iso_child(data, *mdia, b"minf", "the media box")
    stbl = iso_child(data, *minf, b"stbl", "the media information")
    lengths, starts, depends, syncs = mp4_tables(data, stbl)
    if not lengths:
        fail("the film holds no frames")

    at = mb
    for i, (start, length) in enumerate(zip(starts, lengths)):
        if start != at:
            fail(f"sample {i + 1} starts at {start} and the one before it ended at {at}")
        at += length
    if at != me:
        fail(f"the samples end at {at} and the media data at {me}")

    showable = [False] * 8
    keys = []
    for i, (start, length) in enumerate(zip(starts, lengths)):
        sample = data[start:start + length]
        frames = av1_frames(sample)
        if any(f[0] == "fill" and f[1] == 0xFF for f in frames):
            keys.append(i + 1)
            if sample[0] >> 3 & 0xF != 1 or frames[0] != ("fill", 0xFF, False):
                fail(f"sample {i + 1} is a key frame without the sequence header first")
        intra = any(f[0] == "fill" for f in frames)
        if depends[i] != (2 if intra else 1):
            fail(f"sdtp says sample {i + 1} depends {'on others' if depends[i] == 1 else 'on none'} and it {'codes' if intra else 'shows'} a picture")
        for frame in frames:
            if frame[0] == "show":
                if not showable[frame[1]]:
                    fail(f"sample {i + 1} shows slot {frame[1]}, which holds nothing that may be shown again")
            else:
                for slot in range(8):
                    if frame[1] >> slot & 1:
                        showable[slot] = frame[2]
    if keys != syncs:
        fail(f"stss names {len(syncs)} sync samples and the film has {len(keys)} key frames, not the same ones")
    ok(f"{len(lengths)} frames, {len(keys)} key frames, every one a sync sample, the tables agree with the media data")


class GeoNumber(str):
    """A number exactly as the file wrote it, so its decimal places can be counted."""


GEOJSON_KINDS = ["Point", "LineString", "Polygon", "MultiPoint", "MultiLineString",
                 "MultiPolygon", "GeometryCollection"]
GEOJSON_PROPERTY_KEYS = ["name", "amount", "active", "retired", "tags", "address", "note"]
# The longest the closing note gets before spaces take the rest, measured
# against GDAL on 2026-10-07 (docs/GEOJSON-2026-10-07.md section 5).
GEOJSON_NOTE_CAP = 1 << 20
# With unlocated=some, every fifth feature has no place (the format's promise).
GEOJSON_UNLOCATED_EVERY = 5
# Four points and the first again.
GEOJSON_HOLE_POSITIONS = 5


def geo_dump(value, indent, depth=0):
    """The text a layout makes of a value - JSON.stringify(x, null, 2) indented,
    no whitespace at all otherwise - with numbers as the file wrote them."""
    if isinstance(value, GeoNumber):
        return str(value)
    if value is True or value is False:
        return "true" if value else "false"
    if value is None:
        return "null"
    if isinstance(value, str):
        import json
        return json.dumps(value)
    if isinstance(value, dict):
        items = [f'"{k}":' + (" " if indent else "") + geo_dump(v, indent, depth + 1) for k, v in value.items()]
        open_, close = "{", "}"
    else:
        items = [geo_dump(v, indent, depth + 1) for v in value]
        open_, close = "[", "]"
    if not indent:
        return open_ + ",".join(items) + close
    pad = "\n" + "  " * (depth + 1)
    return open_ + pad + ("," + pad).join(items) + "\n" + "  " * depth + close


def geo_layout(text, doc, layout):
    """The file against the text its layout makes of its own content.

    Returns how many spaces stand after the last feature - the one place a
    byte may be other than the rule says, and only once the note is full.
    """
    feats = doc["features"]
    if layout == "indented":
        expected, last = geo_dump(doc, True) + "\n", geo_dump(feats[-1], True, 2)
    elif layout == "minified":
        expected, last = geo_dump(doc, False), geo_dump(feats[-1], False)
    elif layout == "record-per-line":
        box = ',"bbox":' + geo_dump(doc["bbox"], False) if "bbox" in doc else ""
        expected = ('{"type":"FeatureCollection","features":[\n'
                    + ",\n".join(geo_dump(f, False) for f in feats) + "\n]" + box + "}\n")
        last = geo_dump(feats[-1], False)
    else:
        fail(f"the geojson check was told formatting={layout!r}, which is not a layout this tool writes")
    if text == expected:
        return 0
    cut = expected.rindex(last) + len(last)
    spaces = len(text) - len(expected)
    if (spaces <= 0 or not text.startswith(expected[:cut]) or not text.endswith(expected[cut:])
            or text[cut:cut + spaces].strip(" ")):
        at = next(i for i, (a, b) in enumerate(zip(text, expected)) if a != b) if text[:cut] != expected[:cut] else cut
        fail(f"the file is not laid out {layout}: it parts from the rule at byte {at}, "
             f"{text[max(0, at - 30):at + 30]!r}")
    return spaces


def geo_pieces(geom):
    """(what the piece is, its coordinates) for every part of a geometry."""
    kind = geom["type"]
    if kind == "GeometryCollection":
        members = geom["geometries"]
        if [m["type"] for m in members] != ["Point", "LineString", "Polygon"]:
            fail(f"a collection holds {[m['type'] for m in members]}, not a point, a line and a polygon")
        return [(m["type"], m["coordinates"]) for m in members]
    single = {"MultiPoint": "LineString", "MultiLineString": "LineString", "MultiPolygon": "Polygon"}
    if kind in ("MultiLineString", "MultiPolygon"):
        if len(geom["coordinates"]) != 2:
            fail(f"a {kind} has {len(geom['coordinates'])} parts, not two")
        return [(single[kind], c) for c in geom["coordinates"]]
    return [(single.get(kind, kind), geom["coordinates"])]


def geo_position(pos, places, dims):
    if len(pos) != dims:
        fail(f"a position has {len(pos)} numbers and {dims} were ordered")
    for i, n in enumerate(pos):
        if not isinstance(n, GeoNumber):
            fail(f"a position holds {n!r}, which is not a number")
        whole, dot, frac = n.lstrip("-").partition(".")
        if (dot != "") != (places > 0) or len(frac) != places:
            fail(f"{n} is not written with {places} decimal places")
        if n.startswith("-") and not (whole + frac).strip("0"):
            fail(f"{n} is a negative zero")
    lon, lat = float(pos[0]), float(pos[1])
    if not (-180 <= lon <= 180 and -85 <= lat <= 85):
        fail(f"the position {list(map(str, pos))} is outside longitude -180..180 or latitude -85..85")
    if dims == 3 and not -400 <= float(pos[2]) <= 8848:
        fail(f"the height {pos[2]} is outside -400..8848 metres")


def geo_crosses(run):
    return any(abs(float(a[0]) - float(b[0])) > 180 for a, b in zip(run, run[1:]))


def geo_ring(ring, settings, hole=False):
    """A ring: closed, wound the ordered way - and a hole the other way round."""
    if ring[0] != ring[-1]:
        fail(f"{'a hole' if hole else 'an outline'} does not end where it starts")
    xs = [float(p[0]) for p in ring]
    if settings["antimeridian"]:
        for i in range(1, len(xs)):
            while xs[i] - xs[i - 1] > 180:
                xs[i] -= 360
            while xs[i] - xs[i - 1] < -180:
                xs[i] += 360
    ys = [float(p[1]) for p in ring]
    area = sum(xs[i] * ys[i + 1] - xs[i + 1] * ys[i] for i in range(len(ring) - 1)) / 2
    if (area > 0) != ((settings["winding"] == "rfc7946") != hole):
        fail(f"{'a hole' if hole else 'an outline'} runs {'counter-clockwise' if area > 0 else 'clockwise'} "
             f"and winding={settings['winding']} was ordered")


def geo_unlocated(number, settings):
    """Whether feature number has no place, by the rule unlocated promises."""
    return settings["unlocated"] == "all" or (
        settings["unlocated"] == "some" and number % GEOJSON_UNLOCATED_EVERY == 0)


def geo_id(number, feat, settings):
    """The id in the form ids orders: a JSON number, the text f<number>, or none."""
    form = settings["ids"]
    if form == "mixed":
        form = "string" if number % 2 == 0 else "number"
    if form == "none":
        return
    got = feat["id"]
    if form == "number" and not (type(got) is GeoNumber and got == str(number)):
        fail(f"feature {number} carries the id {got!r} and ids={settings['ids']} makes it the number {number}")
    if form == "string" and not (type(got) is str and got == f"f{number}"):
        fail(f"feature {number} carries the id {got!r} and ids={settings['ids']} makes it the text 'f{number}'")


def geo_feature(number, feat, settings, kinds):
    """One feature: its members, its id, its place or the lack of one, its shape.

    Returns whether it has a place, and the box its positions lie in, as drawn,
    when a bbox was ordered - worked out only then, because only then is it
    asked about."""
    if not isinstance(feat, dict):
        fail(f"feature {number} is {type(feat).__name__} rather than an object")
    unlocated = geo_unlocated(number, settings)
    keys = (["type"] + (["id"] if settings["ids"] != "none" else [])
            + (["bbox"] if settings["bbox"] and not unlocated else []) + ["geometry", "properties"])
    if list(feat) != keys or feat["type"] != "Feature":
        fail(f"feature {number} has the members {list(feat)}, not {keys}")
    geo_id(number, feat, settings)
    # properties may be null in RFC 7946 and this tool never writes it so.
    if not isinstance(feat["properties"], dict):
        fail(f"feature {number} has properties of {type(feat['properties']).__name__} - this tool writes an object")
    props = feat["properties"]
    if list(props) != GEOJSON_PROPERTY_KEYS:
        fail(f"feature {number} has the properties {list(props)}, not {GEOJSON_PROPERTY_KEYS}")
    # Every value type JSON has, one each - the format document's promise, not
    # whatever the generator happens to write.
    types = [type(props[k]) for k in GEOJSON_PROPERTY_KEYS]
    if types != [str, GeoNumber, bool, type(None), list, dict, str]:
        fail(f"feature {number} has properties of the types {[t.__name__ for t in types]}")
    if unlocated:
        if feat["geometry"] is not None:
            fail(f"feature {number} has a geometry and unlocated={settings['unlocated']} leaves it without one")
        return False, None
    if not isinstance(feat["geometry"], dict):
        fail(f"feature {number} has a geometry of {type(feat['geometry']).__name__} - "
             f"unlocated={settings['unlocated']} gives it a place")
    want = kinds[(number - 1) % len(kinds)]
    if feat["geometry"]["type"] != want:
        fail(f"feature {number} is a {feat['geometry']['type']} and geometry={settings['geometry']} makes it a {want}")
    geo_shape(number, feat["geometry"], settings)
    if not settings["bbox"]:
        return True, None
    lo, hi = geo_extent(feat["geometry"], settings)
    geo_bbox(f"feature {number}", feat["bbox"], lo, hi, settings["precision"])
    return True, (lo, hi)


def geo_shape(number, geom, settings):
    """The pieces of a geometry: their counts, places, edges, crossing and winding."""
    dims, n, holes = (3 if settings["altitude"] else 2), settings["vertices"], settings["holes"]
    first = geo_anchor(geom, settings)
    for piece, coords in geo_pieces(geom):
        runs = {"Point": [[coords]], "LineString": [coords], "Polygon": coords}[piece]
        # An outline and exactly the holes ordered - with no rings at all the
        # loop below would have nothing to check and a polygon of none would pass.
        if piece == "Polygon" and len(runs) != 1 + holes:
            fail(f"feature {number}: a polygon has {len(runs)} rings and holes={holes} makes it {1 + holes}")
        for i, run in enumerate(runs):
            hole = piece == "Polygon" and i > 0
            count = GEOJSON_HOLE_POSITIONS if hole else {"Point": 1, "LineString": n, "Polygon": n + 1}[piece]
            if len(run) != count:
                fail(f"feature {number}: a {'hole' if hole else piece + ' piece'} has {len(run)} positions "
                     f"and {count} were ordered")
            for pos in run:
                geo_position(pos, settings["precision"], dims)
            geo_edges(number, run, first, settings["precision"])
            # A hole crosses the antimeridian when it happens to lie across it,
            # so only lines and outlines answer for the setting.
            if piece != "Point" and not hole and geo_crosses(run) != settings["antimeridian"]:
                fail(f"feature {number}: a {piece} {'crosses' if geo_crosses(run) else 'does not cross'} "
                     f"the antimeridian and antimeridian={str(settings['antimeridian']).lower()} was ordered")
            if piece == "Polygon":
                geo_ring(run, settings, hole)


def geo_steps(n):
    """A number as the file wrote it, in steps of its last decimal place."""
    return int(n.replace(".", ""))


def geo_text(v, places):
    """A count of steps written back with places decimals, as the format writes numbers."""
    sign, v = ("-" if v < 0 else ""), abs(v)
    if places == 0:
        return f"{sign}{v}"
    scale = 10 ** places
    return f"{sign}{v // scale}.{v % scale:0{places}d}"


def geo_anchor(geom, settings):
    """Where the turn of the globe a shape was drawn in starts, in steps - or None
    when nothing was wrapped.

    Across the antimeridian a shape is drawn as one piece, its longitudes running
    on past 180, and only written wrapped. Every line and outline starts at its
    left end, short of 180 and so written as drawn, and the rest of the shape lies
    within a turn of the globe to its east. A shape of points alone lies beside
    180, so its turn starts at 0. Without the setting nothing is wrapped.
    """
    if not settings["antimeridian"]:
        return None
    pieces = geo_pieces(geom)
    starts = [coords[0] if piece == "LineString" else coords[0][0] for piece, coords in pieces if piece != "Point"]
    return geo_steps(starts[0][0]) if starts else 0


def geo_lon(v, first, places):
    """A longitude as written, in steps, put back in the turn the shape was drawn in."""
    x = geo_steps(v)
    return x if first is None else first + (x - first) % (360 * 10 ** places)


def geo_edges(number, run, first, places):
    """Every edge of a run spans less than half the globe, as drawn.

    An edge of half the globe or more reads to a reader that draws edges on the
    sphere as the short way round the other side - a crossing of the antimeridian
    nobody ordered, or one that was ordered going the wrong way. Walked a pair
    at a time, so no copy of the run is kept (review of #172)."""
    half, before = 180 * 10 ** places, None
    for p in run:
        x = geo_lon(p[0], first, places)
        if before is not None and abs(x - before) >= half:
            fail(f"feature {number}: an edge spans {geo_text(abs(x - before), places)} degrees of longitude, "
                 f"and every edge this tool draws spans less than half the globe")
        before = x


def geo_extent(geom, settings):
    """The box a geometry's positions lie in, in steps, with the longitudes as
    they were drawn - a running minimum and maximum rather than a copy of every
    position, and asked for only when a bbox was ordered (review of #172).

    Not a memory bound: the parsed document and the text its layout is rebuilt
    into are what the check holds at its peak - 638 MiB for a 40 MiB file of
    outlines of 200 000 points and 20 000 holes, measured 2026-10-07 the same
    with the copy and without it."""
    first, places = geo_anchor(geom, settings), settings["precision"]
    lo = hi = None
    for piece, coords in geo_pieces(geom):
        for run in {"Point": [[coords]], "LineString": [coords], "Polygon": coords}[piece]:
            for pos in run:
                p = [geo_lon(pos[0], first, places)] + [geo_steps(v) for v in pos[1:]]
                lo = p if lo is None else [min(a, b) for a, b in zip(lo, p)]
                hi = p if hi is None else [max(a, b) for a, b in zip(hi, p)]
    return lo, hi


def geo_bbox(where, got, lo, hi, places):
    """A bbox against the box its positions lie in: south-west corner then
    north-east, a west edge greater than the east one across the antimeridian,
    and -180 to 180 when the shapes reach all the way round (RFC 7946 5.2, 5.3)."""
    half = 180 * 10 ** places
    west, east = (lo[0] - 2 * half if lo[0] > half else lo[0]), (hi[0] - 2 * half if hi[0] > half else hi[0])
    if hi[0] - lo[0] >= 2 * half:
        west, east = -half, half
    want = [geo_text(v, places) for v in [west] + lo[1:] + [east] + hi[1:]]
    if not isinstance(got, list) or [type(v) for v in got] != [GeoNumber] * len(got) or list(got) != want:
        fail(f"{where} has the bbox {got!r} and its positions lie in {want}")


def check_geojson(data, settings=None):
    """A FeatureCollection to RFC 7946, made the way it was ordered.

    Parsing is CPython's json, and GDAL reads the same file in the reference
    tool beside this. What only this layer asks: that every number carries the
    decimal places ordered, that every outline is closed and wound the way
    winding says and every hole the other way - with longitudes unwrapped where
    antimeridian says the shape crosses, because read flat such an outline is
    wound the other way and crosses itself (measured 2026-10-07) - that the
    kinds take turns as geometry says and unlocated takes the place of the
    features it names, that the ids run 1..N in the type ids orders, that every
    bbox is the box its positions lie in, and that the file is byte for byte
    the text its layout makes of its own content.

    Measured 2026-10-07: GDAL takes a feature with no geometry member and a
    latitude of 120 without a word, and ignores bbox altogether - a box around
    another place and one of three numbers both opened without a word. All of
    them are refused here.
    """
    import json

    given = settings or {}
    settings = {
        "geometry": given.get("geometry", "mixed"),
        "formatting": given.get("formatting", "record-per-line"),
        "precision": int(given.get("precision", "6")),
        "altitude": given.get("altitude", "false") == "true",
        "vertices": int(given.get("vertices", "8")),
        "holes": int(given.get("holes", "0")),
        "winding": given.get("winding", "rfc7946"),
        "antimeridian": given.get("antimeridian", "false") == "true",
        "unlocated": given.get("unlocated", "none"),
        "ids": given.get("ids", "number"),
        "bbox": given.get("bbox", "false") == "true",
    }
    if data.startswith(b"\xef\xbb\xbf"):
        fail("the file starts with a byte order mark")
    try:
        text = data.decode("utf-8")
        doc = json.loads(text, parse_int=GeoNumber, parse_float=GeoNumber)
    except (UnicodeDecodeError, ValueError) as exc:
        fail(f"not valid UTF-8 JSON: {exc}")
    if not isinstance(doc, dict) or list(doc)[:2] != ["type", "features"] or doc["type"] != "FeatureCollection":
        fail("the root is not a FeatureCollection with its type and its features")
    feats = doc["features"]
    if not isinstance(feats, list) or not feats:
        fail(f"the features member is {type(feats).__name__} with nothing in it rather than an array of features")
    kinds = GEOJSON_KINDS if settings["geometry"] == "mixed" else [
        next(k for k in GEOJSON_KINDS if k.lower() == settings["geometry"])]
    # The checks above name the shapes this tool could get wrong. A shape
    # nobody thought of - a number where an array goes, deep inside - still has
    # to come out as a refusal with a reason rather than a Python traceback,
    # because a crash also turns a guard red and proves nothing (review of #171).
    try:
        found = [geo_feature(number, feat, settings, kinds) for number, feat in enumerate(feats, start=1)]
        located = sum(1 for placed, _ in found if placed)
        geo_collection_box(doc, [box for _, box in found if box], located, settings)
    except (TypeError, KeyError, IndexError, AttributeError, ValueError) as exc:
        fail(f"a feature is not shaped the way this tool writes one: {type(exc).__name__}: {exc}")
    spaces = geo_layout(text, doc, settings["formatting"])
    note = len(feats[-1]["properties"]["note"])
    if note > GEOJSON_NOTE_CAP or (spaces and note != GEOJSON_NOTE_CAP):
        fail(f"the last note is {note} B with {spaces} spaces after the feature - "
             f"spaces may only follow a note of exactly {GEOJSON_NOTE_CAP} B")
    ok(f"{len(feats)} features, {located} with a place, {settings['geometry']}, {spaces} trailing spaces, "
       f"collection box {geo_box_shape(doc)}")


def geo_box_shape(doc):
    """What the collection's bbox is, said so a guard can ask that a file reached
    the state it exists to check: none, plain, crossing the antimeridian, or the
    whole way round."""
    if "bbox" not in doc:
        return "none"
    box = [float(v) for v in doc["bbox"]]
    west, east = box[0], box[len(box) // 2]
    if (west, east) == (-180, 180):
        return "round"
    return "crossing" if west > east else "plain"


def geo_collection_box(doc, boxes, located, settings):
    """The root's members after its features: a bbox taking in every feature
    with a place when one was ordered and any feature has one, and nothing else."""
    want = ["type", "features"] + (["bbox"] if settings["bbox"] and located else [])
    if list(doc) != want:
        fail(f"the collection has the members {list(doc)}, not {want}")
    if "bbox" in want:
        lo = [min(b[0][i] for b in boxes) for i in range(len(boxes[0][0]))]
        hi = [max(b[1][i] for b in boxes) for i in range(len(boxes[0][1]))]
        geo_bbox("the collection", doc["bbox"], lo, hi, settings["precision"])


EML_POLISH = "Zażółć gęślą jaźń."
EML_INTERNATIONAL = EML_POLISH + " 日本語のテキストです。"
EML_WIDE_PREFIX = "Załącznik_日本語_"
EML_BASE64_LINE = re.compile(rb"^[A-Za-z0-9+/]+={0,2}$")
EML_NAME = re.compile(r"^(?:" + EML_WIDE_PREFIX + r")?[a-z0-9]+_\d{4,5}\.[a-z0-9.]+$")
EML_CID = re.compile(r"^<(inline_\d{4,5}\.[0-9a-f]{16}@example\.com)>$")
EML_IMG = re.compile(r'<img src="cid:([^"]+)">')
EML_CODECS = {"us-ascii": "ascii", "utf-8": "utf-8", "iso-8859-2": "iso-8859-2", "windows-1250": "cp1250"}
EML_DEFAULTS = (("body", "plain"), ("layout", "simple"), ("text_encoding", "7bit"), ("charset", "utf-8"), ("headers", "ascii"),
                ("recipients", "1"), ("line_endings", "crlf"), ("filename_style", "rfc2231"),
                ("attachments", "0"), ("attachment_format", "txt"), ("message_depth", "1"), ("inline", "0"))
# A newsletter, written here from the setting's meaning rather than imported
# (docs/EML-3-2026-10-15.md): the list in a domain kept for examples, where to
# unsubscribe - a mailto address, then the https one whose opaque part is the
# message's own sixteen digits - and the lines of the plain text around its
# words, the addresses in brackets.
EML_LIST_FIELDS = ["List-Id", "List-Unsubscribe", "List-Unsubscribe-Post"]
EML_LIST_ID = "Example Newsletter <newsletter.example.com>"
EML_UNSUBSCRIBE_MAIL = "mailto:unsubscribe@example.com?subject=unsubscribe"
EML_UNSUBSCRIBE_WEB = "https://example.com/unsubscribe/"
EML_READ_MORE = "https://example.com/newsletter"
EML_PLAIN_OPEN = ["Example Newsletter", ""]
EML_PLAIN_CLOSE = ["", f"Read more ({EML_READ_MORE})", "",
                   "You receive this because you subscribed to Example Newsletter."]
# What a style would fetch on opening the HTML: a picture or a font by
# address, or a sheet imported from one. Every attribute is read by
# EmlFetched.
EML_FETCHING = re.compile(r"url\(|@import", re.IGNORECASE)


def check_eml(data, settings=None):
    """A mail message to RFC 5322 and MIME, made the way it was ordered.

    Measured 2026-10-07 (docs/EML-2026-10-07.md section 5.1): Python's email
    package, mailparser, MimeKit and Go's standard library took a message with
    no From line, a header line of 2000 characters and a line of base64 13 336
    long without a word, and two of them returned the wrong bytes of a broken
    attachment in silence. What only this layer asks: the header lines in their
    order and once each, every address of To, no line past 998 characters and
    none past 78 but a media type too long to fold, every line ending the way
    line_endings says, the boundaries nowhere inside a part, the text in the
    encoding and the character set ordered with the same words in both parts of
    alternative, base64 in full lines of 76, every name written where and how
    filename_style and headers say, every picture the HTML points at and nothing
    else, a newsletter's frame and the list header lines with one address to
    unsubscribe at in all of them, nothing an HTML part would fetch on opening,
    and every message inside judged the same way - one after another
    rather than by recursion, because depth goes to 2000 and Python's own
    recursion does not (docs/EML-2-2026-10-13.md section 7).
    """
    given = settings or {}
    s = {k: given.get(k, v) for k, v in EML_DEFAULTS}
    eol = b"\r\n" if s["line_endings"] == "crlf" else b"\n"
    eml_line_endings(data, eol)
    for number, line in enumerate(data.split(eol), start=1):
        eml_line_length(number, line)
    # A message this tool did not write can break the walk in ways nobody
    # listed - bytes that are not UTF-8, a part with no Content-Type, base64
    # that does not decode. Each has to come out as a refusal with a reason,
    # not a traceback, because a crash turns a guard red and says nothing
    # (the lesson of check_geojson, review of #171, asked again in #173).
    try:
        found = eml_message(data, eol, s)
        deepest = eml_inside(found["messages"], eol, s)
    except (UnicodeDecodeError, KeyError, ValueError, IndexError, TypeError) as exc:
        fail(f"a part is not shaped the way this tool writes one: {type(exc).__name__}: {exc}")
    eml_counts(found, deepest, s)
    files = found["files"]
    ok(f"{len(files)} attached files, {sum(len(f['bytes']) for f in files)} B of them, "
       f"{len(found['pictures'])} pictures, {len(found['messages'])} messages inside, {deepest} deep, "
       f"body {s['body']}, layout {s['layout']}, text {s['text_encoding']} in {s['charset']}, headers {s['headers']}, "
       f"names {s['filename_style']}, {s['recipients']} recipients")


def eml_inside(messages, eol, s):
    """Every message inside a message, judged as the smallest message the
    generator makes - defaults, the line endings of the one around it, and at
    most one message inside it in turn - and how many messages deep they go."""
    inner = {k: v for k, v in EML_DEFAULTS}
    inner["line_endings"], inner["message_depth"] = s["line_endings"], "any"
    deepest = 1
    queue = [(m, 2) for m in messages]
    while queue:
        data, level = queue.pop()
        deepest = max(deepest, level)
        found = eml_message(data, eol, inner)
        if len(found["files"]) or len(found["pictures"]) or len(found["messages"]) > 1:
            fail(f"a message {level} deep carries more than the one message a message inside holds")
        queue.extend((m, level + 1) for m in found["messages"])
    return deepest


def eml_counts(found, deepest, s):
    """What the message carries against what was ordered: the attached files,
    the messages inside - attached ones and the one depth forwards - the
    pictures, and how deep the messages go."""
    attached = int(s["attachments"])
    messages = (attached if s["attachment_format"] == "eml" else 0) + (1 if int(s["message_depth"]) > 1 else 0)
    files = 0 if s["attachment_format"] == "eml" else attached
    if len(found["files"]) != files:
        fail(f"{len(found['files'])} attached files, and {files} were ordered")
    if len(found["messages"]) != messages:
        fail(f"{len(found['messages'])} messages inside, and {messages} were ordered")
    if len(found["pictures"]) != int(s["inline"]):
        fail(f"{len(found['pictures'])} pictures, and {s['inline']} were ordered")
    want = max(int(s["message_depth"]), 2 if messages else 1)
    if deepest != want:
        fail(f"the messages go {deepest} deep, and message_depth={s['message_depth']} makes {want}")


def eml_message(data, eol, s):
    """One message: its header lines, its parts, and its text parts judged
    together - what it carries is returned for the caller to count."""
    head, body = eml_split(data, eol, "the message")
    fields = eml_fields(head, eol, "the message")
    found = {"texts": [], "files": [], "pictures": [], "messages": [], "unsubscribe": eml_headers(fields, s)}
    eml_entity(dict(fields), body, eol, s, found, top=True)
    eml_texts(found, s)
    return found


def eml_texts(found, s):
    """The text parts: the ones body orders, the same words in both parts of
    alternative - what the HTML shows against the plain text without the
    addresses it writes out - each part in the frame layout orders, and in the
    HTML one picture for every picture the message carries beside it."""
    texts = found["texts"]
    want_texts = {"plain": ["text/plain"], "html": ["text/html"], "alternative": ["text/plain", "text/html"]}[s["body"]]
    if [t["type"] for t in texts] != want_texts:
        fail(f"the text parts are {[t['type'] for t in texts]}, and body={s['body']} makes {want_texts}")
    # The frame first: the words are compared without the two addresses where
    # the frame puts them, so where it puts them has to be read already.
    for t in texts:
        eml_frame(t, s, found["unsubscribe"])
    if len(texts) == 2 and eml_spoken(texts[0]["text"], s) != eml_words(eml_shown(texts[1]["text"])):
        fail("the two parts of alternative do not carry the same words")
    shown = EML_IMG.findall(texts[-1]["text"]) if texts[-1]["type"] == "text/html" else []
    cids = [p["cid"] for p in found["pictures"]]
    if shown != [c for c in cids if c]:
        fail(f"the HTML shows {shown} and the pictures beside it are {cids}")


def eml_head(html):
    """Where the head of an HTML part starts and where its closing tag does,
    found rather than matched: a pattern for the two rescanned the rest of the
    part from every <head> left open - 0.022 s at 800 and 0.297 s at 3 200
    (pre-merge check of #186, measured). (-1, -1) when there is none."""
    start = html.find("<head>")
    end = html.find("</head>", start) if start >= 0 else -1
    return (start, end) if end >= 0 else (-1, -1)


def eml_shown(html):
    """What a person reads in the HTML: no head, whose title and styles are
    not shown, and no tags. A tag ends at the next < as well, so a < left
    open costs the text up to the next one rather than the rest of the part."""
    start, end = eml_head(html)
    if start >= 0:
        html = html[:start] + " " + html[end + len("</head>"):]
    return re.sub(r"<[^<>]*>", " ", html)


def eml_spoken(plain, s):
    """The words of the plain text without the two addresses a newsletter
    writes out where the HTML puts them behind its links, taken from the two
    places its frame puts them - which eml_frame has read. An address anywhere
    else is a word the HTML has to carry as well (review of #186: every word
    with :// went, so an address added in the middle passed)."""
    words = eml_words(plain)
    if s["layout"] != "newsletter":
        return words
    tail = eml_words("\n".join(EML_PLAIN_CLOSE)) + ["Unsubscribe", "(address)"]
    read_more = len(words) - len(tail) + tail.index(f"({EML_READ_MORE})")
    return words[:read_more] + words[read_more + 1:-1]


class EmlFetched(HTMLParser):
    """Every attribute of an HTML part a mail program would load on opening
    it: an address in any attribute but the href of a link, a src that is not
    a cid: picture beside it, and a link element. Read by a parser rather than
    a pattern, so the quotes, the attribute and the element do not matter
    (review of #186: object data, background, srcset, poster, a refresh and a
    src in single quotes all passed a check that asked for src in double)."""

    def __init__(self):
        super().__init__(convert_charrefs=True)
        self.found = []

    def handle_starttag(self, tag, attrs):
        for name, value in attrs:
            value = (value or "").strip()
            remote = "://" in value or value.startswith("//")
            if (name == "src" and not value.startswith("cid:")) or (remote and (tag, name) != ("a", "href")):
                self.found.append(f"<{tag} {name}={value[:40]!r}>")
        if tag == "link":
            self.found.append("<link>")

    handle_startendtag = handle_starttag


def eml_fetched(html):
    """What an HTML part would fetch on opening, by attribute and by style."""
    parser = EmlFetched()
    parser.feed(html)
    parser.close()
    return parser.found + EML_FETCHING.findall(html)


def eml_sheet(html):
    """Whether the head holds a style sheet with one rule that declares
    something, read inside the head eml_head finds."""
    start, end = eml_head(html)
    sheet = re.search(r"<style>([^<]*)</style>", html[start:end]) if start >= 0 else None
    return bool(sheet and re.search(r"\{[^}:]*:[^}]*\}", sheet.group(1)))


def eml_frame(text, s, unsubscribe):
    """A text part in the frame layout orders: a newsletter's lines around the
    plain text, and its page around the HTML - two tables of presentation 600
    wide, styles in a sheet and on its elements, the button and the link to
    unsubscribe at the address List-Unsubscribe gives - and with simple none of
    it. Nothing in any HTML may be fetched when it is opened."""
    body, lines = text["text"], text["text"].splitlines()
    html = text["type"] == "text/html"
    if html:
        fetched = eml_fetched(body)
        if fetched:
            fail(f"the HTML holds something a mail program fetches on opening it: {fetched[:4]}")
    framed = "Example Newsletter" in body or "<table" in body
    if s["layout"] == "simple":
        if framed:
            fail(f"layout=simple and the {text['type']} part is in the frame of a newsletter")
        return
    if not html:
        if lines[:2] != EML_PLAIN_OPEN or lines[-5:] != EML_PLAIN_CLOSE + [f"Unsubscribe ({unsubscribe})"]:
            fail(f"layout=newsletter and the plain text opens {lines[:2]} and closes {lines[-5:]}, not with the frame of a newsletter")
        return
    page = [
        (lines[0] == "<!DOCTYPE html>", "doctype"),
        # The language of the page, as the html format's pages say theirs - the
        # Nu HTML Checker asks for it (until 2026-10-15 the newsletter had none).
        ('<html lang="en">' in body, "language of the page"),
        (eml_sheet(body), "style sheet in its head"),
        (body.count('<table role="presentation"') == 2, "two tables of presentation"),
        (re.search(r'<table role="presentation" class="frame" width="600"', body), "frame 600 wide"),
        (body.count(' style="') >= 6, "styles on its elements"),
        (re.search(r'<a class="button" href="' + re.escape(EML_READ_MORE) + r'"[^>]*>\s*Read more</a>', body), "button"),
        (f'<a href="{unsubscribe}">Unsubscribe</a>' in body, "link to unsubscribe at the address in List-Unsubscribe"),
    ]
    if s["text_encoding"] != "7bit":
        # Each half of the line in Polish and Japanese says its language, since
        # the page around it says English (review of #190).
        page.append(('<span lang="pl">' in body, "the Polish line marked as Polish"))
        if s["charset"] == "utf-8":
            page.append(('<span lang="ja">' in body, "the Japanese line marked as Japanese"))
    missing = [what for present, what in page if not present]
    if missing:
        fail(f"layout=newsletter and the HTML lacks: {', '.join(missing)}")


def eml_line_endings(data, eol):
    """Every line ends in eol and in nothing else - no lone carriage return, and
    no line feed without its return when the endings are crlf."""
    if eol == b"\n":
        if b"\r" in data:
            fail("a carriage return in a message whose lines end in lf")
        return
    if re.search(rb"\r(?!\n)|(?<!\r)\n", data):
        fail("a carriage return or a line feed on its own in a message whose lines end in crlf")


def eml_line_length(number, line):
    """RFC 5322 section 2.1.1: no line past 998 characters, and none past 78 -
    but a line that is one media type too long to fold, which a sender can do
    nothing about."""
    text = line.decode("utf-8", "replace")
    if len(text) > 998:
        fail(f"line {number} is {len(text)} characters, past the 998 RFC 5322 allows")
    if len(text) > 78 and not re.fullmatch(r"Content-Type: [a-z]+/[a-z0-9.+-]+;?", text):
        fail(f"line {number} is {len(text)} characters, past the 78 RFC 5322 asks for: {text[:60]!r}")


def eml_split(data, eol, where):
    """The header lines of an entity and what follows the blank line after them."""
    cut = data.find(eol + eol)
    if cut < 0:
        fail(f"{where} has no blank line after its header lines")
    return data[:cut], data[cut + 2 * len(eol):]


def eml_fields(head, eol, where):
    """The header fields, unfolded, as (name, value) in their order."""
    out = []
    for line in head.split(eol):
        if line[:1] in (b" ", b"\t"):
            if not out:
                fail(f"{where} starts with a folded line")
            out[-1] = (out[-1][0], out[-1][1] + line.decode("utf-8"))
            continue
        name, sep, value = line.decode("utf-8").partition(": ")
        if not sep:
            fail(f"{where} has a header line with no name: {line[:40]!r}")
        out.append((name, value))
    return out


def eml_headers(fields, s):
    """The lines a message opens with, in order and once each - From and Date
    are the two RFC 5322 requires - and written the way headers says. A
    newsletter's are the address it unsubscribes at, which is returned."""
    import email.utils

    if s["layout"] not in ("simple", "newsletter"):
        fail(f"the eml check was told layout={s['layout']!r}, which is not one this tool writes")
    names = [name for name, _ in fields]
    lists = EML_LIST_FIELDS if s["layout"] == "newsletter" else []
    want = ["From", "To", "Date", "Message-ID", "Subject"] + lists + ["MIME-Version", "Content-Type"]
    if names[:len(want)] != want or names[len(want):] not in ([], ["Content-Transfer-Encoding"]):
        fail(f"the message opens with {names}, not {want}")
    values = dict(fields)
    if values["MIME-Version"] != "1.0":
        fail(f"MIME-Version is {values['MIME-Version']!r}")
    # One more digit is how a text in base64 with crlf reaches an odd size
    # (docs/EML-2-2026-10-13.md section 8), and nothing else may carry it.
    digits = "16,17" if (s["text_encoding"], s["line_endings"]) == ("base64", "crlf") else "16"
    if not re.fullmatch(r"<[0-9a-f]{" + digits + r"}@example\.com>", values["Message-ID"]):
        fail(f"the Message-ID {values['Message-ID']!r} is not the one this tool writes")
    if email.utils.parsedate_to_datetime(values["Date"]) is None:
        fail(f"the Date {values['Date']!r} is not an RFC 5322 date")
    people = " ".join(values[k] for k in ("From", "To", "Subject"))
    wide = any(ord(c) > 127 for c in people)
    words = "=?UTF-8?B?" in people
    if (s["headers"], wide, words) not in (("ascii", False, False), ("encoded", False, True), ("utf8", True, False)):
        fail(f"headers={s['headers']} and the From, To and Subject lines hold "
             f"{'letters outside ASCII' if wide else 'ASCII only'}{' and encoded words' if words else ''}")
    if not values["From"].endswith(" <alice@example.com>"):
        fail(f"From is {values['From']!r}, not an address in a domain RFC 2606 keeps for examples")
    eml_recipients(values["To"], int(s["recipients"]))
    return eml_list_fields(values) if lists else None


def eml_list_fields(values):
    """What a newsletter adds after Subject: the list (RFC 2919), a mailto
    address and then the https one RFC 8058 requires (RFC 2369), whose opaque
    part is the message's own digits, and the one-click pair. The https
    address is returned for the footers to point at."""
    web = EML_UNSUBSCRIBE_WEB + values["Message-ID"][1:17]
    want = {"List-Id": EML_LIST_ID, "List-Unsubscribe": f"<{EML_UNSUBSCRIBE_MAIL}>, <{web}>",
            "List-Unsubscribe-Post": "List-Unsubscribe=One-Click"}
    for name, value in want.items():
        if values[name] != value:
            fail(f"{name} is {values[name]!r}, and a newsletter writes {value!r}")
    return web


def eml_recipients(to, count):
    """To: the first recipient by name, then every other one by address alone,
    numbered, all in domains RFC 2606 keeps for examples."""
    addresses = to.split(",")
    if not addresses[0].endswith(" <bob@example.org>"):
        fail(f"To starts with {addresses[0][:60]!r}, not an address in a domain RFC 2606 keeps for examples")
    want = [" recipient%06d@example.org" % n for n in range(2, count + 1)]
    if len(addresses) != count or addresses[1:] != want:
        fail(f"To holds {len(addresses)} addresses, and recipients={count} orders them numbered from 2")


def eml_params(value):
    """A header value as its first word and its parameters, quotes kept."""
    parts = re.findall(r'(?:[^;"]|"[^"]*")+', value)
    params = {}
    for p in parts[1:]:
        key, _, v = p.strip().partition("=")
        params[key] = v
    return parts[0].strip(), params


def eml_entity(headers, body, eol, s, found, top):
    """One entity: a multipart one walked part by part, a leaf judged as text,
    as an attached file, as a picture or as a message inside."""
    kind, params = eml_params(headers["Content-Type"])
    if not kind.startswith("multipart/"):
        eml_leaf(kind, params, headers, body, eol, s, found)
        return
    if kind == "multipart/related" and params.get("type") != '"text/html"':
        fail(f"multipart/related says its root is {params.get('type')}, and its root is the HTML (RFC 2387 3.1)")
    boundary = params.get("boundary", "").strip('"').encode()
    if not boundary.startswith(b"=_"):
        fail(f"the boundary {boundary!r} is not one that base64 and quoted-printable cannot produce")
    opener, close = b"--" + boundary + eol, eol + b"--" + boundary + b"--"
    end = body.rfind(close)
    if not body.startswith(opener) or end < 0:
        fail(f"{kind} does not open with its boundary or has no closing one")
    if body[end + len(close):] != (eol if top else b""):
        fail(f"{kind} has something after its closing boundary")
    for piece in body[len(opener):end].split(eol + b"--" + boundary + eol):
        if any(line.startswith(b"--" + boundary) for line in piece.split(eol)):
            fail(f"the boundary of {kind} appears inside one of its parts")
        part_head, part_body = eml_split(piece, eol, f"a part of {kind}")
        eml_entity(dict(eml_fields(part_head, eol, f"a part of {kind}")), part_body, eol, s, found, top=False)


def eml_leaf(kind, params, headers, body, eol, s, found):
    """A part that holds no parts, put where it belongs."""
    if kind == "message/rfc822":
        eml_name_of(kind, params, headers, s, "attachment")
        if "Content-Transfer-Encoding" in headers:
            fail(f"a message inside is in {headers['Content-Transfer-Encoding']}, and RFC 2046 5.2.1 keeps it as it is")
        found["messages"].append(body)
    elif "Content-ID" in headers:
        found["pictures"].append(eml_file(kind, params, headers, body, eol, s, "inline"))
    elif "Content-Disposition" in headers:
        # A picture beside a plain text is inline and has no Content-ID, as
        # nothing points at it. Anything else with a disposition is attached.
        inline = eml_params(headers["Content-Disposition"])[0] == "inline"
        if inline and s["body"] != "plain":
            fail(f"a {kind} part is inline with no Content-ID, and only a plain text carries pictures that way")
        leaf = eml_file(kind, params, headers, body, eol, s, "inline" if inline else "attachment")
        found["pictures" if inline else "files"].append(leaf)
    else:
        found["texts"].append(eml_text(kind, params, headers, body, s))


def eml_text(kind, params, headers, body, s):
    """A text part in the character set and the encoding text_encoding orders,
    with the line in Polish - and in Japanese where the character set has it -
    exactly when it is not 7bit."""
    encoding = s["text_encoding"]
    charset = "us-ascii" if encoding == "7bit" else s["charset"]
    if params.get("charset") != charset or headers.get("Content-Transfer-Encoding") != encoding:
        fail(f"a {kind} part says charset {params.get('charset')} in {headers.get('Content-Transfer-Encoding')}, "
             f"and text_encoding={encoding} with charset={s['charset']} makes {charset} in {encoding}")
    eol = "\r\n" if s["line_endings"] == "crlf" or encoding == "base64" else "\n"
    if encoding == "quoted-printable":
        raw = eml_unquote(body, eol.encode())
    elif encoding == "base64":
        raw = eml_base64_text(body, b"\r\n" if s["line_endings"] == "crlf" else b"\n")
    else:
        raw = body
    text = raw.decode(EML_CODECS[charset])
    wide = encoding != "7bit"
    if (EML_POLISH in text) != wide or ("日本語" in text) != (wide and charset == "utf-8"):
        fail(f"the {kind} part does not carry the line text_encoding={encoding} with charset={s['charset']} makes")
    for line in text.split(eol):
        if line.startswith(("From ", "--")) or line == ".":
            fail(f"a line of the {kind} part starts the way a boundary, an mbox file or SMTP reads: {line[:20]!r}")
    return {"kind": "text", "type": kind, "text": text}


def eml_base64_text(body, eol):
    """A text in base64: full lines of 76 but the last, then nothing but the
    empty lines that bring the message to its size."""
    import base64

    lines = body.split(eol) if body else []
    while lines and lines[-1] == b"":
        lines.pop()
    eml_base64_lines(lines, "the text")
    return base64.b64decode(b"".join(lines), validate=True)


def eml_base64_lines(lines, what):
    for i, line in enumerate(lines):
        if not EML_BASE64_LINE.match(line) or (i < len(lines) - 1 and len(line) != 76) or len(line) > 76:
            fail(f"line {i + 1} of {what} is not a line of base64 76 long: {line[:40]!r}")


def eml_unquote(body, eol):
    """Quoted-printable decoded, after the lines are checked against RFC 2045
    section 6.7: at most 76 characters, no space at the end, no = that is not
    a soft break or two upper case hexadecimal digits."""
    out = bytearray()
    for line in body.split(eol):
        if len(line) > 76 or line[-1:] in (b" ", b"\t"):
            fail(f"a quoted-printable line is {len(line)} characters or ends in white space")
        soft = line.endswith(b"=")
        line = line[:-1] if soft else line
        if re.search(rb"=(?![0-9A-F]{2})", line):
            fail(f"a quoted-printable line holds an = that is not =XX: {line[:40]!r}")
        out += re.sub(rb"=([0-9A-F]{2})", lambda m: bytes([int(m.group(1), 16)]), line)
        if not soft:
            out += eol
    return bytes(out[: -len(eol)])


def eml_words(text):
    return re.findall(r"[^\s<>]+", text)


def eml_file(kind, params, headers, body, eol, s, disposition):
    """An attached file or a picture: base64 in full lines of 76, its
    disposition, its Content-ID when the HTML points at it, and its name where
    and how filename_style and headers put it."""
    if headers.get("Content-Transfer-Encoding") != "base64":
        fail(f"a {kind} file is in {headers.get('Content-Transfer-Encoding')}, not base64")
    cid = None
    if "Content-ID" in headers:
        match = EML_CID.match(headers["Content-ID"])
        if not match:
            fail(f"the Content-ID {headers['Content-ID']!r} is not the one this tool writes")
        cid = match.group(1)
    lines = body.split(eol) if body else []
    eml_base64_lines(lines, f"a {kind} file")
    import base64

    data = base64.b64decode(b"".join(lines), validate=True)
    name = eml_name_of(kind, params, headers, s, disposition)
    return {"kind": "file", "type": kind, "name": name, "bytes": data, "cid": cid}


def eml_name_of(kind, params, headers, s, disposition):
    """The disposition a part is written with, and its name read from where
    filename_style says it is."""
    got, dparams = eml_params(headers["Content-Disposition"])
    if got != disposition:
        fail(f"a {kind} part is {got}, not {disposition}")
    name = eml_file_name(kind, params, dparams, s)
    if name is not None and (not EML_NAME.match(name) or name.startswith(EML_WIDE_PREFIX) != (s["headers"] != "ascii")):
        fail(f"a {kind} part is named {name!r}, not the way headers={s['headers']} names one")
    return name


def eml_file_name(kind, params, dparams, s):
    """The name of an attached file, read from where filename_style says it is
    and nowhere else, decoded the way it says it is written - or none."""
    from urllib.parse import unquote

    style, encoded = s["filename_style"], s["headers"] == "encoded"
    in_type = "name" in params
    in_disposition = sorted(k for k in dparams if k.startswith("filename"))
    want_type = style in ("rfc2047", "both", "content-type")
    want_disposition = style in ("rfc2231", "rfc2047", "both")
    if in_type != want_type or bool(in_disposition) != want_disposition:
        fail(f"filename_style={style} and the name is {'in' if in_type else 'not in'} Content-Type and "
             f"{'in' if in_disposition else 'not in'} Content-Disposition")
    names = []
    if in_type:
        names.append(eml_quoted(params["name"], encoded))
    if in_disposition == ["filename"]:
        names.append(eml_quoted(dparams["filename"], encoded and style == "rfc2047"))
    elif in_disposition:
        if not encoded or style == "rfc2047":
            fail(f"filename_style={style} with headers={s['headers']} writes the name in RFC 2231 form")
        joined = "".join(dparams[k] for k in sorted(in_disposition, key=lambda k: int(re.sub(r"\D", "", k) or 0)))
        if not joined.startswith("UTF-8''"):
            fail(f"an RFC 2231 name does not say UTF-8: {joined[:30]!r}")
        names.append(unquote(joined[len("UTF-8''"):], encoding="utf-8", errors="strict"))
    if style == "none":
        return None
    if len(set(names)) != 1:
        fail(f"the {kind} part has two names: {names}")
    return names[0]


def eml_quoted(value, encoded):
    """A name in quotes, as it is or as RFC 2047 words when encoded is true."""
    import base64

    if not (value.startswith('"') and value.endswith('"')):
        fail(f"a name is not in quotes: {value[:40]!r}")
    inner = value[1:-1]
    words = re.findall(r"=\?UTF-8\?B\?([A-Za-z0-9+/=]+)\?=", inner)
    if not encoded:
        if words:
            fail(f"a name is in encoded words that headers does not ask for: {inner[:40]!r}")
        return inner
    if not words or re.sub(r"=\?UTF-8\?B\?[A-Za-z0-9+/=]+\?=", "", inner).strip():
        fail(f"a name is not encoded words and nothing else: {inner[:40]!r}")
    return b"".join(base64.b64decode(w) for w in words).decode("utf-8")


# RTF, written against the specification (RTF 1.6, read 2026-10-15) and the
# measurement in docs/RTF-2026-10-15.md section 6.1. Five readers took eleven of
# twelve broken files, so this is the layer that refuses them.

RTF_BS = chr(92)
# The code page each \fcharset the generator declares stands for.
RTF_CHARSETS = {0: "cp1252", 238: "cp1250", 204: "cp1251", 128: "cp932", 178: "cp1256"}
RTF_NAMED = {"emdash": chr(0x2014), "endash": chr(0x2013), "lquote": chr(0x2018), "rquote": chr(0x2019),
             "ldblquote": chr(0x201C), "rdblquote": chr(0x201D), "bullet": chr(0x2022), "tab": "\t",
             "line": "\n"}
# The sentences characters=international adds, built from their code points
# here rather than taken from the generator.
RTF_ARABIC = "".join(chr(c) for c in (0x647, 0x630, 0x627, 0x20, 0x646, 0x635, 0x20, 0x628, 0x627, 0x644,
                                      0x644, 0x63A, 0x629, 0x20, 0x627, 0x644, 0x639, 0x631, 0x628, 0x64A,
                                      0x629, 0x2E))
RTF_SCRIPTS = [
    "Za" + chr(0x17C) + chr(0xF3) + chr(0x142) + chr(0x107) + " g" + chr(0x119) + chr(0x15B) + "l" + chr(0x105) +
    " ja" + chr(0x17A) + chr(0x144) + ".",
    "".join(chr(c) for c in (0x42D, 0x442, 0x43E)) + " " + "".join(chr(c) for c in (0x442, 0x435, 0x43A, 0x441, 0x442)) +
    " " + chr(0x43D) + chr(0x430) + " " + "".join(chr(c) for c in (0x440, 0x443, 0x441, 0x441, 0x43A, 0x43E, 0x43C)) +
    " " + "".join(chr(c) for c in (0x44F, 0x437, 0x44B, 0x43A, 0x435)) + ".",
    "".join(chr(c) for c in (0x3053, 0x308C, 0x306F, 0x65E5, 0x672C, 0x8A9E, 0x306E, 0x30C6, 0x30AD, 0x30B9,
                             0x30C8, 0x3067, 0x3059, 0x3002)),
    RTF_ARABIC,
    "Emoji " + chr(0x1F600) + " and a sequence " + chr(0x1F469) + chr(0x200D) + chr(0x1F4BB) +
    ", a letter in two code points e" + chr(0x301) + ", the characters RTF escapes " + RTF_BS + " { }" +
    " and the ones it names " + chr(0x2014) + " " + chr(0x2013) + " " + chr(0x2018) + "q" + chr(0x2019) +
    " " + chr(0x201C) + "qq" + chr(0x201D) + " " + chr(0x2022) + ", a space that does not break" + chr(0xA0) +
    "and the euro " + chr(0x20AC) + ".",
]
# Every control word the generator writes, by what asks for it. A word outside
# these is a typo a tolerant reader would skip in silence.
RTF_WORDS = {"rtf", "ansi", "ansicpg", "deff", "uc", "fonttbl", "f", "fswiss", "par", "pard",
             "outlinelevel", "b", "i", "fs", "li", "fi", "pntext", "bullet", "tab", "pn", "pnlvlblt",
             "pnindent", "pntxtb", "trowd", "cellx", "intbl", "cell", "row"}
RTF_WORDS_INTERNATIONAL = {"fcharset", "fmodern", "rtlpar", "rtlch", "u", "emdash", "endash", "lquote",
                           "rquote", "ldblquote", "rdblquote"}
RTF_WORDS_EVERY = {"info", "title", "author", "keywords", "doccomm", "header", "footer", "super", "chftn",
                   "footnote", "plain", "atnid", "atnauthor", "chatn", "annotation", "v", "field", "fldinst",
                   "fldrslt", "bkmkstart", "bkmkend", "tfgunknown", "tfgword", "line", "page", "sect", "sectd"}
RTF_EVERY_PIECES = ["{" + RTF_BS + "info{" + RTF_BS + "title ", "{" + RTF_BS + "header" + RTF_BS + "pard ",
                    "{" + RTF_BS + "footer" + RTF_BS + "pard ", "{" + RTF_BS + "footnote" + RTF_BS + "pard",
                    RTF_BS + "*" + RTF_BS + "annotation", "{" + RTF_BS + "v ",
                    RTF_BS + "fldinst HYPERLINK \"https://example.com/", RTF_BS + "*" + RTF_BS + "bkmkstart ",
                    "{" + RTF_BS + "*" + RTF_BS + "tfgunknown ", "{" + RTF_BS + "tfgword ",
                    RTF_BS + "line ", RTF_BS + "page", RTF_BS + "sect" + RTF_BS + "sectd"]


def rtf_tokens(text):
    """The tokens of the document, in order: ("{",), ("}",), ("word", name,
    parameter or None), ("hex", byte), ("sym", character), ("text", character)
    and ("eol", character). A word longer than the 32 letters the
    specification allows, a parameter outside a signed 16 bit number and a
    \\' without two hex digits end the check."""
    i, n = 0, len(text)
    while i < n:
        c = text[i]
        if c in "{}":
            yield (c,)
            i += 1
        elif c in "\r\n":
            yield ("eol", c)
            i += 1
        elif c != RTF_BS:
            yield ("text", c)
            i += 1
        else:
            i = yield from rtf_control(text, i + 1)


def rtf_control(text, i):
    """One control word or control symbol after its backslash, and where the
    next token starts."""
    m = re.match(r"([a-z]+)(-?[0-9]+)? ?", text[i:i + 64])
    if m:
        name = m.group(1)
        if len(name) > 32:
            fail(f"a control word of {len(name)} letters, past the 32 the specification allows: {name[:40]}")
        param = int(m.group(2)) if m.group(2) is not None else None
        if param is not None and not -32768 <= param <= 32767:
            fail(f"\\{name} carries {param}, outside a signed 16 bit number")
        yield ("word", name, param)
        return i + m.end()
    if text[i:i + 1] == "'":
        h = text[i + 1:i + 3]
        if not re.fullmatch(r"[0-9a-f]{2}", h):
            fail(f"\\' is followed by {h!r} rather than two lower case hex digits")
        yield ("hex", int(h, 16))
        return i + 3
    if i >= len(text):
        fail("the document ends with a backslash, which escapes nothing")
    yield ("sym", text[i])
    return i + 1


class RtfState:
    """What the reader has to remember per group: the font, the count of
    fallback characters after a \\u, and whether the group is a destination
    whose text is not the body."""

    def __init__(self, font=0, uc=1, hidden=False):
        self.font, self.uc, self.hidden = font, uc, hidden

    def copy(self):
        return RtfState(self.font, self.uc, self.hidden)


def rtf_fonts(data):
    """The fonts the table declares, number to code page.

    Read entry by entry rather than with one expression for the whole table:
    a repeated group of entries whose inside can also match a semicolon backs
    off exponentially on a long table that never closes (CodeQL py/redos on
    the first version, review of #191). Every entry is one group with no
    group inside it, so the table ends at the first two closing braces."""
    start = data.find("{" + RTF_BS + "fonttbl{")
    end = data.find("}}", start)
    if start < 0 or end < 0:
        fail("no font table, which the header of every document has to carry")
    fonts = {}
    for entry in data[start + len("{" + RTF_BS + "fonttbl"):end + 1].split("}")[:-1]:
        m = re.fullmatch(r"\{\\f([0-9]+)([^{};]*);", entry)
        if not m:
            fail(f"a font table entry the generator never writes: {entry[:60]!r}")
        num, rest = m.group(1), m.group(2)
        cs = re.search(r"\\fcharset([0-9]+)", rest)
        fonts[int(num)] = RTF_CHARSETS.get(int(cs.group(1)) if cs else 0)
        if fonts[int(num)] is None:
            fail(f"font {num} declares a character set this check does not know: {rest!r}")
    return fonts


def rtf_read(data, settings):
    """Walk the document once: the groups balance and close at the last byte,
    every word is one the settings ask for, every \\u is followed by the
    fallback text_encoding says, and no line end joins two words. Returns the
    body paragraphs as text and the deepest group."""
    allowed = set(RTF_WORDS)
    if settings.get("characters") == "international":
        allowed |= RTF_WORDS_INTERNATIONAL
    if settings.get("elements") == "every":
        allowed |= RTF_WORDS_EVERY
    if settings.get("links", "0") != "0":
        allowed |= RTF_LINK_WORDS
    fonts = rtf_fonts(data)
    toks = list(rtf_tokens(data))
    stack, state, depth, deepest = [], RtfState(), 0, 0
    paras, cur, pending = [], [], []
    last, eol = None, False
    k = 0
    while k < len(toks):
        t = toks[k]
        k += 1
        if t[0] == "{":
            stack.append(state.copy())
            depth += 1
            deepest = max(deepest, depth)
            if k < len(toks) and toks[k] == ("sym", "*"):
                state.hidden = True
        elif t[0] == "}":
            if depth == 0:
                fail("a closing brace with no group open")
            rtf_flush(pending, fonts, state, cur)
            state = stack.pop()
            depth -= 1
            if depth == 0 and k != len(toks):
                fail(f"{len(toks) - k} token(s) after the brace that closes the document")
        elif t[0] == "eol":
            eol = True
            continue
        elif t[0] == "word":
            rtf_flush(pending, fonts, state, cur)
            name, param = t[1], t[2]
            if name not in allowed:
                fail(f"\\{name}, which these settings never write")
            if name in ("fonttbl", "info", "header", "footer", "footnote", "pntext", "pn", "fldinst", "atnid",
                        "atnauthor", "v"):
                state.hidden = True
            elif name == "f":
                if param not in fonts:
                    fail(f"\\f{param} names a font the table does not declare")
                state.font = param
            elif name == "uc":
                state.uc = param
            elif name == "u":
                k = rtf_fallback(toks, k, param, fonts, state, settings, cur)
            elif name == "par" and not state.hidden:
                paras.append("".join(cur))
                cur.clear()
            elif name in RTF_NAMED and not state.hidden:
                cur.append(RTF_NAMED[name])
        elif t[0] == "hex":
            # Only codepage writes a letter as its bytes alone. The other three
            # write a byte only as the fallback after a number, which the \u
            # branch has already taken.
            if settings.get("text_encoding", "unicode") != "codepage":
                fail(f"a code page byte {t[1]:#04x} outside the fallback of a \\u, which {settings.get('text_encoding', 'unicode')} never writes")
            pending.append(t[1])
        else:
            if eol and last is not None and last[0] == "text" and last[1] != " " and t[0] == "text":
                fail(f"a line end between {last[1]!r} and {t[1]!r}, which joins two words in every reader")
            rtf_flush(pending, fonts, state, cur)
            if not state.hidden:
                cur.append(chr(0xA0) if t == ("sym", "~") else t[1])
        last, eol = t, False
    if depth != 0:
        fail(f"{depth} group(s) still open at the end of the document - five readers measured, three refuse it")
    paras.append("".join(cur))
    return paras, deepest


def rtf_flush(pending, fonts, state, cur):
    """Decode the code page bytes gathered so far in the font's code page."""
    if not pending:
        return
    raw = bytes(pending)
    pending.clear()
    try:
        s = raw.decode(fonts[state.font])
    except UnicodeDecodeError:
        fail(f"the bytes {raw.hex()} are not text in {fonts[state.font]}, the code page of font {state.font}")
    if not state.hidden:
        cur.append(s)


def rtf_fallback(toks, k, unit, fonts, state, settings, cur):
    """A \\u and the uc characters after it: what they have to be under the
    text_encoding the file was ordered in. Returns where the next token is."""
    unit = unit + 65536 if unit < 0 else unit
    back = toks[k:k + state.uc]
    if len(back) < state.uc or any(b[0] not in ("hex", "text") for b in back):
        fail(f"\\u{unit} is followed by {back} rather than {state.uc} fallback character(s)")
    k += state.uc
    enc = settings.get("text_encoding", "unicode")
    if 0xD800 <= unit < 0xDC00:
        nxt = toks[k] if k < len(toks) else None
        if nxt is None or nxt[0] != "word" or nxt[1] != "u" or not 0xDC00 <= (nxt[2] + 65536 if nxt[2] < 0 else nxt[2]) < 0xE000:
            fail(f"the first half of a surrogate pair, {unit:#06x}, is not followed by the second")
    if enc == "literal":
        if back != [("text", "?")]:
            fail(f"literal writes a question mark after \\u{unit}, and found {back}")
    elif enc == "unicode" or 0xD800 <= unit < 0xE000:
        if back != [("hex", 0x3F)]:
            fail(f"{enc} writes \\'3f after \\u{unit}, and found {back}")
    else:
        rtf_page_fallback(unit, back, fonts[state.font], enc)
    if state.hidden:
        return k
    # The second half of a pair joins the first into the code point the two
    # stand for. Kept apart they compare unequal to the emoji, which is the
    # mistake striprtf makes (section 6.1 c).
    if 0xDC00 <= unit < 0xE000 and cur and 0xD800 <= ord(cur[-1][-1]) < 0xDC00:
        high = ord(cur[-1][-1])
        cur[-1] = cur[-1][:-1] + chr(0x10000 + ((high - 0xD800) << 10) + (unit - 0xDC00))
    else:
        cur.append(chr(unit))
    return k


def rtf_page_fallback(unit, back, page, enc):
    """The fallback of both, or a \\u under codepage: the letter in the font's
    code page, or \\'3f for a letter the code page does not hold."""
    try:
        want = chr(unit).encode(page)
    except UnicodeEncodeError:
        want = None
    got = bytes(b[1] for b in back if b[0] == "hex")
    if want is None:
        if back != [("hex", 0x3F)]:
            fail(f"{chr(unit)!r} is not in {page}, so its fallback is \\'3f, and found {back}")
        return
    if enc == "codepage":
        fail(f"codepage writes {chr(unit)!r} as its {page} bytes, and found it as \\u{unit}")
    if got != want or len(got) != len(back):
        fail(f"the fallback of \\u{unit} is {got.hex()} and {page} writes {want.hex()}")


RTF_LINK_WORDS = {"field", "fldinst", "fldrslt", "bkmkstart", "bkmkend"}
# The kinds of link the list goes through, held here on their own rather than
# taken from the generator (docs/RTF-2-2026-10-15.md section 2.5). A switch of
# a field has its backslash escaped.
RTF_LINK_KINDS = [
    ("HYPERLINK " + RTF_BS * 2 + 'l "tfg_links"', "link to a bookmark in this document"),
    ('HYPERLINK "page-2.rtf"', "relative link"),
    ('HYPERLINK "../folder/page-3.rtf"', "link to the folder above"),
    ('HYPERLINK "/root/page-4.rtf"', "link from the root"),
    ('HYPERLINK "https://example.com/path/page.html?a=1&b=2#part"', "absolute link with a query and a fragment"),
    ('HYPERLINK "https://example.com/path/page.html" ' + RTF_BS * 2 + 'l "part"', "absolute link with a location"),
    ('HYPERLINK "http://example.org/"', "http link"),
    ('HYPERLINK "//example.net/scheme-relative"', "link without a scheme"),
    ('HYPERLINK "https://example.com/caf%C3%A9?q=two%20words"', "percent encoded link"),
    ('HYPERLINK "https://xn--bcher-kva.example/"', "international domain link"),
    ('HYPERLINK "https://example.com:8443/port"', "link with a port"),
    ('HYPERLINK "mailto:someone@example.com?subject=Hello%20there"', "mail link"),
    ('HYPERLINK "tel:+1-555-0100"', "phone link"),
    ('HYPERLINK "ftp://example.com/file.txt"', "ftp link"),
    ('HYPERLINK "https://example.org/new" ' + RTF_BS * 2 + 't "_blank"', "link to a new window"),
    ('HYPERLINK "https://example.net/tip" ' + RTF_BS * 2 + 'o "This sentence is the screen tip of a link."', "link with a screen tip"),
    ('HYPERLINK "data:text/plain,hello"', "data link"),
]
RTF_CATALOGUE_LINK = "{" + RTF_BS + "field{" + RTF_BS + "*" + RTF_BS + 'fldinst HYPERLINK "https://example.com/tfg/link"}'
# The picture formats RTF names, the word that names each and its extension.
RTF_BLIPS = {"png": ("pngblip", ".png"), "jpg": ("jpegblip", ".jpg")}
RTF_PICT = re.compile(rb"\{\\pict\\([a-z]+)\\picw([0-9]{1,5})\\pich([0-9]{1,5})\\picwgoal([0-9]{1,5})\\pichgoal([0-9]{1,5})(?:\\bin([0-9]{1,19}) )?")
RTF_HEX_LINE = re.compile(rb"\r\n([0-9a-f]{1,128})")
RTF_PICTURE_NAME = re.compile(rb"(?:^|[\n{])inline_([0-9]{4,5})(\.[a-z]+) $")


def rtf_cut_pictures(data):
    """Every picture group cut out of the bytes before anything reads them as
    text, and each read on its own: with \\bin exactly the count it names,
    in hex lines of 128 digits after a line end each, and then the brace that
    closes it. A picture of 100 MB in hex would be 200 million tokens, and the
    bytes of a binary one are not text at all. The name in front stays in the
    paragraph, where every reader shows it.

    Searched in order from where the last picture ended, so bytes inside a
    binary picture are never taken for the start of another."""
    out, pictures, i = [], [], 0
    start = b"{" + RTF_BS.encode() + b"pict"
    while True:
        j = data.find(start, i)
        if j < 0:
            break
        n = len(pictures) + 1
        m = RTF_PICT.match(data, j)
        if not m:
            fail(f"picture {n} starts in a way the generator never writes: {data[j:j + 90]!r}")
        k = m.end()
        if m.group(6) is not None:
            size = int(m.group(6))
            raw = data[k:k + size]
            if len(raw) != size:
                fail(f"picture {n} says {size} B follow its \\bin, and the document ends {len(raw)} B later")
            k += size
        else:
            lines = []
            while (line := RTF_HEX_LINE.match(data, k)) is not None:
                lines.append(line.group(1))
                k = line.end()
            if not lines or any(len(x) != 128 for x in lines[:-1]) or len(lines[-1]) % 2:
                fail(f"picture {n} is not hex in lines of 128 digits, each after a line end: {data[m.end():m.end() + 40]!r}")
            raw = bytes.fromhex(b"".join(lines).decode("ascii"))
        if data[k:k + 1] != b"}":
            fail(f"after the data of picture {n} stands {data[k:k + 16]!r}, not the brace that closes it")
        name = RTF_PICTURE_NAME.search(data[max(0, j - 24):j])
        pictures.append({"blip": m.group(1).decode(), "w": int(m.group(2)), "h": int(m.group(3)),
                         "gw": int(m.group(4)), "gh": int(m.group(5)), "binary": m.group(6) is not None,
                         "raw": raw, "name": name and (int(name.group(1)), name.group(2).decode())})
        out.append(data[i:j])
        i = k + 1
    out.append(data[i:])
    return b"".join(out), pictures


def rtf_pixels(kind, raw):
    """The width and height a png or jpg file says it is."""
    if kind == "png":
        if raw[12:16] != b"IHDR":
            fail("a png picture without IHDR where the signature ends")
        return struct.unpack(">II", raw[16:24])
    i = 2
    while i + 9 <= len(raw):
        if raw[i] != 0xFF:
            fail(f"a jpg picture with {raw[i]:#04x} where a marker should stand, at {i}")
        if raw[i + 1] in (0xC0, 0xC1, 0xC2, 0xC3):
            h, w = struct.unpack(">HH", raw[i + 5:i + 9])
            return w, h
        i += 2 + struct.unpack(">H", raw[i + 2:i + 4])[0]
    fail("a jpg picture without a frame header to say its size")


def rtf_pictures(pictures, settings):
    """The pictures inline ordered, TOLD rather than counted and believed:
    as many as were asked, numbered in order, each of the format and size
    asked, written the way picture_data says, sized in pixels as the file
    says and on the page at 96 to the inch and no wider than the column, and
    each a file its own check accepts."""
    count = settings.get("inline", "0")
    if not re.fullmatch(r"[0-9]{1,5}", count) or int(count) > 10000:
        fail(f"the rtf check was told inline={count!r}, which is not a whole number from 0 to 10000")
    kind = settings.get("inline_format", "png")
    if kind not in RTF_BLIPS:
        fail(f"the rtf check was told inline_format={kind!r}, and RTF names only png and jpg")
    data = settings.get("picture_data", "hex")
    if data not in ("hex", "binary"):
        fail(f"the rtf check was told picture_data={data!r}, which is neither hex nor binary")
    size = html_size(settings.get("inline_size", "8kb"))
    if len(pictures) != int(count):
        fail(f"inline={count} was ordered and the document carries {len(pictures)} pictures")
    blip, ext = RTF_BLIPS[kind]
    for n, p in enumerate(pictures, start=1):
        if p["name"] != (n, ext) or p["blip"] != blip:
            fail(f"picture {n} is named {p['name']} with \\{p['blip']}, and inline_{n:04d}{ext} with \\{blip} was ordered")
        if p["binary"] != (data == "binary"):
            fail(f"picture {n} is written {'binary' if p['binary'] else 'in hex'}, and picture_data={data} was ordered")
        if len(p["raw"]) != size:
            fail(f"picture {n} is {len(p['raw'])} B, and inline_size={size} B was ordered")
        html_picture_verdict(kind, n, p["raw"])
        w, h = rtf_pixels(kind, p["raw"])
        gw, gh = (w * 15, h * 15) if w * 15 <= 8640 else (8640, h * 8640 // w)
        if (p["w"], p["h"], p["gw"], p["gh"]) != (w, h, gw, gh):
            fail(f"picture {n} says {p['w']}x{p['h']} pixels and {p['gw']}x{p['gh']} twips, and the file is {w}x{h}, which is {gw}x{gh}")


def rtf_links(text, settings):
    """The links ordered: as many fields as were asked besides the one of the
    catalogue, the kinds in turn, each with its own text, inside the bookmark
    the first kind points at.

    With links 0 there is no bookmark to ask about: a basic document carrying
    one is refused by the words rtf_read allows, and the only writer of the
    bookmark is the loop over the links, which a count of 0 never enters."""
    raw = settings.get("links", "0")
    if not re.fullmatch(r"[0-9]{1,7}", raw) or int(raw) > 1000000:
        fail(f"the rtf check was told links={raw!r}, which is not a whole number from 0 to 1000000")
    n = int(raw)
    field = re.compile(r"\{\\field\{\\\*\\fldinst (HYPERLINK [^{}]*)\}\{\\fldrslt ([^{}]*)\}\}")
    found = [(m.start(), m.end(), m.group(1), m.group(2)) for m in field.finditer(text)
             if not text.startswith(RTF_CATALOGUE_LINK, m.start())]
    if len(found) != n:
        fail(f"links={n} was ordered and the document carries {len(found)} links besides the catalogue's")
    for i, (_, _, inst, said) in enumerate(found):
        want = RTF_LINK_KINDS[i % len(RTF_LINK_KINDS)]
        if (inst, said) != want:
            fail(f"link {i + 1} is {inst!r} saying {said!r}, and the kinds in turn give {want[0]!r} saying {want[1]!r}")
    start = "{" + RTF_BS + "*" + RTF_BS + "bkmkstart tfg_links}"
    end = "{" + RTF_BS + "*" + RTF_BS + "bkmkend tfg_links}"
    if n == 0:
        return
    if text.count(start) != 1 or text.count(end) != 1:
        fail("the bookmark of the list stands other than once at each end")
    if text[found[0][0] - len(start):found[0][0]] != start or text[found[-1][1]:found[-1][1] + len(end)] != end:
        fail("the bookmark of the list does not open right before the first link and close right after the last")


def check_rtf(data, settings=None):
    """The document is 7 bit text but for its binary pictures, its groups
    balance and close at the last byte, and it holds what characters,
    text_encoding, elements, nesting, links, the pictures and the label
    ordered - read here by a reader of its own."""
    settings = settings or {}
    data, pictures = rtf_cut_pictures(data)
    bad = [b for b in data if b > 0x7E or (b < 0x20 and b not in (0x0D, 0x0A))]
    if bad:
        fail(f"{len(bad)} byte(s) outside 7 bit text, the first {bad[0]:#04x} - the generator writes every letter outside ASCII as an escape")
    text = data.decode("ascii")
    head = "{" + RTF_BS + "rtf1" + RTF_BS + "ansi" + RTF_BS + "ansicpg1252" + RTF_BS + "deff0" + RTF_BS + "uc1{" + RTF_BS + "fonttbl"
    if not text.startswith(head):
        fail(f"the header is not the one the generator writes: {text[:60]!r}")
    if not text.endswith("}"):
        fail("the document does not end with the brace that closes it")
    paras, deepest = rtf_read(text, settings)
    # Told before it is read, the way html_settings is: a value that is not a
    # number is a verdict, not a traceback (review of #191).
    raw = settings.get("nesting", "0")
    if not re.fullmatch(r"[0-9]{1,8}", raw) or int(raw) > 10000000:
        fail(f"the rtf check was told nesting={raw!r}, which is not a whole number from 0 to 10000000")
    nesting = int(raw)
    trailing = len(text) - len(text.rstrip("}"))
    if trailing != nesting + 1:
        fail(f"the document ends with {trailing} closing brace(s), and nesting {nesting} closes {nesting + 1}")
    if not nesting + 1 <= deepest <= nesting + 4:
        fail(f"the deepest group is {deepest} deep, and nesting {nesting} puts the content at {nesting + 1}")
    rtf_label(paras, settings)
    rtf_international(paras, text, settings)
    rtf_every(text, settings)
    rtf_pictures(pictures, settings)
    rtf_links(text, settings)
    ok(f"{len(paras)} paragraph(s), {deepest} group(s) deep, {len(pictures)} picture(s)")


def rtf_label(paras, settings):
    """The label is the first paragraph of the body when the file carries it."""
    if settings.get("label") == "true" and not (paras and paras[0].startswith("tfg - rtf - ")):
        fail(f"the first paragraph is {paras[0][:40] if paras else ''!r}, not the label")
    if settings.get("label") == "false" and any(p.startswith("tfg - rtf - ") for p in paras):
        fail("the document carries a label it was asked to go without")


def rtf_international(paras, text, settings):
    """The five paragraphs in other scripts, each read back to the sentence,
    when characters is international, and no escape at all when it is ascii."""
    if settings.get("characters") != "international":
        # A number and a right to left paragraph are words rtf_read does not
        # allow an ascii document, so they are refused there. A code page byte
        # is not a word, and under codepage rtf_read lets it through - so it
        # is the one mark asked here (review of #191).
        if RTF_BS + "'" in text:
            fail("characters ascii, and the document carries a code page byte")
        return
    norm = [unicodedata.normalize("NFC", p) for p in paras]
    for sentence in RTF_SCRIPTS:
        if unicodedata.normalize("NFC", sentence) not in norm:
            close = [p for p in paras if p[:6] == sentence[:6]]
            fail(f"no paragraph reads {sentence[:30]!r}, the nearest is {close[0][:40] if close else None!r}")
    if settings.get("text_encoding") == "codepage" and RTF_BS + "'" not in text:
        fail("codepage, and no code page byte in the document")


def rtf_every(text, settings):
    """With every, each part where text hides, the properties and the page
    header and footer in front of the label.

    With basic there is nothing to ask here: every word of those parts is
    missing from the words rtf_read allows a basic document, so a basic file
    carrying one is refused there, and a second check of the same words could
    never fail (review of #191)."""
    if settings.get("elements") != "every":
        return
    for piece in RTF_EVERY_PIECES:
        if piece not in text:
            fail(f"elements every, and no {piece!r}")
    first = text.find("tfg - rtf - ") if "tfg - rtf - " in text else len(text)
    for piece in RTF_EVERY_PIECES[:3]:
        if text.find(piece) > first:
            fail(f"{piece!r} comes after the first paragraph, and RTF puts it in front of the text")


OTLP_LINE_CEILING = 1 << 20
OTLP_SCHEMA = "https://opentelemetry.io/schemas/1.45.0"
OTLP_PADDING = "tfg.padding"
OTLP_NAMES = {"traces": ("resourceSpans", "scopeSpans", "spans"), "logs": ("resourceLogs", "scopeLogs", "logRecords"),
              "metrics": ("resourceMetrics", "scopeMetrics", "metrics")}
# The instruments of a file of metrics, written out here a second time rather
# than read from the generator: the member that holds the points, the unit,
# what a point carries, how many series, the attribute keys of a series, and
# whether a sum only grows or stays cumulative under delta (UpDownCounter).
OTLP_HTTP_KEYS = (["http.request.method", "url.scheme", "http.response.status_code", "http.route"],
                  ["http.request.method", "url.scheme", "error.type", "http.response.status_code", "http.route"])
OTLP_INSTRUMENTS = {
    "jvm.cpu.recent_utilization": {"member": "gauge", "unit": "1", "value": "double", "series": 1, "keys": ([],)},
    "shop.orders.pending": {"member": "gauge", "unit": "{order}", "value": "int", "series": 1, "keys": ([],)},
    "jvm.cpu.time": {"member": "sum", "unit": "s", "value": "double", "series": 1, "keys": ([],), "monotonic": True},
    "jvm.class.loaded": {"member": "sum", "unit": "{class}", "value": "int", "series": 1, "keys": ([],), "monotonic": True},
    "jvm.memory.used": {"member": "sum", "unit": "By", "value": "int", "series": 3, "keys": (["jvm.memory.pool.name", "jvm.memory.type"],),
                        "updown": True},
    "http.server.request.duration": {"member": "histogram", "unit": "s", "value": "histogram", "series": 16, "keys": OTLP_HTTP_KEYS},
    "jvm.gc.duration": {"member": "exponentialHistogram", "unit": "s", "value": "exponential", "series": 2,
                        "keys": (["jvm.gc.action", "jvm.gc.name"],)},
    "http.server.requests": {"member": "summary", "unit": "s", "value": "summary", "series": 16,
                             "keys": (["exception", "method", "outcome", "status", "uri"],)},
}
OTLP_METRIC_KINDS = {
    "gauge": ["jvm.cpu.recent_utilization", "shop.orders.pending"],
    "sum": ["jvm.cpu.time", "jvm.class.loaded", "jvm.memory.used"],
    "histogram": ["http.server.request.duration"],
    "exponential-histogram": ["jvm.gc.duration"],
    "summary": ["http.server.requests"],
}
OTLP_METRIC_KINDS["mixed"] = [n for k in ("gauge", "sum", "histogram", "exponential-histogram", "summary") for n in OTLP_METRIC_KINDS[k]]
# The bucket boundaries the HTTP conventions name for request durations.
OTLP_REQUEST_BOUNDS = [0.005, 0.01, 0.025, 0.05, 0.075, 0.1, 0.25, 0.5, 0.75, 1, 2.5, 5, 7.5, 10]
OTLP_QUANTILES = [0.5, 0.95, 0.99]
OTLP_MOST_MEASUREMENTS = 3
# The pitfalls. The enums by the names their .proto files give them, the
# fields that hold a number of 64 bits, and the fields that hold an id.
OTLP_ENUM_NAMES = {"kind": {1: "SPAN_KIND_INTERNAL", 2: "SPAN_KIND_SERVER"}, "code": {2: "STATUS_CODE_ERROR"},
                   "severityNumber": {5: "SEVERITY_NUMBER_DEBUG", 9: "SEVERITY_NUMBER_INFO", 13: "SEVERITY_NUMBER_WARN",
                                      17: "SEVERITY_NUMBER_ERROR"},
                   "aggregationTemporality": {1: "AGGREGATION_TEMPORALITY_DELTA", 2: "AGGREGATION_TEMPORALITY_CUMULATIVE"}}
OTLP_WIDE = {"startTimeUnixNano", "endTimeUnixNano", "timeUnixNano", "observedTimeUnixNano", "intValue", "asInt",
             "count", "bucketCounts", "zeroCount"}
OTLP_ID_KEYS = {"traceId", "spanId", "parentSpanId"}
OTLP_DIGITS = re.compile(r"[0-9]{1,20}")
OTLP_PITFALLS = {"id_encoding": ("hex", "upper-hex", "base64"), "enum_encoding": ("number", "name"), "key_case": ("camel", "snake"),
                 "large_numbers": ("text", "number"), "bom": ("false", "true"), "time_order": ("in-order", "out-of-order"),
                 "end_before_start": ("false", "true"), "empty_envelope": ("false", "true"), "body": ("text", "any-value"),
                 "non_finite": ("false", "true")}
# 2^53 + 1, the whole number a log body of any-value holds.
OTLP_BEYOND_DOUBLES = "9007199254740993"


def otlp_camel(key):
    head, *rest = key.split("_")
    return head + "".join(p[:1].upper() + p[1:] for p in rest)


def otlp_snake(key):
    return "".join("_" + c.lower() if c.isupper() else c for c in key)


def otlp_respell(value, settings, canonical, key=None):
    """A batch spelled the way the specification asks, out of one spelled with
    the pitfalls of settings, or the other way round. Each way changes only
    what the settings name, so a file that ignored one of them does not come
    back to itself when spelled again."""
    import base64
    import binascii

    if isinstance(value, dict):
        out = {}
        for k, v in value.items():
            plain = otlp_camel(k) if canonical and settings["key_case"] == "snake" else k
            name = otlp_snake(k) if not canonical and settings["key_case"] == "snake" else plain
            out[name] = otlp_respell(v, settings, canonical, plain)
        return out
    if isinstance(value, list):
        return [otlp_respell(v, settings, canonical, key) for v in value]
    if key in OTLP_ENUM_NAMES and settings["enum_encoding"] == "name":
        names = OTLP_ENUM_NAMES[key]
        if canonical:
            return {n: v for v, n in names.items()}.get(value, value) if isinstance(value, str) else value
        return names.get(value, value) if type(value) is int else value
    if key in OTLP_WIDE and settings["large_numbers"] == "number":
        if canonical:
            return str(value) if type(value) is int else value
        # ASCII digits alone: str.isdigit also takes a superscript two, which
        # int() refuses (review of #233). Twenty is the most a uint64 has.
        return int(value) if isinstance(value, str) and OTLP_DIGITS.fullmatch(value) else value
    if key in OTLP_ID_KEYS and settings["id_encoding"] != "hex" and isinstance(value, str):
        if settings["id_encoding"] == "upper-hex":
            return value.lower() if canonical else value.upper()
        try:
            return base64.b64decode(value, validate=True).hex() if canonical else base64.b64encode(bytes.fromhex(value)).decode()
        except (binascii.Error, ValueError):
            return value
    return value


def otlp_canonical(batches, settings):
    """The batches spelled the way the specification asks, each checked to be
    exactly what the pitfalls make of that spelling."""
    out = []
    for number, doc in enumerate(batches, start=1):
        canon = otlp_respell(doc, settings, True)
        if otlp_respell(canon, settings, False) != doc:
            fail(f"batch {number} is not spelled the way id_encoding={settings['id_encoding']}, enum_encoding={settings['enum_encoding']}, "
                 f"key_case={settings['key_case']} and large_numbers={settings['large_numbers']} spell it")
        out.append(canon)
    return out


def otlp_tick(n, settings):
    """Where on the clock the nth trace, log record or collection is dated:
    there, or with time_order out-of-order where its neighbour would be."""
    return n ^ 1 if settings["time_order"] == "out-of-order" else n
OTLP_STATUSES = {"realistic": {200, 201, 204, 301, 302, 304, 400, 401, 403, 404, 409, 429, 500, 502, 503},
                 "success": {200, 201, 204, 206},
                 "client-errors": {400, 401, 403, 404, 409, 410, 422, 429},
                 "server-errors": {500, 502, 503, 504}}
# The severity numbers logs.proto gives the first of each range.
OTLP_LEVELS = {"DEBUG": 5, "INFO": 9, "WARN": 13, "ERROR": 17}
OTLP_LEVEL_MIXES = {"realistic": {"INFO", "WARN", "ERROR", "DEBUG"}, "quiet": {"INFO"},
                    "errors": {"ERROR", "WARN", "INFO"}, "debug": {"DEBUG", "INFO", "WARN"}}
# What the HTTP conventions ask of a server span, in the order this tool writes them.
OTLP_REQUEST_ATTRIBUTES = ["http.request.method", "http.route", "url.path", "url.scheme", "http.response.status_code",
                           "server.address", "client.address", "user_agent.original"]
OTLP_HEX = re.compile(r"^[0-9a-f]+$")
# Nineteen digits: every moment from 2001 to 2262 counted in nanoseconds.
OTLP_TIME = re.compile(r"^[1-9][0-9]{18}$")


def otlp_dump(value, indented):
    """The text one layout makes of a value: no whitespace at all, or two
    spaces a level with every value on its own line."""
    import json

    if indented:
        return json.dumps(value, indent=2, ensure_ascii=False)
    return json.dumps(value, separators=(",", ":"), ensure_ascii=False)


def otlp_parted(text, expected):
    """Where a text parts from the text it should be, with what stands there."""
    at = next((i for i, (a, b) in enumerate(zip(text, expected)) if a != b), min(len(text), len(expected)))
    return f"at byte {at}, {text[max(0, at - 30):at + 30]!r}"


def otlp_not_json(literal):
    """NaN, Infinity and -Infinity, which CPython's json reads and writes back
    and no JSON grammar has. Read quietly, one of them in a value nothing else
    looks at would pass the comparison of the layout (review of #230)."""
    raise ValueError(f"{literal} is not a JSON number")


def otlp_object(text, where):
    import json

    try:
        doc = json.loads(text, parse_constant=otlp_not_json)
    except RecursionError:
        fail(f"{where} is nested deeper than a JSON reader goes")
    except ValueError as exc:
        fail(f"{where} is not JSON: {exc}")
    if not isinstance(doc, dict):
        fail(f"{where} is not a JSON object")
    return doc


def otlp_batches(text, settings):
    """The batches of the file, each read from text laid out the way formatting
    says and written exactly the way this tool writes a batch."""
    layout = settings["formatting"]
    if layout == "record-per-line":
        if not text.endswith("\n"):
            fail("the file does not end with a newline")
        batches = []
        for number, line in enumerate(text[:-1].split("\n"), start=1):
            size = len(line.encode("utf-8"))
            if size > OTLP_LINE_CEILING:
                fail(f"line {number} is {size} B, and the file receiver of the Collector drops a line longer than {OTLP_LINE_CEILING} B")
            doc = otlp_object(line, f"line {number}")
            if otlp_dump(doc, False) != line:
                fail(f"line {number} is not written the way a batch is: it parts from the rule {otlp_parted(line, otlp_dump(doc, False))}")
            batches.append(doc)
        return batches
    if layout not in ("minified", "indented"):
        fail(f"the otlp check was told formatting={layout!r}, which is not a layout this tool writes")
    doc = otlp_object(text, "the file")
    expected = otlp_dump(doc, True) + "\n" if layout == "indented" else otlp_dump(doc, False)
    if text != expected:
        fail(f"the file is not laid out {layout}: it parts from the rule {otlp_parted(text, expected)}")
    return [doc]


def otlp_records(batches, settings):
    """Every record of the file in order, out of batches that each name one
    resource and one scope and hold as many records as batch says."""
    records, sizes = [], []
    for number, doc in enumerate(batches, start=1):
        held = otlp_scope(doc, number, settings)
        sizes.append(len(held))
        records.extend(held)
    if settings["formatting"] == "record-per-line":
        size = settings["batch"]
        if any(n != size for n in sizes[:-1]) or sizes[-1] > size:
            fail(f"the batches hold {sizes[:6]} records, and batch={size} asks for that many on every line and no more on the last")
    return records


def otlp_scope(doc, number, settings):
    """The records of one batch, out of an envelope that names one resource
    and one scope."""
    top, mid, leaf = OTLP_NAMES[settings["signal"]]
    if list(doc) != [top] or len(doc[top]) != 1:
        fail(f"batch {number} is not one {top} entry: its members are {list(doc)}")
    res = doc[top][0]
    if list(res) != ["resource", mid, "schemaUrl"] or res["schemaUrl"] != OTLP_SCHEMA:
        fail(f"batch {number}: the resource entry has the members {list(res)}, not a resource, {mid} and the schema of the conventions")
    if list(res["resource"]) != ["attributes"] or [a["key"] for a in res["resource"]["attributes"]] != ["service.name", "service.version"]:
        fail(f"batch {number}: the resource does not carry service.name and service.version and nothing else")
    for a in res["resource"]["attributes"]:
        if list(a) != ["key", "value"] or not otlp_text(f"the resource of batch {number}", a["value"]):
            fail(f"batch {number}: the resource attribute {a['key']} is not one key with a text in it")
    if len(res[mid]) != 1:
        fail(f"batch {number} holds {len(res[mid])} scopes, not one")
    scope = res[mid][0]
    if list(scope) != ["scope", leaf, "schemaUrl"] or scope["schemaUrl"] != OTLP_SCHEMA or list(scope["scope"]) != ["name", "version"]:
        fail(f"batch {number}: the scope entry has the members {list(scope)}, not a named scope, {leaf} and the schema of the conventions")
    if not all(isinstance(v, str) and v for v in scope["scope"].values()):
        fail(f"batch {number}: the scope does not carry its name and its version as text")
    if not scope[leaf]:
        fail(f"batch {number} holds no record, an envelope the specification asks senders not to write")
    return scope[leaf]


def otlp_attributes(what, record, last):
    """The attributes of a record by key, in the order written. The padding
    attribute is taken out: it belongs on the last record of the file and on
    no other, after every attribute that says something."""
    found = {}
    for a in record["attributes"]:
        if list(a) != ["key", "value"] or len(a["value"]) != 1 or a["key"] in found:
            fail(f"{what} has an attribute that is not one key with one value, or a key twice")
        found[a["key"]] = a["value"]
    if (OTLP_PADDING in found) != last:
        fail(f"{what} {'carries' if OTLP_PADDING in found else 'carries no'} {OTLP_PADDING} attribute, and the last record of the file is the one that does")
    if last:
        if list(found)[-1] != OTLP_PADDING:
            fail(f"{what} does not carry {OTLP_PADDING} as its last attribute")
        otlp_text(what, found.pop(OTLP_PADDING))
    return found


def otlp_text(what, value):
    if list(value) != ["stringValue"] or not isinstance(value["stringValue"], str):
        fail(f"{what} has a value that is not text where this tool writes text")
    return value["stringValue"]


def otlp_whole(what, value):
    """A whole number, which the JSON encoding of OTLP writes as text."""
    if list(value) != ["intValue"] or not isinstance(value["intValue"], str) or not OTLP_DIGITS.fullmatch(value["intValue"]):
        fail(f"{what} has a whole number that is not written as text of digits")
    return int(value["intValue"])


def otlp_id(what, value, digits):
    if not isinstance(value, str) or len(value) != digits or not OTLP_HEX.match(value) or not value.strip("0"):
        fail(f"{what} is {value!r}, not {digits} hex digits in lower case with a bit set")


def otlp_time(what, value):
    if not isinstance(value, str) or not OTLP_TIME.match(value):
        fail(f"{what} is {value!r}, not a time in nanoseconds written as text of nineteen digits")
    return int(value)


def otlp_spans(spans, settings, start, step):
    """Spans in traces of depth spans each: a request, then the work inside it,
    every span the child of the one before and lying inside it."""
    depth, traces, previous = settings["depth"], 0, None
    for number, sp in enumerate(spans, start=1):
        level, what = (number - 1) % depth, f"span {number}"
        want = (["traceId", "spanId"] + (["parentSpanId"] if level else [])
                + ["name", "kind", "startTimeUnixNano", "endTimeUnixNano", "attributes", "status"])
        if list(sp) != want:
            fail(f"{what} has the members {list(sp)}, not {want}")
        otlp_id(f"the trace id of {what}", sp["traceId"], 32)
        otlp_id(f"the id of {what}", sp["spanId"], 16)
        begin, end = otlp_time(f"the start of {what}", sp["startTimeUnixNano"]), otlp_time(f"the end of {what}", sp["endTimeUnixNano"])
        if settings["end_before_start"] == "true":
            if end >= begin:
                fail(f"{what} ends at or after the moment it starts, and end_before_start=true dates every span the other way round")
            begin, end = end, begin
        if end <= begin:
            fail(f"{what} ends at or before the moment it starts")
        attrs = otlp_attributes(what, sp, number == len(spans))
        if level == 0:
            if begin != start + otlp_tick(traces, settings) * step:
                fail(f"{what} opens trace {traces + 1} at {begin}, and start, rate and time_order put it at {start + otlp_tick(traces, settings) * step}")
            traces += 1
            otlp_request(what, sp, attrs, settings)
        else:
            if sp["traceId"] != previous[0]["traceId"] or sp["parentSpanId"] != previous[0]["spanId"]:
                fail(f"{what} is not the child of the span before it, in the same trace")
            if type(sp["kind"]) is not int or sp["kind"] != 1 or sp["status"] != {}:
                fail(f"{what} is work inside a request, and is not an internal span with its status unset")
            if list(attrs) != ["code.function.name"] or otlp_text(what, attrs["code.function.name"]) != sp["name"]:
                fail(f"{what} is not named after the function it carries")
            if not (previous[1] < begin and end < previous[2]):
                fail(f"{what} does not lie inside its parent")
        previous = (sp, begin, end)
    return f"{len(spans)} spans in {traces} traces"


def otlp_request(what, sp, attrs, settings):
    """A server span of the HTTP conventions: named after its method and its
    route, and an error exactly when the response code is 500 or above."""
    if list(attrs)[:len(OTLP_REQUEST_ATTRIBUTES)] != OTLP_REQUEST_ATTRIBUTES:
        fail(f"{what} carries the attributes {list(attrs)}, not those the HTTP conventions ask of a server span")
    code = otlp_whole(what, attrs["http.response.status_code"])
    failed = code >= 500
    if list(attrs)[len(OTLP_REQUEST_ATTRIBUTES):] != (["error.type"] if failed else []):
        fail(f"{what} ends with {code} and {'carries no' if failed else 'carries an'} error.type beside it")
    if type(sp["kind"]) is not int or sp["kind"] != 2:
        fail(f"{what} is a request and its kind is {sp['kind']!r}, not 2 for a server span")
    if sp["name"] != otlp_text(what, attrs["http.request.method"]) + " " + otlp_text(what, attrs["http.route"]):
        fail(f"{what} is named {sp['name']!r}, not after its method and its route")
    if code not in OTLP_STATUSES[settings["status_mix"]]:
        fail(f"{what} ends with {code}, which status_mix={settings['status_mix']} does not hold")
    if failed and (otlp_text(what, attrs["error.type"]) != str(code) or sp["status"] != {"code": 2}):
        fail(f"{what} ends with {code} and is not recorded as an error with that code as its type")
    if not failed and sp["status"] != {}:
        fail(f"{what} ends with {code} and its status is {sp['status']!r}, where the conventions leave it unset")


def otlp_log_records(entries, settings, start, step):
    """Log records one tick of the clock apart, each with a severity of the mix
    and, when trace_context says so, the trace and the span it was written in."""
    context = ["flags", "traceId", "spanId"] if settings["trace_context"] else []
    want = ["timeUnixNano", "observedTimeUnixNano", "severityNumber", "severityText", "body", "attributes"] + context
    for number, en in enumerate(entries, start=1):
        what = f"log record {number}"
        if list(en) != want:
            fail(f"{what} has the members {list(en)}, not {want}")
        at = otlp_time(f"the time of {what}", en["timeUnixNano"])
        due = start + otlp_tick(number - 1, settings) * step
        if at != due or en["observedTimeUnixNano"] != en["timeUnixNano"]:
            fail(f"{what} is dated {at}, and start, rate and time_order put it at {due} with the same moment observed")
        level = en["severityText"]
        if level not in OTLP_LEVEL_MIXES[settings["level_mix"]]:
            fail(f"{what} has the severity {level!r}, which level_mix={settings['level_mix']} does not hold")
        if type(en["severityNumber"]) is not int or en["severityNumber"] != OTLP_LEVELS[level]:
            fail(f"{what} says {level} and carries the number {en['severityNumber']!r}, not {OTLP_LEVELS[level]}")
        otlp_body(what, en["body"], number - 1, settings)
        attrs = otlp_attributes(what, en, number == len(entries))
        if list(attrs) != ["code.function.name", "code.line.number"]:
            fail(f"{what} carries the attributes {list(attrs)}, not the function and the line it was written at")
        otlp_text(what, attrs["code.function.name"])
        otlp_whole(what, attrs["code.line.number"])
        if context:
            if type(en["flags"]) is not int or en["flags"] != 1:
                fail(f"{what} names a trace and its flags are {en['flags']!r}, not 1")
            otlp_id(f"the trace id of {what}", en["traceId"], 32)
            otlp_id(f"the span id of {what}", en["spanId"], 16)
    return f"{len(entries)} log records"


def otlp_body(what, body, n, settings):
    """What a log record says: a sentence, or with body any-value the seven
    kinds of AnyValue in turn, each holding what the record says."""
    import base64

    kind = n % 7 if settings["body"] == "any-value" else 0
    shapes = ["stringValue", "boolValue", "intValue", "doubleValue", "arrayValue", "kvlistValue", "bytesValue"]
    if list(body) != [shapes[kind]]:
        fail(f"{what} has the body {list(body)}, and record {n + 1} with body={settings['body']} holds {shapes[kind]}")
    v = body[shapes[kind]]
    good = {
        0: lambda: isinstance(v, str) and v,
        1: lambda: v is True,
        2: lambda: v == OTLP_BEYOND_DOUBLES,
        3: lambda: type(v) in (int, float) and 0 < v < 1,
        4: lambda: [list(x) for x in v["values"]] == [["stringValue"], ["intValue"]] and v["values"][0]["stringValue"],
        5: lambda: [x["key"] for x in v["values"]] == ["message", "code.line.number"],
        6: lambda: base64.b64decode(v, validate=True).decode("utf-8"),
    }[kind]
    try:
        held = good()
    except (ValueError, TypeError, KeyError, UnicodeDecodeError):
        held = False
    if not held:
        fail(f"{what} has a {shapes[kind]} body that does not hold what a record says")


def otlp_metric_points(batches, settings):
    """Every point of the file in order, each with its metric and its place in
    a collection: the instruments of metric_kind in their order, every series
    of each, a metric opening at the first series of a collection and closing
    at the last, and in record-per-line one collection to a line."""
    names = OTLP_METRIC_KINDS[settings["metric_kind"]]
    slots = [(name, j) for name in names for j in range(OTLP_INSTRUMENTS[name]["series"])]
    points, sizes = [], []
    for number, doc in enumerate(batches, start=1):
        held = 0
        for m in otlp_scope(doc, number, settings):
            inst = OTLP_INSTRUMENTS.get(m.get("name")) if isinstance(m, dict) else None
            if inst is None:
                fail(f"batch {number} holds a metric {m.get('name') if isinstance(m, dict) else m!r} this tool does not write")
            if list(m) != ["name", "description", "unit", inst["member"]] or not m["description"] or m["unit"] != inst["unit"]:
                fail(f"the metric {m['name']} has the members {list(m)} and the unit {m.get('unit')!r}, not a {inst['member']} in {inst['unit']}")
            data = m[inst["member"]]
            temporal = inst["member"] in ("sum", "histogram", "exponentialHistogram")
            want = ["dataPoints"] + (["aggregationTemporality"] if temporal else []) + (["isMonotonic"] if inst.get("monotonic") else [])
            if list(data) != want or (inst.get("monotonic") and data["isMonotonic"] is not True):
                fail(f"the {inst['member']} of {m['name']} has the members {list(data)}, not {want}")
            if temporal:
                cumulative = settings["temporality"] == "cumulative" or inst.get("updown")
                if type(data["aggregationTemporality"]) is not int or data["aggregationTemporality"] != (2 if cumulative else 1):
                    fail(f"{m['name']} states the temporality {data['aggregationTemporality']!r} and temporality={settings['temporality']} asks for {2 if cumulative else 1}")
            if not data["dataPoints"]:
                fail(f"{m['name']} in batch {number} holds no point")
            for k, pt in enumerate(data["dataPoints"]):
                name, series = slots[len(points) % len(slots)]
                if name != m["name"] or (k == 0 and series != 0):
                    fail(f"point {len(points) + 1} is a point of {m['name']}, where the order of a collection puts series {series + 1} of {name}")
                points.append((m["name"], series, len(points) // len(slots), pt))
            held += len(data["dataPoints"])
            if points[-1][1] != OTLP_INSTRUMENTS[m["name"]]["series"] - 1 and number != len(batches):
                fail(f"{m['name']} in batch {number} closes before its last series")
        sizes.append(held)
    if settings["formatting"] == "record-per-line" and (any(n != len(slots) for n in sizes[:-1]) or sizes[-1] > len(slots)):
        fail(f"the lines hold {sizes[:6]} points, and a line holds one collection of {len(slots)}")
    return points


def otlp_double(what, value, low=0.0, high=1e16):
    if type(value) not in (int, float) or not low <= value < high:
        fail(f"{what} is {value!r}, not a number from {low} up to {high}")
    return value


def otlp_count(what, value):
    if not isinstance(value, str) or not OTLP_DIGITS.fullmatch(value) or (len(value) > 1 and value[0] == "0"):
        fail(f"{what} is {value!r}, not a count written as text of digits")
    return int(value)


def otlp_metrics(batches, settings, start, step):
    """Points dated by their collection, every series carrying the same
    attributes in every collection, and values that add up: a cumulative count
    never falls, the buckets of a histogram hold its count, a delta holds what
    one interval measured, and an exemplar sits in a bucket its collection
    counted."""
    points = otlp_metric_points(batches, settings)
    seen, before = {}, {}
    for number, (name, series, collection, pt) in enumerate(points, start=1):
        inst, what = OTLP_INSTRUMENTS[name], f"point {number} ({name})"
        cumulative = settings["temporality"] == "cumulative" or inst.get("updown") or inst["member"] in ("gauge", "summary")
        at = start + (otlp_tick(collection, settings) + 1) * step
        if otlp_time(f"the time of {what}", pt.get("timeUnixNano")) != at:
            fail(f"{what} is dated {pt.get('timeUnixNano')}, and collection {collection + 1} at interval={settings['interval']} is at {at}")
        begun = otlp_time(f"the start of {what}", pt.get("startTimeUnixNano"))
        if begun != (start if cumulative else at - step):
            fail(f"{what} starts at {begun}, and a {'cumulative' if cumulative else 'delta'} point starts at {start if cumulative else at - step}")
        attrs = otlp_attributes(what, pt, number == len(points)) if "attributes" in pt else {}
        if "attributes" not in pt and number == len(points):
            fail(f"{what} is the last point of the file and carries no {OTLP_PADDING} attribute")
        if list(attrs) not in [list(k) for k in inst["keys"]]:
            fail(f"{what} carries the attributes {list(attrs)}, not those of {name}")
        key = (name, series)
        if seen.setdefault(key, attrs) != attrs:
            fail(f"{what} carries other attributes than series {series + 1} of {name} carried before")
        rest = [k for k in pt if k not in ("attributes", "startTimeUnixNano", "timeUnixNano")]
        value = inst["value"]
        if value in ("double", "int"):
            if rest != (["asDouble"] if value == "double" else ["asInt"]):
                fail(f"{what} carries {rest}, not one {'asDouble' if value == 'double' else 'asInt'}")
            if name == "jvm.cpu.recent_utilization" and settings["non_finite"] == "true" and collection % 4 in (1, 3):
                want = "NaN" if collection % 4 == 1 else ("Infinity" if collection // 4 % 2 == 0 else "-Infinity")
                if pt["asDouble"] != want:
                    fail(f"{what} reports {pt['asDouble']!r} in collection {collection + 1}, where non_finite=true reports {want!r}")
                continue
            n = otlp_double(what, pt["asDouble"], 0.0001) if value == "double" else otlp_count(what, pt["asInt"])
            if name == "jvm.cpu.recent_utilization" and not n < 1:
                fail(f"{what} says the process used {n} of one processor")
            if inst.get("monotonic") and cumulative and n < before.get(key, 0):
                fail(f"{what} is {n}, below the {before[key]} the counter had reached")
            before[key] = n
            continue
        count = otlp_count(f"the count of {what}", pt.get("count"))
        total = otlp_double(f"the sum of {what}", pt.get("sum"), 0.0001)
        if count < 1 or (not cumulative and count > OTLP_MOST_MEASUREMENTS):
            fail(f"{what} counts {count} measurements, and a {'cumulative' if cumulative else 'delta'} point here counts 1 to {OTLP_MOST_MEASUREMENTS if not cumulative else 'any'}")
        if cumulative and count < before.get(key, (0,))[0]:
            fail(f"{what} counts {count}, fewer than the {before[key][0]} the series had counted")
        if value == "summary":
            if rest != ["count", "sum", "quantileValues"]:
                fail(f"{what} carries {rest}, not the count, the sum and the quantiles")
            qs = pt["quantileValues"]
            if [q.get("quantile") for q in qs] != OTLP_QUANTILES or any(list(q) != ["quantile", "value"] for q in qs):
                fail(f"{what} reports the quantiles {[q.get('quantile') for q in qs]}, not {OTLP_QUANTILES}")
            vals = [otlp_double(f"a quantile of {what}", q["value"], 0.001, 2.000001) for q in qs]
            if vals != sorted(vals):
                fail(f"{what} has quantile values {vals} that fall")
            before[key] = (count,)
            continue
        least = otlp_double(f"the least of {what}", pt.get("min"), 0.001, 2.000001)
        most = otlp_double(f"the most of {what}", pt.get("max"), least, 2.000001)
        if not count * least - 1e-6 <= total <= count * most + 1e-6:
            fail(f"{what} sums {total} over {count} measurements from {least} to {most}")
        if value == "histogram":
            want = ["count", "sum", "bucketCounts", "explicitBounds"] + (["exemplars"] if "exemplars" in pt else []) + ["min", "max"]
            if rest != want or pt["explicitBounds"] != OTLP_REQUEST_BOUNDS:
                fail(f"{what} carries {rest}, not {want} with the bounds the HTTP conventions name")
            buckets = [otlp_count(f"a bucket of {what}", c) for c in pt["bucketCounts"]]
            if len(buckets) != len(OTLP_REQUEST_BOUNDS) + 1:
                fail(f"{what} has {len(buckets)} buckets for {len(OTLP_REQUEST_BOUNDS)} bounds")
            otlp_exemplars(what, pt, settings, buckets, at, step, cumulative, before.get(key))
        else:
            want = ["count", "sum", "scale", "positive", "negative", "min", "max"]
            if rest != want or type(pt["scale"]) is not int or pt["scale"] != 3 or pt["negative"] != {}:
                fail(f"{what} carries {rest} at scale {pt.get('scale')!r}, not {want} at scale 3 with nothing below nought")
            positive = pt["positive"]
            offset = positive.get("offset", 0)
            if list(positive) not in (["offset", "bucketCounts"], ["bucketCounts"]) or type(offset) is not int or offset == 0 and "offset" in positive:
                fail(f"{what} has the positive buckets {list(positive)}, not an offset left out at nought and the counts")
            buckets = [otlp_count(f"a bucket of {what}", c) for c in positive["bucketCounts"]]
            if not buckets or buckets[0] == 0 or buckets[-1] == 0 or offset < -80 or offset + len(buckets) > 8:
                fail(f"{what} writes buckets {offset} to {offset + len(buckets) - 1}, which do not start and end with a count inside -80 to 7")
            if not 2 ** ((offset) / 8) < least * (1 + 1e-9) or not most <= 2 ** ((offset + len(buckets)) / 8) * (1 + 1e-9):
                fail(f"{what} measured from {least} to {most}, outside the buckets it writes")
        if sum(buckets) != count:
            fail(f"the buckets of {what} hold {sum(buckets)} measurements and its count says {count}")
        if cumulative and value == "histogram" and key in before and any(a < b for a, b in zip(buckets, before[key][1])):
            fail(f"a bucket of {what} holds fewer measurements than it held a collection before")
        before[key] = (count, buckets)
    return f"{len(points)} points in {points[-1][2] + 1} collections"


def otlp_exemplars(what, pt, settings, buckets, at, step, cumulative, earlier):
    """When exemplars is on, one exemplar for every bucket the collection
    measured in and none for any other, each dated inside its interval, in the
    order of the buckets."""
    measured = buckets if not cumulative or earlier is None else [a - b for a, b in zip(buckets, earlier[1])]
    if "exemplars" not in pt:
        if settings["exemplars"]:
            fail(f"{what} names no measurement, and exemplars=true asks it to")
        return
    if not settings["exemplars"]:
        fail(f"{what} names measurements, and exemplars=false asks for none")
    hit = [i for i, n in enumerate(measured) if n]
    found = []
    for ex in pt["exemplars"]:
        if list(ex) != ["timeUnixNano", "asDouble", "traceId", "spanId"]:
            fail(f"an exemplar of {what} has the members {list(ex)}, not the time, the value, the trace and the span")
        when = otlp_time(f"the time of an exemplar of {what}", ex["timeUnixNano"])
        if not at - step < when <= at:
            fail(f"an exemplar of {what} is dated {when}, outside the interval its collection covers")
        otlp_id(f"the trace of an exemplar of {what}", ex["traceId"], 32)
        otlp_id(f"the span of an exemplar of {what}", ex["spanId"], 16)
        v = otlp_double(f"the value of an exemplar of {what}", ex["asDouble"], 0.001, 2.000001)
        found.append(next((i for i, b in enumerate(OTLP_REQUEST_BOUNDS) if v <= b), len(OTLP_REQUEST_BOUNDS)))
    if found != hit:
        fail(f"{what} names measurements in the buckets {found}, and its collection measured in {hit}")


def check_otlp(data, settings=None):
    """OTLP in its JSON encoding, made the way it was ordered.

    The Collector reads the same file in the reference tool beside this and is
    asked to write it back byte for byte. What only this layer asks, because
    it is told the settings: that the file is laid out as formatting says and
    no line is longer than the file receiver reads, that every batch but the
    last holds batch records, that the clock runs from start at rate, that the
    traces are depth spans deep with every child inside its parent, that a
    span is an error exactly when its response code says so, that the
    severities and the response codes come from the mix ordered, and that the
    padding attribute sits on the last record and on no other.

    Measured 2026-11-10 (docs/OTLP-2026-11-10.md section 3): the Collector
    reads an enum written as a name, keys in snake case and a span that ends
    before it starts, and drops a line it cannot read without a word. All of
    them are refused here.
    """
    import calendar
    import time

    given = settings or {}
    settings = {
        "signal": given.get("signal", "traces"),
        "formatting": given.get("formatting", "record-per-line"),
        "start": given.get("start", "2026-08-01T12:00:00Z"),
        "status_mix": given.get("status_mix", "realistic"),
        "level_mix": given.get("level_mix", "realistic"),
        "trace_context": given.get("trace_context", "true") == "true",
        "metric_kind": given.get("metric_kind", "mixed"),
        "temporality": given.get("temporality", "cumulative"),
        "exemplars": given.get("exemplars", "false") == "true",
    }
    # The numbers are read against the ranges the format declares, so a word
    # or a nought handed to this check is a refusal that names the setting
    # rather than a traceback a guard would read as the checker falling over
    # (review of #230).
    for name, default, most in (("batch", "512", 1000), ("rate", "1", 1000000), ("depth", "3", 100), ("interval", "60", 86400)):
        told = given.get(name, default)
        if not OTLP_DIGITS.fullmatch(told) or not 1 <= int(told) <= most:
            fail(f"the otlp check was told {name}={told!r}, and {name} is a whole number from 1 to {most}")
        settings[name] = int(told)
    if settings["signal"] not in OTLP_NAMES:
        fail(f"the otlp check was told signal={settings['signal']!r}, which is not a kind of telemetry this tool writes")
    if settings["status_mix"] not in OTLP_STATUSES or settings["level_mix"] not in OTLP_LEVEL_MIXES:
        fail(f"the otlp check was told status_mix={settings['status_mix']!r} and level_mix={settings['level_mix']!r}, and one of them is not a mix this tool draws from")
    if settings["metric_kind"] not in OTLP_METRIC_KINDS or settings["temporality"] not in ("cumulative", "delta"):
        fail(f"the otlp check was told metric_kind={settings['metric_kind']!r} and temporality={settings['temporality']!r}, and one of them is not one this tool writes")
    for name, spellings in OTLP_PITFALLS.items():
        settings[name] = given.get(name, spellings[0])
        if settings[name] not in spellings:
            fail(f"the otlp check was told {name}={settings[name]!r}, and {name} is one of {', '.join(spellings)}")
    bom = data.startswith(b"\xef\xbb\xbf")
    if bom != (settings["bom"] == "true"):
        fail(f"the file {'starts' if bom else 'does not start'} with a byte order mark, and bom={settings['bom']}")
    if bom:
        data = data[3:]
    try:
        text = data.decode("utf-8")
    except UnicodeDecodeError as exc:
        fail(f"not valid UTF-8: {exc}")
    try:
        start = calendar.timegm(time.strptime(settings["start"], "%Y-%m-%dT%H:%M:%SZ")) * 10**9
    except ValueError:
        fail(f"the otlp check was told start={settings['start']!r}, which is not a moment written as 2026-08-01T12:00:00Z")
    if settings["empty_envelope"] == "true":
        top = OTLP_NAMES[settings["signal"]][0]
        empty = '{"%s":[]}\n' % (otlp_snake(top) if settings["key_case"] == "snake" else top)
        if settings["formatting"] != "record-per-line" or not text.startswith(empty):
            fail(f"empty_envelope=true and the file does not open with the line {empty.strip()}")
        text = text[len(empty):]
    try:
        batches = otlp_canonical(otlp_batches(text, settings), settings)
    except RecursionError:
        # The JSON reader of Python goes deeper than the functions that write
        # and spell a batch again, which stop at a thousand levels (review of
        # #233).
        fail("a batch is nested deeper than this check follows")
    step = 10**9 // settings["rate"] if settings["signal"] != "metrics" else settings["interval"] * 10**9
    # The checks name the shapes this tool could get wrong. A shape nobody
    # thought of still has to come out as a refusal with a reason rather than
    # a Python traceback, because a crash also turns a guard red and proves
    # nothing (the lesson of check_geojson, review of #171).
    try:
        if settings["signal"] == "metrics":
            held = otlp_metrics(batches, settings, start, step)
        elif settings["signal"] == "traces":
            held = otlp_spans(otlp_records(batches, settings), settings, start, step)
        else:
            held = otlp_log_records(otlp_records(batches, settings), settings, start, step)
    except (TypeError, KeyError, IndexError, AttributeError, ValueError) as exc:
        fail(f"a record is not shaped the way this tool writes one: {type(exc).__name__}: {exc}")
    ok(f"{held}, {len(batches)} batches, laid out {settings['formatting']}")


MULTIPART_DEFAULTS = (("line_endings", "crlf"), ("filename_style", "browser"), ("part_type", "extension"),
                      ("field", "file"), ("files", "1"))

# Each shape below is held to the whole value with fullmatch: a pattern
# ending in $ also matches before a final line break.
# RFC 2046 section 5.1.1: the characters a boundary may hold, and at most 70.
BOUNDARY_SHAPE = re.compile(rb"[0-9A-Za-z'()+_,\-./:=?]{1,70}")
# A media type as a part's Content-Type line carries it.
MEDIA_SHAPE = re.compile(rb"[a-z0-9][a-z0-9.+-]*/[a-z0-9][a-z0-9.+-]*")
# RFC 5987 section 3.2.1: what a filename* value carries as it is.
ATTR_CHARS = re.compile(rb"(?:[A-Za-z0-9!#$&+\-.^_`|~]|%[0-9A-F]{2})*")


def check_multipart(data, settings=None):
    """A multipart/form-data body (RFC 7578), made the way it was ordered.

    Measured 2026-12-16 (docs/API-TESTING-2026-12-16.md section 11.17): the
    eight form parsers tested disagree about one body once a name or a line
    ending moves off the standard - with line_endings lf three take it and
    five refuse it, Django only once a body passes 1 KiB, below which it reads
    a form with no file. What only this layer asks: the body opens with its
    boundary and ends with its closing one and nothing after it, every line
    outside the files ends the way line_endings says, each part names the
    field ordered and writes the file's name where and how filename_style
    says, the Content-Type line is there or not as part_type says, and there
    are as many parts as files were ordered.
    """
    given = settings or {}
    s = {k: given.get(k, v) for k, v in MULTIPART_DEFAULTS}
    eol = b"\r\n" if s["line_endings"] == "crlf" else b"\n"
    first, _, _ = data.partition(eol)
    if not first.startswith(b"--") or not BOUNDARY_SHAPE.fullmatch(first[2:]):
        fail("the body does not open with a boundary line RFC 2046 allows")
    boundary = first[2:]
    closing = eol + b"--" + boundary + b"--" + eol
    if not data.endswith(closing):
        fail("the body does not end with its closing boundary, or has bytes after its closing boundary")
    inner = data[len(first) + len(eol):len(data) - len(closing)]
    parts = inner.split(eol + b"--" + boundary + eol)
    want = int(s["files"]) if s["files"].isdigit() else None
    if want is not None and len(parts) != max(want, 1):
        fail(f"{len(parts)} parts where {max(want, 1)} were ordered")
    field = s["field"].encode("utf-8").replace(b'"', b"%22").replace(b"\r", b"%0D").replace(b"\n", b"%0A")
    held = 0
    for number, part in enumerate(parts, start=1):
        head, sep, body = part.partition(eol + eol)
        if not sep:
            fail(f"part {number} has no blank line after its headers")
        lines = head.split(eol)
        multipart_disposition(number, lines[0], field, s["filename_style"], empty=want == 0)
        multipart_type(number, lines[1:], s["part_type"])
        if want == 0 and body:
            fail(f"part {number} is the part of a form with no file chosen and holds {len(body)} B")
        held += len(body)
    ok(f"{len(parts)} parts, {held} B in them, boundary {len(boundary)} characters")


def multipart_disposition(number, line, field, style, empty):
    """The Content-Disposition line of a part, with the field and the file's
    name where filename_style puts it."""
    opening = b'Content-Disposition: form-data; name="' + field + b'"'
    if not line.startswith(opening):
        fail(f"part {number} does not open with form-data and the field ordered: {line[:80]!r}")
    rest = line[len(opening):]
    if style == "none":
        if rest:
            fail(f"part {number} names its file and filename_style none was ordered")
        return
    if style == "rfc5987":
        star = rest[len(b"; filename*=UTF-8''"):]
        if not rest.startswith(b"; filename*=UTF-8''") or not ATTR_CHARS.fullmatch(star):
            fail(f"part {number} does not write its name as filename* alone: {rest[:80]!r}")
        if empty and star:
            fail(f"part {number} is the part of a form with no file chosen and names a file")
        return
    if not rest.startswith(b'; filename="'):
        fail(f"part {number} does not write filename: {rest[:80]!r}")
    if style == "both":
        name, sep, star = rest[len(b'; filename="'):].partition(b"\"; filename*=UTF-8''")
        if not sep or not ATTR_CHARS.fullmatch(star) or any(c >= 0x80 for c in name):
            fail(f"part {number} does not write filename in ASCII and filename* beside it: {rest[:80]!r}")
        if empty and (name or star):
            fail(f"part {number} is the part of a form with no file chosen and names a file")
        return
    if not rest.endswith(b'"'):
        fail(f"part {number} does not close the name's quotes: {rest[:80]!r}")
    name = rest[len(b'; filename="'):-1]
    if style == "browser" and (b'"' in name or b"\r" in name or b"\n" in name):
        fail(f"part {number} writes a quote or a line break in its name where a browser writes %22, %0D or %0A")
    if empty and name:
        fail(f"part {number} is the part of a form with no file chosen and names a file")


def multipart_type(number, lines, style):
    """The lines under Content-Disposition: one Content-Type line, or none for
    part_type none."""
    if style == "none":
        if lines:
            fail(f"part {number} has header lines and part_type none was ordered: {lines[0][:80]!r}")
        return
    if len(lines) != 1 or not lines[0].startswith(b"Content-Type: "):
        fail(f"part {number} does not carry one Content-Type line under its Content-Disposition")
    media = lines[0][len(b"Content-Type: "):]
    if not MEDIA_SHAPE.fullmatch(media):
        fail(f"part {number} declares {media[:80]!r}, which is not a media type")
    if style == "octet-stream" and media != b"application/octet-stream":
        fail(f"part {number} declares {media.decode('latin-1')} and part_type octet-stream was ordered")


JSON_BASE64_DEFAULTS = (("file_encoding", "base64"), ("field", "file"), ("name_field", "filename"),
                        ("type_field", "content_type"))
STANDARD_BASE64 = re.compile(r"(?:[A-Za-z0-9+/]{4})*(?:[A-Za-z0-9+/]{2}==|[A-Za-z0-9+/]{3}=)?")
URL_BASE64 = re.compile(r"[A-Za-z0-9_-]*")


def check_json_base64(data, settings=None):
    """A JSON body carrying one file in base64, made the way it was ordered.

    Measured 2026-12-16 (docs/API-TESTING-2026-12-16.md sections 11.17 and
    11.19): four of the decoders tested read one encoding as another and hand
    back other bytes without an error, in six cases over two files - which of
    them errs instead depends on the file - so a body that decodes somewhere
    proves little.
    What only this layer asks: the keys ordered and in their order, the file's
    text in exactly the alphabet, padding and lines the encoding says, white
    space only before the closing brace, and nothing after it.
    """
    import base64
    import json

    given = settings or {}
    s = {k: given.get(k, v) for k, v in JSON_BASE64_DEFAULTS}
    if not data.startswith(b'{"'):
        fail("the body does not open with an object and a key")
    quote = data.rfind(b'"')
    if quote < 0 or not re.fullmatch(rb" *[}]", data[quote + 1:]):
        fail("the body does not end with the file's closing quote, spaces and a brace, or has bytes after the brace")
    try:
        doc = json.loads(data.decode("utf-8"))
    except (UnicodeDecodeError, ValueError) as exc:
        fail(f"the body is not JSON: {exc}")
    keys = [k for k in (s["name_field"], s["type_field"]) if k != "none"] + [s["field"]]
    if not isinstance(doc, dict) or list(doc) != keys:
        fail(f"the keys are {list(doc) if isinstance(doc, dict) else type(doc).__name__} where {keys} were ordered")
    for key in keys:
        if not isinstance(doc[key], str):
            fail(f"{key} carries {type(doc[key]).__name__} where text was ordered")
    value = doc[s["field"]]
    media = doc.get(s["type_field"]) if s["type_field"] != "none" else None
    encoding = s["file_encoding"]
    if encoding == "data-uri":
        head = "data:" + (media or "") + ";base64,"
        if media is None:
            head = value.partition(",")[0] + ","
        if not value.startswith(head) or not head.startswith("data:") or not head.endswith(";base64,"):
            fail(f"the file does not open with a data URL head of its type: {value[:60]!r}")
        value = value[len(head):]
    if encoding == "mime":
        lines = value.split("\r\n")
        if any(len(line) != 76 for line in lines[:-1]) or len(lines[-1]) > 76:
            fail("the MIME lines are not 76 characters each, the last one at most")
        value = "".join(lines)
    if encoding == "base64url":
        if not URL_BASE64.fullmatch(value) or len(value) % 4 == 1:
            fail("the file is not base64url with the = left out")
        base64.urlsafe_b64decode(value + "=" * (-len(value) % 4))
    elif not STANDARD_BASE64.fullmatch(value):
        fail(f"the file is not {encoding} in the standard alphabet with its = at the end")
    held = len(base64.urlsafe_b64decode(value + "=" * (-len(value) % 4))) if encoding == "base64url" else len(base64.b64decode(value))
    ok(f"{held} B of file in {encoding} under {len(keys)} keys")


CHECKS = {"png": check_png, "wav": check_wav, "pdf": check_pdf, "zip": check_zip,
          "log": check_log, "csv": check_csv, "json": check_json, "xml": check_xml,
          "svg": check_svg, "html": check_html, "targz": check_targz,
          "bmp": check_bmp, "gif": check_gif, "ico": check_ico, "jpg": check_jpg,
          "tiff": check_tiff, "webp": check_webp, "avif": check_avif, "jxl": check_jxl,
          "webm": check_webm, "mp4": check_mp4,
          "docx": check_docx, "xlsx": check_xlsx, "pptx": check_pptx,
          "txt": check_txt, "md": check_md,
          "yaml": check_yaml, "toml": check_toml, "geojson": check_geojson,
          "eml": check_eml, "rtf": check_rtf, "otlp": check_otlp,
          "multipart": check_multipart, "json-base64": check_json_base64}

# Checks that take the shape of the file as well as its bytes. Everything else
# is handed the bytes alone, so adding a setting to one check cannot change how
# any other one is called.
TAKES_SETTINGS = {"csv", "txt", "md", "json", "xml", "html", "geojson", "eml", "rtf", "otlp", "multipart", "json-base64"}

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
