"""Structural checks of ACH files, the ones Nacha keeps the rules of.

The reference reader adds up the totals. It does not say whether a file is
filled up to whole blocks, whether the numbers run without a hole or whether the
file is the one its settings ordered, so that is asked here, record by record
(docs/TEXT-FORMATS-2026-12-23.md section 2.3).
"""

import datetime
import re

from strictchecks.entries import only_the_pitfall
from strictchecks.verdict import fail, ok

WIDTH, BLOCK = 94, 10
ENDINGS = {"crlf": "\r\n", "lf": "\n", "none": ""}
CLASSES = {"mixed": "200", "credits": "220", "debits": "225"}
COMPANY = "1000000001"
OPENS = re.compile(rf"101 (?P<bank>80\d{{7}}){COMPANY}(?P<made>\d{{6}})0900A094101SAMPLE BANK {{12}}SAMPLE COMPANY {{17}}")
BATCH = re.compile(rf"5(?P<way>\d{{3}})SAMPLE COMPANY {{22}}{COMPANY}(?P<code>[A-Z]{{3}})(?P<about>[A-Z ]{{10}})(?P<day>\d{{6}})(?P=day) {{3}}1"
                   r"(?P<bank>\d{8})(?P<number>\d{7})")
PAYMENT = re.compile(r"6(?P<code>[23][27])(?P<to>80\d{6})(?P<check>\d)(?P<account>\d{9}) {8}(?P<amount>\d{10})ID(?P<id>\d{13})(?P<name>[A-Z ]{22})"
                     r"(?P<mark>S | {2})(?P<titled>[01])(?P<bank>\d{8})(?P<number>\d{7})")
TITLE = re.compile(r"705(?P<text>[ -~]{80})0001(?P<number>\d{7})")
SUMS = r"(?P<hash>\d{10})(?P<debit>\d{12})(?P<credit>\d{12})"
BATCH_END = re.compile(rf"8(?P<way>\d{{3}})(?P<records>\d{{6}}){SUMS}{COMPANY} {{25}}(?P<bank>\d{{8}})(?P<number>\d{{7}})")
FILE_END = re.compile(rf"9(?P<batches>\d{{6}})(?P<blocks>\d{{6}})(?P<records>\d{{8}}){SUMS} *")


def check_digit(eight):
    """The last digit of the number of a bank."""
    return -sum(int(d) * w for d, w in zip(eight, (3, 7, 1, 3, 7, 1, 3, 7))) % 10


class File:
    """What is known of a file while it is read."""

    def __init__(self, settings):
        self.settings = settings
        self.odd = []
        self.payments = self.batches = 0
        self.whole = dict.fromkeys(("records", "hash", "debit", "credit"), 0)
        self.batch = None
        self.sizes = []
        self.titled = False
        self.label = ""
        self.day = datetime.date.fromisoformat(settings.get("payment_date", "2027-01-04"))

    def ordered(self, name, fallback):
        """The value of a setting."""
        return self.settings.get(name, fallback)

    def opens(self, record):
        """The first record."""
        found = OPENS.fullmatch(record)
        if not found or found["made"] != f"{self.day - datetime.timedelta(1):%y%m%d}":
            fail(f"the file begins {record!r}")
        self.bank = found["bank"][:8]
        if int(found["bank"][8]) != check_digit(self.bank):
            fail(f"the bank {found['bank']} has a wrong check digit")

    def opens_batch(self, record):
        """The first record of a batch."""
        found = BATCH.fullmatch(record)
        self.batches += 1
        if self.batch is not None or not found or int(found["number"]) != self.batches:
            fail(f"batch {self.batches} begins {record!r}")
        said = (found["way"], found["code"].lower(), found["day"], found["bank"])
        want = (CLASSES[self.ordered("direction", "credits")], self.ordered("sec_code", "ppd"), f"{self.day:%y%m%d}", self.bank)
        if said != want or not found["about"].strip():
            fail(f"batch {self.batches} is {said} and {want} was ordered")
        self.batch = dict.fromkeys(self.whole, 0)
        self.batch["payments"] = 0

    def pays(self, record):
        """One payment."""
        found = PAYMENT.fullmatch(record)
        self.payments += 1
        n = self.payments
        if self.batch is None or not found or (int(found["number"]), int(found["id"]), found["bank"]) != (n, n, self.bank):
            fail(f"payment {n} is {record!r}")
        if int(found["check"]) != check_digit(found["to"]):
            self.odd.append("wrong-check-digit")
            if n > 1:
                fail(f"payment {n} goes to a bank with a wrong check digit")
        amount, way = int(found["amount"]), "credit" if found["code"][1] == "2" else "debit"
        if self.ordered("direction", "credits") not in ("mixed", way + "s"):
            fail(f"payment {n} is a {way}")
        if not 1_000 <= amount < 100_000:
            fail(f"payment {n} is of {amount}")
        if (found["mark"] == "S ") != (self.ordered("sec_code", "ppd") == "web"):
            fail(f"payment {n} has the mark {found['mark']!r}")
        self.batch[way] += amount
        self.batch["hash"] += int(found["to"])
        self.batch["records"] += 1
        self.batch["payments"] += 1
        self.titled = found["titled"] == "1"
        if not self.titled and self.ordered("addenda", "false") == "true":
            fail(f"payment {n} has no title and every one was ordered with a title")

    def titles(self, record):
        """The title after a payment that says it has one."""
        found = TITLE.fullmatch(record)
        if not self.titled or not found or int(found["number"]) != self.payments:
            fail(f"payment {self.payments} has the title {record!r}")
        self.titled = False
        self.batch["records"] += 1
        text = found["text"].rstrip()
        labels = len(self.label) == 80 * (self.payments - 1) and (self.payments > 1 or text.startswith("tfg - nacha - "))
        if re.fullmatch(r"INVOICE \d{6} [A-Z ]+", text):
            if self.ordered("addenda", "false") != "true":
                fail(f"payment {self.payments} has a title and none was ordered")
        elif labels:
            self.label += text
        else:
            fail(f"payment {self.payments} has the title {text!r}")

    def after_payment(self):
        """What has to be true once the records of a payment are behind."""
        if self.titled:
            fail(f"payment {self.payments} says it has a title and has none")

    def sums(self, found, own, what):
        """The four sums at the end of a batch or of the file."""
        for name in ("records", "hash", "debit", "credit"):
            said, want = int(found[name]), own[name] % (10**10 if name == "hash" else 10**12)
            if said == want + 1 and what == "the file" and name != "records":
                self.odd.append("wrong-hash" if name == "hash" else "wrong-total")
            elif said != want:
                fail(f"{what} states {name} {said} and has {want}")

    def closes_batch(self, record):
        """The last record of a batch."""
        found = BATCH_END.fullmatch(record)
        if self.batch is None or not found or found["way"] != CLASSES[self.ordered("direction", "credits")] or found["bank"] != self.bank:
            fail(f"batch {self.batches} ends {record!r}")
        if int(found["number"]) != self.batches:
            self.odd.append("wrong-batch-number")
            if self.batches > 1:
                fail(f"batch {self.batches} ends with the number {found['number']}")
        self.sums(found, self.batch, f"batch {self.batches}")
        for name in self.whole:
            self.whole[name] += self.batch[name]
        self.sizes.append(self.batch["payments"])
        self.batch = None

    def closes(self, record, blocks):
        """The last record of the file."""
        found = FILE_END.fullmatch(record)
        if self.batch is not None or not found or (int(found["batches"]), int(found["blocks"])) != (self.batches, blocks):
            fail(f"the file of {self.batches} batches and {blocks} blocks ends {record!r}")
        self.sums(found, self.whole, "the file")
        full = int(self.ordered("batch_entries", "100"))
        if not self.sizes or any(n != full for n in self.sizes[:-1]) or not 1 <= self.sizes[-1] <= full:
            fail(f"a batch holds {full} payments and the file has batches of {self.sizes[:20]}")


def file_end_width(text, at, odd):
    """How wide the last record of the file is: 55 when its empty end was cut off."""
    if text[at + 55:at + 56] not in ("\r", "\n", "", "9"):
        return WIDTH
    odd.append("trimmed-record")
    return 55


def records_of(text, eol, odd):
    """The records, how many of them fill the last block, and what is after."""
    records, at, filling = [], 0, 0
    while at < len(text) and text[at] not in "\r\n":
        wide = WIDTH
        if text[at] == "9" and not filling:
            wide = file_end_width(text, at, odd)
            filling = len(records) + 1
        record = text[at:at + wide]
        at += wide + len(eol)
        if len(record) != wide or text[at - len(eol):at] != eol:
            fail(f"record {len(records) + 1} is {record!r} and does not end with {eol!r}")
        records.append(record)
    if not filling or any(r != "9" * WIDTH for r in records[filling:]):
        fail(f"after the last record of the file there is {records[filling:][:3]!r}")
    return records[:filling], len(records) - filling, text[at:]


def blocked(records, filling, rest, eol, odd):
    """Whether the file is filled up to whole blocks, with only empty lines after."""
    whole = (records + filling) % BLOCK == 0
    if not whole:
        odd.append("no-block-padding")
    if not re.fullmatch(r"(?:\r\n)*\n?" if eol == "\r\n" else r"\n*", rest):
        fail(f"after the last block there is {rest[:80]!r}")
    if filling > 6 or len(rest) >= (WIDTH + len(eol)) * (BLOCK if whole else 6) or filling and not whole:
        fail(f"{filling} records fill the last block and {len(rest)} B of empty lines follow")


def check_nacha(data, settings=None):
    """An ACH file."""
    settings = settings or {}
    file = File(settings)
    eol = ENDINGS[file.ordered("line_ending", "crlf")]
    try:
        text = data.decode("ascii")
    except UnicodeDecodeError as exc:
        fail(f"not plain ASCII: {exc}")
    records, filling, rest = records_of(text, eol, file.odd)
    blocked(len(records), filling, rest, eol, file.odd)
    file.opens(records[0])
    for record in records[1:-1]:
        if record[0] == "7":
            file.titles(record)
            continue
        if file.payments:
            file.after_payment()
        {"5": file.opens_batch, "6": file.pays, "8": file.closes_batch}.get(record[0], fail)(record)
    file.closes(records[-1], -(-len(records) // BLOCK))
    only_the_pitfall(settings, file.odd)
    ok(f"{file.payments} payments in {file.batches} batches")
