"""The structural check of a message, eml."""

import re
from html.parser import HTMLParser

from strictchecks.verdict import fail, ok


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
    inner = dict(EML_DEFAULTS)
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


def eml_transfer(body, s):
    """The bytes a text part stands for, out of the encoding text_encoding orders."""
    if s["text_encoding"] == "quoted-printable":
        return eml_unquote(body, b"\r\n" if s["line_endings"] == "crlf" else b"\n")
    if s["text_encoding"] == "base64":
        return eml_base64_text(body, b"\r\n" if s["line_endings"] == "crlf" else b"\n")
    return body


def eml_text(kind, params, headers, body, s):
    """A text part in the character set and the encoding text_encoding orders,
    with the line in Polish - and in Japanese where the character set has it -
    exactly when it is not 7bit."""
    encoding = s["text_encoding"]
    charset = "us-ascii" if encoding == "7bit" else s["charset"]
    if params.get("charset") != charset or headers.get("Content-Transfer-Encoding") != encoding:
        fail(f"a {kind} part says charset {params.get('charset')} in {headers.get('Content-Transfer-Encoding')}, "
             f"and text_encoding={encoding} with charset={s['charset']} makes {charset} in {encoding}")
    text = eml_transfer(body, s).decode(EML_CODECS[charset])
    wide = encoding != "7bit"
    if (EML_POLISH in text) != wide or ("日本語" in text) != (wide and charset == "utf-8"):
        fail(f"the {kind} part does not carry the line text_encoding={encoding} with charset={s['charset']} makes")
    for line in text.split("\r\n" if s["line_endings"] == "crlf" or encoding == "base64" else "\n"):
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


def eml_extended_name(dparams, s):
    """A name written in RFC 2231 form, in one parameter or in numbered parts."""
    from urllib.parse import unquote

    style = s["filename_style"]
    if s["headers"] != "encoded" or style == "rfc2047":
        fail(f"filename_style={style} with headers={s['headers']} writes the name in RFC 2231 form")
    parts = [k for k in dparams if k.startswith("filename")]
    joined = "".join(dparams[k] for k in sorted(parts, key=lambda k: (int(re.sub(r"\D", "", k) or 0), k)))
    if not joined.startswith("UTF-8''"):
        fail(f"an RFC 2231 name does not say UTF-8: {joined[:30]!r}")
    return unquote(joined[len("UTF-8''"):], encoding="utf-8", errors="strict")


def eml_file_name(kind, params, dparams, s):
    """The name of an attached file, read from where filename_style says it is
    and nowhere else, decoded the way it says it is written - or none."""
    style, encoded = s["filename_style"], s["headers"] == "encoded"
    in_type = "name" in params
    in_disposition = [k for k in dparams if k.startswith("filename")]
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
        names.append(eml_extended_name(dparams, s))
    if style == "none":
        return None
    said = set(names)
    if len(said) != 1:
        fail(f"the {kind} part has two names: {names}")
    return said.pop()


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
