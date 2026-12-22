"""Structural checks of the raster pictures: png, bmp, gif, ico, jpg, tiff and webp."""

import struct
import zlib

from strictchecks.verdict import fail, ok


def check_png(data):
    if data[:8] != b"\x89PNG\r\n\x1a\n":
        fail("the signature is not a PNG signature")

    pos, seen, chunks = 8, [], 0
    while pos < len(data):
        if pos + 8 > len(data):
            fail(f"a chunk header runs past the end of the file at offset {pos}")
        length = struct.unpack(">I", data[pos:pos + 4])[0]
        kind = data[pos + 4:pos + 8]
        body = data[pos + 8:pos + 8 + length]
        if len(body) != length:
            fail(f"chunk {kind!r} declares {length} B and the file holds {len(body)}")
        if pos + 12 + length > len(data):
            fail(f"chunk {kind!r} ends at {len(data)} B, before its 4 B checksum")
        want = struct.unpack(">I", data[pos + 8 + length:pos + 12 + length])[0]
        got = zlib.crc32(kind + body) & 0xFFFFFFFF
        if want != got:
            fail(f"chunk {kind.decode('latin1')} has checksum {want:08x} and its bytes give {got:08x}")
        seen.append(kind)
        chunks += 1
        pos += 12 + length

    if not seen:
        fail("the signature is followed by no chunk at all")
    if seen[0] != b"IHDR":
        fail("the first chunk is not IHDR")
    if seen[-1] != b"IEND":
        fail("the last chunk is not IEND")
    if b"IDAT" not in seen:
        fail("there is no image data")
    ok(f"{chunks} chunks, every checksum matches")


def check_bmp(data):
    if data[:2] != b"BM":
        fail("the signature is not a BMP signature")
    if len(data) < 54:
        fail(f"the file is {len(data)} B and the two headers alone are 54 B")

    declared, offbits = struct.unpack("<I", data[2:6])[0], struct.unpack("<I", data[10:14])[0]
    # A tolerant reader never looks at this. A wrong size here is exactly the
    # kind of defect that passes every viewer and breaks a parser.
    if declared != len(data):
        fail(f"the header says the file is {declared} B and it is {len(data)} B")

    header = struct.unpack("<I", data[14:18])[0]
    if header != 40:
        fail(f"the info header is {header} B, and this generator writes the 40 B form")

    width, height = struct.unpack("<ii", data[18:26])
    planes, depth = struct.unpack("<HH", data[26:30])
    compression, image_bytes = struct.unpack("<II", data[30:38])

    if width < 1:
        fail(f"the width is {width}")
    if height == 0:
        fail("the height is zero")
    if planes != 1:
        fail(f"the header declares {planes} colour planes and a BMP has one")
    if depth not in (1, 4, 8, 16, 24, 32):
        fail(f"the header declares {depth} bits per pixel")
    if compression != 0:
        fail(f"the header declares compression {compression} and this generator writes none")

    rows = abs(height)
    stride = (width * depth + 31) // 32 * 4
    if image_bytes not in (0, stride * rows):
        fail(f"the header says the pixels are {image_bytes} B and the geometry gives {stride * rows} B")
    if offbits < 54:
        fail(f"the pixels are said to start at {offbits}, inside the headers")
    if offbits + stride * rows > len(data):
        fail(f"the pixels run to {offbits + stride * rows} and the file ends at {len(data)}")

    # The padding stands in front of the pixels, in the gap bfOffBits points
    # past, and in a file laid out for a cut partly behind them, where no field
    # points (internal/format/bmp/cut.go).
    gap = offbits - 54
    behind = len(data) - offbits - stride * rows
    ok(f"{width}x{rows}, {depth} bit, stride {stride} B, gap {gap} B, {behind} B behind the pixels, size field agrees")


def gif_blocks(data, pos):
    """Walk a chain of sub blocks and return where it ends."""
    while True:
        if pos >= len(data):
            fail("a chain of sub blocks runs off the end of the file")
        size = data[pos]
        pos += 1
        if size == 0:
            return pos
        if pos + size > len(data):
            fail(f"a sub block of {size} B runs past the end of the file")
        pos += size


def check_gif(data):
    if data[:6] not in (b"GIF87a", b"GIF89a"):
        fail("the signature is not a GIF signature")
    if len(data) < 14:
        fail(f"the file is {len(data)} B and the screen descriptor alone needs 13 B")

    width, height, packed = struct.unpack("<HHB", data[6:11])
    pos = 13
    table = 0
    if packed & 0x80:
        table = 3 * (1 << ((packed & 0x07) + 1))
        pos += table
        if pos > len(data):
            fail(f"the colour table of {table} B runs past the end of the file")

    images, extensions, comment = 0, 0, 0
    while True:
        if pos >= len(data):
            fail("the file ends with no trailer")
        marker = data[pos]
        pos += 1
        if marker == 0x3B:
            break
        if marker == 0x21:
            if pos >= len(data):
                fail("an extension has no label")
            label = data[pos]
            pos += 1
            if label == 0xFE:
                start = pos
                pos = gif_blocks(data, pos)
                comment += pos - start - 1
            else:
                pos = gif_blocks(data, pos)
            extensions += 1
            continue
        if marker == 0x2C:
            if pos + 9 > len(data):
                fail("an image descriptor runs past the end of the file")
            local = data[pos + 8]
            pos += 9
            if local & 0x80:
                pos += 3 * (1 << ((local & 0x07) + 1))
            if pos >= len(data):
                fail("an image has no code size")
            pos += 1
            pos = gif_blocks(data, pos)
            images += 1
            continue
        fail(f"the byte {marker:#04x} at offset {pos - 1} is not a block marker")

    # A tolerant reader stops at the trailer and never looks further. Bytes
    # after it are outside the data stream, so a file carrying them is not the
    # file it claims to be.
    if pos != len(data):
        fail(f"the trailer is at {pos - 1} and the file holds {len(data) - pos} B after it")
    if images < 1:
        fail("there is no image block")
    ok(f"{width}x{height}, table {table} B, {images} image(s), "
       f"{extensions} extension(s), {comment} B of comment")


def check_ico(data):
    if len(data) < 6:
        fail(f"the file is {len(data)} B and the directory header alone is 6 B")
    reserved, kind, count = struct.unpack("<HHH", data[:6])
    if reserved != 0:
        fail(f"the reserved field is {reserved} and it has to be zero")
    if kind != 1:
        fail(f"the type is {kind} and an icon is 1")
    if count < 1:
        fail("the directory says it holds no images")
    if 6 + 16 * count > len(data):
        fail(f"the directory of {count} entries runs past the end of the file")

    described = []
    for i in range(count):
        at = 6 + 16 * i
        side_w, side_h = data[at], data[at + 1]
        length, offset = struct.unpack("<II", data[at + 8:at + 16])
        want_w = side_w if side_w else 256
        want_h = side_h if side_h else 256
        if offset < 6 + 16 * count:
            fail(f"image {i} starts at {offset}, inside the directory")
        if offset + length > len(data):
            fail(f"image {i} runs to {offset + length} and the file ends at {len(data)}")
        blob = data[offset:offset + length]
        described.append((want_w, want_h, len(blob), inside_icon(i, blob, want_w, want_h)))

    shapes = ", ".join(f"{w}x{h} {kindname} {n} B" for w, h, n, kindname in described)
    ok(f"{count} image(s): {shapes}")


def inside_icon(index, blob, want_w, want_h):
    """Say what sits inside one directory entry, and check it against the entry."""
    if blob[:8] == b"\x89PNG\r\n\x1a\n":
        if len(blob) < 24 or blob[12:16] != b"IHDR":
            fail(f"image {index} starts like a PNG and has no IHDR")
        w, h = struct.unpack(">II", blob[16:24])
        if (w, h) != (want_w, want_h):
            fail(f"the directory says image {index} is {want_w}x{want_h} and the PNG inside is {w}x{h}")
        return "png"

    if len(blob) < 40:
        fail(f"image {index} is {len(blob)} B, too small for a bitmap header")
    header = struct.unpack("<I", blob[:4])[0]
    if header != 40:
        fail(f"image {index} has a {header} B bitmap header, and 40 B is the form icons use")
    w, h = struct.unpack("<ii", blob[4:12])
    depth = struct.unpack("<H", blob[14:16])[0]
    # The height of an embedded bitmap counts the colour rows and the mask
    # rows together, so it is twice the height the directory states. Getting
    # this wrong gives an icon that draws upside down or half transparent, and
    # no reader complains about the header itself.
    if w != want_w:
        fail(f"the directory says image {index} is {want_w} wide and the bitmap says {w}")
    if h != want_h * 2:
        fail(f"the bitmap for image {index} declares height {h} and it has to be twice {want_h}")
    colour = (w * depth + 31) // 32 * 4 * want_h
    mask = (w + 31) // 32 * 4 * want_h
    if 40 + colour + mask != len(blob):
        fail(f"image {index} needs {40 + colour + mask} B for header, pixels and mask and holds {len(blob)}")
    return f"{depth} bit bitmap"


def check_jpg(data):
    """JPEG walked segment by segment, against the specification.

    The tolerant readers are worth very little here and that is measured, not
    assumed (MVP-FORMATS.md 2.10). Of six deliberately broken files, GDI+ and
    exiftool called four of them fine - a flipped byte in the scan, bytes
    injected into the scan, a missing end marker and a file cut in half - and
    ffprobe accepted one whose signature was not even a JPEG signature. So
    this layer carries most of the weight for this format.

    What it asks that no reader here does: every segment length has to be
    consistent with where the next marker actually is, and nothing may follow
    the end of image marker.
    """
    if data[:2] != b"\xFF\xD8":
        fail("the file does not start with the start of image marker")
    if data[-2:] != b"\xFF\xD9":
        fail("the file does not end with the end of image marker")

    pos, segments, comments, comment_bytes = 2, 0, 0, 0
    scans, width, height = 0, None, None

    while pos + 1 < len(data):
        if data[pos] != 0xFF:
            fail(f"a marker was expected at offset {pos} and the file holds {data[pos]:#04x}")
        marker = data[pos + 1]

        if marker == 0xD8:
            fail(f"a second start of image marker at offset {pos}")
        if marker == 0xD9:
            pos += 2
            break
        if marker == 0x01 or 0xD0 <= marker <= 0xD7:
            # Markers that carry no payload at all.
            pos += 2
            continue

        if pos + 4 > len(data):
            fail(f"the segment at offset {pos} has no room for its length")
        length = struct.unpack(">H", data[pos + 2:pos + 4])[0]
        if length < 2:
            fail(f"the segment at offset {pos} declares a length of {length}, and the field counts itself")
        end = pos + 2 + length
        if end > len(data):
            fail(f"the segment at offset {pos} declares {length} B and the file ends after {len(data) - pos - 2}")

        segments += 1
        if marker == 0xFE:
            comments += 1
            comment_bytes += length - 2
        if marker in (0xC0, 0xC1, 0xC2, 0xC3) and length >= 7:
            height, width = struct.unpack(">HH", data[pos + 5:pos + 9])

        pos = end

        if marker == 0xDA:
            scans += 1
            # The entropy coded data has no length of its own. It ends at the
            # first marker that is neither a stuffed FF00 nor a restart.
            scan = pos
            while scan + 1 < len(data):
                if data[scan] != 0xFF:
                    scan += 1
                    continue
                nxt = data[scan + 1]
                if nxt == 0x00 or 0xD0 <= nxt <= 0xD7 or nxt == 0xFF:
                    scan += 2 if nxt != 0xFF else 1
                    continue
                break
            if scan + 1 >= len(data):
                fail("the scan runs to the end of the file without a closing marker")
            pos = scan

    if pos != len(data):
        fail(f"the end of image marker is at {pos} and {len(data) - pos} B follow it")
    if scans < 1:
        fail("there is no scan, so the file carries no image data")
    if width is None:
        fail("there is no frame header, so nothing says how large the picture is")
    ok(f"{width}x{height}, {segments} segments, {scans} scan(s), "
       f"{comments} comment(s) carrying {comment_bytes} B")


def check_tiff(data):
    # This layer earns more at TIFF than anywhere else, and that is measured
    # rather than assumed. On 2026-08-29 six deliberately broken files went
    # through five readers: a StripByteCounts announcing half the pixel data
    # was accepted by FOUR of them - Pillow, exiftool, WIC and GDI+ - and
    # caught only by x/image. A reader that decodes the image it can find does
    # not have to care that the directory lied about how much there was.
    if data[:2] != b"II":
        fail("the byte order mark is not II, and this generator writes little-endian only")
    if len(data) < 8:
        fail(f"the file is {len(data)} B and the header alone is 8 B")

    magic = struct.unpack("<H", data[2:4])[0]
    if magic != 42:
        fail(f"the magic number is {magic} and a TIFF says 42")

    ifd_at = struct.unpack("<I", data[4:8])[0]
    # TIFF 6.0: the directory "must begin on a word boundary", and a value
    # outside its entry "is expected to begin on a word boundary". Readers take
    # an odd one, so only a check written to the specification sees it (O342).
    if ifd_at % 2:
        fail(f"the directory starts on byte {ifd_at}, and TIFF 6.0 starts it on a word boundary")
    if ifd_at + 2 > len(data):
        fail(f"the directory is said to start at {ifd_at} and the file ends at {len(data)}")

    count = struct.unpack("<H", data[ifd_at:ifd_at + 2])[0]
    if count < 1:
        fail("the directory holds no entries")
    end = ifd_at + 2 + 12 * count + 4
    if end > len(data):
        fail(f"a directory of {count} entries runs to {end} and the file ends at {len(data)}")

    sizes = {1: 1, 2: 1, 3: 2, 4: 4, 5: 8, 7: 1}
    tags, previous, values_end = {}, -1, end
    for i in range(count):
        at = ifd_at + 2 + 12 * i
        tag, kind, n = struct.unpack("<HHI", data[at:at + 8])
        raw = data[at + 8:at + 12]
        # The specification requires ascending tag order and readers rely on
        # it. Nothing that merely decodes the picture would notice.
        if tag <= previous:
            fail(f"entry {i} has tag {tag} after tag {previous}, and a directory is in ascending order")
        previous = tag
        width = sizes.get(kind)
        if width is None:
            fail(f"entry {i} declares data type {kind}, which is not one this generator writes")
        total = width * n
        if total > 4:
            off = struct.unpack("<I", raw)[0]
            if off % 2:
                fail(f"the value of tag {tag} starts on byte {off}, and TIFF 6.0 starts it on a word boundary")
            if off + total > len(data):
                fail(f"the value of tag {tag} runs to {off + total} and the file ends at {len(data)}")
            value = data[off:off + total]
            values_end = max(values_end, off + total)
        else:
            value = raw[:total]
        tags[tag] = (kind, n, value)

    nxt = struct.unpack("<I", data[ifd_at + 2 + 12 * count:end])[0]
    if nxt != 0:
        fail(f"the directory points at another one at {nxt}, and this generator writes a single page")

    def one(tag, name):
        if tag not in tags:
            fail(f"the directory has no {name}")
        kind, n, value = tags[tag]
        if n != 1:
            fail(f"{name} has {n} values and it should have one")
        return struct.unpack("<H", value)[0] if kind == 3 else struct.unpack("<I", value)[0]

    width = one(256, "ImageWidth")
    height = one(257, "ImageLength")
    compression = one(259, "Compression")
    photometric = one(262, "PhotometricInterpretation")
    offset = one(273, "StripOffsets")
    samples = one(277, "SamplesPerPixel")
    counts = one(279, "StripByteCounts")

    if width < 1 or height < 1:
        fail(f"the picture is {width}x{height}")
    if compression != 1:
        fail(f"the directory declares compression {compression} and this generator writes none")
    if photometric != 2:
        fail(f"the directory declares photometric {photometric} and this generator writes RGB")
    if samples != 3:
        fail(f"the directory declares {samples} samples per pixel and this generator writes three")

    if 258 not in tags:
        fail("the directory has no BitsPerSample")
    bits = tags[258][2]
    if len(bits) != samples * 2:
        fail(f"BitsPerSample carries {len(bits)} B for {samples} samples")
    for i in range(samples):
        depth = struct.unpack("<H", bits[i * 2:i * 2 + 2])[0]
        if depth != 8:
            fail(f"sample {i} is {depth} bits and this generator writes eight")

    # The defect four readers of five let through: the directory saying the
    # pixels are one length while the geometry says another.
    expected = width * height * samples
    if counts != expected:
        fail(f"the directory says the pixels are {counts} B and {width}x{height} at {samples} bytes is {expected} B")
    if offset < 8:
        fail(f"the pixels are said to start at {offset}, inside the header")
    if offset + counts > len(data):
        fail(f"the pixels run to {offset + counts} and the file ends at {len(data)}")
    # The generator writes one of two layouts. A file nothing cuts has its
    # padding in front of the pixels and the directory right behind them, so
    # the pixels end where the directory begins. A file a damage will cut has
    # the directory and its values right behind the header, and the padding
    # split around the pixels (internal/format/tiff/cut.go). Anything else is a
    # file this generator does not write.
    if ifd_at == 8:
        if offset < values_end:
            fail(f"the pixels start at {offset}, inside the directory and its values, which run to {values_end}")
        layout = (f"the directory first, {offset - values_end} B in front of the pixels and "
                  f"{len(data) - offset - counts} B behind them")
    elif offset + counts == ifd_at:
        layout = f"gap {offset - 8} B"
    else:
        fail(f"the pixels end at {offset + counts} and the directory begins at {ifd_at}")

    ok(f"{width}x{height}, {samples * 8} bit, uncompressed, {layout}, "
       f"{count} entries in one directory, byte counts agree with the geometry")


def check_webp(data):
    if data[:4] != b"RIFF" or data[8:12] != b"WEBP":
        fail("the signature is not a WebP signature")
    if len(data) < 20:
        fail(f"the file is {len(data)} B and the container alone needs 20 B")

    declared = struct.unpack("<I", data[4:8])[0]
    # Everything the RIFF size covers, plus whatever sits after it. This
    # generator puts one to seven bytes there on purpose, because a chunk
    # block always costs an even number and half of every size would
    # otherwise be unreachable. More than seven means the padding went to the
    # wrong place, which no viewer would ever complain about.
    payload_end = 8 + declared
    if payload_end > len(data):
        fail(f"the header says the payload runs to {payload_end} and the file is {len(data)} B")
    trailing = len(data) - payload_end
    if trailing > 7:
        fail(f"{trailing} B sit after the RIFF payload, and only the odd byte belongs there - "
             "the bulk of the padding belongs in a chunk")

    pos, chunks = 12, []
    while pos + 8 <= payload_end:
        tag = data[pos:pos + 4]
        size = struct.unpack("<I", data[pos + 4:pos + 8])[0]
        end = pos + 8 + size
        if end > payload_end:
            fail(f"the chunk {tag.decode('latin1')!r} says {size} B and only "
                 f"{payload_end - pos - 8} B are left")
        chunks.append((tag, pos + 8, size))
        pos = end + (size & 1)

    if pos != payload_end:
        fail(f"the chunks end at {pos} and the payload ends at {payload_end}")
    tags = [t for t, _, _ in chunks]
    seen = [t.decode("latin1") for t in tags]
    if tags.count(b"VP8L") != 1 or b"VP8 " in tags:
        fail(f"the file carries the chunks {seen}, and a still lossless WebP has one VP8L chunk")
    picture = tags.index(b"VP8L")
    _, at, size = chunks[picture]
    # The signature byte and the four that carry the picture's size come
    # first. A chunk shorter than that has no header to read, and reading it
    # anyway would take the next chunk's bytes, or none, for it.
    if size < 5:
        fail(f"the VP8L chunk carries {size} B and its header alone is 5 B")
    if data[at] != 0x2F:
        fail("the lossless stream does not start with its signature byte")
    bits = struct.unpack("<I", data[at + 1:at + 5])[0]
    width, height = (bits & 0x3FFF) + 1, ((bits >> 14) & 0x3FFF) + 1

    # RFC 9649 has the simple format carry the VP8L chunk and nothing in front
    # of it (section 2.6), and lets unknown chunks of the extended one, which
    # opens with a VP8X chunk, appear out of order (section 2.7). The generator
    # writes the extended format only for a file a damage will cut, with
    # padding in front of the picture (internal/format/webp/cut.go). Eight
    # decoders of ten refuse a chunk in front of the picture without the VP8X
    # (docs/TRUNCATE-2026-11-11.md section 15.3).
    if b"VP8X" in tags:
        if tags.index(b"VP8X") != 0 or tags.count(b"VP8X") != 1:
            fail(f"the chunks are {seen}, and the VP8X chunk stands first and once")
        _, at, size = chunks[0]
        if size != 10:
            fail(f"the VP8X chunk is {size} B and it carries 10")
        if data[at:at + 4] != bytes(4):
            fail("the VP8X chunk claims a colour profile, alpha, metadata or animation the file does not carry")
        canvas = (int.from_bytes(data[at + 4:at + 7], "little") + 1, int.from_bytes(data[at + 7:at + 10], "little") + 1)
        if canvas != (width, height):
            fail(f"the VP8X canvas is {canvas[0]}x{canvas[1]} and the picture is {width}x{height}")
        form, private = "extended", len(tags) - 2
    else:
        if picture != 0:
            fail(f"the chunks are {seen}: something stands in front of the picture without a VP8X chunk first")
        form, private = "simple", len(tags) - 1

    ok(f"riff {declared} B, {form} format, chunks {seen}, {private} private, {trailing} B after the payload")
