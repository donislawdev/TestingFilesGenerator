"""Structural checks of bank statements in MT940.

The readers of this format take a statement whose balances do not add up, one
that is missing from the row and an account with wrong check digits
(docs/TEXT-FORMATS-2026-12-23.md section 10), so that is what is asked here. A
file with a pitfall holds that one and no other surprise.
"""

import datetime
import re

from strictchecks.entries import lines_of, only_the_pitfall
from strictchecks.verdict import fail, ok

BANK = "50000005"
DIGITS = {"pln": 2, "eur": 2, "usd": 2, "jpy": 0, "kwd": 3}
MARKERS = {"question-mark": "?", "caret": "^", "tilde": "~", "less-than": "<"}
OWN_LINES = ("tilde", "less-than")
AROUND = {
    "none": ([], ["-"]),
    "swift": (["{1:F01EXAMPLP0AXXX0000000000}{2:I940EXAMPLP0XXXXN}{4:"], ["-}"]),
    "control-characters": (["\x01"], ["-", "\x03"]),
}
FIRST_DAY = datetime.date(2026, 1, 1)
TEN_YEARS = 3652
KINDS = {"051 PRZELEW PRZYCHODZACY": ("C", True), "020 PRZELEW WYCHODZACY": ("D", True),
         "814 ODSETKI": ("C", False), "808 OPLATA BANKOWA": ("D", False)}
ENTRY = re.compile(r"(\d{6})(\d{4})(R?)([CD])(\d+[.,]\d*)N(TRF|INT|CHG)(NONREF|FV\d{6})//(\d{11,16})")


def account_ok(number, what):
    """A Polish account of twenty six digits in the bank that does not exist."""
    if not re.fullmatch(r"\d{26}", number) or int(number[2:] + "2521" + number[:2]) % 97 != 1:
        fail(f"{what} has the account {number!r}, whose check digits are wrong")
    if number[2:10] != BANK:
        fail(f"{what} has an account in the bank {number[2:10]}, and only {BANK} belongs to nobody")


def fields_of(lines):
    """The fields of a statement: a tag and the lines under it."""
    fields = []
    for line in lines:
        tag = re.match(r":(\d\d[A-Z]?):", line)
        if tag:
            fields.append((tag[1], [line[tag.end():]]))
        elif fields and line:
            fields[-1][1].append(line)
        else:
            fail(f"a statement begins with {line[:40]!r}")
    return fields


def statements_of(lines, envelope):
    """The statements of a file, each checked for what stands around it."""
    first, last = AROUND[envelope]
    out, at = [], 0
    while at < len(lines):
        if lines[at:at + len(first)] != first:
            fail(f"statement {len(out) + 1} begins with {lines[at][:60]!r}")
        at += len(first)
        end = at
        while lines[end:end + len(last)] != last:
            end += 1
            if end >= len(lines):
                fail(f"statement {len(out) + 1} does not end")
        out.append(fields_of(lines[at:end]))
        at = end + len(last)
    return out


class Reader:
    """One file as it is read: what the settings say, and what was found so far."""

    def __init__(self, settings):
        self.details = settings.get("details", "question-mark")
        self.currency = settings.get("currency", "pln")
        self.digits = DIGITS[self.currency]
        self.each = int(settings.get("statement_entries", 20))
        self.odd = []
        self.number = 0
        self.parties = 0

    def amount(self, text, what):
        """An amount in the smallest unit of the currency."""
        if "." in text:
            self.odd.append("dot-in-amount")
            text = text.replace(".", ",")
        if not re.fullmatch(rf"[1-9]\d*,\d{{{self.digits}}}|0,\d{{{self.digits}}}", text):
            fail(f"{what} is {text!r}, and {self.currency} has {self.digits} digits after the comma")
        return int(text.replace(",", ""))

    def balance(self, text, day, what):
        """A balance, below zero where its letter is D."""
        found = re.fullmatch(r"([CD])(\d{6})([A-Z]{3})(\S+)", text)
        if not found or found[2] != f"{day:%y%m%d}" or found[3] != self.currency.upper():
            fail(f"{what} is {text!r} on {day}")
        value = self.amount(found[4], what)
        return -value if found[1] == "D" else value

    def entry(self, first, day):
        """The first line of field 61: how much it adds, and its letters."""
        what = f"transaction {self.number}"
        found = ENTRY.fullmatch(first)
        if not found:
            fail(f"{what} is {first!r}")
        if int(found[8]) != self.number:
            fail(f"{what} is numbered {found[8]}")
        if found[2] != f"{day:%m%d}":
            fail(f"{what} is booked on {found[2]} in the statement of {day}")
        if found[1] != f"{day:%y%m%d}":
            if found[1] != f"{day.year - 2001:02}1231":
                fail(f"{what} counts from {found[1]} in the statement of {day}")
            self.odd.append("year-change")
        added = self.amount(found[5], what)
        if added == 0:
            fail(f"{what} is of nothing")
        if found[3]:
            self.odd.append("reversal")
        return -added if (found[4] == "D") != bool(found[3]) else added, found

    def transaction(self, line61, line86, day):
        """Fields 61 and 86 of one transaction, and what it adds."""
        self.number += 1
        what = f"transaction {self.number}"
        added, found = self.entry(line61[0], day)
        if line86[1:] and line86[-1] == ":nr 12/2026":
            self.odd.append("colon-line")
            line86 = line86[:-1]
        kind, title, party = self.described(line86, what)
        if kind not in KINDS and self.details != "code-words":
            fail(f"{what} is called {kind!r}")
        if self.details != "code-words" and KINDS[kind] != ("C" if added > 0 else "D", party is not None):
            fail(f"{what} adds {added} and is called {kind!r}")
        if line61[1:] != ([kind.replace(" ", "-", 1)] if self.details == "text" else []):
            fail(f"{what} goes on with {line61[1:]!r}")
        if (found[7] == "NONREF") != (party is None):
            fail(f"{what} has the reference {found[7]} and the other side {party!r}")
        if party is not None:
            self.parties += 1
            account_ok(party, what)
        if not title:
            fail(f"{what} has no title")
        if len(title) > 300:
            self.odd.append("long-description")
        return added

    def described(self, lines, what):
        """Field 86: the name of the transaction, its title and the account of
        the other side."""
        if self.details in OWN_LINES:
            for line in lines[1:]:
                if line[0] != MARKERS[self.details]:
                    fail(f"{what}: a part begins with {line[:20]!r}")
            return numbered("".join(lines), MARKERS[self.details], what)
        for line in lines[:-1]:
            if len(line) not in (64, 65):
                fail(f"{what} has a line of {len(line)} characters in field 86")
        if len(lines[-1]) > 65 or len(lines) > 15 or any(x[0] in ":-" for x in lines[1:]):
            fail(f"{what} has field 86 in lines no reader takes: {lines!r}")
        text = "".join(lines)
        if self.details in MARKERS:
            return numbered(text, MARKERS[self.details], what)
        return slashed(text, what) if self.details == "code-words" else plain(text, what)

    def statement(self, fields, index, page, opening):
        """One statement: its tags in order, its account and its balances."""
        what, day = f"statement {index + 1}", FIRST_DAY + datetime.timedelta(index % TEN_YEARS)
        tags = [tag for tag, _ in fields]
        if len(tags) < 5:
            fail(f"{what} has only the fields {tags}")
        ends = 2 if tags[-1] == "64" else 1
        kinds = {("60F", "62F"): "", ("60F", "62M"): "split-statement", ("60M", "62F"): "last"}
        kind = kinds.get((tags[3], tags[-ends]))
        inside = fields[4:-ends]
        if tags[:3] != ["20", "25", "28C"] or kind is None or [t for t, _ in inside] != ["61", "86"] * (len(inside) // 2):
            fail(f"{what} has the fields {tags}")
        if (kind == "last") != (page > 1) or (ends == 2) != (tags[-ends] == "62F"):
            fail(f"{what}, page {page}, has the fields {tags}")
        heads = [f"ST{day:%y%m%d}/{page:05}", fields[1][1][0], f"{day.timetuple().tm_yday}/{page}"]
        if [f[1][0] for f in fields[:3]] != heads or not heads[1].startswith("PL"):
            fail(f"{what} is named {[f[1] for f in fields[:3]]}")
        account_ok(heads[1][2:], what)
        start = self.balance(fields[3][1][0], day, f"the opening balance of {what}")
        if opening is not None and start != opening:
            fail(f"{what} opens with {start} and the one before closed with {opening}")
        end = start + sum(self.transaction(inside[i][1], inside[i + 1][1], day) for i in range(0, len(inside), 2))
        closing = self.balance(fields[-ends][1][0], day, f"the closing balance of {what}")
        if fields[-1][1][0] != fields[-ends][1][0]:
            fail(f"{what} has two closing balances")
        self.surprises(kind, len(inside) // 2, start, end, closing)
        # What the next one opens with is where the transactions lead, also
        # where the closing balance is wrong on purpose.
        return kind == "split-statement", end, heads[1]

    def surprises(self, kind, held, start, end, closing):
        if kind == "split-statement":
            self.odd.append(kind)
        if held == 0:
            self.odd.append("no-transactions")
        if closing < 0:
            self.odd.append("overdrawn")
        if closing != end:
            if closing != end + 100:
                fail(f"a statement opens with {start}, its transactions lead to {end} and it closes with {closing}")
            self.odd.append("wrong-closing-balance")


def numbered(text, mark, what):
    """Parts that begin with a marker and two digits."""
    head, *parts = text.split(mark)
    found = {}
    title = []
    for part in parts:
        number, value = part[:2], part[2:]
        if "20" <= number <= "29" or "60" <= number <= "63":
            title.append(value)
        elif number in found:
            fail(f"{what} has two parts {number}")
        else:
            found[number] = value
    if not title or "00" not in found:
        fail(f"{what} has no title or no name: {text[:120]!r}")
    if any(len(x) != 27 for x in title[:-1]) or len(title[-1]) > 27:
        fail(f"{what} has a title in parts of {[len(x) for x in title]}")
    party = found.get("31")
    if party is not None and (found.get("30"), found.get("38")) != (party[2:10], "PL" + party):
        fail(f"{what} has three accounts: {found}")
    if set(found) - {"00", "10", "30", "31", "32", "33", "38"}:
        fail(f"{what} has the parts {sorted(found)}")
    return f"{head} {found['00']}", "".join(title), party


def slashed(text, what):
    """Parts between slashes, each after a word that names it."""
    found = re.fullmatch(r"(?:/EREF/FV\d{6}//CNTP/PL(\d{26})/EXAMPLP0/[^/]+/[^/]+/)?/REMI/USTD//([^/]+)/", text)
    if not found:
        fail(f"{what} is described as {text[:120]!r}")
    return None, found[2], found[1]


def plain(text, what):
    """Text with a few words before each part."""
    found = re.fullmatch(r"(\d{3} [A-Z ]+)(?:; (NA|Z) RACH\.: (\d{26}); (DLA|OD): [^;]+)?; TYT\.: (.+)", text)
    if not found or (found[2] == "NA") != (found[4] == "DLA"):
        fail(f"{what} is described as {text[:120]!r}")
    return found[1], found[5], found[3]


def letters_ok(lines, page, expected):
    """Polish letters stand in a file whose code page has them, and in no other."""
    foreign = any(ord(c) > 126 for line in lines for c in line)
    if foreign != expected:
        fail(f"code_page is {page} and the file {'has' if foreign else 'has no'} Polish letters")


def sizes_ok(sizes, each, pitfall):
    """Every statement holds as many transactions as ordered, but the first
    ones when they carry the pitfall, and the last."""
    taken = {"none": 0, "no-transactions": 1, "split-statement": 2, "overdrawn": 2}.get(pitfall, 1)
    if any(n != each for n in sizes[taken:-1]) or sizes[-1] < 1:
        fail(f"the statements hold {sizes[:20]} transactions and {each} were ordered")


def check_mt940(data, settings=None):
    """The statements of an account, one a day, whose balances run on."""
    settings = settings or {}
    page_name = settings.get("code_page", "ascii")
    lines = lines_of(data, {**settings, "encoding": page_name}, "crlf")
    read = Reader(settings)
    pitfall = settings.get("pitfall", "none")
    statements = statements_of(lines, settings.get("envelope", "none"))
    index, page, opening, account, sizes = 0, 1, None, None, []
    for fields in statements:
        before = read.number
        if pitfall == "missing-statement" and index == 1:
            # The day that is not there: its one transaction is counted and the
            # balance after it is nobody's to check.
            read.odd.append(pitfall)
            read.number, index, opening = read.number + 1, 2, None
            before = read.number
        goes_on, opening, own = read.statement(fields, index, page, opening)
        if account not in (None, own) and index % TEN_YEARS:
            fail(f"statement {index + 1} is of another account")
        account = own
        sizes.append(read.number - before)
        index, page = (index, page + 1) if goes_on else (index + 1, 1)
    only_the_pitfall(settings, read.odd)
    sizes_ok(sizes, read.each, pitfall)
    letters_ok(lines, page_name, page_name != "ascii" and read.parties > 0)
    ok(f"{len(statements)} statements, {read.number} transactions, the balances run on")
