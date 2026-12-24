"""Structural checks of the archives, zip and targz."""

import struct
import zlib

from strictchecks.verdict import fail, ok


def check_zip(data):
    entries, comment_len = zip_structure(data)
    ok(f"{entries} entries, comment {comment_len} B")


def zip_local(data, name, local, packed, cd_at):
    """The local header the central directory sends an entry to: it is there,
    it names the same entry, and its data ends before the directory starts."""
    if local + 30 > cd_at or data[local:local + 4] != b"PK\x03\x04":
        fail(f"the central directory sends {name!r} to offset {local}, "
             f"where there is no local file header")
    local_name_len, local_extra_len = struct.unpack("<HH", data[local + 26:local + 30])
    local_name = data[local + 30:local + 30 + local_name_len]
    if local_name != name:
        fail(f"the local header at {local} names {local_name!r} "
             f"and the central directory names {name!r}")
    data_end = local + 30 + local_name_len + local_extra_len + packed
    if data_end > cd_at:
        fail(f"the data of {name!r} runs from {local} to {data_end}, "
             f"past the start of the central directory at {cd_at}")


def zip_structure(data):
    """The archive as the specification lays it out, walked from its end.

    The end of central directory record says where the central directory is
    and how many entries it holds. Every entry there says where its local
    header is, and that has to be a local header carrying the same name, with
    its data ending before the central directory starts. Reading the end alone
    took an archive whose first bytes were zeroed (measured 2026-11-09): every
    record read from the end was intact, and the local header a reader needs
    to reach the data was gone.

    Shared with the Office packages, which are ZIP archives first.
    Returns the number of entries and the length of the archive comment.
    """
    end = data.rfind(b"PK\x05\x06")
    if end < 0 or end + 22 > len(data):
        fail("there is no end of central directory record")
    comment_len = struct.unpack("<H", data[end + 20:end + 22])[0]
    if end + 22 + comment_len != len(data):
        fail(f"the comment declares {comment_len} B and {len(data) - end - 22} follow the record")
    entries = struct.unpack("<H", data[end + 10:end + 12])[0]
    cd_size, cd_at = struct.unpack("<II", data[end + 12:end + 20])
    if data[cd_at:cd_at + 4] != b"PK\x01\x02":
        fail(f"the central directory should start at {cd_at} and does not")
    if cd_at + cd_size != end:
        fail(f"the central directory is {cd_size} B from {cd_at}, so it ends at "
             f"{cd_at + cd_size}, and the end record is at {end}")

    pos = cd_at
    for number in range(1, entries + 1):
        if pos + 46 > end or data[pos:pos + 4] != b"PK\x01\x02":
            fail(f"central directory entry {number} of {entries} should start at {pos} and does not")
        packed = struct.unpack("<I", data[pos + 20:pos + 24])[0]
        name_len, extra_len, note_len = struct.unpack("<HHH", data[pos + 28:pos + 34])
        local = struct.unpack("<I", data[pos + 42:pos + 46])[0]
        name = data[pos + 46:pos + 46 + name_len]
        pos += 46 + name_len + extra_len + note_len
        if pos > end:
            fail(f"central directory entry {number} of {entries} runs past the end record at {end}")
        zip_local(data, name, local, packed, cd_at)

    if pos != end:
        fail(f"the {entries} central directory entries end at {pos} and the end record is at {end}")
    return entries, comment_len


def gzip_header_end(data):
    """Where the deflate stream starts, per RFC 1952 section 2.3.

    Walked by hand rather than handed to the gzip module, because the module
    skips these fields without checking that they are terminated inside the
    file - which is exactly the class of defect this layer exists to catch.
    Returns the offset and the header comment.
    """
    if data[:2] != b"\x1f\x8b":
        fail("there is no gzip magic at the start of the file")
    if data[2] != 8:
        fail(f"the compression method is {data[2]} and deflate is 8")
    flg = data[3]
    if flg & 0xE0:
        fail(f"reserved bits are set in the flag byte ({flg:#04x})")

    at = 10
    if flg & 0x04:
        if at + 2 > len(data):
            fail("the extra field length runs past the end of the file")
        xlen = struct.unpack("<H", data[at:at + 2])[0]
        at += 2 + xlen
    if flg & 0x08:
        end = data.find(b"\x00", at)
        if end < 0:
            fail("the original name field is not terminated")
        at = end + 1
    comment = b""
    if flg & 0x10:
        end = data.find(b"\x00", at)
        if end < 0:
            fail("the header comment is not terminated")
        comment = data[at:end]
        at = end + 1
    if flg & 0x02:
        at += 2
    if at > len(data):
        fail("the gzip header runs past the end of the file")
    return at, comment


def tar_entries(tar):
    """Every ustar header, with its stored checksum verified.

    The checksum is the reason this is here. Readers accept a header whose
    checksum is wrong - GNU tar warns and carries on - so a header corrupted in
    a way that leaves the sizes intact passes a listing and fails here.
    """
    if len(tar) % 512:
        fail(f"the tar stream is {len(tar)} B, which is not whole 512 B blocks")
    if len(tar) < 1024 or tar[-1024:] != b"\x00" * 1024:
        fail("the tar stream does not end with two zero blocks")

    entries = []
    at = 0
    limit = len(tar) - 1024
    while at < limit:
        head = tar[at:at + 512]
        if head[257:263] != b"ustar\x00":
            fail(f"the header at {at} does not carry the ustar magic")

        stored = head[148:156].split(b"\x00")[0].split(b" ")[0]
        try:
            claimed = int(stored, 8)
        except ValueError:
            fail(f"the header at {at} has an unreadable checksum field")
        # The checksum is computed with its own eight bytes read as spaces.
        actual = sum(head[:148]) + sum(head[156:]) + 8 * 32
        if claimed != actual:
            fail(f"the header at {at} claims checksum {claimed} and its bytes add up to {actual}")

        name = head[:100].split(b"\x00")[0].decode("ascii", "replace")
        raw = head[124:136].split(b"\x00")[0].strip()
        try:
            size = int(raw, 8) if raw else 0
        except ValueError:
            fail(f"the entry {name} has an unreadable size field")
        entries.append((name, size))
        at += 512 + (size + 511) // 512 * 512

    if at != limit:
        fail(f"the entries end at {at} and the end of archive marker starts at {limit}")
    return entries


def check_targz(data):
    at, comment = gzip_header_end(data)

    stream = zlib.decompressobj(-zlib.MAX_WBITS)
    try:
        tar = stream.decompress(data[at:]) + stream.flush()
    except zlib.error as exc:
        fail(f"the deflate stream does not decompress: {exc}")

    # Measured 2026-08-04: four readers out of five refuse a file with anything
    # after the stream, so the trailer has to be the last eight bytes and there
    # has to be nothing behind it.
    trailer = stream.unused_data
    if len(trailer) != 8:
        fail(f"exactly 8 B of trailer should follow the stream and {len(trailer)} B do")
    crc, isize = struct.unpack("<II", trailer)
    if crc != zlib.crc32(tar) & 0xFFFFFFFF:
        fail("the CRC32 in the trailer does not match the data it covers")
    if isize != len(tar) & 0xFFFFFFFF:
        fail(f"the trailer says {isize} B uncompressed and the stream holds {len(tar)}")

    entries = tar_entries(tar)
    if b"\x00" in comment:
        fail("the header comment holds a zero byte, which ends the field early")
    ok(f"{len(entries)} entries, comment {len(comment)} B, tar {len(tar)} B")
