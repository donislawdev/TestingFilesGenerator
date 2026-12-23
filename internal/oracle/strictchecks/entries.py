"""Structural checks of the text files made of whole entries: env, ini, srt and
fastq.

The readers beside these take almost anything (docs/TEXT-FORMATS-2026-12-23.md
section 2.2), so what is asked here is what they never say: that every entry
has all its lines in their order, that the numbers run 1 to N with none
missing, that the file is written the way its settings say, and that a file
with a pitfall holds that one and no other surprise.
"""

import re

from strictchecks.verdict import fail, ok

BOMS = {"utf-8": b"\xef\xbb\xbf", "utf-16le": b"\xff\xfe", "utf-16be": b"\xfe\xff"}
CODECS = {"utf-8": "utf-8", "utf-16le": "utf-16-le", "utf-16be": "utf-16-be"}
PERSON = r"[^\W\d_]+{0}[^\W\d_]+"
SERVICE = "(?:billing|catalog|gateway|mailer|orders|reports|search|storage)"


def lines_of(data, settings, fallback):
    """The lines of the file, after its encoding, its byte order mark and the
    ending of every line are checked against the settings."""
    name = settings.get("encoding", "utf-8")
    # A set of one byte a character has no mark, and one of UTF-8 has no place in it.
    mark = BOMS.get(name, BOMS["utf-8"])
    if (settings.get("bom", "false") == "true") != data.startswith(mark):
        fail(f"a byte order mark was {'ordered' if settings.get('bom') == 'true' else 'not ordered'} and the file begins {data[:4]!r}")
    try:
        text = data.removeprefix(mark).decode(CODECS.get(name, name))
    except UnicodeDecodeError as exc:
        fail(f"not valid {name}: {exc}")
    eol = {"lf": "\n", "crlf": "\r\n"}[settings.get("line_ending", fallback)]
    if not text.endswith(eol):
        fail("the last line does not end")
    lines = text.split(eol)
    for i, line in enumerate(lines):
        if "\r" in line or "\n" in line:
            fail(f"line {i + 1} holds a line ending of the other kind")
    return lines[:-1]


def letters_agree(lines, settings):
    """A file ordered with international letters has some, and one without has none."""
    foreign = any(ord(c) > 126 for line in lines for c in line)
    if foreign != (settings.get("letters", "ascii") == "international"):
        fail(f"letters is {settings.get('letters', 'ascii')} and the file {'has' if foreign else 'has no'} letters outside ASCII")


def blocks_of(lines, shape, what):
    """The entries of a file, each matched against the patterns of its lines.

    shape(n) is the patterns of entry number n. Entries are apart by one empty
    line, which is the one thing that may stand between them.
    """
    n, at = 0, 0
    while at < len(lines):
        n += 1
        patterns = shape(n)
        for k, pattern in enumerate(patterns):
            if at + k >= len(lines):
                fail(f"{what} {n} ends after {k} of its {len(patterns)} lines")
            if not re.fullmatch(pattern, lines[at + k]):
                fail(f"{what} {n}, line {at + k + 1}: {lines[at + k][:90]!r} is not {pattern}")
        at += len(patterns)
        if at < len(lines):
            if lines[at]:
                fail(f"{what} {n} goes on past its last line: {lines[at][:90]!r}")
            at += 1
    if not n:
        fail(f"the file holds no {what}")
    return n


def pitfall_first(lines, expected, name):
    """Takes the lines of a pitfall off the front of the file."""
    if lines[:len(expected)] != expected:
        fail(f"{name} was ordered and the file begins {lines[:len(expected)]!r}")
    return lines[len(expected):]


ENV_PITFALLS = {
    "comment-after-value": ["PITFALL_BARE=blue#sky", "PITFALL_SPACED=blue # sky"],
    "duplicate-key": ["PITFALL_KEY=first", "PITFALL_KEY=second"],
    "escaped-line-break": [r'PITFALL_TEXT="first\nsecond"'],
    "key-only": ["PITFALL_EMPTY=", "PITFALL_KEY"],
    "spaces-around-equals": ["PITFALL_KEY = value"],
    "two-lines": ['PITFALL_TEXT="first', 'second"'],
    "unquoted-spaces": ["PITFALL_TEXT=two words"],
    "variable": ["PITFALL_HOST=example.com", 'PITFALL_DOUBLE="https://${PITFALL_HOST}/"', "PITFALL_SINGLE='https://${PITFALL_HOST}/'"],
}


def check_env(data, settings=None):
    """Whole blocks of variables, quoted and exported the way they were ordered."""
    settings = settings or {}
    lines = lines_of(data, settings, "lf")
    letters_agree(lines, settings)
    if lines and lines[0].startswith("# tfg - env - "):
        lines = lines[1:]
    export = "export " if settings.get("export") == "true" else ""
    pitfall = settings.get("pitfall", "none")
    if pitfall != "none":
        expected = [export + x if x.startswith("PITFALL") else x for x in ENV_PITFALLS[pitfall]]
        lines = pitfall_first(lines, expected, pitfall)
    style = settings.get("quote_style", "minimal")
    plain, spaced = {"minimal": ("", '"'), "none": ("", ""), "double": ('"', '"'), "single": ("'", "'")}[style]
    gap = "-" if style == "none" else " "

    def shape(n):
        def line(key, value, quote=plain):
            return f"{export}[A-Z]+_{n}_{key}={quote}{value}{quote}"
        return [f"# [A-Z]+ {n}", line("HOST", rf"{SERVICE}-{n}\.example\.com"), line("PORT", r"\d{4,5}"), line("USER", SERVICE),
                line("PASSWORD", "change-me"), line("DEBUG", "(?:true|false)"), line("TIMEOUT_MS", r"\d{3,5}"),
                line("OWNER", PERSON.format(gap), spaced), line("NOTE", f"[a-z{gap}]*", spaced)]

    n = blocks_of(lines, shape, "service")
    names = [m.group(1) for line in lines if (m := re.match(r"(?:export )?([A-Z]+_\d+_[A-Z_]+)=", line))]
    if len(names) != 8 * n or len(set(names)) != len(names):
        fail(f"{n} services have {len(names)} variables, {len(set(names))} of them different")
    ok(f"{n} services, {len(names)} variables")


INI_SECTION = "[pitfall]"
INI_PITFALLS = {
    "comment-after-value": [INI_SECTION, "color=blue ; a comment", "size=large # a comment"],
    "continued-value": [INI_SECTION, "text=first line", "  second line"],
    "duplicate-key": [INI_SECTION, "key=first", "key=second"],
    "duplicate-section": [INI_SECTION, "first=1", INI_SECTION, "second=2"],
    "key-before-section": ["key=value", INI_SECTION, "other=value"],
    "key-only": [INI_SECTION, "key", "other=value"],
    "letter-case": [INI_SECTION, "Name=first", "name=second"],
    "percent-sign": [INI_SECTION, "share=50%", "folder=%(home)s/data"],
}


def check_ini(data, settings=None):
    """Whole sections, with the signs and the comments that were ordered."""
    settings = settings or {}
    lines = lines_of(data, settings, "lf")
    letters_agree(lines, settings)
    sign = {"equals": "=", "spaced": " = ", "colon": ": "}[settings.get("assignment", "equals")]
    mark = {"semicolon": ";", "hash": "#"}[settings.get("comments", "semicolon")]
    if lines and lines[0].startswith(f"{mark} tfg - ini - "):
        lines = lines[1:]
    pitfall = settings.get("pitfall", "none")
    if pitfall != "none":
        lines = pitfall_first(lines, [x.replace("=", sign) for x in INI_PITFALLS[pitfall]], pitfall)

    def shape(n):
        def line(key, value):
            return re.escape(key + sign) + value
        return [f"{mark} settings of the {SERVICE} service", rf"\[{SERVICE}_{n}\]", line("host", rf"{SERVICE}-{n}\.example\.com"),
                line("port", r"\d{4,5}"), line("enabled", "(?:true|false)"), line("timeout", r"\d{1,2}\.5"),
                line("folder", rf"C:\\Data\\{SERVICE}"), line("owner", PERSON.format(" ")), line("note", "[a-z ]*")]

    n = blocks_of(lines, shape, "section")
    ok(f"{n} sections")


# The subtitles of each pitfall: when each is shown, in milliseconds, and its
# lines.
SRT_PITFALLS = {
    "dot-in-time": [(0, 3000, ["The times of this subtitle have a dot"])],
    "empty-cue": [(0, 3000, [""])],
    "empty-line": [(0, 3000, ["First line", "", "Third line"])],
    "end-before-start": [(3000, 1000, ["This subtitle ends before it starts"])],
    "overlap": [(0, 7000, ["This subtitle is still shown"]), (4000, 7000, ["when this one starts"])],
}


def srt_times(line, n, mark=","):
    stamp = rf"(\d{{2,}}):([0-5]\d):([0-5]\d){re.escape(mark)}(\d{{3}})"
    m = re.fullmatch(f"{stamp} --> {stamp}", line)
    if not m:
        fail(f"the times of subtitle {n} are {line[:60]!r}")
    v = [int(x) for x in m.groups()]
    return [((v[i] * 60 + v[i + 1]) * 60 + v[i + 2]) * 1000 + v[i + 3] for i in (0, 4)]


def srt_cue(lines, at, n, numbered=True, inside=0):
    """Subtitle n, which begins at line at: its times, its text and where the
    next one begins. inside is how many empty lines its text holds."""
    end = at
    for _ in range(inside + 1):
        try:
            end = lines.index("", end) + 1
        except ValueError:
            fail(f"subtitle {n} does not end with an empty line")
    cue = lines[at:end - 1]
    if numbered:
        if cue[:1] != [str(n)]:
            fail(f"subtitle {n} is numbered {cue[:1]}")
        cue = cue[1:]
    if not cue:
        fail(f"subtitle {n} has no times")
    return cue[0], cue[1:], end


def srt_text(text, n, settings, labelled):
    """The lines of one subtitle: how many, and the markup of the first."""
    want = int(settings.get("cue_lines", "2"))
    if labelled:
        text = text[1:]
    if len(text) != want:
        fail(f"subtitle {n} has {len(text)} lines and cue_lines is {want}")
    markup = {"none": r"[^<{]+", "position": r"\{\\an8\}[^<{]+",
              "basic": r'(?:<i>[^<{]+</i>|<b>[^<{]+</b>|<u>[^<{]+</u>|<font color="#ffcc00">[^<{]+</font>).*'}[settings.get("tags", "none")]
    if not re.fullmatch(markup, text[0]) or any(re.search("[<{]", x) for x in text[1:]):
        fail(f"subtitle {n} reads {text!r}, which is not tags {settings.get('tags', 'none')}")


def srt_trouble(lines, pitfall):
    """The first subtitles, which are the pitfall that was ordered. Returns how
    many they are, the line after them and when the last of them ends."""
    at = shown = n = 0
    for start, stop, text in SRT_PITFALLS.get(pitfall, []):
        n += 1
        times, said, at = srt_cue(lines, at, n, inside=text.count(""))
        if said != text or srt_times(times, n, "." if pitfall == "dot-in-time" else ",") != [start, stop]:
            fail(f"{pitfall} was ordered and subtitle {n} is {times!r} {said!r}")
        shown = max(shown, start, stop)
    return n, at, shown


def check_srt(data, settings=None):
    """Whole subtitles, numbered from one, each shown after the one before."""
    settings = settings or {}
    lines = lines_of(data, settings, "crlf")
    letters_agree(lines, settings)
    pitfall = settings.get("pitfall", "none")
    n, at, shown = srt_trouble(lines, pitfall)
    opened = n
    while at < len(lines):
        n += 1
        times, text, at = srt_cue(lines, at, n, pitfall != "no-numbers")
        start, stop = srt_times(times, n)
        if not shown <= start < stop:
            fail(f"subtitle {n} is shown from {start} to {stop} ms, after one that ended at {shown}")
        if (start >= 100 * 3600 * 1000) != (pitfall == "past-99-hours"):
            fail(f"subtitle {n} starts at {start} ms with pitfall {pitfall}")
        shown = stop
        srt_text(text, n, settings, n == opened + 1 and text[:1] != [] and text[0].startswith("tfg - srt - "))
    if n == opened:
        fail("the file holds no subtitle of its own")
    ok(f"{n} subtitles, the last ends at {shown} ms")


FASTQ_FIRST = "@PITFALL:1"
FASTQ_PITFALLS = {
    "at-sign-quality": [FASTQ_FIRST, "ACGTACGT", "+", "@FFFFFFF"],
    "duplicate-names": [FASTQ_FIRST, "ACGTACGT", "+", "FFFFFFFF", FASTQ_FIRST, "TTGGCCAA", "+", "FFFFFFFF"],
    "empty-read": [FASTQ_FIRST, "", "+", ""],
    "lowercase-bases": [FASTQ_FIRST, "acgtACGT", "+", "FFFFFFFF"],
    "many-lines": [FASTQ_FIRST, "ACGTACGT", "TTGGCCAA", "+", "FFFFFFFF", "FFFFFFFF"],
    "other-name-after-plus": [FASTQ_FIRST, "ACGTACGT", "+PITFALL:2", "FFFFFFFF"],
    "quality-length": [FASTQ_FIRST, "ACGTACGT", "+", "FFFFFFF"],
}
FASTQ_MARKS = {"binned": "#,:F", "full": "".join(chr(33 + q) for q in range(2, 42)), "phred64": "BPX^acdefgh"}


def fastq_name(settings, n, end):
    """The pattern of the first line of read n, before its description."""
    return {
        "illumina": rf"(@TFG01:1:FLOWCELL:1:1101:\d+:{n}) {end}:N:0:ACGTACGT",
        "sra": rf"(@SRR0000001\.{n})\.{end} {n}",
        "nanopore": rf"(@[0-9a-f]{{8}}-[0-9a-f]{{4}}-4[0-9a-f]{{3}}-8[0-9a-f]){end:02d}-\d{{12,}} runid=[0-9a-f]{{16}} ch=\d+ read={n}",
    }[settings.get("read_names", "illumina")]


def fastq_length(settings):
    """The fewest and the most bases a read may have."""
    longest = int(settings.get("read_length", "150"))
    return (longest + 1) // 2 if settings.get("trimmed") == "true" else longest, longest


def fastq_read(read, n, end, settings):
    """One read of four lines. Returns how many of its bases are unknown."""
    name, bases, plus, quality = read
    shortest, longest = fastq_length(settings)
    scores = settings.get("quality_scores", "binned")
    marks = set(FASTQ_MARKS[scores])
    if not re.fullmatch(fastq_name(settings, n, end) + "(?: .*)?", name):
        fail(f"read {n} is named {name[:90]!r}")
    if not shortest <= len(bases) <= longest or len(quality) != len(bases) or plus != "+":
        fail(f"read {n} has {len(bases)} bases and {len(quality)} qualities, and read_length is {longest}")
    if set(bases) - set("ACGTN") or set(quality) - marks:
        fail(f"read {n} holds {sorted(set(bases) - set('ACGTN'))} among its bases and {sorted(set(quality) - marks)} among its qualities")
    lowest = min(marks) if scores != "phred64" else "B"
    if any(b == "N" and q != lowest for b, q in zip(bases, quality)):
        fail(f"read {n} has an unknown base that is not of the lowest quality")
    return bases.count("N")


def check_fastq(data, settings=None):
    """Whole reads of four lines, as long and as named as they were ordered."""
    settings = settings or {}
    lines = lines_of(data, settings, "lf")
    letters_agree(lines, {})
    pitfall = settings.get("pitfall", "none")
    n = 0
    if pitfall != "none":
        lines = pitfall_first(lines, FASTQ_PITFALLS[pitfall], pitfall)
        n = 2 if pitfall == "duplicate-names" else 1
    ends = 2 if settings.get("layout") == "interleaved" else 1
    if not lines or len(lines) % (4 * ends):
        fail(f"{len(lines)} lines are not whole reads of {4 * ends}")
    unknown = total = 0
    seen = set()
    for at in range(0, len(lines), 4):
        end = at // 4 % ends + 1
        n += end == 1
        unknown += fastq_read(lines[at:at + 4], n, end, settings)
        total += len(lines[at + 1])
        seen.update(lines[at + 3])
    share = int(settings.get("unknown_bases", "0"))
    if (share == 0 and unknown) or (share == 100 and unknown != total) or (total > 20000 and abs(100 * unknown / total - share) > 5):
        fail(f"{unknown} of {total} bases are unknown and unknown_bases is {share}")
    unused = set(FASTQ_MARKS[settings.get("quality_scores", "binned")]) - seen
    if total > 20000 and share <= 50 and len(unused - {"#", "B"}) > 0:
        fail(f"no base of {total} has the quality {sorted(unused)}")
    ok(f"{n} reads, {total} bases")


def only_the_pitfall(settings, found):
    """The mistakes a file holds are the one it was ordered with, or none."""
    pitfall = settings.get("pitfall", "none")
    if found != ([] if pitfall == "none" else [pitfall]):
        fail(f"the pitfall is {pitfall} and the file holds {found}")
