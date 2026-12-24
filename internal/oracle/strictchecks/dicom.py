"""Structural check of a DICOM file, written from PS3.3, PS3.5 and PS3.10.

A reader takes a file whose attributes are out of order, whose picture is
shorter than it says or whose patient is another one than was ordered. This
reads every attribute, holds it against the settings the file was made with, and
decodes the picture whichever way it is written. The answer names the digest of
the pixels, so a guard can ask whether two files hold the same picture.
"""

import hashlib
import struct

from strictchecks.verdict import fail, ok

# The transfer syntaxes: the identifier, the order of bytes, whether an
# attribute states its type, and how the pixels are kept.
SYNTAXES = {
    "explicit-little": ("1.2.840.10008.1.2.1", "<", True, "plain"),
    "implicit-little": ("1.2.840.10008.1.2", "<", False, "plain"),
    "explicit-big": ("1.2.840.10008.1.2.2", ">", True, "plain"),
    "rle": ("1.2.840.10008.1.2.5", "<", True, "rle"),
    "jpeg-lossless": ("1.2.840.10008.1.2.4.70", "<", True, "jpeg"),
}
CLAIMED = {"explicit-little": "implicit-little", "implicit-little": "explicit-little", "explicit-big": "explicit-little",
           "rle": "jpeg-lossless", "jpeg-lossless": "rle"}
# What each modality is: its name, the class of the object, the class with many
# frames, what a value means, values a pixel, bits kept and bits used.
KINDS = {
    "ct": ("CT", "1.2.840.10008.5.1.4.1.1.2", None, "MONOCHROME2", 1, 16, 12),
    "mr": ("MR", "1.2.840.10008.5.1.4.1.1.4", None, "MONOCHROME2", 1, 16, 12),
    "xray": ("CR", "1.2.840.10008.5.1.4.1.1.1", None, "MONOCHROME1", 1, 16, 12),
    "ultrasound": ("US", "1.2.840.10008.5.1.4.1.1.6.1", "1.2.840.10008.5.1.4.1.1.3.1", "RGB", 3, 8, 8),
    "secondary-capture": ("OT", "1.2.840.10008.5.1.4.1.1.7", None, "MONOCHROME2", 1, 8, 8),
}
# The types an implicit file leaves out, for the attributes this program writes.
NUMBERS = {0x00280002, 0x00280006, 0x00280010, 0x00280011, 0x00280100, 0x00280101, 0x00280102, 0x00280103}
LONG = ("OB", "OW")
UNKNOWN = 0xFFFFFFFF
ITEM, CLOSING = 0xFFFEE000, 0xFFFEE0DD
CLASS, INSTANCE, STUDY_DATE = 0x00080016, 0x00080018, 0x00080020
STUDY, SERIES = 0x0020000D, 0x0020000E
NAME, PATIENT_ID, BIRTH, SEX, DOCTOR = 0x00100010, 0x00100020, 0x00100030, 0x00100040, 0x00080090
FRAMES, ROWS, COLUMNS = 0x00280008, 0x00280010, 0x00280011
PIXELS, PADDING = 0x7FE00010, 0xFFFCFFFC
# A file laid out for a cut has padding in front of its pixels as well, in a
# private attribute, and the one that says whose it is.
FRONT_OWNER, FRONT = 0x7FDF0010, 0x7FDF1001
# What an object of any modality states, and what only some of them do.
COMMON = (0x00080008, CLASS, INSTANCE, STUDY_DATE, 0x00080030, 0x00080060, 0x00180015, STUDY, SERIES, 0x00200011, 0x00200013,
          0x00280002, 0x00280004, ROWS, COLUMNS, 0x00280301, NAME, PATIENT_ID, BIRTH, SEX)
SLICE = (0x00180050, 0x00185100, 0x00200032, 0x00200037, 0x00200052, 0x00280030)
OWN = {"ct": (*SLICE, 0x00180060, 0x00281052, 0x00281053), "mr": (*SLICE, 0x00180020, 0x00180080, 0x00180081, 0x00200060),
       "xray": (0x00185101,), "ultrasound": (), "secondary-capture": (0x00080064,)}


class Attributes:
    """The attributes of a file from one place on, each read once."""

    def __init__(self, data, at, order, explicit):
        self.data, self.at, self.order, self.explicit = data, at, order, explicit

    def number(self, form):
        """The next number of the file."""
        size = struct.calcsize(form)
        if self.at + size > len(self.data):
            fail(f"the file ends inside an attribute at {self.at}")
        value = struct.unpack(self.order + form, self.data[self.at:self.at + size])[0]
        self.at += size
        return value

    def header(self):
        """The tag, the type and the length of the next attribute."""
        tag = self.number("H") << 16
        tag |= self.number("H")
        if not self.explicit or tag in (ITEM, CLOSING):
            return tag, None, self.number("I")
        kind = self.data[self.at:self.at + 2].decode("latin-1")
        self.at += 2
        if kind not in LONG:
            return tag, kind, self.number("H")
        if self.number("H") != 0:
            fail(f"the two bytes after the type of {tag:08x} are not empty")
        return tag, kind, self.number("I")

    def value(self, tag, length):
        """The bytes of a value, all of them inside the file."""
        if self.at + length > len(self.data):
            fail(f"{tag:08x} states {length} B and {len(self.data) - self.at} B are left")
        self.at += length
        return self.data[self.at - length:self.at]

    def frames(self):
        """The compressed frames: an empty list of offsets, the frames, a mark."""
        found = []
        while True:
            tag, _, length = self.header()
            if tag == CLOSING:
                break
            if tag != ITEM or length % 2:
                fail(f"{tag:08x} of {length} B stands where a compressed frame belongs")
            found.append(self.value(tag, length))
        if length or not found or found[0]:
            fail("the compressed frames do not begin with an empty list and end with an empty mark")
        return found[1:]


def opening(data, settings):
    """The attributes that say how the rest is written, and where they end."""
    at, pitfall = 0, settings.get("pitfall")
    if pitfall != "no-preamble":
        if data[128:132] != b"DICM":
            fail("no DICM at byte 128")
        if data[:128] != (b"MZ" if pitfall == "exe-preamble" else b"").ljust(128, b"\0"):
            fail(f"the first 128 bytes begin with {data[:8]!r}")
        at = 132
    meta = Attributes(data, at, "<", True)
    tag, kind, length = meta.header()
    if (tag, kind, length) != (0x00020000, "UL", 4):
        fail(f"the file opens with {tag:08x} {kind}")
    length = meta.number("I")
    end, found, before = meta.at + length, {}, 0
    while meta.at < end:
        tag, _, length = meta.header()
        if not before < tag < 0x00030000 or length % 2:
            fail(f"{tag:08x} of {length} B stands after {before:08x} in the opening")
        found[tag], before = meta.value(tag, length), tag
    if meta.at != end:
        fail(f"the opening states that it ends at {end} and ends at {meta.at}")
    return found, end


def attribute(rest, tag, kind, length, syntax):
    """The value of one attribute, or the frames of a compressed picture."""
    if tag == PIXELS and length == UNKNOWN:
        if SYNTAXES[syntax][3] == "plain":
            fail(f"the pixels of {syntax} are compressed")
        return rest.frames()
    if length % 2 and (tag != PADDING or len(rest.data) % 2 == 0):
        fail(f"{tag:08x} has an odd length of {length} B")
    value = rest.value(tag, length)
    if rest.explicit and (kind == "US") != (tag in NUMBERS):
        fail(f"{tag:08x} is stated as {kind}")
    return value


def attributes(data, at, syntax):
    """Every attribute after the opening, in the order of their tags."""
    _, order, explicit, _ = SYNTAXES[syntax]
    rest, found, before = Attributes(data, at, order, explicit), {}, 0
    while rest.at < len(data):
        if before == PADDING:
            fail(f"{len(data) - rest.at} B stand after the padding, which is the last attribute there is")
        tag, kind, length = rest.header()
        if tag <= before:
            fail(f"{tag:08x} stands after {before:08x}")
        found[tag], before = attribute(rest, tag, kind, length, syntax), tag
    if before != PADDING and not (before == PIXELS and FRONT in found):
        fail(f"the last attribute is {before:08x} and not the padding")
    if words(found.get(FRONT_OWNER, b"")) != ("TFG" if FRONT in found else ""):
        fail("the padding in front of the pixels does not say whose it is")
    return found


def words(value):
    """A text or an identifier without what makes its length even."""
    return value.rstrip(b" \0").decode("utf-8")


def rle_plane(body, columns, rows):
    """One plane unpacked, each row on its own."""
    out, at = bytearray(), 0
    for y in range(1, rows + 1):
        while len(out) < y * columns:
            mark = body[at]
            if mark == 128:
                fail("a mark of the packed pixels says nothing")
            take = mark + 1 if mark < 128 else 1
            out += body[at + 1:at + 1 + take] * (1 if mark < 128 else 257 - mark)
            at += 1 + take
        if len(out) != y * columns:
            fail(f"row {y} runs past its end")
    if at + at % 2 != len(body):
        fail(f"a plane has {len(body)} B and takes {at}")
    return out


def rle(body, columns, rows, samples, bits):
    """The values of a frame packed plane by plane, the upper byte first."""
    planes, *offsets = struct.unpack("<16I", body[:64])
    width = bits // 8
    if planes != samples * width or offsets[0] != 64 or any(offsets[planes:]):
        fail(f"the frame has {planes} planes that begin at {offsets}")
    ends = [*offsets[1:planes], len(body)]
    unpacked = [rle_plane(body[a:b], columns, rows) for a, b in zip(offsets, ends)]
    return [int.from_bytes(bytes(unpacked[s * width + b][i] for b in range(width)), "big")
            for i in range(columns * rows) for s in range(samples)]


def jpeg_segments(body):
    """The segments of a JPEG by their marker, and the bits of its scan."""
    if body[:2] != b"\xff\xd8":
        fail("a frame does not open as a JPEG")
    found, at = {}, 2
    while True:
        marker, length = struct.unpack(">HH", body[at:at + 4])
        found[marker] = body[at + 4:at + 2 + length]
        at += 2 + length
        if marker == 0xFFDA:
            break
    end = body.rindex(b"\xff\xd9")
    if body[end + 2:].strip(b"\0") or len(body) - end > 3:
        fail("something stands after the end of a JPEG")
    scan = body[at:end].replace(b"\xff\x00", b"\xff")
    return found, "".join(f"{b:08b}" for b in scan)


def huffman(table):
    """The codes of a table as texts of ones and noughts."""
    codes, code, at = {}, 0, 17
    for size, count in enumerate(table[1:17], 1):
        for _ in range(count):
            codes[f"{code:0{size}b}"] = table[at]
            code, at = code + 1, at + 1
        code <<= 1
    return codes


def differences(bits, codes, count):
    """What the scan says, one number for every value, and nothing after it but
    ones up to a whole byte."""
    at, out = 0, []
    for _ in range(count):
        end = at + 1
        while bits[at:end] not in codes:
            end += 1
            if end - at > 16:
                fail(f"no code stands at bit {at} of a scan")
        size = codes[bits[at:end]]
        at = end + size
        said = bits[end:at]
        value = int(said, 2) if said else 0
        out.append(value if not said.startswith("0") else value - (1 << size) + 1)
    if len(bits) - at > 7 or "0" in bits[at:]:
        fail(f"{len(bits) - at} bits are left after the last value")
    return out


def jpeg(body, columns, rows, samples, used):
    """The values of a lossless JPEG, each told from the one to its left."""
    found, bits = jpeg_segments(body)
    head = found.get(0xFFC3, b"")
    if struct.unpack(">BHHB", head[:6]) != (used, rows, columns, samples) or found[0xFFDA][-3:] != b"\x01\x00\x00":
        fail("a JPEG states another picture than the file")
    said = differences(bits, huffman(found[0xFFC4]), columns * rows * samples)
    out, across = [], columns * samples
    for i, d in enumerate(said):
        if i % across >= samples:
            guess = out[i - samples]
        else:
            guess = out[i - across] if i >= across else 1 << (used - 1)
        out.append((guess + d) & 0xFFFF)
    return out


def pictures(found, syntax, shape):
    """The values of every pixel of every frame."""
    columns, rows, frames, samples, bits, used = shape
    if SYNTAXES[syntax][3] == "plain":
        body = found[PIXELS]
        count = columns * rows * frames * samples
        size = count * bits // 8
        if len(body) != size + size % 2 or any(body[size:]):
            fail(f"{frames} frames of {columns}x{rows} take {size} B and the pixels have {len(body)}")
        values = struct.unpack(f"{SYNTAXES[syntax][1]}{count}{'H' if bits == 16 else 'B'}", body[:size])
    else:
        if len(found[PIXELS]) != frames:
            fail(f"{len(found[PIXELS])} compressed frames stand where {frames} belong")
        unpack, depth = (rle, bits) if syntax == "rle" else (jpeg, used)
        values = [v for body in found[PIXELS] for v in unpack(body, columns, rows, samples, depth)]
    if max(values) >= 1 << used:
        fail(f"a value of {max(values)} takes more than {used} bits")
    return hashlib.sha256(struct.pack(f"<{len(values)}H", *values)).hexdigest()[:16]


def patient_agrees(found, settings):
    """Who was examined, as it was ordered."""
    who = {tag: words(found[tag]) for tag in (NAME, PATIENT_ID, SEX, DOCTOR)}
    born, day = words(found[BIRTH]), words(found[STUDY_DATE])
    marked = words(found.get(0x00120062, b""))
    if settings.get("patient") == "removed":
        if any(who.values()) or marked != "YES":
            fail(f"the patient was removed and the file says {who}, marked {marked!r}")
    elif "^" not in who[NAME] or not all(who.values()) or marked:
        fail(f"the patient is {who}, marked {marked!r}")
    if settings.get("pitfall") == "birth-after-study":
        if born <= day:
            fail(f"born on {born}, before the study of {day}")
    elif born and not born < day or bool(born) != bool(who[NAME]):
        fail(f"born on {born!r}, and the study is of {day}")
    international = words(found.get(0x00080005, b"")) == "ISO_IR 192"
    if international != (settings.get("letters") == "international"):
        fail("the letters are not the ones that were ordered")
    if not international and not all(v.isascii() for v in who.values()):
        fail(f"{who} holds letters the file does not declare")


def identifiers_agree(meta, found, settings):
    """The identifiers: which of them has to be missing or another one."""
    pitfall = settings.get("pitfall")
    stated, own = words(meta[0x00020003]), words(found.get(INSTANCE, b""))
    if pitfall == "missing-uid":
        if INSTANCE in found:
            fail("the identifier that should be missing is there")
    elif (stated == own) == (pitfall == "other-uid"):
        fail(f"the opening names {stated} and the file {own}")
    if meta[0x00020002] != found[CLASS]:
        fail("the opening names another class than the file")
    syntax = settings.get("transfer_syntax", "explicit-little")
    expected = SYNTAXES[CLAIMED[syntax] if pitfall == "wrong-syntax" else syntax][0]
    if words(meta[0x00020010]) != expected:
        fail(f"the transfer syntax is {words(meta[0x00020010])} and not {expected}")
    for tag in (STUDY, SERIES):
        if not words(found[tag]).startswith("2.25."):
            fail(f"{tag:08x} is {words(found[tag])!r}")
    private = words(found.get(0x00091001, b""))
    if ("^" in private) != (pitfall == "private-tags"):
        fail(f"the private attribute is {private!r}")


def picture_shape(found, settings, order):
    """The columns, rows, frames, values a pixel, and the bits kept and used,
    each held against what was ordered."""
    modality = settings.get("modality", "ct")
    name, one, many, meaning, samples, bits, used = KINDS[modality]
    pitfall = settings.get("pitfall")
    missing = [f"{t:08x}" for t in (*COMMON, *OWN[modality]) if t not in found and not (t == INSTANCE and pitfall == "missing-uid")]
    if missing:
        fail(f"{modality} has no {missing}")
    frames = int(words(found.get(FRAMES, b"1")))
    stated = [struct.unpack(order + "H", found[t])[0] for t in (0x00280002, 0x00280100, 0x00280101, 0x00280102, 0x00280103)]
    if stated != [samples, bits, used, used - 1, 0]:
        fail(f"the pixels are stated as {stated}")
    said = (words(found[0x00080060]), words(found[CLASS]), words(found[0x00280004]), frames)
    ordered = int(settings.get("frames", "1")) if many else 1
    if said != (name, many if ordered > 1 else one, meaning, ordered):
        fail(f"the picture is stated as {said}")
    columns, rows = (struct.unpack(order + "H", found[t])[0] for t in (COLUMNS, ROWS))
    if pitfall == "short-pixels":
        if rows % 2:
            fail(f"{rows} rows are not twice as many as there are")
        rows //= 2
    for setting, side in (("width", columns), ("height", rows)):
        if settings.get(setting, str(side)) != str(side):
            fail(f"{setting} is {side} and {settings[setting]} was ordered")
    return columns, rows, frames, samples, bits, used


def check_dicom(data, settings=None):
    """Every attribute, the picture and the padding of a file."""
    settings = settings or {}
    syntax = settings.get("transfer_syntax", "explicit-little")
    meta, at = opening(data, settings)
    found = attributes(data, at, syntax)
    shape = picture_shape(found, settings, SYNTAXES[syntax][1])
    identifiers_agree(meta, found, settings)
    patient_agrees(found, settings)
    digest = pictures(found, syntax, shape)
    ok(f"{shape[0]}x{shape[1]}, {shape[2]} frames, pixels {digest}")
