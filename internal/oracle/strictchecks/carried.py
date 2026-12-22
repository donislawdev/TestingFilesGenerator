"""Pictures carried inside another file, each judged by the check of its own format."""

import re

from strictchecks.boxes import check_avif, check_jxl
from strictchecks.markup import check_svg
from strictchecks.pictures import check_bmp, check_gif, check_ico, check_jpg, check_png, check_tiff, check_webp
from strictchecks.verdict import Verdict, fail


# Every picture format and its check, which is every kind of picture another
# file may carry.
PICTURES = {"png": check_png, "bmp": check_bmp, "gif": check_gif, "ico": check_ico, "jpg": check_jpg,
            "tiff": check_tiff, "webp": check_webp, "avif": check_avif, "jxl": check_jxl, "svg": check_svg}


def inline_size(word):
    """A size as a recipe writes it, in units of 1024 or as a byte count."""
    match = re.fullmatch(r"([0-9]{1,15})(b|kb|mb|gb)?", word.lower())
    if not match:
        fail(f"the check was told inline_size={word!r}, which is not a size this tool takes")
    return int(match.group(1)) * {None: 1, "b": 1, "kb": 1024, "mb": 1024 ** 2, "gb": 1024 ** 3}[match.group(2)]


def picture_verdict(kind, n, raw):
    """One picture judged by its own format's check, and only a failure passed on.

    A check that stops on an exception is not caught here. Until 2026-11-09 it
    was, and given as a verdict about the picture (review of #178, a PNG whose
    last chunk ran to the very end). That check now refuses such a PNG itself,
    and an exception left anywhere is a fault in the checker. It has to show
    as one (CRASH in --batch), because a crash counted as a refusal is how a
    broken checker passes for a working one."""
    try:
        PICTURES[kind](raw)
    except Verdict as said:
        if said.word != "OK":
            fail(f"picture {n} is not a good {kind} file: {said.reason}")
        return
    fail(f"the {kind} check gave no verdict on picture {n}")
