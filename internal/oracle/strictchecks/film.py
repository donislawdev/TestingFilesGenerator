"""Structural checks of sound and film: wav, webm and mp4."""

import struct

from strictchecks.boxes import iso_boxes
from strictchecks.verdict import fail, ok


def check_wav(data):
    if data[:4] != b"RIFF" or data[8:12] != b"WAVE":
        fail("this is not a RIFF WAVE file")

    declared = struct.unpack("<I", data[4:8])[0]
    actual = len(data) - 8
    if declared != actual:
        fail(f"the RIFF header declares {declared} B after itself and the file holds {actual}")

    pos, seen, total = 12, [], 0
    while pos + 8 <= len(data):
        kind = data[pos:pos + 4]
        length = struct.unpack("<I", data[pos + 4:pos + 8])[0]
        body_end = pos + 8 + length
        if body_end > len(data):
            fail(f"chunk {kind!r} declares {length} B and runs past the end")
        seen.append(kind.decode("latin1").strip())
        total += 1
        pos = body_end
        # A chunk of odd length is padded to an even boundary, except when it
        # is the last one in the file.
        if length % 2 and pos < len(data):
            if data[pos:pos + 1] != b"\x00":
                fail(f"chunk {kind!r} has an odd length and is not followed by an alignment byte")
            pos += 1

    if pos != len(data):
        fail(f"the chunks end at {pos} and the file is {len(data)} B")
    if "fmt" not in seen:
        fail("there is no format chunk")
    if "data" not in seen:
        fail("there is no data chunk")
    ok(f"{total} chunks: {', '.join(seen)}")


def ebml_vint(data, at, keep_marker):
    """A Matroska variable length number: an element ID with its marker, or a
    size without it. RFC 9559 section 4."""
    if at >= len(data):
        fail(f"the file ends at {at} where an element should start")
    first = data[at]
    length = 1
    mask = 0x80
    while length <= 8 and not first & mask:
        length += 1
        mask >>= 1
    if length > 8 or at + length > len(data):
        fail(f"a variable length number at {at} runs past the end")
    value = first if keep_marker else first & (0xFF >> length)
    for b in data[at + 1:at + length]:
        value = value << 8 | b
    return value, length


def ebml_elements(data, start, stop):
    """Every element between start and stop, each one ending where the next
    starts and the last one ending exactly at stop."""
    at = start
    while at < stop:
        ident, n = ebml_vint(data, at, True)
        size, m = ebml_vint(data, at + n, False)
        body = at + n + m
        if body + size > stop:
            fail(f"element {ident:#x} at {at} says {size} B and {stop - body} remain inside its parent")
        yield ident, at, body, body + size
        at = body + size


def av1_size(sample, at):
    """The length an OBU states behind its header, and the bytes that state it."""
    size = 0
    for i in range(1, 9):
        if at + i >= len(sample):
            fail("an OBU size runs past its sample")
        size |= (sample[at + i] & 0x7F) << 7 * (i - 1)
        if not sample[at + i] & 0x80:
            return size, i
    return fail("an OBU size longer than the eight bytes AV1 allows")


def av1_frame(payload):
    """What a frame header asks for: a slot shown again, or the slots its
    picture fills and whether they may be shown."""
    # Every field read here sits in the first three bytes.
    bits = int.from_bytes(payload[:3].ljust(3, b"\0"), "big")
    left = 24

    def take(n):
        nonlocal left
        left -= n
        return bits >> left & ((1 << n) - 1)

    if take(1):
        return "show", take(3)
    frame_type, shown = take(2), take(1)
    showable = frame_type != 0 if shown else take(1)
    if frame_type == 0 and shown:
        return "fill", 0xFF, False
    take(3)  # error_resilient_mode, disable_cdf_update, frame_size_override_flag
    return "fill", take(8), bool(showable)


def av1_frames(sample):
    """The frame headers of one sample, under the sequence header this
    generator writes: no frame ids, no order hint, screen content off."""
    frames = []
    at = 0
    while at < len(sample):
        header = sample[at]
        if header & 0x80 or header & 0x04 or not header & 0x02:
            fail(f"an OBU header {header:#04x} with the forbidden bit, an extension or no size")
        kind = header >> 3 & 0xF
        size, used = av1_size(sample, at)
        payload = sample[at + 1 + used:at + 1 + used + size]
        if len(payload) != size:
            fail(f"an OBU of type {kind} says {size} B and its sample has {len(payload)}")
        at += 1 + used + size
        if kind == 2:
            fail("a temporal delimiter inside a sample, which the AV1 mappings of Matroska and of ISO base media both leave out")
        if kind in (3, 6):
            frames.append(av1_frame(payload))
        elif kind != 1:
            fail(f"an OBU of type {kind} in a block")
    return frames


def av1_shown(slots, frames, what):
    """Follows one sample through the eight slots a decoder keeps, and refuses
    a slot shown again that holds no picture meant for it."""
    for frame in frames:
        if frame[0] == "show":
            if not slots[frame[1]]:
                fail(f"{what} shows slot {frame[1]}, which holds nothing that may be shown again")
            continue
        for slot in range(8):
            if frame[1] >> slot & 1:
                slots[slot] = frame[2]


def webm_segment(data):
    """Where the one segment of the file starts and ends."""
    top = list(ebml_elements(data, 0, len(data)))
    if len(top) != 2 or top[0][0] != 0x1A45DFA3 or top[1][0] != 0x18538067:
        fail("the file is not an EBML header followed by one segment reaching its end")
    header_ids = {i: data[b:e] for i, _, b, e in ebml_elements(data, top[0][2], top[0][3])}
    if header_ids.get(0x4282) != b"webm":
        fail(f"the DocType is {header_ids.get(0x4282)!r} and a WebM says webm")
    return top[1][2], top[1][3]


def webm_padded(ids):
    """Which elements of the segment are padding, each where this generator pads."""
    first_cluster = ids.index(0x1F43B675) if 0x1F43B675 in ids else len(ids)
    padded = [i for i, ident in enumerate(ids) if ident == 0xEC]
    if not ids or ids[-1] != 0x1C53BB6B or not padded or \
            any(i != first_cluster - 1 and i != len(ids) - 2 for i in padded):
        fail("the segment does not end in the Cues with a Void right before them, right before the first cluster "
             "or both, which is where this generator pads")
    return padded


def webm_seeks(data, body, stop, at_offset):
    """How many elements the SeekHead names, each found where it says."""
    seeks = 0
    for _, _, sb, se in ebml_elements(data, body, stop):
        fields = {i: data[b:e] for i, _, b, e in ebml_elements(data, sb, se)}
        if 0x53AB not in fields or 0x53AC not in fields:
            fail("a Seek without the ID or the position it names")
        target = int.from_bytes(fields[0x53AB], "big")
        where = int.from_bytes(fields[0x53AC], "big")
        if at_offset.get(where) != target:
            fail(f"the SeekHead points at {where} for {target:#x} and finds {at_offset.get(where)}")
        seeks += 1
    return seeks


def webm_blocks(data, body, stop, place):
    """The blocks of one cluster, as (time, key frame or not, sample, place)."""
    blocks, cluster_ts = [], None
    for ci, _, cb, ce in ebml_elements(data, body, stop):
        if ci == 0xE7:
            cluster_ts = int.from_bytes(data[cb:ce], "big")
            continue
        if ci != 0xA3:
            fail(f"a cluster holds element {ci:#x}")
        if cluster_ts is None:
            fail("a block before its cluster's Timestamp, which this generator writes first")
        if ce - cb < 4:
            fail(f"a SimpleBlock of {ce - cb} B, shorter than its track, time and flags")
        if data[cb] != 0x81:
            fail("a block on a track other than 1")
        rel = int.from_bytes(data[cb + 1:cb + 3], "big", signed=True)
        blocks.append((cluster_ts + rel, bool(data[cb + 3] & 0x80), data[cb + 4:ce], place))
    return blocks


def webm_cues(data, body, stop):
    """The cue points, as (time, the cluster each points at)."""
    cues = []
    for _, _, pb, pe in ebml_elements(data, body, stop):
        point = {i: (b, e) for i, _, b, e in ebml_elements(data, pb, pe)}
        if 0xB3 not in point or 0xB7 not in point:
            fail("a cue point without its time or its track position")
        when = int.from_bytes(data[point[0xB3][0]:point[0xB3][1]], "big")
        where = {i: data[b:e] for i, _, b, e in ebml_elements(data, *point[0xB7])}
        cues.append((when, int.from_bytes(where.get(0xF1, b""), "big")))
    return cues


def check_webm(data):
    """A WebM film as this generator writes it, read without its code.

    The questions are the ones a film can get wrong while every frame still
    plays: the segment ends where the file does, with the Cues last and its
    padding in a Void right before them (docs/WIDEO-2026-10-06.md section
    15), right before the first cluster - a film laid out for a cut
    (docs/TRUNCATE-2026-11-11.md section 14) - or in both, the SeekHead points
    at what it names, every block is whole AV1 with no temporal delimiter,
    nothing shows a picture that may not be shown again (section 9.2), and the
    Cues point at the key frames and nothing else.
    """
    seg_start, seg_end = webm_segment(data)
    children = list(ebml_elements(data, seg_start, seg_end))
    padded = webm_padded([c[0] for c in children])
    at_offset = {at - seg_start: ident for ident, at, _, _ in children}

    blocks, cues, seeks = [], [], 0
    for ident, at, body, stop in children:
        if ident == 0x114D9B74:
            seeks += webm_seeks(data, body, stop, at_offset)
        elif ident == 0x1F43B675:
            blocks += webm_blocks(data, body, stop, at - seg_start)
        elif ident == 0x1C53BB6B:
            cues += webm_cues(data, body, stop)
    if seeks != 3:
        fail(f"the SeekHead names {seeks} elements and this generator writes three")
    if not blocks:
        fail("the film holds no frames")

    slots = [False] * 8
    for number, (_, _, sample, _) in enumerate(blocks):
        av1_shown(slots, av1_frames(sample), f"frame {number}")

    keys = [(ts, cluster) for ts, key, _, cluster in blocks if key]
    if [ts for ts, _ in keys] != [ts for ts, _ in cues] or [c for _, c in keys] != [p for _, p in cues]:
        fail(f"the Cues name {len(cues)} points and the film has {len(keys)} key frames, not at the same places")
    ok(f"{len(blocks)} frames, {len(keys)} key frames, every one in the Cues, padding in {len(padded)} Void")


def iso_child(data, start, end, name, depth="the movie box"):
    """The one box called name between start and end."""
    found = [(b, e) for n, b, e in iso_boxes(data, start, end) if n == name]
    if len(found) != 1:
        fail(f"{depth} holds {len(found)} {name.decode('latin1')!r} boxes and a film has one")
    return found[0]


def u32(data, at):
    return struct.unpack(">I", data[at:at + 4])[0]


def mp4_entries(data, tables, name, head, size):
    """The entries of one sample table, each size bytes, after head bytes that
    end in their count - refused unless the box is exactly that long, so no
    count a file states is read past the box that states it."""
    b, e = tables[name]
    if e - b < head:
        fail(f"{name.decode()} is {e - b} B, shorter than its own header")
    count = u32(data, b + head - 4)
    if e - b != head + size * count:
        fail(f"{name.decode()} says {count} entries and is {e - b} B long")
    return [data[b + head + size * i:b + head + size * (i + 1)] for i in range(count)]


def mp4_chunks(data, tables):
    """Where every chunk starts, and the runs of chunks of one length each."""
    wide = b"co64" in tables
    if wide == (b"stco" in tables):
        fail("the sample tables carry both stco and co64, or neither")
    places = [int.from_bytes(x, "big") for x in mp4_entries(data, tables, b"co64" if wide else b"stco", 8, 8 if wide else 4)]

    chunk_runs = [(int.from_bytes(x[:4], "big"), int.from_bytes(x[4:8], "big")) for x in mp4_entries(data, tables, b"stsc", 8, 12)]
    if not chunk_runs or chunk_runs[0][0] != 1:
        fail("stsc does not start at the first chunk")
    if any(a[0] >= b[0] for a, b in zip(chunk_runs, chunk_runs[1:])):
        fail("stsc lists its runs out of order")
    return places, chunk_runs


def mp4_starts(places, chunk_runs, lengths):
    """Where every sample starts, out of the chunks that hold them."""
    # One forward walk over the runs, not a search of them for every chunk -
    # a film of irregular intervals has nearly a run per chunk.
    count, starts, run = len(lengths), [], 0
    for c, at in enumerate(places):
        while run + 1 < len(chunk_runs) and chunk_runs[run + 1][0] <= c + 1:
            run += 1
        for _ in range(chunk_runs[run][1]):
            if len(starts) == count:
                fail(f"the chunks hold more samples than the {count} stsz lists")
            starts.append(at)
            at += lengths[len(starts) - 1]
    if len(starts) != count:
        fail(f"the chunks hold {len(starts)} samples and stsz lists {count}")
    return starts


def mp4_tables(data, stbl):
    """The sample tables, read into the length, the place and the dependency
    of every sample, and the sync samples."""
    tables = {n: (b, e) for n, b, e in iso_boxes(data, *stbl)}
    for name in (b"stsd", b"stts", b"stss", b"sdtp", b"stsc", b"stsz"):
        if name not in tables:
            fail(f"the sample tables have no {name.decode()!r}, which this generator always writes")
    b, e = tables[b"stsz"]
    if e - b < 12 or u32(data, b + 4) != 0:
        fail("stsz gives every sample one length, and this generator lists each")
    lengths = [int.from_bytes(x, "big") for x in mp4_entries(data, tables, b"stsz", 12, 4)]
    count = len(lengths)

    runs = [(int.from_bytes(x[:4], "big"), int.from_bytes(x[4:], "big")) for x in mp4_entries(data, tables, b"stts", 8, 8)]
    if sum(n for n, _ in runs) != count or any(d != 1 for _, d in runs):
        fail(f"stts covers {sum(n for n, _ in runs)} samples, not each of the {count} one tick long")
    starts = mp4_starts(*mp4_chunks(data, tables), lengths)

    b, e = tables[b"sdtp"]
    if e - b != 4 + count:
        fail(f"sdtp is {e - b - 4} B for {count} samples")
    depends = [data[b + 4 + i] >> 4 & 3 for i in range(count)]
    syncs = [int.from_bytes(x, "big") for x in mp4_entries(data, tables, b"stss", 8, 4)]
    return lengths, starts, depends, syncs


def mp4_outline(data):
    """Where the movie box and the media data stand, in a file laid out the
    way this generator lays it out."""
    top = list(iso_boxes(data, 0, len(data)))
    names = [n for n, _, _ in top]
    media = names.index(b"mdat") if b"mdat" in names else -1
    if names[:2] != [b"ftyp", b"moov"] or media < 2 or b"free" not in names or \
            any(n != b"free" for i, n in enumerate(names[2:], 2) if i != media):
        fail(f"the file is {[n.decode('latin1') for n in names]} and this generator writes ftyp, moov and mdat with "
             "free boxes in front of mdat, behind it or both")
    _, fb, fe = top[0]
    brands = [data[at:at + 4] for at in range(fb + 8, fe, 4)]
    if b"av01" not in brands:
        fail("av01 is not among the compatible brands, which the AV1 binding requires (section 2.1)")
    return top[1][1:], top[media][1:]


def mp4_end_to_end(starts, lengths, media):
    """The samples follow one another from the first byte of the media data to
    its last."""
    at, end = media
    for i, (start, length) in enumerate(zip(starts, lengths)):
        if start != at:
            fail(f"sample {i + 1} starts at {start} and the one before it ended at {at}")
        at += length
    if at != end:
        fail(f"the samples end at {at} and the media data at {end}")


def mp4_picture(what, sample, frames, depends):
    """Whether one sample is a key frame, after what is said of it is held
    against what it holds."""
    key = any(f[0] == "fill" and f[1] == 0xFF for f in frames)
    if key and (sample[0] >> 3 & 0xF != 1 or frames[0] != ("fill", 0xFF, False)):
        fail(f"{what} is a key frame without the sequence header first")
    intra = any(f[0] == "fill" for f in frames)
    if depends != (2 if intra else 1):
        fail(f"sdtp says {what} depends {'on others' if depends == 1 else 'on none'} and it {'codes' if intra else 'shows'} a picture")
    return key


def mp4_pictures(data, starts, lengths, depends):
    """The samples that are key frames, after every sample is read the way a
    decoder would read it."""
    slots, keys = [False] * 8, []
    for i, (start, length) in enumerate(zip(starts, lengths)):
        what, sample = f"sample {i + 1}", data[start:start + length]
        frames = av1_frames(sample)
        if mp4_picture(what, sample, frames, depends[i]):
            keys.append(i + 1)
        av1_shown(slots, frames, what)
    return keys


def check_mp4(data):
    """An MP4 film as this generator writes it, read without its code.

    The questions a film can get wrong while every frame still plays
    (docs/MP4-2026-10-07.md): the boxes cover the file with the free boxes
    last, right in front of the media data - a film laid out for a cut
    (docs/TRUNCATE-2026-11-11.md section 14) - or both, and with at least
    one, the sample tables agree with the media data byte for byte - the
    samples follow one another from its first byte to its last - every sync
    sample opens with the sequence header and a shown key frame and every key
    frame is a sync sample (AV1 binding section 2.4), sdtp says which samples
    depend on none, and nothing shows a picture that may not be shown again
    (docs/WIDEO-2026-10-06.md section 9.2).
    """
    movie, media = mp4_outline(data)
    trak = iso_child(data, *movie, b"trak")
    mdia = iso_child(data, *trak, b"mdia", "the track")
    minf = iso_child(data, *mdia, b"minf", "the media box")
    stbl = iso_child(data, *minf, b"stbl", "the media information")
    lengths, starts, depends, syncs = mp4_tables(data, stbl)
    if not lengths:
        fail("the film holds no frames")
    mp4_end_to_end(starts, lengths, media)
    keys = mp4_pictures(data, starts, lengths, depends)
    if keys != syncs:
        fail(f"stss names {len(syncs)} sync samples and the film has {len(keys)} key frames, not the same ones")
    ok(f"{len(lengths)} frames, {len(keys)} key frames, every one a sync sample, the tables agree with the media data")
