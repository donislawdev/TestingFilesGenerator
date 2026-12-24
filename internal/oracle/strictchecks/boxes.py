"""Structural checks of the pictures kept in ISO boxes, avif and jxl, and the box reader the films share."""

import struct

from strictchecks.verdict import fail, ok


def iso_boxes(data, start, end):
    """Walks one level of the box tree and yields (name, payload start, payload end).

    Shared by AVIF and JPEG XL, which both sit in ISO base media boxes.
    """
    pos = start
    while pos + 8 <= end:
        size = struct.unpack(">I", data[pos:pos + 4])[0]
        name = data[pos + 4:pos + 8]
        body = pos + 8
        if size == 1:
            if pos + 16 > end:
                fail("a box says its length is written in 64 bits and the file ends first")
            size = struct.unpack(">Q", data[pos + 8:pos + 16])[0]
            body = pos + 16
        elif size == 0:
            size = end - pos
        if size < body - pos:
            fail(f"the box {name.decode('latin1')!r} declares {size} B, which is shorter than its own header")
        stop = pos + size
        if stop > end:
            fail(f"the box {name.decode('latin1')!r} runs to {stop} and its parent ends at {end}")
        yield name, body, stop
        pos = stop
    if pos != end:
        fail(f"the boxes end at {pos} and the area they sit in ends at {end}")


def iso_brands(data, start, end):
    """The major brand of a ftyp box and the compatible ones after it."""
    if end - start < 8:
        fail("the ftyp box is too short to carry a brand")
    return [data[start:start + 4]] + [data[at:at + 4] for at in range(start + 8, end, 4)]


def parted(top, i, held_at, kind):
    """Whether padding number i stands in front of the box at held_at with a
    box of another kind between the two."""
    return i < held_at and any(n != kind for n, _, _ in top[i + 1:held_at])


def avif_says(data, meta):
    """The metadata says what the item is and where it lives. Without these a
    reader has a container and no picture, which is exactly the shape a padding
    channel written to the wrong place would produce. Returns where the item
    locations are."""
    start, end = meta
    inner = {n.decode("latin1"): (s, e) for n, s, e in reversed(list(iso_boxes(data, start + 4, end)))}
    for needed in ("hdlr", "pitm", "iloc", "iinf", "iprp"):
        if needed not in inner:
            fail(f"the meta box has no {needed} box, so it does not say {AVIF_MEANING[needed]}")
    return inner["iloc"]


def avif_padding(top, mdat_at):
    """How many bytes the free boxes take. Padding stands after the picture
    data, and a file laid out for a cut puts part of it right in front of the
    picture data too (docs/TRUNCATE-2026-11-11.md section 13) - nowhere else."""
    free_bytes = 0
    for i, (name, start, stop) in enumerate(top):
        if name != b"free":
            continue
        free_bytes += stop - start + 8
        if parted(top, i, mdat_at, b"free"):
            fail("a free box sits in front of the picture data with other boxes between them, and this generator "
                 "puts padding right in front of the picture data or after it")
    return free_bytes


def check_avif(data):
    if len(data) < 16:
        fail(f"the file is {len(data)} B and the smallest container needs more than that")

    top = list(iso_boxes(data, 0, len(data)))
    if not top:
        fail("the file carries no boxes at all")

    names = [n.decode("latin1") for n, _, _ in top]
    if names[0] != "ftyp":
        fail(f"the first box is {names[0]!r} and every ISO base media file starts with ftyp")

    brands = iso_brands(data, *top[0][1:])
    if b"avif" not in brands:
        fail("no box says this file is an AVIF - the brand avif is in neither the major brand nor the compatible ones")

    if names.count("meta") != 1:
        fail(f"the file carries {names.count('meta')} meta boxes and an AVIF has one")
    if names.count("mdat") < 1:
        fail("the file carries no mdat box, so there is nothing for the picture to be stored in")

    iloc = avif_says(data, top[names.index("meta")][1:])
    free_bytes = avif_padding(top, names.index("mdat"))

    # The item locations give the picture's place in bytes from the start of
    # the file, so padding in front of it moves them. Each has to land inside
    # the media data.
    media = [(s, e) for n, s, e in top if n == b"mdat"]
    for at, length in iloc_extents(data, *iloc):
        if not any(s <= at and at + length <= e for s, e in media):
            fail(f"an item location gives {length} B at {at}, which is not inside the media data at {media}")

    ok(f"boxes {names}, brands {[b.decode('latin1') for b in brands]}, {free_bytes} B of free")


class IlocFields:
    """The fields of an item location box, taken one after another."""

    def __init__(self, box, at):
        self.box, self.at = box, at

    def take(self, n):
        if self.at + n > len(self.box):
            fail("the item location box ends inside a field")
        self.at += n
        return int.from_bytes(self.box[self.at - n:self.at], "big")


def iloc_extents(data, start, stop):
    """The places in this file an item location box's payload between start and
    stop gives, as (offset, length) - ISO 14496-12 section 8.11.3, versions 0
    to 2. Places in other files or in idat are left out."""
    b = data[start:stop]
    if len(b) < 8 or b[0] > 2:
        fail("the item location box is too short or in a version this does not read")
    version = b[0]
    off_size, len_size, base_size = b[4] >> 4, b[4] & 15, b[5] >> 4
    index_size = b[5] & 15 if version in (1, 2) else 0
    fields, places = IlocFields(b, 6), []
    for _ in range(fields.take(4 if version == 2 else 2)):
        fields.take(4 if version == 2 else 2)
        method = fields.take(2) & 15 if version in (1, 2) else 0
        fields.take(2)
        base = fields.take(base_size)
        for _ in range(fields.take(2)):
            fields.take(index_size)
            offset, length = fields.take(off_size), fields.take(len_size)
            if method == 0:
                places.append((base + offset, length))
    if fields.at != len(b):
        fail("the item location box carries bytes its fields do not account for")
    return places


JXL_SIGNATURE = b"\x00\x00\x00\x0cJXL \x0d\x0a\x87\x0a"


def jxl_padding(top, code_at):
    """How many bytes the skip boxes take. Padding stands in them right in
    front of the codestream, and a file laid out for a cut puts part of it
    behind the codestream, past the cut (docs/TRUNCATE-2026-11-11.md section
    13) - nowhere else. Never a free box: ffmpeg takes a JPEG XL with one in
    its first two kilobytes for a movie (O341)."""
    free_bytes = 0
    for i, (name, start, stop) in enumerate(top):
        if name == b"free":
            fail("the file carries a free box, and this generator pads a JPEG XL with skip boxes, which ffmpeg "
                 "does not take for a movie")
        if name != b"skip":
            continue
        free_bytes += stop - start + 8
        if parted(top, i, code_at, b"skip"):
            fail("a skip box sits in front of the codestream with other boxes between them, and this generator "
                 "puts padding right in front of the codestream or after it")
    return free_bytes


def check_jxl(data):
    """A JPEG XL in the container form this generator writes.

    Two shapes are legal for the format - a bare codestream starting FF 0A, and
    the container. This tool always writes the container, because that is where
    a free box can live, so a bare codestream here means the writer changed and
    the padding went somewhere undefined.
    """
    if len(data) < len(JXL_SIGNATURE) + 8:
        fail(f"the file is {len(data)} B and the smallest container needs more than that")

    if data[:2] == b"\xff\x0a":
        fail("the file is a bare codestream, and this generator writes the container form")
    if data[:len(JXL_SIGNATURE)] != JXL_SIGNATURE:
        fail("the file does not open with the JPEG XL signature box")

    top = list(iso_boxes(data, 0, len(data)))
    names = [n.decode("latin1") for n, _, _ in top]
    if names[0] != "JXL ":
        fail(f"the first box is {names[0]!r} and a JPEG XL container starts with the signature box")
    if len(names) < 2 or names[1] != "ftyp":
        fail("the signature box is not followed by ftyp, so nothing says what this file is")

    brands = iso_brands(data, *top[1][1:])
    if brands[0] != b"jxl ":
        fail(f"the major brand is {brands[0]!r} and a JPEG XL says jxl ")
    # Measured 2026-08-31: libjxl refuses the file when the compatible brand is
    # missing, while the pure Go decoder accepts it. The stricter reader is the
    # one worth writing for, so this checker asks for it too.
    if b"jxl " not in brands[1:]:
        fail("ftyp names no compatible brand jxl , which libjxl refuses")

    if names.count("jxlc") != 1:
        fail(f"the file carries {names.count('jxlc')} jxlc boxes and this generator writes one")

    code_at = names.index("jxlc")
    _, code_start, code_end = top[code_at]
    if data[code_start:code_start + 2] != b"\xff\x0a":
        fail("the jxlc box does not start with the codestream signature FF 0A")
    free_bytes = jxl_padding(top, code_at)

    tail = len(data) - top[-1][2]
    if tail:
        fail(f"{tail} B sit after the last box, outside any box at all")

    ok(f"boxes {names}, brands {[b.decode('latin1') for b in brands]}, "
       f"codestream {code_end - code_start} B, {free_bytes} B of free")


AVIF_MEANING = {
    "hdlr": "what kind of thing it holds",
    "pitm": "which item is the picture",
    "iloc": "where the picture data is",
    "iinf": "what the item is",
    "iprp": "how wide and tall the picture is",
}
