"""Structural checks of xml and svg."""

import re

from strictchecks.text import decode_declared
from strictchecks.verdict import fail, ok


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
            self_closing = tag.endswith("/")
            body = tag[:-1] if self_closing else tag
            name = body.split()[0] if body.split() else ""
            if not name:
                fail(f"an empty tag at offset {nxt}")
            # Every attribute value has to be quoted.
            for attr in re.finditer(r"(\w+)\s*=\s*(.?)", body[len(name):]):
                if attr.group(2) not in ('"', "'"):
                    fail(f"attribute {attr.group(1)} of <{name}> is not quoted")
            elements += 1
            seen[name] = seen.get(name, 0) + 1
            if not self_closing:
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
