"""The map of a file, read back from its structure.

A generator marks the map of the file it writes - which bytes are structure,
content, padding and the end (internal/format/layout.go). This reads the same
map out of the finished file, from the format's own rules, so the guard
TestEveryFormatsMapIsTheOneItsStructureReadsBack can hold one against the
other. The same bargain as strict.py: a second implementation, in another
language, written to the specification rather than to what the generator
meant. Its own walkers rather than strict.py's, which end the process on the
first refusal - right for a verdict, and fatal to a batch of maps.

Coarse on purpose. Every role is one or a few regions, never one per record:
an archive's entries are content with their local headers, a picture's chunks
are content with their checksums. A damage aims at a role, and a role is all
the map has to answer.

Usage: python layout.py --batch
Reads one JSON request per line, {"format": ..., "path": ...}, and writes one
JSON answer per line in the order asked, {"path": ..., "regions": [[role, at,
length], ...]} or {"path": ..., "error": ...}.
"""

import json
import re
import struct
import sys
import zlib

from strictchecks.dicom import FRONT_OWNER, PIXELS, SYNTAXES, UNKNOWN, Attributes
from strictchecks.parquet import Thrift
from strictchecks.verdict import Verdict

STRUCTURE, CONTENT, PADDING, END = "structure", "content", "padding", "end"


class NoMap(Exception):
    """The file does not have the shape its map is read from."""


def merged(regions):
    """Neighbouring regions of one role as one, and empty ones dropped."""
    out = []
    for role, at, length in regions:
        if length == 0:
            continue
        if out and out[-1][0] == role and out[-1][1] + out[-1][2] == at:
            out[-1][2] += length
        else:
            out.append([role, at, length])
    return out


def layout_text(data):
    """A text is its words. The label, the records and the padding note of
    the last record are all words a reader hands back."""
    return [[CONTENT, 0, len(data)]]


def layout_nacha(data):
    """Records of ninety four characters, and the empty lines after the last
    one. A file written as one line has no line end after a record."""
    end = len(data.rstrip(b"\r\n"))
    if data[94:96] == b"\r\n":
        end += 2
    elif data[94:95] == b"\n":
        end += 1
    # A file that is to be cut stops inside a record, with no line end after it.
    end = min(end, len(data))
    return [[CONTENT, 0, end], [PADDING, end, len(data) - end]]


def layout_parquet(data):
    """The mark, the pages, and the end of the file, whose length stands before
    the last mark. Every group says where it begins and how long it is, so the
    pages begin where the first does and end where the last one does."""
    if data[:4] != b"PAR1" or data[-4:] != b"PAR1":
        raise NoMap("no PAR1 at both ends")
    foot = len(data) - 8 - int.from_bytes(data[-8:-4], "little")
    groups = Thrift(data, foot).fields()[4]
    start, pages = groups[0][5], groups[-1][5] + groups[-1][6]
    return [[STRUCTURE, 0, 4], [PADDING, 4, start - 4], [CONTENT, start, pages - start], [PADDING, pages, foot - pages], [END, foot, len(data) - foot]]


def layout_dicom(data, settings):
    """Everything in front of the pixels - the empty list of offsets of
    compressed ones with it - the pixels, and the attribute that is padding. A
    file laid out for a cut has padding right in front of the pixels as well.

    How the file is written is taken from the settings: a pitfall states
    another way than the one it uses, and another leaves out the letters DICM."""
    opens = 0 if settings.get("pitfall") == "no-preamble" else 132
    if opens and data[128:132] != b"DICM":
        raise NoMap("no DICM at byte 128")
    end = opens + 12 + Attributes(data, opens + 8, "<", True).number("I")
    _, order, explicit, _ = SYNTAXES[settings.get("transfer_syntax", "explicit-little")]
    rest, here, front = Attributes(data, end, order, explicit), end, None
    tag, _, length = rest.header()
    while tag != PIXELS:
        if tag == FRONT_OWNER:
            front = here
        rest.value(tag, length)
        here = rest.at
        tag, _, length = rest.header()
    front, start = here if front is None else front, rest.at
    if length == UNKNOWN:
        start += 8
        rest.frames()
    else:
        rest.value(tag, length)
    return [[STRUCTURE, 0, front], [PADDING, front, here - front], [STRUCTURE, here, start - here],
            [CONTENT, start, rest.at - start], [PADDING, rest.at, len(data) - rest.at]]


PNG_ROLES = {b"IHDR": STRUCTURE, b"IDAT": CONTENT, b"tfGp": PADDING, b"IEND": END}


def layout_png(data):
    if data[:8] != b"\x89PNG\r\n\x1a\n":
        raise NoMap("no PNG signature")
    out, pos = [[STRUCTURE, 0, 8]], 8
    while pos < len(data):
        if pos + 8 > len(data):
            raise NoMap(f"a chunk header runs past the end at {pos}")
        length = struct.unpack(">I", data[pos:pos + 4])[0]
        kind = data[pos + 4:pos + 8]
        if pos + 12 + length > len(data):
            raise NoMap(f"chunk {kind!r} at {pos} declares {length} B and runs past the end")
        out.append([PNG_ROLES.get(kind, STRUCTURE), pos, 12 + length])
        pos += 12 + length
    return out


RIFF_ROLES = {b"data": CONTENT, b"JUNK": PADDING}


def riff_chunks(data, start, roles):
    """The chunks of a RIFF list from start, each as a region, an alignment
    byte after an odd length counted to its chunk unless it is the last one
    (the walk strict.check_wav makes)."""
    out, pos = [], start
    while pos + 8 <= len(data):
        kind = data[pos:pos + 4]
        length = struct.unpack("<I", data[pos + 4:pos + 8])[0]
        end = pos + 8 + length
        if length % 2 and end < len(data):
            end += 1
        out.append([roles.get(kind, STRUCTURE), pos, end - pos])
        pos = end
    if pos != len(data):
        raise NoMap(f"the chunks end at {pos} and the file is {len(data)} B")
    return out


def layout_wav(data):
    if data[:4] != b"RIFF" or data[8:12] != b"WAVE":
        raise NoMap("no RIFF WAVE header")
    return [[STRUCTURE, 0, 12]] + riff_chunks(data, 12, RIFF_ROLES)


def layout_webp(data):
    """The container's header and a VP8X chunk, the picture's chunk, any other
    chunk as padding, and whatever lies past the length the container declares
    as padding."""
    if data[:4] != b"RIFF" or data[8:12] != b"WEBP":
        raise NoMap("no RIFF WEBP header")
    declared = 8 + struct.unpack("<I", data[4:8])[0]
    if declared > len(data):
        raise NoMap(f"the container declares {declared} B and the file is {len(data)} B")
    roles = {b"VP8L": CONTENT, b"VP8 ": CONTENT, b"VP8X": STRUCTURE}
    out = [[STRUCTURE, 0, 12]]
    out += [[roles.get(data[at:at + 4], PADDING), at, n] for _, at, n in riff_chunks(data[:declared], 12, roles)]
    out.append([PADDING, declared, len(data) - declared])
    return out


def iso_boxes(data, roles):
    """The top level boxes of an ISO base media file, each by the role its name
    has in roles, structure when it has none."""
    out, pos = [], 0
    while pos + 8 <= len(data):
        size = struct.unpack(">I", data[pos:pos + 4])[0]
        kind = data[pos + 4:pos + 8]
        if size == 1:
            size = struct.unpack(">Q", data[pos + 8:pos + 16])[0]
        elif size == 0:
            size = len(data) - pos
        if size < 8 or pos + size > len(data):
            raise NoMap(f"box {kind!r} at {pos} declares {size} B")
        out.append([roles.get(kind, STRUCTURE), pos, size])
        pos += size
    if pos != len(data):
        raise NoMap(f"the boxes end at {pos} and the file is {len(data)} B")
    return out


def layout_avif(data):
    return iso_boxes(data, {b"mdat": CONTENT, b"free": PADDING, b"skip": PADDING})


def layout_jxl(data):
    return iso_boxes(data, {b"jxlc": CONTENT, b"jxlp": CONTENT, b"free": PADDING, b"skip": PADDING})


def ebml_id(data, at):
    """An element ID at at, with its marker bits kept, and its length."""
    first = data[at]
    width = 1
    while width <= 4 and not first & (0x80 >> (width - 1)):
        width += 1
    if width > 4:
        raise NoMap(f"no element ID at {at}")
    return int.from_bytes(data[at:at + width], "big"), width


def ebml_size(data, at):
    """An element's data size at at, and the length of the field."""
    first = data[at]
    width = 1
    while width <= 8 and not first & (0x80 >> (width - 1)):
        width += 1
    if width > 8:
        raise NoMap(f"no size at {at}")
    value = first & (0xFF >> width)
    for b in data[at + 1:at + width]:
        value = value << 8 | b
    return value, width


WEBM_ROLES = {0x1F43B675: CONTENT, 0xEC: PADDING, 0x1C53BB6B: END}


def layout_webm(data):
    """The EBML header and the segment's headers, the seek head, the info and
    the tracks as structure, the clusters as content, a Void as padding and the
    Cues as the end."""
    out, pos = [], 0
    while pos < len(data):
        ident, w = ebml_id(data, pos)
        size, s = ebml_size(data, pos + w)
        if ident != 0x18538067:
            out.append([STRUCTURE, pos, w + s + size])
            pos += w + s + size
            continue
        out.append([STRUCTURE, pos, w + s])
        inner, stop = pos + w + s, pos + w + s + size
        while inner < stop:
            child, cw = ebml_id(data, inner)
            csize, cs = ebml_size(data, inner + cw)
            out.append([WEBM_ROLES.get(child, STRUCTURE), inner, cw + cs + csize])
            inner += cw + cs + csize
        pos = stop
    if pos != len(data):
        raise NoMap(f"the elements end at {pos} and the file is {len(data)} B")
    return out


def layout_mp4(data):
    return iso_boxes(data, {b"mdat": CONTENT, b"free": PADDING, b"skip": PADDING})


def layout_pdf(data):
    """The header lines, any comment between them and the first object as
    padding, the objects up to the cross reference table startxref points at,
    the table with the trailer, any comment after the trailer as padding, and
    startxref with the closing marker - the end in two parts.

    The header is the %PDF- line and the comment of bytes above 127 that marks
    the file as binary (ISO 32000-1 section 7.5.2). A comment line after them
    is padding only when it is ASCII, so the binary line is never read as it."""
    if not data.startswith(b"%PDF-"):
        raise NoMap("no PDF header")
    head = data.index(b"\n") + 1
    line = data[head:data.index(b"\n", head) + 1]
    if line.startswith(b"%") and any(b > 127 for b in line):
        head += len(line)
    first = re.search(rb"\d+ 0 obj\n", data)
    sx = data.rfind(b"startxref\n")
    if first is None or sx < 0:
        raise NoMap("no object or no startxref")
    front = data[head:first.start()]
    if front and not re.fullmatch(rb"(%[\x20-\x7e]*\n)+", front):
        raise NoMap(f"between the header and the first object at {first.start()} stands something other than comments")
    xref = int(data[sx + 10:data.index(b"\n", sx + 10)])
    trailer = data.find(b"trailer\n", xref)
    if data[xref:xref + 5] != b"xref\n" or trailer < 0:
        raise NoMap(f"startxref points at {xref}, where no cross reference table starts")
    closed = data.index(b">>\n", trailer) + 3
    return [[STRUCTURE, 0, head], [PADDING, head, first.start() - head],
            [CONTENT, first.start(), xref - first.start()],
            [END, xref, closed - xref], [PADDING, closed, sx - closed], [END, sx, len(data) - sx]]


ZIP_FILLERS = (b"tfg-padding.bin", b"tfg/padding.bin", b"tfg-padding-end.bin", b"tfg/padding-end.bin")


def zip_end(data):
    """Where the end of central directory record starts, found from the end."""
    for at in range(len(data) - 22, -1, -1):
        if data[at:at + 4] == b"PK\x05\x06" and at + 22 + struct.unpack("<H", data[at + 20:at + 22])[0] == len(data):
            return at
    raise NoMap("no end of central directory record")


def zip_directory(data, eocd):
    """How many entries the archive has and where their directory starts."""
    count, _, directory = struct.unpack("<HII", data[eocd + 10:eocd + 20])
    if directory != 0xFFFFFFFF and count != 0xFFFF:
        return count, directory
    locator = eocd - 20
    if data[locator:locator + 4] != b"PK\x06\x07":
        raise NoMap("a ZIP64 directory with no locator")
    record = struct.unpack("<Q", data[locator + 8:locator + 16])[0]
    count, _, directory = struct.unpack("<QQQ", data[record + 32:record + 56])
    return count, directory


def zip64_offset(sizes, field):
    """The offset a ZIP64 extra field gives. It holds the sizes it replaces
    first, then the offset."""
    skip = 8 * sum(1 for s in sizes if s == 0xFFFFFFFF)
    i, offset = 0, 0xFFFFFFFF
    while i + 4 <= len(field):
        kind, length = struct.unpack("<HH", field[i:i + 4])
        if kind == 1:
            offset = struct.unpack("<Q", field[i + 4 + skip:i + 12 + skip])[0]
        i += 4 + length
    return offset


def zip_entries(data):
    """The end of central directory record, where the directory starts, and
    each entry the directory lists as (local header offset, name)."""
    eocd = zip_end(data)
    count, directory = zip_directory(data, eocd)
    entries, pos = [], directory
    for _ in range(count):
        if data[pos:pos + 4] != b"PK\x01\x02":
            raise NoMap(f"no central directory entry at {pos}")
        n, extra, note = struct.unpack("<HHH", data[pos + 28:pos + 34])
        offset = struct.unpack("<I", data[pos + 42:pos + 46])[0]
        name = data[pos + 46:pos + 46 + n]
        if offset == 0xFFFFFFFF:
            offset = zip64_offset(struct.unpack("<II", data[pos + 20:pos + 28]), data[pos + 46 + n:pos + 46 + n + extra])
        entries.append((offset, name))
        pos += 46 + n + extra + note
    return eocd, directory, sorted(entries)


def layout_zip(data):
    """The entries of directories before the first file as structure, the
    files' entries as content, the filler entry as padding, the central
    directory with its end record as the end, and the archive comment as
    padding. Read from the central directory, not from the order of writing."""
    eocd, directory, entries = zip_entries(data)
    out = []
    files_seen = False
    for i, (offset, name) in enumerate(entries):
        end = entries[i + 1][0] if i + 1 < len(entries) else directory
        if name in ZIP_FILLERS:
            role = PADDING
        elif name.endswith(b"/") and not files_seen:
            role = STRUCTURE
        else:
            role, files_seen = CONTENT, True
        out.append([role, offset, end - offset])
    if entries and entries[0][0] != 0:
        raise NoMap(f"the first entry starts at {entries[0][0]}")
    out.append([END, directory, eocd + 22 - directory])
    out.append([PADDING, eocd + 22, len(data) - eocd - 22])
    return out


def gzip_header_length(data):
    """The fixed part of a gzip header, the extra field, and everything the
    flags add after it, as regions, and where the stream starts."""
    if data[:3] != b"\x1f\x8b\x08":
        raise NoMap("no gzip header")
    flags, pos = data[3], 10
    out = [[STRUCTURE, 0, 10]]
    if flags & 4:
        xlen = struct.unpack("<H", data[10:12])[0]
        out.append([PADDING, 10, 2 + xlen])
        pos = 12 + xlen
    start = pos
    for flag in (8, 16):
        if flags & flag:
            pos = data.index(b"\x00", pos) + 1
    if flags & 2:
        pos += 2
    out.append([STRUCTURE, start, pos - start])
    return out, pos


# DEFLATE's lengths and distances (RFC 1951 section 3.2.5): the base of each
# length code from 257 and how many extra bits it reads, how many each distance
# code reads, and the order the lengths of the code length code come in.
LENGTH_BASE = (3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 17, 19, 23, 27, 31, 35, 43, 51, 59, 67, 83, 99, 115,
               131, 163, 195, 227, 258)
LENGTH_EXTRA = (0,) * 8 + (1,) * 4 + (2,) * 4 + (3,) * 4 + (4,) * 4 + (5,) * 4 + (0,)
DISTANCE_EXTRA = (0, 0, 0, 0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9, 9, 10, 10, 11, 11, 12, 12, 13, 13)
CODE_LENGTH_ORDER = (16, 17, 18, 0, 8, 7, 9, 6, 10, 5, 11, 4, 12, 3, 13, 2, 14, 1, 15)


class Bits:
    """A deflate stream read bit by bit, the least significant bit of each
    byte first (RFC 1951 section 3.1.1)."""

    def __init__(self, data, pos):
        self.data, self.at = data, pos * 8

    def peek(self, n):
        """The next n bits, as zeros past the end of the data, so a short code
        at the very end still decodes."""
        i = self.at >> 3
        return (int.from_bytes(self.data[i:i + 4], "little") >> (self.at & 7)) & ((1 << n) - 1)

    def skip(self, n):
        """Moves past n bits, and stops a stream that runs off the end of the
        data: there peek reads zeros, and a code of zeros for a byte would
        otherwise decode for ever."""
        self.at += n
        if self.at > len(self.data) * 8:
            raise NoMap(f"the deflate stream runs off the end of the file at bit {self.at - n}")

    def take(self, n):
        value = self.peek(n)
        self.skip(n)
        return value


def huffman(lengths):
    """The decoding table of the canonical Huffman code these lengths give
    (RFC 1951 section 3.2.2): for every value of the next maxbits bits, the
    symbol they open with and its length, or None for a value no code opens."""
    maxbits = max(lengths, default=0)
    table = [(None, 0)] * (1 << maxbits)
    count = [0] * (maxbits + 2)
    for n in lengths:
        count[n] += 1
    count[0] = 0
    code, first = 0, [0] * (maxbits + 1)
    for bits in range(1, maxbits + 1):
        code = (code + count[bits - 1]) << 1
        first[bits] = code
    for symbol, n in enumerate(lengths):
        if n:
            reversed_code = int(format(first[n], f"0{n}b")[::-1], 2)
            first[n] += 1
            for value in range(reversed_code, 1 << maxbits, 1 << n):
                table[value] = (symbol, n)
    return table, maxbits


def decode(bits, code):
    table, maxbits = code
    symbol, n = table[bits.peek(maxbits)]
    if symbol is None:
        raise NoMap(f"no Huffman code opens the bits at {bits.at}")
    bits.skip(n)
    return symbol


FIXED = (huffman([8] * 144 + [9] * 112 + [7] * 24 + [8] * 8), huffman([5] * 32))


def dynamic_codes(bits):
    """The two codes a block of dynamic Huffman codes opens with (RFC 1951
    section 3.2.7)."""
    literals, distances, lengths = bits.take(5) + 257, bits.take(5) + 1, bits.take(4) + 4
    order = [0] * 19
    for i in range(lengths):
        order[CODE_LENGTH_ORDER[i]] = bits.take(3)
    code = huffman(order)
    out = []
    while len(out) < literals + distances:
        symbol = decode(bits, code)
        if symbol < 16:
            out.append(symbol)
        elif symbol == 16 and out:
            out += [out[-1]] * (3 + bits.take(2))
        elif symbol == 17:
            out += [0] * (3 + bits.take(3))
        elif symbol == 18:
            out += [0] * (11 + bits.take(7))
        else:
            raise NoMap(f"a repeat with nothing to repeat at {bits.at}")
    if len(out) != literals + distances:
        raise NoMap(f"the code lengths run past the {literals + distances} the block declares")
    return huffman(out[:literals]), huffman(out[literals:])


def inflated_length(bits, literals, distances):
    """How many bytes a block of Huffman codes carries, read up to its end of
    block code. Nothing of the bytes is kept: a match's length counts, and its
    distance is read past."""
    n = 0
    while True:
        symbol = decode(bits, literals)
        if symbol < 256:
            n += 1
            continue
        if symbol == 256:
            return n
        if symbol > 285:
            raise NoMap(f"the length code {symbol} at {bits.at} is not one")
        n += LENGTH_BASE[symbol - 257] + bits.take(LENGTH_EXTRA[symbol - 257])
        distance = decode(bits, distances)
        if distance > 29:
            raise NoMap(f"the distance code {distance} at {bits.at} is not one")
        bits.skip(DISTANCE_EXTRA[distance])


def stored_block(data, at):
    """Where the bytes of the stored block at this bit start, and how many
    there are."""
    i = (at + 7) >> 3
    n, check = struct.unpack("<HH", data[i:i + 4])
    if n ^ check != 0xFFFF:
        raise NoMap(f"the stored block at {i} gives its length as {n} and its check as {check}")
    return i + 4, n


def deflate_blocks(data, pos):
    """Every block of the deflate stream from pos (RFC 1951 section 3.2.3), as
    (the bit its header starts at, the byte its data starts at - a stored
    block's, None for the rest -, where its bytes start in what the stream
    inflates to, how many there are, whether it is stored), and the byte after
    the stream."""
    bits, t, blocks = Bits(data, pos), 0, []
    final = 0
    while not final:
        start = bits.at
        final, kind = bits.take(1), bits.take(2)
        if kind == 0:
            held, n = stored_block(data, bits.at)
            blocks.append((start, held, t, n, True))
            bits.at = (held + n) * 8
        elif kind == 3:
            raise NoMap(f"the block at bit {start} is of the reserved type")
        else:
            n = inflated_length(bits, *(FIXED if kind == 1 else dynamic_codes(bits)))
            blocks.append((start, None, t, n, False))
        t += n
        if bits.at > len(data) * 8:
            raise NoMap("the deflate stream runs off the end of the file")
    return blocks, (bits.at + 7) >> 3


def stream_at(blocks, t):
    """Where the stream holds the tar's byte t: at the header of the block it
    opens, when that block starts on a byte, or in its place in a stored block.
    None when it lies in a compressed block, which has no byte for it."""
    for start, data_at, first, n, stored in blocks:
        if n == 0:
            continue
        if t == first:
            return start >> 3 if start % 8 == 0 else None
        if first < t < first + n:
            return data_at + t - first if stored else None
    return None


def tar_parts(tar):
    """The tar's parts, as (role, where it starts): directories in front of the
    files as structure, the files as content, the entries tfg-padding.bin and
    tfg-padding-end.bin as padding, and the end of archive marker as the end.
    Neighbours of one role are one."""
    t, files_seen, parts = 0, False, []

    def add(role, at):
        if not parts or parts[-1][0] != role:
            parts.append((role, at))

    while t + 512 <= len(tar):
        head = tar[t:t + 512]
        if head == bytes(512):
            add(END, t)
            return parts
        name = head[:100].rstrip(b"\x00")
        size = int(head[124:136].rstrip(b"\x00 ") or b"0", 8)
        if size < 0:
            # int() takes a sign, and a size below zero would hold t in place.
            raise NoMap(f"the tar header at {t} gives a size below zero")
        kind = head[156:157]
        if name in (b"tfg-padding.bin", b"tfg-padding-end.bin"):
            role = PADDING
        elif kind == b"5" and not files_seen:
            role = STRUCTURE
        else:
            role, files_seen = CONTENT, True
        add(role, t)
        t += 512 + (size + 511) // 512 * 512
    raise NoMap("the tar has no end of archive marker")


def layout_targz(data, settings):
    """The gzip header, then the tar's parts (tar_parts) from where the deflate
    stream holds their first bytes, the end of archive marker to the end of the
    file with whatever closes the stream and the trailer.

    A part starts inside a stored block, or at the header of the block it opens
    when that block starts on a byte - as each part of an archive laid out for a
    cut does, in blocks of its own. A part that starts inside a compressed block
    has no byte to start at. A squeezed archive nothing cuts is one compressed
    stream, so its parts do, and then the stream from its first byte to the
    trailer is content."""
    out, pos = gzip_header_length(data)
    blocks, stop = deflate_blocks(data, pos)
    if stop != len(data) - 8:
        raise NoMap(f"the deflate stream ends at {stop}, where the trailer starts at {len(data) - 8}")
    squeezed = settings.get("compression", "none") != "none"
    if not squeezed and not all(stored for _, _, _, n, stored in blocks if n):
        raise NoMap("a block of a stored archive is compressed")
    parts = tar_parts(zlib.decompress(data[pos:stop], -15))
    starts = [stream_at(blocks, t) for _, t in parts]
    if None in starts:
        if not squeezed:
            raise NoMap(f"a part of the tar starts on no byte of the stream: {starts}")
        return out + [[CONTENT, pos, len(data) - 8 - pos], [END, len(data) - 8, 8]]
    for (role, _), start, end in zip(parts, starts, starts[1:] + [len(data)]):
        out.append([role, start, end - start])
    return out


def layout_bmp(data):
    """The two headers, then whatever lies before the offset the file header
    gives for the pixels, then the pixels the information header counts, then
    whatever lies behind them."""
    if data[:2] != b"BM":
        raise NoMap("no BM signature")
    pixels_at = struct.unpack("<I", data[10:14])[0]
    head = 14 + struct.unpack("<I", data[14:18])[0]
    pixels = struct.unpack("<I", data[34:38])[0]
    if pixels_at + pixels > len(data):
        raise NoMap(f"the pixels run from {pixels_at} for {pixels} B and the file is {len(data)} B")
    return [[STRUCTURE, 0, head], [PADDING, head, pixels_at - head], [CONTENT, pixels_at, pixels],
            [PADDING, pixels_at + pixels, len(data) - pixels_at - pixels]]


def sub_blocks_end(data, pos):
    """Where a chain of GIF sub blocks from pos ends, its terminator counted."""
    while True:
        if pos >= len(data):
            raise NoMap("a chain of sub blocks runs off the end")
        size = data[pos]
        pos += 1 + size
        if size == 0:
            return pos


def gif_table(packed):
    """How many bytes a colour table takes, by the flags that announce it."""
    return 3 * (1 << ((packed & 0x07) + 1)) if packed & 0x80 else 0


def layout_gif(data):
    """The signature, the screen descriptor, the global colour table and any
    application extension in front of the first frame (the loop count) as
    structure, the frames and their extensions as content, a comment anywhere
    as padding, and the trailer as the end."""
    if data[:6] not in (b"GIF87a", b"GIF89a"):
        raise NoMap("no GIF signature")
    pos = 13 + gif_table(data[10])
    out, framed = [[STRUCTURE, 0, pos]], False
    while pos < len(data):
        start, marker = pos, data[pos]
        if marker == 0x3B:
            role, pos = END, pos + 1
        elif marker == 0x2C:
            role, framed = CONTENT, True
            pos = sub_blocks_end(data, pos + 10 + gif_table(data[pos + 9]) + 1)
        elif marker == 0x21:
            label = data[pos + 1]
            pos = sub_blocks_end(data, pos + 2)
            role = PADDING if label == 0xFE else CONTENT
            if label == 0xFF and not framed:
                role = STRUCTURE
            framed = framed or role == CONTENT
        else:
            raise NoMap(f"the byte {marker:#04x} at {pos} is not a block marker")
        out.append([role, start, pos - start])
    return out


def jpg_fill_end(data, pos):
    """Where a marker starts, after any fill bytes in front of it: every FF of
    a run but the last."""
    while pos + 1 < len(data) and data[pos + 1] == 0xFF:
        pos += 1
    return pos


def jpg_scan_end(data, end):
    """Where a scan ends: at the next marker that is not a stuffed byte or a
    restart marker."""
    while end + 1 < len(data) and not (data[end] == 0xFF and data[end + 1] not in (0x00, *range(0xD0, 0xD8))):
        end += 1
    return end


def layout_jpg(data):
    """The start marker, the comment segments, then every segment and the scan
    up to the end marker as content, fill bytes in front of a marker as
    padding, and the end marker.

    Fill bytes are X'FF' bytes, any number of which may stand in front of any
    marker (ITU T.81 B.1.1.2): every FF of a run but the last, which starts the
    marker itself."""
    if data[:2] != b"\xff\xd8":
        raise NoMap("no start of image marker")
    out, pos = [[STRUCTURE, 0, 2]], 2
    while pos < len(data):
        if data[pos] != 0xFF:
            raise NoMap(f"no marker at {pos}")
        run = jpg_fill_end(data, pos)
        if run > pos:
            out.append([PADDING, pos, run - pos])
        pos, kind = run, data[run + 1]
        if kind == 0xD9:
            out.append([END, pos, 2])
            pos += 2
            continue
        end = pos + 2 + struct.unpack(">H", data[pos + 2:pos + 4])[0]
        if kind == 0xDA:
            end = jpg_scan_end(data, end)
        out.append([PADDING if kind == 0xFE else CONTENT, pos, end - pos])
        pos = end
    return out


def layout_ico(data):
    """The directory, then whatever lies before the offset its one entry gives,
    then the picture it counts, then whatever lies behind it - space no entry
    points at, as the space in front is."""
    if data[:4] != b"\x00\x00\x01\x00" or struct.unpack("<H", data[4:6])[0] != 1:
        raise NoMap("not an icon directory of one entry")
    head = 6 + 16
    size, at = struct.unpack("<II", data[14:22])
    if at < head or at + size > len(data):
        raise NoMap(f"the picture runs from {at} for {size} B and the file is {len(data)} B")
    out = [[STRUCTURE, 0, head], [PADDING, head, at - head], [CONTENT, at, size]]
    if at + size < len(data):
        out.append([PADDING, at + size, len(data) - at - size])
    return out


# TIFF_SIZES is how many bytes a value of each TIFF data type the generator
# writes takes.
TIFF_SIZES = {1: 1, 2: 1, 3: 2, 4: 4, 5: 8, 7: 1}


def tiff_values(data, kind, count, value_at):
    """The values of one directory entry, inline or where it points."""
    width = {3: 2, 4: 4}[kind]
    form = {3: "<H", 4: "<I"}[kind]
    at = value_at if width * count <= 4 else struct.unpack("<I", data[value_at:value_at + 4])[0]
    return [struct.unpack(form, data[at + width * i:at + width * (i + 1)])[0] for i in range(count)]


def layout_tiff(data):
    """The header, the strips the directory points at, and the directory - the
    end, as the generator writes it last. What lies between the header and the
    first strip is not anything the directory names. In a file laid out for a
    cut the directory and its values follow the header, and what lies between
    them and the first strip, and behind the last, is padding."""
    if data[:4] != b"II*\x00":
        raise NoMap("no little-endian TIFF header")
    ifd_at = struct.unpack("<I", data[4:8])[0]
    count = struct.unpack("<H", data[ifd_at:ifd_at + 2])[0]
    tags, head = {}, ifd_at + 2 + 12 * count + 4
    for i in range(count):
        at = ifd_at + 2 + 12 * i
        tag, kind, n = struct.unpack("<HHI", data[at:at + 8])
        if tag in (273, 279):
            tags[tag] = tiff_values(data, kind, n, at + 8)
        width = TIFF_SIZES.get(kind, 1) * n
        if width > 4:
            head = max(head, struct.unpack("<I", data[at + 8:at + 12])[0] + width)
    if 273 not in tags or 279 not in tags:
        raise NoMap("the directory names no strips")
    first = min(tags[273])
    last = max(o + n for o, n in zip(tags[273], tags[279]))
    if ifd_at == 8:
        if first < head:
            raise NoMap(f"the strips start at {first}, inside the directory and its values, which run to {head}")
        if last > len(data):
            raise NoMap(f"the strips run to {last} and the file is {len(data)} B")
        return [[STRUCTURE, 0, head], [PADDING, head, first - head], [CONTENT, first, last - first],
                [PADDING, last, len(data) - last]]
    if last != ifd_at:
        raise NoMap(f"the strips end at {last} and the directory starts at {ifd_at}")
    return [[STRUCTURE, 0, 8], [PADDING, 8, first - 8], [CONTENT, first, last - first],
            [END, ifd_at, len(data) - ifd_at]]


def layout_multipart(data):
    """The boundary line and the headers of the first part, then everything
    from the first file's first byte to the last file's last byte - the lines
    between files with them, as an archive's entries are content with their
    headers - and the line break and closing boundary at the end (RFC 2046
    section 5.1.1)."""
    eol = b"\r\n" if data.split(b"\n", 1)[0].endswith(b"\r") else b"\n"
    first = data.split(eol, 1)[0]
    if not first.startswith(b"--"):
        raise NoMap("the body does not open with a boundary line")
    closing = eol + first + b"--" + eol
    if not data.endswith(closing):
        raise NoMap("the body does not end with its closing boundary")
    head = data.find(eol + eol)
    if head < 0:
        raise NoMap("the first part has no blank line after its headers")
    start, end = head + 2 * len(eol), len(data) - len(closing)
    return [[STRUCTURE, 0, start], [CONTENT, start, end - start], [END, end, len(closing)]]


def layout_json_base64(data):
    """The keys and everything in front of the file's text as structure - a
    data URL's head with them - the text itself as content, and the closing
    quote and brace as the end, with the spaces between them the padding."""
    quote = data.rfind(b'"')
    opening = data.rfind(b'"', 0, quote)
    if quote < 0 or opening < 0 or not re.fullmatch(rb" *}", data[quote + 1:]):
        raise NoMap("the body does not end with a quote, spaces and a brace")
    start = opening + 1
    if data.startswith(b"data:", start):
        start = data.index(b",", start) + 1
    spaces = len(data) - quote - 2
    return [[STRUCTURE, 0, start], [CONTENT, start, quote - start], [END, quote, 1],
            [PADDING, quote + 1, spaces], [END, quote + 1 + spaces, 1]]


TEXT = ("csv", "elixir0", "eml", "env", "fastq", "geojson", "html", "ics", "ini", "json", "log",
        "md", "mt940", "otlp", "ps1", "rtf", "srt", "svg", "toml", "txt", "vcf", "xml", "yaml")

LAYOUTS = {"png": layout_png, "wav": layout_wav, "bmp": layout_bmp, "tiff": layout_tiff, "ico": layout_ico, "gif": layout_gif, "jpg": layout_jpg, "webp": layout_webp, "avif": layout_avif, "jxl": layout_jxl, "mp4": layout_mp4, "webm": layout_webm, "pdf": layout_pdf, "zip": layout_zip, "docx": layout_zip, "xlsx": layout_zip, "pptx": layout_zip}
LAYOUTS.update({kind: layout_text for kind in TEXT})
LAYOUTS["targz"] = layout_targz
LAYOUTS["nacha"] = layout_nacha
LAYOUTS["parquet"] = layout_parquet
LAYOUTS["dicom"] = layout_dicom
LAYOUTS["multipart"] = layout_multipart
LAYOUTS["json-base64"] = layout_json_base64

# The readers that take the settings the file was made with as well as its
# bytes - only where the map's shape follows a setting the file does not say.
TAKES_SETTINGS = {"dicom", "targz"}


def answer(line):
    try:
        ask = json.loads(line)
        kind, path = ask["format"], ask["path"]
        settings = ask.get("settings") or {}
    except (ValueError, KeyError, TypeError) as exc:
        return {"path": "", "error": f"the request {line[:80]!r} is not readable: {exc}"}
    if kind not in LAYOUTS:
        return {"path": path, "error": f"there is no map for {kind!r}"}
    try:
        with open(path, "rb") as handle:
            data = handle.read()
        read = LAYOUTS[kind]
        regions = read(data, settings) if kind in TAKES_SETTINGS else read(data)
        return {"path": path, "regions": merged(regions)}
    except NoMap as exc:
        return {"path": path, "error": f"{kind}: {exc}"}
    except Verdict as said:
        # A walker of a structural check, which ends a check with its answer.
        return {"path": path, "error": f"{kind}: {said.reason}"}
    except Exception as exc:  # noqa: BLE001 - a fault in a reader, named in the answer
        return {"path": path, "error": f"{kind}: the reader stopped on {type(exc).__name__}: {exc}"}


def main():
    if sys.argv[1:] != ["--batch"]:
        print(__doc__, file=sys.stderr)
        return 2
    for line in sys.stdin:
        if line.strip():
            print(json.dumps(answer(line)), flush=False)
    return 0


if __name__ == "__main__":
    sys.exit(main())
