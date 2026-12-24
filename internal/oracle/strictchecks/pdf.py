"""The structural check of a PDF."""

import re

from strictchecks.verdict import fail, ok


def pdf_objects(data, xref_at):
    """Where every object starts, out of a table whose every offset lands on
    the object it claims."""
    lines = data[xref_at:].split(b"\n")
    if len(lines) < 2:
        fail("the xref table has no entries")
    try:
        _, count = lines[1].split()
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
    return objects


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

    objects = pdf_objects(data, offset)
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


def pdf_reference(pattern, data, missing):
    """The number of the object a reference points at."""
    found = re.search(pattern, data)
    if found:
        return int(found.group(1))
    return fail(missing)


def pdf_page_tree(data, objects, xref_at):
    """The trailer's /Root is the catalog, and the catalog's /Pages is an
    object of the file that is the root of the page tree - both required
    (ISO 32000-1 sections 7.5.5 and 7.7.2). A reference to an object the file
    does not have reads as null, so a catalog pointing at one has no pages."""
    spans = {number: (at, end) for number, at, end in pdf_object_spans(objects, xref_at)}
    catalog = pdf_reference(rb"/Root (\d+) \d+ R", data[xref_at:], "the trailer names no /Root catalog")
    if catalog not in spans:
        fail(f"the trailer's /Root is object {catalog}, which the file does not have")
    at, end = spans[catalog]
    if b"/Type/Catalog" not in data[at:end] and b"/Type /Catalog" not in data[at:end]:
        fail(f"the trailer's /Root is object {catalog}, which is not a catalog")
    tree = pdf_reference(rb"/Pages (\d+) \d+ R", data[at:end], "the catalog has no /Pages page tree")
    if tree not in spans:
        fail(f"the catalog's /Pages is object {tree}, which the file does not have")
    at, end = spans[tree]
    if b"/Type/Pages" not in data[at:end] and b"/Type /Pages" not in data[at:end]:
        fail(f"the catalog's /Pages is object {tree}, which is not a page tree")
