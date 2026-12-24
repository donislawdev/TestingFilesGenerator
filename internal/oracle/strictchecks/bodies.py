"""Structural checks of the request bodies, multipart and json-base64."""

import re

from strictchecks.verdict import fail, ok


MULTIPART_DEFAULTS = (("line_endings", "crlf"), ("filename_style", "browser"), ("part_type", "extension"),
                      ("field", "file"), ("files", "1"))


# Each shape below is held to the whole value with fullmatch: a pattern
# ending in $ also matches before a final line break.
# RFC 2046 section 5.1.1: the characters a boundary may hold, and at most 70.
BOUNDARY_SHAPE = re.compile(rb"[0-9A-Za-z'()+_,\-./:=?]{1,70}")


# A media type as a part's Content-Type line carries it.
MEDIA_SHAPE = re.compile(rb"[a-z0-9][a-z0-9.+-]*/[a-z0-9][a-z0-9.+-]*")


# RFC 5987 section 3.2.1: what a filename* value carries as it is, and the
# percent sign that opens a byte written as two digits. Asked in two steps, so
# neither pattern has two ways to read the same characters.
ATTR_CHARS = re.compile(rb"[A-Za-z0-9!#$&+\-.^_`|~%]*")
BARE_PERCENT = re.compile(rb"%(?![0-9A-F]{2})")


def is_ext_value(value):
    """Whether value is what may stand after UTF-8'' in a filename*."""
    return ATTR_CHARS.fullmatch(value) is not None and BARE_PERCENT.search(value) is None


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


NO_FILE_CHOSEN = "is the part of a form with no file chosen and names a file"


FILENAME = b'; filename="'


FILENAME_STAR = b"; filename*=UTF-8''"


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
        names = multipart_star_alone(number, rest)
    elif not rest.startswith(FILENAME):
        fail(f"part {number} does not write filename: {rest[:80]!r}")
    elif style == "both":
        names = multipart_both_names(number, rest)
    else:
        names = multipart_quoted_name(number, rest, style)
    if empty and names:
        fail(f"part {number} {NO_FILE_CHOSEN}")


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


def multipart_star_alone(number, rest):
    """The name written as filename* and nothing else."""
    star = rest[len(FILENAME_STAR):]
    if not rest.startswith(FILENAME_STAR) or not is_ext_value(star):
        fail(f"part {number} does not write its name as filename* alone: {rest[:80]!r}")
    return star


def multipart_both_names(number, rest):
    """The name written as filename and as filename* beside it."""
    name, sep, star = rest[len(FILENAME):].partition(b'"' + FILENAME_STAR)
    if not sep or not is_ext_value(star) or any(c >= 0x80 for c in name):
        fail(f"part {number} does not write filename in ASCII and filename* beside it: {rest[:80]!r}")
    return name + star


def multipart_quoted_name(number, rest, style):
    """The name written as filename, in quotes."""
    if not rest.endswith(b'"'):
        fail(f"part {number} does not close the name's quotes: {rest[:80]!r}")
    name = rest[len(FILENAME):-1]
    if style == "browser" and (b'"' in name or b"\r" in name or b"\n" in name):
        fail(f"part {number} writes a quote or a line break in its name where a browser writes %22, %0D or %0A")
    return name


def json_base64_document(data, s):
    """The object the body holds and its keys, each carrying text."""
    import json

    if not data.startswith(b'{"'):
        fail("the body does not open with an object and a key")
    quote = data.rfind(b'"')
    if quote < 0 or not re.fullmatch(rb" *}", data[quote + 1:]):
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
    return doc, keys


def data_uri_file(value, media):
    """The file of a data URL, after the head that names its type."""
    head = "data:" + (media or "") + ";base64,"
    if media is None:
        head = value.partition(",")[0] + ","
    if not value.startswith(head) or not head.startswith("data:") or not head.endswith(";base64,"):
        fail(f"the file does not open with a data URL head of its type: {value[:60]!r}")
    return value[len(head):]


def mime_joined(value):
    """The lines of a MIME body put together, each as long as MIME writes it."""
    lines = value.split("\r\n")
    if any(len(line) != 76 for line in lines[:-1]) or len(lines[-1]) > 76:
        fail("the MIME lines are not 76 characters each, the last one at most")
    return "".join(lines)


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

    given = settings or {}
    s = {k: given.get(k, v) for k, v in JSON_BASE64_DEFAULTS}
    doc, keys = json_base64_document(data, s)
    value, encoding = doc[s["field"]], s["file_encoding"]
    if encoding == "data-uri":
        value = data_uri_file(value, doc.get(s["type_field"]) if s["type_field"] != "none" else None)
    if encoding == "mime":
        value = mime_joined(value)
    if encoding == "base64url":
        if not URL_BASE64.fullmatch(value) or len(value) % 4 == 1:
            fail("the file is not base64url with the = left out")
        held = len(base64.urlsafe_b64decode(value + "=" * (-len(value) % 4)))
    else:
        if not STANDARD_BASE64.fullmatch(value):
            fail(f"the file is not {encoding} in the standard alphabet with its = at the end")
        held = len(base64.b64decode(value))
    ok(f"{held} B of file in {encoding} under {len(keys)} keys")
