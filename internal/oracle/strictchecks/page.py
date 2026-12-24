"""The structural check of an HTML page."""

import re

from strictchecks.carried import inline_size, picture_verdict
from strictchecks.text import OpenElements, ampersands_escaped
from strictchecks.verdict import fail, ok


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


# A name is read whole or not at all (the ++), so a page of many unclosed tags
# is not read again from every letter of every name. A hyphen belongs to a name
# since the catalogue carries a custom element, and a name cut at it would still
# balance - <tfg> opened and closed - so the cut would never show.
HTML_TAG = re.compile(r"<(/?)([a-zA-Z][a-zA-Z0-9-]*+)([^>]*)>")


HTML_ENTITY = re.compile(r"&(?:[a-zA-Z][a-zA-Z0-9]{1,31}|#[0-9]+|#x[0-9a-fA-F]+);")


def html_content(text, shape, settings, nl):
    """What stands inside the levels nesting orders: the body of the page or
    the fragment, without the style sheet and the label in front of it."""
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
    return body


def html_levels(body, want, nl):
    """As many levels opened in a row and closed in a row as nesting orders."""
    div_open, div_close = "<div>" + nl, "</div>" + nl
    opened = 0
    while body.startswith(div_open, opened * len(div_open)):
        opened += 1
    closed, end = 0, len(body)
    while end >= len(div_close) and body[end - len(div_close):end] == div_close:
        closed, end = closed + 1, end - len(div_close)
    if opened != want or closed != want:
        fail(f"nesting={want} was ordered and the content opens {opened} levels and closes {closed}")


def html_characters(text, bare, chars):
    """The characters ordered: every sentence in another script, or ASCII alone."""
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


def html_every_element(text, shape, names):
    """The catalogue of every element, and every kind of input in it."""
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
    html_levels(html_content(text, shape, settings, nl), int(nesting), nl)

    # The paragraphs and the pictures are looked for as written, so the style
    # attributes come off first. That they are there at all is html_styles'
    # question, asked before this one.
    bare = re.sub(r' style="[^"]*"', "", text) if settings.get("styles") == "inline" else text
    html_characters(text, bare, settings.get("characters", "ascii"))

    elements = settings.get("elements", "basic")
    names = {m.lower() for m in re.findall(r"<([a-zA-Z][a-zA-Z0-9-]*)", text)}
    if elements == "every":
        html_every_element(text, shape, names)
    elif elements != "basic":
        fail(f"the html check was told elements={elements!r}, which is not one this tool writes")
    elif "main" in names or "form" in names:
        fail("elements=basic was ordered and the page carries the catalogue of every element")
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
    size = inline_size(settings.get("inline_size", "8kb"))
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
        picture_verdict(kind, n, raw)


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


def html_nested(line, depth, in_pre):
    """How many elements are open where a line ends, and whether pre is one."""
    for m in HTML_TAG.finditer(line):
        closing, name, rest = m.group(1) == "/", m.group(2).lower(), m.group(3)
        if name in HTML_VOID or rest.endswith("/"):
            continue
        if name == "pre":
            in_pre = not closing
        depth += -1 if closing else 1
    return depth, in_pre


def html_indentation(text, indented):
    """Every line indented by the elements open where it starts - two spaces a
    level, one level fewer for a line that starts by closing one - or, on a
    page of lines, by nothing. The text of pre is text and takes none. Given
    back without the indentation.

    The depth is counted here from the tags themselves, written from the
    standard's list of void elements rather than from the generator, so the two
    cannot agree on a wrong one."""
    out, depth, in_pre = [], 0, False
    for number, line in enumerate(text[:-1].split("\n"), start=1):
        body = line
        if not in_pre:
            body = line.lstrip(" ")
            lead = depth - 1 if body.startswith("</") else depth
            want = 2 * max(lead, 0) if indented else 0
            if len(line) - len(body) != want:
                fail(f"line {number} is indented {len(line) - len(body)} spaces where the elements around it make {want}: {body[:40]!r}")
        out.append(body)
        depth, in_pre = html_nested(line, depth, in_pre)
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


def html_listed(text, want, nl):
    """The addresses in the list of links, which holds links and nothing else."""
    head = '<ul id="tfg-links">' + nl
    start = text.find(head)
    if want == 0:
        if start >= 0:
            fail("links=0 was ordered and the page carries a list of links")
        return []
    if start < 0:
        fail(f"links={want} was ordered and the page has no list of links")
    end = text.find("</ul>" + nl, start)
    if end < 0:
        fail(f"links={want} was ordered and the list of links is never closed")
    # Read item by item, a list closed only at the end of the page carried
    # every block inside it and still counted right, in the two layouts no
    # indentation is checked in (review of #185). Matches that do not overlap
    # and add up to the whole list are the whole list.
    inside = text[start + len(head):end]
    items, covered = [], 0
    for m in re.finditer(r'<li><a href="([^"]*)"[^>]*>[^<]+</a></li>' + re.escape(nl), inside):
        items.append(m.group(1))
        covered += m.end() - m.start()
    if covered != len(inside):
        fail(f"links={want} was ordered and the list of links holds something other than links")
    return items


def html_links(text, settings, nl):
    """The links links= ordered: a list of them where the list is, the kinds in
    turn, and not one address that could reach a real host.

    TOLD, never counted and believed. The catalogue of every element carries
    links of its own, outside the list, which is found by its id."""
    count = settings.get("links", "0")
    if not re.fullmatch(r"[0-9]{1,7}", count) or int(count) > 1000000:
        fail(f"the html check was told links={count!r}, which is not a whole number from 0 to 1000000")
    want = int(count)
    items = html_listed(text, want, nl)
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


HTML_STYLE = ' style="'


def html_declares(css):
    """Whether a rule or an attribute holds a declaration, a property and a value.

    One without any styles nothing - "p {}", style="" and style=";;" all name an
    element and say nothing about it (review of #179)."""
    for part in css.split(";"):
        pieces = part.split(":")
        for i, value in enumerate(pieces[1:], start=1):
            named = re.fullmatch(r"[a-z-]", pieces[i - 1].rstrip()[-1:])
            if named and (value.strip() or i + 1 < len(pieces)):
                return True
    return False


# One rule of a sheet, the name it is for and what stands between its braces. A
# lookbehind and not a group: on one line the brace that ends a rule is all that
# stands before the next, and a group would eat it and skip every other rule. A
# rule stops at the brace that opens another, so a sheet of nothing but opening
# braces is read once and not once from each.
HTML_RULE = re.compile(r"(?<![a-z0-9-])([a-z0-9]++)\s*+\{([^{}]*+)\}")


def html_sheet(text, shape):
    """The sheet embedded orders: a rule that declares something for every
    element it is for, where a page or a fragment keeps its sheet."""
    at = text.rfind("<style>") if shape == "document" else text.find("<style>")
    sheet = text[at:text.find("</style>", at)]
    declared = {}
    for name, body in HTML_RULE.findall(sheet):
        declared[name] = declared.get(name, False) or html_declares(body)
    missing = [e for e in HTML_STYLED if not declared.get(e)]
    if missing:
        fail(f"styles=embedded was ordered and the sheet has no rule that declares anything for {missing}")
    if shape == "fragment" and at != 0:
        fail("styles=embedded was ordered and the sheet is not where a fragment opens")
    if shape == "document" and not at < text.find("</head>"):
        fail("styles=embedded was ordered and the sheet is not in the head of the page")


def html_style_attributes(text, every):
    """The attributes inline orders: one that declares something on every
    element they are for, the catalogue of every element left out."""
    outside = text
    if every:
        outside = text[:text.find("<header>")] + text[text.rfind("</footer>"):]
    # The attributes are optional in the pattern, so a bare <p> is found and
    # counted as bare - and the name has to end where they start, so p does
    # not find pre nor th find thead.
    tags = re.findall(r"<(" + "|".join(HTML_STYLED) + r")(\s[^>]*)?>", outside)
    bare = [name for name, rest in tags
            if not (rest.startswith(HTML_STYLE) and html_declares(rest[len(HTML_STYLE):rest.find('"', len(HTML_STYLE))]))]
    if not tags or bare:
        fail(f"styles=inline was ordered and {len(bare)} of {len(tags)} elements it is for carry no style that declares anything: {bare[:6]}")


def html_fetches_nothing(text):
    """No sheet and no style attribute names an address a page would fetch."""
    for css in re.findall(r"<style>(.*?)</style>", text, re.DOTALL) + re.findall(r' style="([^"]*)"', text):
        if HTML_FETCHING_CSS.search(css):
            fail(f"the styles of the page name something to fetch: {css[:80]!r}")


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
    attributes = text.count(HTML_STYLE)
    html_fetches_nothing(text)

    if styles == "none":
        if own_sheets or attributes:
            fail(f"styles=none was ordered and the page carries {own_sheets} style sheets and {attributes} style attributes")
    elif styles == "embedded":
        if own_sheets != 1 or attributes:
            fail(f"styles=embedded was ordered and the page carries {own_sheets} style sheets of its own and {attributes} style attributes")
        html_sheet(text, shape)
    else:
        if own_sheets:
            fail(f"styles=inline was ordered and the page carries {own_sheets} style sheets of its own")
        html_style_attributes(text, every)


def html_decoded(data, settings):
    """The text of the file, past the byte order mark when bom asks for one."""
    # Every setting is TOLD, for the reason check_html gives for the shape: a
    # checker that worked out what was ordered from the file would agree with
    # whatever the file turned out to be.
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
        return data.decode("utf-8")
    except UnicodeDecodeError as exc:
        fail(f"not valid UTF-8: {exc}")


def html_whole_page(text, opens, closes):
    """The skeleton of a document: its doctype, its end and a title that says something."""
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


def html_fragment(text, opens, closes):
    """A fragment is what a content field or the body of an email holds. The
    skeleton being ABSENT is the whole of what was ordered, so its presence is
    the failure rather than a curiosity."""
    if opens:
        fail("a fragment was ordered and the file opens with a doctype, so it is a whole page")
    if closes:
        fail("a fragment was ordered and the file ends with a closing html tag")
    # By the whole name: "<head" is also the start of <header>, which the
    # catalogue of every element carries in a fragment as well.
    skeleton = re.search(r"<(html|head|body)[\s>]", text, re.IGNORECASE)
    if skeleton:
        fail(f"a fragment was ordered and the file holds <{skeleton.group(1).lower()}>, which belongs to a whole page")


HTML_CLOSES_ITSELF = {"area", "base", "br", "col", "embed", "hr", "img", "input",
                      "link", "meta", "param", "source", "track", "wbr"}


HTML_BLOCKS = {"p", "h1", "h2", "h3", "ul", "ol", "table", "blockquote"}


def html_balanced(text):
    """How many blocks the page holds, once every element that has to close does."""
    elements, blocks, i = OpenElements(), 0, 0
    for m in HTML_TAG.finditer(text):
        # Character data between the previous tag and this one.
        ampersands_escaped(text[i:m.start()], i, HTML_ENTITY)
        i = m.end()

        closing, name, rest = m.group(1) == "/", m.group(2).lower(), m.group(3)
        if name in HTML_CLOSES_ITSELF or rest.rstrip().endswith("/"):
            continue
        if closing:
            elements.close(name)
        else:
            elements.open(name)
            blocks += name in HTML_BLOCKS
    elements.all_closed()
    return blocks


def check_html(data, settings):
    """Balanced, the shape that was ordered, and with real blocks in it.

    HTML is the weakest format in this project for checking, and that is a
    property of the format rather than of this machine. A parser is required to
    recover from almost anything, so the tolerant reader beside this one accepts
    documents nobody would want - "it parsed" is close to no information. This
    check is written to the specification instead: the void elements are the
    HTML5 list, everything else has to close, and an ampersand has to start
    a real entity reference.
    """
    settings = settings or {}
    text = html_decoded(data, settings)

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
        html_whole_page(text, opens, closes)
    else:
        html_fragment(text, opens, closes)

    blocks = html_balanced(text)
    if blocks == 0:
        fail("there are no block elements, so this renders as nothing")
    ok(f"{blocks} blocks, all tags balanced, shape is {shape}")
