"""Structural checks of iCalendar and vCard, the two formats of folded lines.

Both libraries asked on 2026-12-23 took a calendar with no UID, a line of 300
octets, an event that ends before it starts and a time zone nobody defined
without a word (docs/TEXT-FORMATS-2026-12-23.md section 2.2). So every rule of
the standards that this tool promises to keep is asked here.
"""

import base64
import binascii
import quopri
import re
from datetime import datetime, timedelta

from strictchecks.carried import picture_verdict
from strictchecks.entries import letters_agree
from strictchecks.verdict import fail, ok

FOLDED = 75
UTC = "%Y%m%dT%H%M%SZ"
LOCAL = "%Y%m%dT%H%M%S"
OPENING = "the pitfall"


def as_long_as_it_may_be(i, raw, widest, long_line):
    """One line as it stands in the file, before a folded one is put together."""
    if b"\r" in raw or b"\n" in raw:
        fail(f"line {i + 1} holds a line ending of the other kind")
    if len(raw) > widest and not (long_line and len(raw) == 300):
        fail(f"line {i + 1} is {len(raw)} octets long, and {widest} is the most")


def content_lines(data, settings, widest):
    """The lines of the file unfolded, each checked for its ending and length."""
    eol = {"lf": b"\n", "crlf": b"\r\n"}[settings.get("line_ending", "crlf")]
    if not data.endswith(eol):
        fail("the last line does not end")
    long_line = settings.get("pitfall") == "long-line"
    raws = data[:-len(eol)].split(eol)
    out = []
    for i, raw in enumerate(raws):
        as_long_as_it_may_be(i, raw, widest, long_line)
        if raw.startswith(b" ") and out:
            out[-1] += raw[1:]
        else:
            out.append(raw)
    if long_line and not any(len(x) == 300 for x in raws):
        fail("long-line was ordered and no line is 300 octets long")
    try:
        return [x.decode("utf-8") for x in out]
    except UnicodeDecodeError as exc:
        fail(f"not valid UTF-8: {exc}")


def split(line):
    """A content line as its name, its parameters and its value."""
    m = re.fullmatch(r"([A-Z0-9-]+)((?:;[^:]*)?):(.*)", line)
    if not m:
        fail(f"{line[:80]!r} is not a name and a value")
    return m.group(1), m.group(2), m.group(3)


def escaped(value, what, allowed=False):
    """A text with a comma, a semicolon or a backslash that is not escaped."""
    if re.search(r"[,;\\]", re.sub(r"\\[\\,;nN]", "", value)) and not allowed:
        fail(f"{what} holds a character that has to be escaped: {value[:60]!r}")


def one(entry, name, what):
    found = [x for x in entry if x[0] == name]
    if len(found) != 1:
        fail(f"{what} has {len(found)} {name} lines")
    return found[0]


def moment(line, times, what):
    """A DTSTART, DTEND or DUE in the form that was ordered."""
    _, params, value = line
    want, form = {"utc": ("", UTC), "zone": (";TZID=Europe/Warsaw", LOCAL), "floating": ("", LOCAL), "date": (";VALUE=DATE", "%Y%m%d")}[times]
    if params != want:
        fail(f"{what} has a time with {params!r}, and times is {times}")
    try:
        return datetime.strptime(value, form)
    except ValueError:
        fail(f"{what} has the time {value!r}, which is not {times}")


def ics_event(entry, n, settings):
    """One event the settings describe, not one of a pitfall."""
    todo = settings.get("component") == "todo"
    what = f"event {n}"
    uid = one(entry, "UID", what)[2]
    if not re.fullmatch(rf"{settings.get('component', 'event')}-{n}-[0-9a-f]{{16}}@example\.com", uid):
        fail(f"{what} has the UID {uid!r}")
    one(entry, "DTSTAMP", what)
    times = settings.get("times", "utc")
    start = moment(one(entry, "DTSTART", what), times, what)
    end = moment(one(entry, "DUE" if todo else "DTEND", what), times, what)
    if end - start != (timedelta(days=1) if times == "date" else timedelta(hours=1)):
        fail(f"{what} takes {end - start}")
    if not 2026 <= start.year <= 2036:
        fail(f"{what} is in the year {start.year}")
    for name in ("SUMMARY", "LOCATION", "DESCRIPTION"):
        escaped(one(entry, name, what)[2], f"{what} {name}")
    rule = [x[2] for x in entry if x[0] == "RRULE"]
    often = settings.get("recurrence", "none")
    if rule != ([] if often == "none" else [f"FREQ={often.upper()};COUNT=10"]):
        fail(f"{what} repeats {rule}, and recurrence is {often}")
    guests = [x[2] for x in entry if x[0] == "ATTENDEE"]
    want = int(settings.get("attendees", "0"))
    if guests != [f"mailto:guest{i + 1}@example.com" for i in range(want)] or (want > 0) != any(x[0] == "ORGANIZER" for x in entry):
        fail(f"{what} invites {len(guests)} people, and attendees is {want}")
    return uid


def ics_trouble(events, pitfall, usual):
    """Whether the first events hold the pitfall that was ordered."""
    names = [[x[0] for x in e] for e in events]
    found = {
        "bare-comma": lambda: re.search(r"[^\\],.*[^\\];", one(events[0], "SUMMARY", OPENING)[2]),
        "end-before-start": lambda: usual(events[0])[1] < usual(events[0])[0],
        "long-line": lambda: len(one(events[0], "DESCRIPTION", OPENING)[2]) == 288,
        "no-dtstamp": lambda: "DTSTAMP" not in names[0] and "UID" in names[0],
        "no-uid": lambda: "UID" not in names[0] and "DTSTAMP" in names[0],
        "repeated-uid": lambda: one(events[0], "UID", OPENING) == one(events[1], "UID", OPENING),
        "unknown-zone": lambda: one(events[0], "DTSTART", OPENING)[1] == ";TZID=Nowhere/Somewhere",
    }[pitfall]
    if not found():
        fail(f"{pitfall} was ordered and the first event is {events[0]!r}")


def ics_blocks(lines, block):
    """The lines of the calendar itself, and those of every event in it."""
    head, entries, stack = [], [], []
    for line in lines:
        name, params, value = split(line)
        if name == "BEGIN":
            stack.append(value)
            if value == block:
                entries.append([])
        elif name == "END":
            if stack[-1:] != [value]:
                fail(f"END:{value} closes something else")
            stack.pop()
        elif not stack:
            fail(f"{line[:60]!r} stands outside the calendar")
        elif stack[-1] == block:
            entries[-1].append((name, params, value))
        elif len(stack) == 1:
            head.append(name)
    if stack or lines[0] != "BEGIN:VCALENDAR" or lines[-1] != "END:VCALENDAR":
        fail(f"the calendar is not closed, {stack} is still open")
    return head, entries


ZONE = [r"BEGIN:VTIMEZONE", r"TZID:Europe/Warsaw"] + [
    x for part in ("DAYLIGHT", "STANDARD")
    for x in (f"BEGIN:{part}", r"TZOFFSETFROM:\+0[12]00", r"TZOFFSETTO:\+0[12]00", r"TZNAME:CES?T", r"DTSTART:1997\d{4}T0[23]0000",
              r"RRULE:FREQ=YEARLY;BYMONTH=(?:3|10);BYDAY=-1SU", f"END:{part}")] + [r"END:VTIMEZONE"]
ALARM = ["BEGIN:VALARM", "ACTION:DISPLAY", "DESCRIPTION:Reminder", "TRIGGER:-PT15M", "END:VALARM"]


def blocks(lines, kind):
    """The lines of every block of this kind, its first and its last included."""
    return [lines[i:lines.index(f"END:{kind}", i) + 1] for i, x in enumerate(lines) if x == f"BEGIN:{kind}"]


def ics_around(lines, head, settings, own):
    """What stands around the events: the head, the time zone, the reminders."""
    if head[:3] != ["VERSION", "PRODID", "CALSCALE"] or head[3:] not in ([], ["X-WR-CALNAME"]):
        fail(f"the calendar begins with {head}")
    zones = blocks(lines, "VTIMEZONE")
    if len(zones) != (settings.get("times") == "zone"):
        fail("the time zone is there without being used, or used without being there")
    for zone in zones:
        if len(zone) != len(ZONE) or not all(re.fullmatch(want, x) for want, x in zip(ZONE, zone)):
            fail(f"the time zone the events name is not the one defined: {zone}")
    alarms = blocks(lines, "VALARM")
    if len(alarms) != (own if settings.get("alarm") == "true" else 0) or any(x != ALARM for x in alarms):
        fail(f"{len(alarms)} reminders for {own} events, or one that does not say when")


def check_ics(data, settings=None):
    """A calendar to RFC 5545, holding whole events made the way they were ordered."""
    settings = settings or {}
    lines = content_lines(data, settings, FOLDED)
    letters_agree(lines, settings)
    head, entries = ics_blocks(lines, "V" + settings.get("component", "event").upper())
    opened = pitfalls_in(settings)
    ics_around(lines, head, settings, len(entries) - opened)
    if opened:
        ends = "DUE" if settings.get("component") == "todo" else "DTEND"
        ics_trouble(entries, settings["pitfall"], lambda e: [datetime.strptime(one(e, x, OPENING)[2], UTC) for x in ("DTSTART", ends)])
    uids = [ics_event(e, i + 1, settings) for i, e in enumerate(entries[opened:])]
    if not uids or len(set(uids)) != len(uids):
        fail(f"{len(uids)} events have {len(set(uids))} UIDs")
    ok(f"{len(uids)} events")


def pitfalls_in(settings):
    return {"none": 0, "repeated-uid": 2}.get(settings.get("pitfall", "none"), 1)


VCF_KIND = {"2.1": r";(CELL|WORK|HOME)", "3.0": r";TYPE=(CELL|WORK|HOME)", "4.0": r";TYPE=(cell|work|home)"}
VCF_PHOTO = {"2.1": ";ENCODING=BASE64;PNG", "3.0": ";ENCODING=b;TYPE=PNG", "4.0": ""}


def soft_breaks(data, eol):
    """Version 2.1 with the lines of its quoted-printable values put together.

    Only of those: the base64 of a picture ends with an equals sign as well,
    and there it goes on nowhere.
    """
    out, going_on = [], False
    for line in data.split(eol):
        if going_on:
            out[-1] += line
        else:
            out.append(line)
        going_on = line.endswith(b"=") and b"ENCODING=QUOTED-PRINTABLE" in out[-1].partition(b":")[0]
        if going_on:
            out[-1] = out[-1][:-1]
    return eol.join(out)


def vcf_value(line, what):
    """The text of a line, taken out of quoted-printable where it is in it."""
    name, params, value = line
    if "ENCODING=QUOTED-PRINTABLE" in params:
        try:
            return quopri.decodestring(value.encode("ascii")).decode("utf-8")
        except (UnicodeEncodeError, UnicodeDecodeError) as exc:
            fail(f"{what} {name} is not quoted-printable: {exc}")
    return value


def vcf_reached(card, n, what, settings, version):
    """The phones and the addresses of one contact, all of them its own."""
    phones = [x for x in card if x[0] == "TEL"]
    if len(phones) != int(settings.get("phones", "2")):
        fail(f"{what} has {len(phones)} phone numbers")
    for _, params, value in phones:
        if not re.fullmatch(VCF_KIND[version], params) or not re.fullmatch(r"\+1 \d{3} 555 01\d\d", value):
            fail(f"{what} has the phone number {params}:{value}")
    if one(card, "EMAIL", what)[2] != f"person{n}@example.com" or not one(card, "URL", what)[2].endswith(f"/{n}"):
        fail(f"{what} carries the number of another one")


def vcf_card(card, n, settings, version):
    """One contact the settings describe, not one of a pitfall."""
    what = f"contact {n}"
    if card[0] != ("VERSION", "", version):
        fail(f"{what} begins with {card[0]!r}")
    family, given = vcf_value(one(card, "N", what), what).split(";")[:2]
    if vcf_value(one(card, "FN", what), what) != f"{given} {family}":
        fail(f"{what} is called {given} {family} in N and something else in FN")
    for name in ("ORG", "TITLE", "NOTE"):
        escaped(vcf_value(one(card, name, what), what), f"{what} {name}")
    if vcf_value(one(card, "ADR", what), what).count(";") != 6:
        fail(f"{what} has an address of the wrong number of parts")
    vcf_reached(card, n, what, settings, version)
    photo = [x for x in card if x[0] == "PHOTO"]
    if len(photo) != (settings.get("photo") == "true"):
        fail(f"{what} has {len(photo)} pictures")
    for _, params, value in photo:
        if params != VCF_PHOTO[version]:
            fail(f"{what} has a picture written as {params!r}")
        try:
            picture = base64.b64decode(value.removeprefix("data:image/png;base64,"), validate=True)
        except binascii.Error as exc:
            fail(f"{what} has a picture that is not base64: {exc}")
        picture_verdict("png", n, picture)
    return one(card, "UID", what)[2]


def vcf_cards(lines, version):
    """The lines of every contact, each closed before the next begins."""
    cards, card = [], None
    for line in lines:
        if line == "BEGIN:VCARD":
            card = [] if card is None else fail("a contact begins inside another")
        elif card is None:
            fail(f"{line[:60]!r} stands outside a contact")
        elif line == "END:VCARD":
            cards.append(card)
            card = None
        elif line or version != "2.1" or not card or card[-1][0] != "PHOTO":
            # The empty line after a picture is how version 2.1 ends one.
            card.append(split(line))
    if card is not None or not cards:
        fail("the last contact does not end")
    return cards


def vcf_trouble(first, pitfall, version):
    """Whether the first contact holds the pitfall that was ordered."""
    names = [x[0] for x in first]
    held = {"no-fn": "FN" not in names, "no-n": "N" not in names, "mixed-versions": first[0][2] != version,
            "bare-comma": ", " in first[-1][2], "long-line": names[-1] == "NOTE"}[pitfall]
    if not held:
        fail(f"{pitfall} was ordered and the first contact is {first!r}")


def check_vcf(data, settings=None):
    """Whole contacts in one version of vCard, made the way they were ordered."""
    settings = settings or {}
    version, pitfall = settings.get("version", "3.0"), settings.get("pitfall", "none")
    eol = b"\n" if settings.get("line_ending") == "lf" else b"\r\n"
    # Quoted-printable ends a line it goes on with by an equals sign, which is
    # the seventy sixth character.
    lines = content_lines(data, settings, FOLDED + (version == "2.1"))
    if version == "2.1":
        lines = content_lines(soft_breaks(data, eol), settings, len(data))
    cards = vcf_cards(lines, version)
    if pitfall != "none":
        vcf_trouble(cards.pop(0), pitfall, version)
    if any(x[0].endswith("PRODID") for c in cards[1:] for x in c):
        fail("the label stands in more than the first contact")
    letters_agree([vcf_value(x, "a contact") for c in cards for x in c], settings)
    uids = [vcf_card(c, i + 1, settings, version) for i, c in enumerate(cards)]
    if not uids or len(set(uids)) != len(uids):
        fail(f"{len(uids)} contacts have {len(set(uids))} UIDs")
    ok(f"{len(uids)} contacts")
