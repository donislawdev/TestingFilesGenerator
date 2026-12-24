"""The structural check of RTF."""

import re
import struct
import unicodedata

from strictchecks.carried import inline_size, picture_verdict
from strictchecks.verdict import fail, ok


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
        m = re.fullmatch(r"\{\\f([0-9]++)([^{};]*+);", entry)
        if not m:
            fail(f"a font table entry the generator never writes: {entry[:60]!r}")
        num, rest = m.group(1), m.group(2)
        cs = re.search(r"\\fcharset([0-9]+)", rest)
        fonts[int(num)] = RTF_CHARSETS.get(int(cs.group(1)) if cs else 0)
        if fonts[int(num)] is None:
            fail(f"font {num} declares a character set this check does not know: {rest!r}")
    return fonts


# The words that open a destination, whose text is not the body.
RTF_HIDING = {"fonttbl", "info", "header", "footer", "footnote", "pntext", "pn", "fldinst", "atnid", "atnauthor", "v"}


def rtf_allowed(settings):
    """The words these settings write."""
    allowed = set(RTF_WORDS)
    if settings.get("characters") == "international":
        allowed |= RTF_WORDS_INTERNATIONAL
    if settings.get("elements") == "every":
        allowed |= RTF_WORDS_EVERY
    if settings.get("links", "0") != "0":
        allowed |= RTF_LINK_WORDS
    return allowed


class RtfReader:
    """One walk through the document, and what each token does to it: the
    groups open, the text of the paragraph so far, and the code page bytes
    still to be read as letters."""

    def __init__(self, data, settings):
        self.encoding = settings.get("text_encoding", "unicode")
        self.allowed, self.fonts = rtf_allowed(settings), rtf_fonts(data)
        self.toks, self.at = list(rtf_tokens(data)), 0
        self.stack, self.state, self.deepest = [], RtfState(), 0
        self.paras, self.cur, self.pending = [], [], []

    def read(self):
        take = {"{": self.opens, "}": self.closes, "word": self.word, "hex": self.byte}
        last, eol = None, False
        while self.at < len(self.toks):
            t = self.toks[self.at]
            self.at += 1
            if t[0] == "eol":
                eol = True
                continue
            if eol and t[0] == "text" and last is not None and last[0] == "text" and last[1] != " ":
                fail(f"a line end between {last[1]!r} and {t[1]!r}, which joins two words in every reader")
            take.get(t[0], self.character)(t)
            last, eol = t, False
        if self.stack:
            fail(f"{len(self.stack)} group(s) still open at the end of the document - five readers measured, three refuse it")
        self.paras.append("".join(self.cur))
        return self.paras, self.deepest

    def opens(self, _):
        self.stack.append(self.state.copy())
        self.deepest = max(self.deepest, len(self.stack))
        if self.toks[self.at:self.at + 1] == [("sym", "*")]:
            self.state.hidden = True

    def closes(self, _):
        if not self.stack:
            fail("a closing brace with no group open")
        self.flush()
        self.state = self.stack.pop()
        if not self.stack and self.at != len(self.toks):
            fail(f"{len(self.toks) - self.at} token(s) after the brace that closes the document")

    def word(self, t):
        self.flush()
        _, name, param = t
        if name not in self.allowed:
            fail(f"\\{name}, which these settings never write")
        if name in RTF_HIDING:
            self.state.hidden = True
        elif name == "f":
            if param not in self.fonts:
                fail(f"\\f{param} names a font the table does not declare")
            self.state.font = param
        elif name == "uc":
            self.state.uc = param
        elif name == "u":
            self.number(param)
        elif self.state.hidden:
            return
        elif name == "par":
            self.paras.append("".join(self.cur))
            self.cur.clear()
        elif name in RTF_NAMED:
            self.cur.append(RTF_NAMED[name])

    def byte(self, t):
        # Only codepage writes a letter as its bytes alone. The other three
        # write a byte only as the fallback after a number, which number() has
        # already taken.
        if self.encoding != "codepage":
            fail(f"a code page byte {t[1]:#04x} outside the fallback of a \\u, which {self.encoding} never writes")
        self.pending.append(t[1])

    def character(self, t):
        self.flush()
        if not self.state.hidden:
            self.cur.append(chr(0xA0) if t == ("sym", "~") else t[1])

    def flush(self):
        """Decode the code page bytes gathered so far in the font's code page."""
        if not self.pending:
            return
        raw, page = bytes(self.pending), self.fonts[self.state.font]
        self.pending.clear()
        try:
            s = raw.decode(page)
        except UnicodeDecodeError:
            fail(f"the bytes {raw.hex()} are not text in {page}, the code page of font {self.state.font}")
        if not self.state.hidden:
            self.cur.append(s)

    def number(self, unit):
        """A \\u and the uc characters after it: what they have to be under the
        text_encoding the file was ordered in."""
        unit = unit + 65536 if unit < 0 else unit
        back = self.toks[self.at:self.at + self.state.uc]
        if len(back) < self.state.uc or any(b[0] not in ("hex", "text") for b in back):
            fail(f"\\u{unit} is followed by {back} rather than {self.state.uc} fallback character(s)")
        self.at += self.state.uc
        if 0xD800 <= unit < 0xDC00 and not self.second_half_next():
            fail(f"the first half of a surrogate pair, {unit:#06x}, is not followed by the second")
        if self.encoding == "literal":
            if back != [("text", "?")]:
                fail(f"literal writes a question mark after \\u{unit}, and found {back}")
        elif self.encoding == "unicode" or 0xD800 <= unit < 0xE000:
            if back != [("hex", 0x3F)]:
                fail(f"{self.encoding} writes \\'3f after \\u{unit}, and found {back}")
        else:
            rtf_page_fallback(unit, back, self.fonts[self.state.font], self.encoding)
        if not self.state.hidden:
            self.letter(unit)

    def second_half_next(self):
        """Whether the next token is the second half of a surrogate pair."""
        nxt = self.toks[self.at:self.at + 1]
        if not nxt or nxt[0][:2] != ("word", "u"):
            return False
        unit = nxt[0][2]
        return 0xDC00 <= (unit + 65536 if unit < 0 else unit) < 0xE000

    def letter(self, unit):
        # The second half of a pair joins the first into the code point the two
        # stand for. Kept apart they compare unequal to the emoji, which is the
        # mistake striprtf makes (section 6.1 c).
        if 0xDC00 <= unit < 0xE000 and self.cur and 0xD800 <= ord(self.cur[-1][-1]) < 0xDC00:
            high = ord(self.cur[-1][-1])
            self.cur[-1] = self.cur[-1][:-1] + chr(0x10000 + ((high - 0xD800) << 10) + (unit - 0xDC00))
        else:
            self.cur.append(chr(unit))


def rtf_read(data, settings):
    """Walk the document once: the groups balance and close at the last byte,
    every word is one the settings ask for, every \\u is followed by the
    fallback text_encoding says, and no line end joins two words. Returns the
    body paragraphs as text and the deepest group."""
    return RtfReader(data, settings).read()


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
RTF_PICT = re.compile(rb"\{\\pict\\([a-z]+)\\picw(\d{1,5})\\pich(\d{1,5})\\picwgoal(\d{1,5})\\pichgoal(\d{1,5})(?:\\bin(\d{1,19}) )?")
RTF_HEX_LINE = re.compile(rb"\r\n([0-9a-f]{1,128})")
RTF_PICTURE_NAME = re.compile(rb"(?:^|[\n{])inline_(\d{4,5})(\.[a-z]+) $")


def rtf_picture_data(data, start, size, n):
    """The bytes of picture n, and where they end: as many as \\bin names, or
    as many as its hex lines hold when there is no \\bin."""
    if size is not None:
        raw = data[start:start + size]
        if len(raw) != size:
            fail(f"picture {n} says {size} B follow its \\bin, and the document ends {len(raw)} B later")
        return raw, start + size
    lines, k = [], start
    while (line := RTF_HEX_LINE.match(data, k)) is not None:
        lines.append(line.group(1))
        k = line.end()
    if not lines or any(len(x) != 128 for x in lines[:-1]) or len(lines[-1]) % 2:
        fail(f"picture {n} is not hex in lines of 128 digits, each after a line end: {data[start:start + 40]!r}")
    return bytes.fromhex(b"".join(lines).decode("ascii")), k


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
    while (j := data.find(start, i)) >= 0:
        n = len(pictures) + 1
        m = RTF_PICT.match(data, j)
        if not m:
            fail(f"picture {n} starts in a way the generator never writes: {data[j:j + 90]!r}")
        binary = m.group(6) is not None
        raw, k = rtf_picture_data(data, m.end(), int(m.group(6)) if binary else None, n)
        if data[k:k + 1] != b"}":
            fail(f"after the data of picture {n} stands {data[k:k + 16]!r}, not the brace that closes it")
        name = RTF_PICTURE_NAME.search(data[max(0, j - 24):j])
        pictures.append({"blip": m.group(1).decode(), "w": int(m.group(2)), "h": int(m.group(3)),
                         "gw": int(m.group(4)), "gh": int(m.group(5)), "binary": binary,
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


def rtf_picture(n, p, kind, data, size):
    """One picture as it was ordered: its name and format, how it is written,
    its length, a file its own check accepts, and its size on the page."""
    blip, ext = RTF_BLIPS[kind]
    if p["name"] != (n, ext) or p["blip"] != blip:
        fail(f"picture {n} is named {p['name']} with \\{p['blip']}, and inline_{n:04d}{ext} with \\{blip} was ordered")
    if p["binary"] != (data == "binary"):
        fail(f"picture {n} is written {'binary' if p['binary'] else 'in hex'}, and picture_data={data} was ordered")
    if len(p["raw"]) != size:
        fail(f"picture {n} is {len(p['raw'])} B, and inline_size={size} B was ordered")
    picture_verdict(kind, n, p["raw"])
    w, h = rtf_pixels(kind, p["raw"])
    gw, gh = (w * 15, h * 15) if w * 15 <= 8640 else (8640, h * 8640 // w)
    if (p["w"], p["h"], p["gw"], p["gh"]) != (w, h, gw, gh):
        fail(f"picture {n} says {p['w']}x{p['h']} pixels and {p['gw']}x{p['gh']} twips, and the file is {w}x{h}, which is {gw}x{gh}")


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
    size = inline_size(settings.get("inline_size", "8kb"))
    if len(pictures) != int(count):
        fail(f"inline={count} was ordered and the document carries {len(pictures)} pictures")
    for n, p in enumerate(pictures, start=1):
        rtf_picture(n, p, kind, data, size)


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
