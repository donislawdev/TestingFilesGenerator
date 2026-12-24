"""Structural checks of Apache Parquet files.

Readers answer from what the end of the file says without comparing it with the
pages: four of them take a table with wrong statistics or a wrong number of rows
(docs/TEXT-FORMATS-2026-12-23.md section 2.4). So the whole file is decoded here
from the specification alone, every page of it, and compared with what its end
says and with what its settings ordered.
"""

import datetime
import re
import struct
import zlib

from strictchecks.verdict import fail, ok

MAGIC = b"PAR1"
COLUMNS = ["id", "name", "city", "active", "amount", "score", "joined", "created", "note"]
PHYSICAL = {"id": 2, "ID": 2, "name": 6, "city": 6, "active": 0, "amount": 1, "score": 5, "joined": 1, "created": 2, "note": 6}
WIDTHS = {1: ("i", 4), 2: ("q", 8), 5: ("d", 8)}
CODECS = {"none": 0, "snappy": 1, "gzip": 2, "zstd": 6}
UNITS = {"millis": (1, 9, 1_000), "micros": (2, 10, 1_000_000), "nanos": (3, None, 1_000_000_000)}
OPTIONAL = ("city", "score")
PAGE_ROWS = 8192
FIRST = int(datetime.datetime(2026, 1, 1, tzinfo=datetime.timezone.utc).timestamp()) * 1000
# A title, the number of the note, and the words that fill the last one.
NOTE = re.compile(r"[^\d]+ \d{6}( [a-z ]*)?")
TWINS = {"duplicate-column": "id", "letter-case": "ID"}


class Thrift:
    """A reader of the compact protocol. A struct is a dict by field number."""

    def __init__(self, data, at):
        self.data, self.at = data, at

    def byte(self):
        """The next byte."""
        self.at += 1
        return self.data[self.at - 1]

    def unsigned(self):
        """A whole number of seven bits a byte."""
        out = shift = 0
        while True:
            b = self.byte()
            out |= (b & 127) << shift
            shift += 7
            if b < 128:
                return out

    def signed(self):
        """The same with the sign in the lowest bit."""
        n = self.unsigned()
        return n >> 1 ^ -(n & 1)

    def binary(self):
        """Bytes with their length in front."""
        n = self.unsigned()
        self.at += n
        return self.data[self.at - n:self.at]

    def value(self, kind):
        """A value of this kind."""
        if kind in (1, 2):
            return kind == 1
        read = {4: self.signed, 5: self.signed, 6: self.signed, 8: self.binary, 9: self.items, 12: self.fields}.get(kind)
        if read is None:
            fail(f"a value of kind {kind} at {self.at}")
        return read()

    def items(self):
        """A list."""
        head = self.byte()
        n = head >> 4 if head >> 4 < 15 else self.unsigned()
        return [self.value(head & 15) for _ in range(n)]

    def fields(self):
        """A struct."""
        out, number = {}, 0
        while head := self.byte():
            if not head >> 4:
                fail(f"a field further than fifteen at {self.at}")
            number += head >> 4
            out[number] = self.value(head & 15)
        return out


def unsnappy(data):
    """Literals of snappy, which are all these files have."""
    size = Thrift(data, 0)
    want, at, out = size.unsigned(), size.at, bytearray()
    while at < len(data):
        if data[at] != 61 << 2:
            fail(f"a block of snappy begins {data[at]:#x}")
        n = int.from_bytes(data[at + 1:at + 3], "little") + 1
        out += data[at + 3:at + 3 + n]
        at += 3 + n
    if len(out) != want or at != len(data):
        fail(f"a page of snappy states {want} B and holds {len(out)}")
    return bytes(out)


def unzstd(data):
    """A frame of zstd whose blocks are the bytes as they are."""
    if data[:5] != b"\x28\xb5\x2f\xfd\xa0":
        fail(f"a frame of zstd begins {data[:5]!r}")
    want, at, out, last = int.from_bytes(data[5:9], "little"), 9, bytearray(), 0
    while not last:
        if at + 3 > len(data):
            fail(f"a frame of zstd of {len(data)} B ends before its last block")
        head = int.from_bytes(data[at:at + 3], "little")
        last, kind, n = head & 1, head >> 1 & 3, head >> 3
        if kind or n > 128 << 10:
            fail(f"a block of zstd has the head {head:#x}")
        out += data[at + 3:at + 3 + n]
        at += 3 + n
    if len(out) != want or at != len(data):
        fail(f"a frame of zstd states {want} B and holds {len(out)}")
    return bytes(out)


def ungzip(data):
    """One member of gzip and nothing after it."""
    d = zlib.decompressobj(31)
    out = d.decompress(data)
    if not d.eof or d.unused_data:
        fail("a page of gzip does not end where it should")
    return out


UNPACK = {0: bytes, 1: unsnappy, 2: ungzip, 6: unzstd}


def bits(data, width, n):
    """n numbers packed from the lowest bit up, and zeros after them."""
    whole = int.from_bytes(data, "little")
    if whole >> width * n:
        fail("the bits after the last value are not zero")
    return [whole >> width * i & (1 << width) - 1 for i in range(n)]


def run(data, width, n):
    """One run of the mix of repeated and packed values, which is the whole."""
    head = Thrift(data, 0)
    count = head.unsigned()
    if count & 1:
        groups, body = count >> 1, data[head.at:]
        if groups != (n + 7) // 8 or len(body) != groups * width:
            fail(f"{n} values are packed in {groups} groups and {len(body)} B")
        return bits(body, width, n)
    if count >> 1 != n or len(data) != head.at + 1:
        fail(f"{n} values are a run of {count >> 1}")
    return [data[-1]] * n


def texts(data):
    """Values of bytes, each with its length in front."""
    out, at = [], 0
    while at < len(data):
        n = int.from_bytes(data[at:at + 4], "little")
        out.append(data[at + 4:at + 4 + n])
        at += 4 + n
    if at != len(data):
        fail("a text ends after its page")
    return out


def plain(data, physical, n):
    """Values written one after another."""
    if physical == 0:
        if len(data) != (n + 7) // 8:
            fail(f"{n} flags take {len(data)} B")
        return bits(data, 1, n)
    if physical == 6:
        return texts(data)
    if physical == 3:
        return [(b - 2_440_588) * 86_400_000 + a // 1_000_000 for a, b in struct.iter_unpack("<qi", data)]
    code, width = WIDTHS[physical]
    if len(data) != n * width:
        fail(f"{n} values of {width} B take {len(data)} B")
    return list(struct.unpack(f"<{n}{code}", data))


class Chunk:
    """One column of one group, read page by page."""

    def __init__(self, data, meta, name, physical):
        self.data, self.meta, self.name, self.physical = data, meta, name, physical
        self.at = self.start = meta.get(11, meta[9])
        self.raw = 0
        self.values, self.words = [], None

    def page(self):
        """The header of the next page and its bytes."""
        head = Thrift(self.data, self.at)
        header = head.fields()
        body = self.data[head.at:head.at + header[3]]
        body = UNPACK[self.meta[4]](body)
        if len(body) != header[2]:
            fail(f"a page of {self.name} states {header[2]} B and holds {len(body)}")
        self.raw += head.at - self.at + len(body)
        self.at = head.at + header[3]
        return header, body

    def dictionary(self):
        """The page of values the others point at."""
        header, body = self.page()
        self.words = texts(body)
        if header[1] != 2 or header[7] != {1: len(self.words), 2: 0} or len(set(self.words)) != len(self.words):
            fail(f"the dictionary of {self.name} is {header} with {self.words}")
        if self.at != self.meta[9]:
            fail(f"the first page of {self.name} is at {self.at} and the end of the file says {self.meta[9]}")

    def rows(self, left):
        """One page of rows, with None where there is no value."""
        header, body = self.page()
        n = min(left, PAGE_ROWS)
        want = {1: n, 2: 8 if self.words else 0, 3: 3, 4: 3}
        if header[1] != 0 or header[5] != want:
            fail(f"a page of {self.name} is {header} and {want} was expected")
        there = [1] * n
        if self.name in OPTIONAL:
            size = int.from_bytes(body[:4], "little")
            there, body = run(body[4:4 + size], 1, n), body[4 + size:]
        some = sum(there)
        if self.words:
            if body[0] != 3 or not some and len(body) > 1:
                fail(f"a page of {self.name} points with {body[0]} bits")
            values = [self.words[i] for i in run(body[1:], 3, some)] if some else []
        else:
            values = plain(body, self.physical, some)
        if len(values) != some:
            fail(f"a page of {self.name} has {len(values)} values for {some} rows")
        values = iter(values)
        self.values += [next(values) if t else None for t in there]
        return n

    def read(self, rows):
        """The whole column."""
        if 11 in self.meta:
            self.dictionary()
        while rows:
            rows -= self.rows(rows)
        if (self.raw, self.at - self.start) != (self.meta[6], self.meta[7]):
            fail(f"{self.name} takes {self.raw} and {self.at - self.start} B and the end of the file says {self.meta[6]} and {self.meta[7]}")
        return self.values


class Table:
    """The end of a file, and the columns it describes."""

    def __init__(self, data, settings):
        self.data, self.settings, self.odd = data, settings, []
        if data[:4] != MAGIC or data[-4:] != MAGIC:
            fail("the file does not begin and end with PAR1")
        length = int.from_bytes(data[-8:-4], "little")
        self.end = len(data) - 8 - length
        reader = Thrift(data, self.end)
        self.foot = reader.fields()
        if reader.at != len(data) - 8:
            fail(f"the end of the file is {length} B and {reader.at - self.end} B of it are read")
        self.names = [e[4].decode() for e in self.foot[2][1:]]
        self.text = any(6 in e for e in self.foot[2][1:] if e[1] == 6)

    def ordered(self, name, fallback):
        """The value of a setting."""
        return self.settings.get(name, fallback)

    def described(self):
        """The columns, what they stand for, and who wrote the file."""
        extra = [t for t in self.names if self.names.count(t) > 1 or t == "ID"]
        want = list(COLUMNS)
        if extra:
            self.odd += [p for p, t in TWINS.items() if t == extra[-1]]
            want.insert(1, extra[-1])
        if self.names != want or self.foot[2][0] != {4: b"schema", 5: len(want)} or self.foot[1] != 2:
            fail(f"the columns are {self.names} after {self.foot[2][0]}")
        for e in self.foot[2][1:]:
            name = e[4].decode()
            want = {1: PHYSICAL[name], 3: int(name in OPTIONAL), 4: e[4], **self.meaning(name)}
            if e != want:
                fail(f"the column {name} is {e} and {want} was expected")
        if not self.text:
            self.odd.append("text-as-bytes")
        if self.foot[6] != b"Testing Files Generator version 1" or self.foot[7] != [{1: {}}] * len(self.names):
            fail(f"the file was written by {self.foot[6]!r} with the orders {self.foot[7]}")

    def meaning(self, name):
        """What the values of a column stand for."""
        if PHYSICAL[name] == 6:
            return {6: 0, 10: {1: {}}} if self.text else {}
        if name == "amount":
            return {6: 5, 7: 2, 8: 9, 10: {5: {1: 2, 2: 9}}}
        if name == "joined":
            return {6: 6, 10: {6: {}}}
        if name != "created":
            return {}
        kind = self.ordered("timestamp_type", "micros")
        if kind == "int96":
            return {1: 3}
        unit, older, _ = UNITS[kind]
        return {**({6: older} if older else {}), 10: {8: {1: True, 2: {unit: {}}}}}

    def group(self, number, group, first, at):
        """One group: its columns, one after another from this byte."""
        rows = group[3]
        columns = {}
        raw = 0
        start = at
        for name, element, c in zip(self.names, self.foot[2][1:], group[1], strict=True):
            meta = c[3]
            words = self.ordered("dictionary", "true") == "true" and name in ("name", "city")
            want = {1: element[1], 2: [0, 3, 8] if words else [0, 3], 3: [element[4]], 4: CODECS[self.ordered("compression", "snappy")], 5: rows}
            if {k: meta.get(k) for k in want} != want or c.get(2) != 0 or (11 in meta) != words or meta.get(11, meta[9]) != at:
                fail(f"{name} of group {number} at {at} is {c}")
            if 12 in meta or name == "id":
                self.statistics(number, meta.get(12), first, rows)
            chunk = Chunk(self.data, meta, name, element[1])
            columns.setdefault(name, chunk.read(rows))
            at, raw = chunk.at, raw + chunk.raw
        if group != {1: group[1], 2: raw, 3: rows, 5: start, 6: at - start, 7: number}:
            fail(f"group {number} of {raw} raw bytes from {start} to {at} says {[v for k, v in group.items() if k > 1]}")
        return columns, at

    def statistics(self, number, said, first, rows):
        """The least and the most number of a group."""
        want = {3: 0, 5: struct.pack("<q", first + rows), 6: struct.pack("<q", first + 1)}
        if said == {3: 0, 5: bytes(8), 6: bytes(8)} and number == 0:
            self.odd.append("wrong-statistics")
        elif said != want:
            fail(f"the statistics of group {number} are {said}")

    def label(self):
        """The label, which is a comment in the end of the file."""
        said = self.foot.get(5)
        if said is not None and (len(said) != 1 or said[0].get(1) != b"comment" or not said[0][2].startswith(b"tfg - parquet - ")):
            fail(f"the end of the file has the comment {said}")


def rows_agree(table, first, columns):
    """What every row of a group has to hold."""
    rows = len(columns["id"])
    if columns["id"] != list(range(first + 1, first + rows + 1)) or columns.get("ID", columns["id"]) != columns["id"]:
        fail(f"the numbers after {first} are {columns['id'][:5]}")
    created = [FIRST + (first + i) % (1 << 33) * 250 for i in range(rows)]
    kind = table.ordered("timestamp_type", "micros")
    if kind != "int96":
        created = [ms * UNITS[kind][2] // 1000 for ms in created]
    if columns["created"] != created:
        fail(f"the times after row {first} are {columns['created'][:3]}")
    if any(not 100 <= v < 10_000_000 for v in columns["amount"]):
        fail("an amount is out of its range")
    if any(v is not None and not 0 <= v <= 100 for v in columns["score"]):
        fail("a score is out of its range")
    days = columns["joined"]
    if first == 0 and days[0] == 2_932_896:
        table.odd.append("far-date")
        days = days[1:]
    if any(not 16_801 <= d < 16_801 + 3650 for d in days):
        fail("somebody joined out of the ten years from 2016")


def texts_agree(table, columns, last):
    """The texts are in the letters ordered, and only the last note is longer."""
    notes = columns["note"]
    if notes[0][:2] == b"\xc3(":
        table.odd.append("invalid-utf8")
        notes = [b"Xx" + notes[0][2:], *notes[1:]]
    for at, note in enumerate(notes, 1):
        found = NOTE.fullmatch(note.decode("utf-8"))
        if not found or found[1] is not None and not (last and at == len(notes)):
            fail(f"note {at} of a group of {len(notes)} is {note!r}")
    foreign = any(not v.isascii() for v in [*columns["name"], *filter(None, columns["city"])])
    if foreign != (table.ordered("letters", "ascii") == "international"):
        fail(f"letters is {table.ordered('letters', 'ascii')} and the names are {columns['name'][:3]}")


def nulls_agree(table, first, columns):
    """One row in four has no value where that was ordered. A group that ends inside
    eight rows has as many of the two as the rows it lacks leave, and the first row
    of the file has every value."""
    kind = table.ordered("nulls", "some")
    for name in OPTIONAL:
        values = columns[name]
        if kind == "some" and first == 0 and values[0] is None:
            fail(f"the first row of the file has no {name}")
        for at in range(0, len(values), 8):
            rows = values[at:at + 8]
            least, most = {"none": (0, 0), "some": (max(0, len(rows) - 6), 2), "all": (len(rows), len(rows))}[kind]
            if not least <= rows.count(None) <= most:
                fail(f"nulls is {kind} and {name} has {rows.count(None)} rows of {len(rows)} without a value after row {first + at}")


def check_parquet(data, settings=None):
    """A table in Parquet."""
    table = Table(data, settings or {})
    table.described()
    table.label()
    first, full, groups = 0, int(table.ordered("group_rows", "10000")), table.foot[4]
    # A table laid out for a cut has padding between the mark and the first page,
    # so where the pages begin is read from the end of the file.
    at = groups[0][5] if groups else 0
    if at < len(MAGIC):
        fail(f"the first of {len(groups)} groups begins at {at}")
    for number, group in enumerate(groups):
        last = number == len(groups) - 1
        if group[3] != full and not (last and 0 < group[3] < full):
            fail(f"group {number} has {group[3]} rows and a full one has {full}")
        columns, at = table.group(number, group, first, at)
        rows_agree(table, first, columns)
        nulls_agree(table, first, columns)
        texts_agree(table, columns, last)
        first += group[3]
    if table.foot[3] == first + 1:
        table.odd.append("wrong-row-count")
    elif table.foot[3] != first:
        fail(f"the file states {table.foot[3]} rows and has {first}")
    if data[at:table.end].strip(b"\0") or table.end - at > 24:
        fail(f"between the last page and the end of the file there are {table.end - at} B")
    pitfall = table.ordered("pitfall", "none")
    if table.odd != ([] if pitfall == "none" else [pitfall]):
        fail(f"the pitfall is {pitfall} and the file has {table.odd}")
    ok(f"{first} rows in {len(groups)} groups")
