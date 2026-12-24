"""Structural checks of the Office packages: docx, xlsx and pptx."""

import io
import zlib

from strictchecks.archives import zip_structure
from strictchecks.verdict import fail, ok


OPC_NS_CT = "{http://schemas.openxmlformats.org/package/2006/content-types}"
OPC_NS_REL = "{http://schemas.openxmlformats.org/package/2006/relationships}"


# Measured 2026-08-19: a reader stops accepting the package above this.
OPC_COMMENT_LIMIT = 512


def opc_open(data):
    import zipfile
    try:
        return zipfile.ZipFile(io.BytesIO(data))
    except Exception as exc:
        fail("the package is not a readable ZIP: %s" % exc)


def opc_tree(z, name, broken):
    """One part read as XML, or a verdict that opens with broken."""
    import xml.etree.ElementTree as ET
    try:
        return ET.fromstring(opc_part(z, name))
    except ET.ParseError as exc:
        fail("%s: %s" % (broken, exc))


def opc_typed(z, names):
    """Every part named by the content types is there, and every part has a type."""
    types = opc_tree(z, "[Content_Types].xml", "[Content_Types].xml is not well formed")
    defaults = {e.get("Extension", "").lower(): e.get("ContentType")
                for e in types.findall(OPC_NS_CT + "Default")}
    overrides = {e.get("PartName"): e.get("ContentType")
                 for e in types.findall(OPC_NS_CT + "Override")}

    for part, ct in overrides.items():
        if part.lstrip("/") not in names:
            fail("the content types name %s and the package does not hold it" % part)
        if not ct:
            fail("the content types give %s no type" % part)

    # Every part needs a type, from an override or from its extension. The
    # reader measured here does not check this - the specification does.
    for name in names:
        ext = name.rsplit(".", 1)[-1].lower() if "." in name else ""
        if not name.endswith("/") and ("/" + name) not in overrides and ext not in defaults:
            fail("the part %s has no content type, by override or by extension" % name)


def opc_linked(z, names):
    """Relationship targets exist, or a reader follows a link to nothing."""
    for name in names:
        if not name.endswith(".rels"):
            continue
        base = name.rsplit("_rels/", 1)[0]
        rels = opc_tree(z, name, "the part %s is not well formed XML" % name)
        for rel in rels.findall(OPC_NS_REL + "Relationship"):
            if rel.get("TargetMode") == "External":
                continue
            resolved = opc_resolve(base, rel.get("Target", ""))
            if resolved not in names:
                fail("%s points at %s and the package does not hold it"
                     % (name, resolved))


def opc_check(data, roots, kind, key):
    """Checks every OOXML package has to pass, whatever is inside it.

    Written to the packaging specification rather than to what a viewer will
    put up with. Two of these were found the hard way and neither is visible to
    a ZIP tool: an entry carrying its sizes after the data instead of in the
    header, which LibreOffice's Writer and Impress filters refuse while its Calc
    filter accepts, and an archive comment above 512 B, which every ZIP reader
    accepts and no OOXML reader does.
    """
    # The ZIP layer first, the same walk a plain archive gets. Python's own
    # reader finds the central directory by searching back from the end, so
    # bytes after the comment and a local header that is not there both reach
    # the checks below unnoticed, or stop them with an exception instead of a
    # verdict (measured 2026-11-09).
    zip_structure(data)
    z = opc_open(data)
    names = [i.filename for i in z.infolist()]

    if len(z.comment) > OPC_COMMENT_LIMIT:
        fail("the archive comment is %d B and a reader stops at %d B"
             % (len(z.comment), OPC_COMMENT_LIMIT))

    for info in z.infolist():
        if info.flag_bits & 0x08:
            fail("the entry %s carries its sizes after the data instead of in "
                 "the header, which an Office reader refuses" % info.filename)

    if "[Content_Types].xml" not in names:
        fail("there is no [Content_Types].xml, so nothing says what the parts are")
    if "_rels/.rels" not in names:
        fail("there is no _rels/.rels, so nothing points at the document")

    opc_typed(z, names)
    for name in names:
        if name.endswith((".xml", ".rels")):
            opc_tree(z, name, "the part %s is not well formed XML" % name)
    opc_linked(z, names)

    for want in roots:
        if want not in names:
            fail("a %s needs %s and the package does not hold it" % (kind, want))

    padding = [i for i in z.infolist() if i.filename.startswith("tfg/")]
    pad = padding[0].file_size if padding else 0
    try:
        read = OPC_READERS[key](data)
    except Exception as exc:
        # A reader refusing the package is a verdict about the package, and it
        # has to read as one. Letting the exception out gave a stack trace and
        # "the checker said nothing useful", which names the wrong culprit. A
        # verdict the reader's own function gives is no Exception, and passes.
        fail("an independent reader would not read the package: %s: %s"
             % (type(exc).__name__, str(exc)[:120]))
    ok("%s, %d parts, %d B of padding, comment %d B, %s"
       % (kind, len(names), pad, len(z.comment), read))


def opc_part(z, name):
    """The bytes of one part, or a verdict when the archive will not give them.

    A part whose checksum does not match, whose compressed data ends early, or
    whose compression method no reader knows is a defect in the package, and
    it has to read as one rather than as a stack trace from the ZIP reader.
    Office packages are written with deflate or stored entries only.

    Any other method is named here rather than left to the ZIP reader, whose
    words for it differ between versions: 3.14 says the method is not
    supported, 3.15 that the central directory and the local header disagree
    (measured on 2026-12-15).
    """
    import zipfile
    method = z.getinfo(name).compress_type
    if method not in (zipfile.ZIP_STORED, zipfile.ZIP_DEFLATED):
        fail("the part %s cannot be read from the archive: its compression method is %d, "
             "and an Office package uses 0 (stored) or 8 (deflate)" % (name, method))
    try:
        return z.read(name)
    except (zipfile.BadZipFile, zlib.error, EOFError, NotImplementedError) as exc:
        fail("the part %s cannot be read from the archive: %s" % (name, exc))


def opc_resolve(base, target):
    """Turns a relationship target into a path inside the package."""
    import posixpath
    if target.startswith("/"):
        return target.lstrip("/")
    return posixpath.normpath(posixpath.join(base, target)).replace("\\", "/")


def docx_read(data):
    """How many paragraphs python-docx reads."""
    try:
        from docx import Document
    except ImportError:
        return "no reader: python-docx"
    texts = [p.text for p in Document(io.BytesIO(data)).paragraphs]
    if not texts:
        fail("python-docx opened the document and found no paragraph in it")
    return "python-docx read %d paragraph(s)" % len(texts)


def xlsx_read(data):
    """How many rows openpyxl reads from the first sheet."""
    try:
        from openpyxl import load_workbook
    except ImportError:
        return "no reader: openpyxl"
    book = load_workbook(io.BytesIO(data), read_only=True)
    sheet = book[book.sheetnames[0]]
    rows = sum(1 for _ in sheet.iter_rows(values_only=True))
    book.close()
    if rows < 1:
        fail("openpyxl opened the workbook and found no row in it")
    return "openpyxl read %d row(s)" % rows


def pptx_read(data):
    """How many slides and shapes python-pptx reads.

    The SHAPES of every slide are walked, not only the slides counted. Measured
    2026-08-19: python-pptx counts slides from presentation.xml and never opens
    the slide itself, so a slide replaced with `<nonsense/>` went through.
    """
    try:
        from pptx import Presentation
    except ImportError:
        return "no reader: python-pptx"
    held = [sum(1 for _ in slide.shapes) for slide in Presentation(io.BytesIO(data)).slides]
    slides, shapes = len(held), sum(held)
    if slides < 1:
        fail("python-pptx opened the presentation and found no slide in it")
    if shapes < 1:
        fail("python-pptx went through %d slide(s) and found no shape on them" % slides)
    return "python-pptx read %d slide(s) and %d shape(s)" % (slides, shapes)


OPC_READERS = {"docx": docx_read, "xlsx": xlsx_read, "pptx": pptx_read}


def check_docx(data):
    opc_check(data, ["word/document.xml"], "Word document", "docx")


def check_xlsx(data):
    opc_check(data, ["xl/workbook.xml"], "Excel workbook", "xlsx")


def check_pptx(data):
    opc_check(data, ["ppt/presentation.xml",
                     "ppt/slideMasters/slideMaster1.xml",
                     "ppt/slideLayouts/slideLayout1.xml",
                     "ppt/theme/theme1.xml"], "PowerPoint presentation", "pptx")
