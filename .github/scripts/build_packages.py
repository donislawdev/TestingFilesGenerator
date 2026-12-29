#!/usr/bin/env python3
"""Render the WinGet and Chocolatey packages for one published release.

Two programs ship, the window and the command line, each in an archive of its
own, and each becomes a package of its own in both feeds - decided by the owner
on 2026-09-25, so that a build agent can take the command line without the
window and one package waiting in moderation does not hold the other.

The templates in packaging/ hold the shape. This fills them from the one place
each value lives: the version from the tag, the checksums from the release's
own checksum file, the addresses from go.mod and web/public/CNAME, the date
from CHANGELOG.md. Nothing is typed twice, and the three values that are - the
product's name, its licence and its copyright line - are held to their Go
originals by a guard.

Usage:
    python .github/scripts/build_packages.py --tag vX.Y.Z \\
        --sums verify-SHA256SUMS.txt --out <a directory outside the repository>

The window's WinGet package installs the Windows installer first, so a
checksum file without the installer's line is refused. A release published
without one can still be packaged for Chocolatey, with --only chocolatey.

Exit codes:
    0  every package was rendered into --out
    1  refused, and the message says which input and why

Nothing here submits anything. Submitting is a person's step: a package is
published under the project's name to a feed somebody else moderates.
"""
import argparse
import os
import re
import shutil
import stat
import sys
import tempfile
from collections import namedtuple

# realpath, not abspath: the check that keeps --out outside the repository
# compares resolved paths, so a symbolic link or a junction pointing into the
# tree cannot walk the packages into it (outside review of #143).
ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.realpath(__file__))))
TEMPLATES = os.path.join(ROOT, "packaging")
TEMPLATE_SUFFIX = ".in"
PLACEHOLDER = re.compile(r"\{\{([A-Z0-9_]+)\}\}")

# The manifest schema WinGet's submission pipeline accepts TODAY, and it moves.
# On 2026-09-25 it refused 1.28.0 from the sibling project and 7 of 7 freshly
# merged manifests carried 1.12.0. On 2026-10-30 it marked both 0.4.0
# submissions Manifest-Version-Deprecated and asked for 1.28.0, and on
# 2026-11-02 9 of 20 freshly merged manifests carried it. The question to ask
# again is what merged manifests carry, not what the winget-pkgs tree
# documents. 1.28.0 adds one optional field to 1.12.0 and changes nothing else
# (DesiredStateConfiguration, in the installer schema of microsoft/winget-cli,
# read 2026-11-02), so every field the templates write means what it did.
WINGET_SCHEMA = "1.28.0"

# Held by a guard to internal/front/words/words.go and internal/legal/spdx.go.
APP_NAME = "Testing Files Generator"
LICENCE = "GPL-3.0-only"

# The line tfg license prints, held by a guard to internal/version/version.go.
# Chocolatey's moderation asked for it in the nuspec after 0.4.0, and it
# refuses one shorter than four characters (rule CPMR0001).
COPYRIGHT = "Copyright (C) 2026 DonislawDev"

# The name both feeds show as the author, and the first part of the WinGet
# identifiers - the same publisher folder the sibling project already has in
# winget-pkgs.
PUBLISHER = "DonislawDev"
ICON = "internal/gui/icon/chickpea.png"

# WinGet's name for an architecture, keyed by the one the archive names use.
WINGET_ARCH = {"amd64": "x64", "arm64": "arm64"}

Package = namedtuple("Package", "kind winget_id choco_id title program archive arches moniker")

PACKAGES = (
    Package("window", "DonislawDev.TestingFilesGenerator", "testing-files-generator",
            APP_NAME, "tfg-gui", "tfg-gui_{version}_windows_{arch}.zip", ("amd64",), "tfg-gui"),
    Package("cli", "DonislawDev.TestingFilesGenerator.CLI", "testing-files-generator-cli",
            APP_NAME + " CLI", "tfg", "tfg_{version}_windows_{arch}.zip", ("amd64", "arm64"), "tfg"),
)

# What the program does, for somebody who meets it in the feed. Both feeds show
# the lines that start with a hyphen as a list. A guard holds the counts to the
# program and every text to the limits of the feeds (packagingtext_test.go).
DESCRIPTION = """\
Testing Files Generator makes real files for testing anything that takes a file, such as an upload form, a parser, an import or an API. Pick a format and a size, and you get a file of exactly that size, to the byte, that a real reader opens.

What it does:

- Makes 46 formats: documents, pictures, medical images, text, scripts, archives, mail, calendars, subtitles, bank files, data tables, telemetry, sound, video and the bodies of upload requests.
- Breaks files on purpose. It cuts off the end, overwrites the first bytes, adds junk after the end or damages one part of a PDF.
- Has ready-made sets for common questions: size limits, the upload limits of a server, unexpected file names, the PDFs people send, text encodings, table imports and picture sizes.
- Says what should happen. Every run writes a manifest with the reaction your system should have to each file, and says so where that depends on your setup.
- Repeats itself. The same recipe and seed give the same bytes on every machine, so a small recipe can stand in your repository instead of large files.
- Helps you test an API. It writes the requests that upload the files, for curl, Postman, Bruno, k6 or JMeter, and checks each answer against the manifest.
- Works with files you already have. It checks an archive before you unpack it, checks and writes checksums, finds files you have more than once and makes photos small enough to send.
- Lets AI assistants such as Claude, Copilot and Codex make the files, through a local MCP server in the command line, tfg. It is off until you allow it, and it works only in the folders you open.

Everything runs on your machine, with no account, no telemetry and no update check. It is free and open source."""

# Also the tooltip of the Start menu shortcut (build_msi.py), so it stays short.
SHORT = {
    "window": "Real test files in 46 formats at any exact size, whole or broken on purpose, "
              "with a manifest saying how your system should react. The desktop window.",
    "cli": "Real test files in 46 formats at any exact size, whole or broken on purpose, "
           "with a manifest saying how your system should react. The command line, for "
           "scripts, pipelines and AI assistants.",
}

# WinGet takes 16 tags and one of them is the kind of package, so this list is full.
TAGS = ("qa", "testing", "test-automation", "test-data", "test-files", "file-generator", "fixtures",
        "file-upload", "boundary-testing", "corrupt-files", "api-testing", "mcp", "checksum",
        "duplicate-finder", "image-compression")
KIND_TAG = {"window": "gui", "cli": "cli"}


def how_to_start(package, feed):
    """The paragraph that differs by feed: what the package gives and how to start it.

    The WinGet sentences about upgrading are measured, not assumed, with WinGet
    1.29.380 on 2026-09-25: on Windows Server 2025 in machine scope and on
    Windows 11 in user scope, upgrading the window while it was open failed
    with "Access is denied" and left the package folder half removed until the
    upgrade ran again with the window closed. On Windows 11 the command line
    did the same while a tfg command was running. A portable package can carry
    no script to warn at that moment, so the description is the only place a
    person can read it first.
    """
    other = next(p for p in PACKAGES if p is not package)
    other_id = other.winget_id if feed == "winget" else other.choco_id
    if package.kind == "cli":
        text = ("This package is the command line, for scripts and pipelines. The desktop "
                "window is the package %s. Type tfg help to see the commands." % other_id)
        if feed == "winget":
            # "when tfg is not running" rather than naming a command: any tfg
            # command holds the program file while it runs, and "a tfg run" read
            # as a command that does not exist (outside review of #144).
            text += (" Upgrade it when tfg is not running. WinGet cannot replace tfg while "
                     "it runs, so it stops half way, and the package works again once the "
                     "upgrade runs after tfg has finished.")
        return text
    if feed == "winget":
        # Two installers, so two shapes to describe. The archive is what
        # --scope user gets, and what an install made before the package had
        # the installer keeps: WinGet upgrades only within the kind installed.
        return ("This package is the desktop window, which speaks 19 languages. WinGet installs "
                "it with the Windows installer, for every account on the machine, and asks for "
                "administrator rights. That puts it in the Start menu and puts both tfg-gui and the command "
                "line tfg on PATH, so the package %s is not needed beside it. Started from "
                "the Start menu, the window offers a tfg-out folder in your user profile. "
                "With --scope user it needs no administrator rights, but WinGet installs the "
                "archive instead, which has no Start menu shortcut. Open a new terminal and "
                "type tfg-gui, and the window offers a tfg-out folder in the directory it was "
                "started from. An install made before this package had the installer stays "
                "without a shortcut when it is upgraded. Uninstall it and install it again to "
                "get one. Close the window before you upgrade. Without the installer WinGet "
                "cannot replace a running program, so it stops half way, and the package "
                "works again once the upgrade runs with the window closed." % other_id)
    # The assistant apps start tfg, and this archive holds the window alone.
    return ("This package is the desktop window, which speaks 19 languages. It adds a Start "
            "menu shortcut and the tfg-gui command. Started from the shortcut, the window "
            "offers a tfg-out folder in your user profile. With the Windows installer of the "
            "program installed as well, the Start menu keeps the installer's shortcut. The "
            "command line is the package %s, and AI assistants need it." % other_id)


def refuse(message):
    raise SystemExit("build_packages: %s" % message)


def read_text(path):
    """A file of this repository - the templates, go.mod, CNAME, the changelog.

    These are not inputs a person chooses, so a failure here is a broken
    checkout and a traceback says so. What a person DOES choose - the checksum
    file - is read by read_sums, which refuses with a sentence instead.
    """
    with open(path, encoding="utf-8-sig") as handle:
        return handle.read().replace("\r\n", "\n")


# A release's checksum file is under a kilobyte - 970 bytes for v0.4.0. Anything
# near this is another file passed by mistake, an archive for instance, and
# reading stops one byte past it.
SUMS_LIMIT = 1024 * 1024


def repository():
    """owner/name, from the module path - the one place the address is written."""
    found = re.search(r"^module github\.com/([^/\s]+/[^/\s]+)\s*$",
                      read_text(os.path.join(ROOT, "go.mod")), re.M)
    if not found:
        refuse("go.mod does not name a github.com module, so there is no address to point at")
    return found.group(1)


def site():
    return "https://%s/" % read_text(os.path.join(ROOT, "web", "public", "CNAME")).strip()


def parse_tag(tag):
    """The version a tag names, or a refusal saying why it names none."""
    if re.fullmatch(r"v\d+\.\d+\.\d+-.+", tag):
        refuse("%s is a release candidate. The feeds get published releases only, "
               "because a person installing from them has no way to see the difference" % tag)
    found = re.fullmatch(r"v(\d+)\.(\d+)\.(\d+)", tag)
    if not found:
        refuse("%r is not a release tag. Pass it the way the release is tagged, for "
               "example v0.4.0" % tag)
    return "%s.%s.%s" % found.groups()


def release_date(version):
    """The date the changelog gives the version - one reader, not a second answer."""
    found = re.search(r"^## \[%s\] - (\d{4}-\d{2}-\d{2})\s*$" % re.escape(version),
                      read_text(os.path.join(ROOT, "CHANGELOG.md")), re.M)
    if not found:
        refuse("CHANGELOG.md has no dated section for %s. Package a version that has "
               "been released" % version)
    return found.group(1)


def read_sums(path):
    """{file name: lowercase sha256} from a checksum file, in any of its spellings.

    sha256sum writes '<hash>  <name>' in text mode and '<hash> *<name>' in binary
    mode, and that star is not part of the name. A file saved on Windows may
    carry a byte order mark and CRLF. None of that may reach an address.
    """
    # Opened once and read at most one byte past the limit, from a regular file
    # only: a size asked for first and a read made after could see two different
    # files, and a pipe or a device has no size to ask (outside review of #145).
    hint = "Download verify-SHA256SUMS.txt from the release you are packaging and pass that"
    try:
        with open(path, "rb") as handle:
            if not stat.S_ISREG(os.fstat(handle.fileno()).st_mode):
                refuse("%s is not a file. %s" % (path, hint))
            data = handle.read(SUMS_LIMIT + 1)
    except OSError as err:
        refuse("cannot read the checksum file %s: %s. %s" % (path, err.strerror or err, hint))
    if len(data) > SUMS_LIMIT:
        refuse("%s is larger than %d bytes, so it is not a release's checksum file. %s"
               % (path, SUMS_LIMIT, hint))
    try:
        text = data.decode("utf-8-sig").replace("\r\n", "\n")
    except UnicodeDecodeError:
        refuse("%s is not UTF-8 text, so it is not a release's checksum file. %s" % (path, hint))
    sums = {}
    for number, line in enumerate(text.split("\n"), 1):
        if not line.strip():
            continue
        found = re.fullmatch(r"([0-9A-Fa-f]{64}) [ *](\S.*)", line.strip())
        if not found:
            refuse("%s line %d is not '<sha256>  <file>': %r" % (path, number, line))
        sums[found.group(2).strip()] = found.group(1).lower()
    return sums


def archives(package, version):
    return {arch: package.archive.format(version=version, arch=arch) for arch in package.arches}


def installer():
    """The Windows installer's file name, with {version} in it, and its UpgradeCode.

    build_msi.py owns both, and a guard pins the UpgradeCode for good. It
    imports this script, so it is imported here, when asked, and not at the top.
    """
    import build_msi  # the sibling script, found beside this one
    return build_msi.NAME, build_msi.UPGRADE_CODE


def another_release(sums, pattern):
    """The hint for a missing line: a name that fits the pattern with another version."""
    other = sorted(n for n in sums if re.fullmatch(
        re.escape(pattern).replace(r"\{version\}", r"[^_]+"), n))
    return (" It lists %s - that is the checksum file of another release." % other[0]
            if other else "")


def checked_archives(sums, version, path, feeds):
    """Every file the packages download, with its checksum, or a refusal naming what is missing."""
    found = {}
    for package in PACKAGES:
        for arch, name in archives(package, version).items():
            if name in sums:
                found[name] = sums[name]
                continue
            refuse("%s has no line for %s.%s Download the checksum file of the release "
                   "you are packaging." % (path, name, another_release(
                       sums, package.archive.replace("{arch}", arch))))
    if "winget" in feeds:
        pattern, _ = installer()
        name = pattern.format(version=version)
        if name not in sums:
            hint = another_release(sums, pattern)
            refuse("%s has no line for %s, the Windows installer, which the window's WinGet "
                   "package installs first.%s %s" % (path, name, hint, (
                       "Download the checksum file of the release you are packaging." if hint
                       else "A release published without an installer can be packaged for "
                            "Chocolatey only - pass --only chocolatey.")))
        found[name] = sums[name]
    return found


def values(package, version, tag, sums):
    """Every placeholder a template may use, for one package."""
    repo = repository()
    repo_url = "https://github.com/%s" % repo
    names = archives(package, version)
    installers = []
    for arch, name in names.items():
        installers += ["- Architecture: %s" % WINGET_ARCH[arch],
                       "  InstallerUrl: %s/releases/download/%s/%s" % (repo_url, tag, name),
                       "  InstallerSha256: %s" % sums[name].upper()]
    # Only when the release has an installer - checked_archives asks for its
    # line whenever WinGet is rendered, so a WinGet template never goes without.
    pattern, upgrade_code = installer()
    msi = pattern.format(version=version)
    with_installer = {} if msi not in sums else {
        "MSI_URL": "%s/releases/download/%s/%s" % (repo_url, tag, msi),
        "MSI_SHA256": sums[msi].upper(),
        # In braces, as Windows Installer spells a code and as merged
        # manifests in winget-pkgs carry it (7zip.7zip, read 2026-10-06).
        "UPGRADE_CODE": "{%s}" % upgrade_code,
    }
    return dict(with_installer, **{
        "VERSION": version,
        "WINGET_SCHEMA": WINGET_SCHEMA,
        "WINGET_ID": package.winget_id,
        "CHOCO_ID": package.choco_id,
        "TITLE": package.title,
        "PUBLISHER": PUBLISHER,
        "PROGRAM": package.program,
        "EXE": package.program + ".exe",
        "MONIKER": package.moniker,
        "LICENSE": LICENCE,
        "COPYRIGHT": COPYRIGHT,
        "REPO_URL": repo_url,
        "PROJECT_URL": site(),
        "DOCS_URL": site() + "docs/",
        "LICENSE_URL": "%s/blob/%s/LICENSE" % (repo_url, tag),
        "RELEASE_NOTES_URL": "%s/releases/tag/%s" % (repo_url, tag),
        "PACKAGE_SOURCE_URL": "%s/tree/main/packaging/chocolatey" % repo_url,
        # A CDN pinned to the tag, both halves load-bearing: Chocolatey's moderation
        # refuses raw.githubusercontent.com and github.com/.../raw alike, and an icon
        # on a branch keeps changing under a package that is already approved.
        "ICON_URL": "https://cdn.jsdelivr.net/gh/%s@%s/%s" % (repo, tag, ICON),
        "RELEASE_DATE": release_date(version),
        "URL_AMD64": "%s/releases/download/%s/%s" % (repo_url, tag, names["amd64"]),
        "SHA256_AMD64": sums[names["amd64"]],
        "WINGET_SHA256_AMD64": sums[names["amd64"]].upper(),
        "SHORT_DESCRIPTION": SHORT[package.kind],
        "DESCRIPTION": DESCRIPTION,
        "WINGET_HOW_TO_START": how_to_start(package, "winget"),
        "CHOCO_HOW_TO_START": how_to_start(package, "chocolatey"),
        "WINGET_TAGS": "\n".join("- " + t for t in TAGS + (KIND_TAG[package.kind],)),
        "CHOCO_TAGS": " ".join(TAGS + (KIND_TAG[package.kind],)),
        "WINGET_INSTALLERS": "\n".join(installers),
    })


def render(text, table, name):
    """Fill every placeholder, or refuse. An unknown one is an error, never an empty string.

    A placeholder alone on its line may hold several lines, and each takes the
    indentation the placeholder had - that is how a YAML block stays a block. A
    placeholder inside a line takes one line only.
    """
    out = []
    for line in text.split("\n"):
        for key in PLACEHOLDER.findall(line):
            if key not in table:
                refuse("%s uses {{%s}}, which the renderer does not know" % (name, key))
        alone = re.fullmatch(r"( *)\{\{([A-Z0-9_]+)\}\}", line)
        if alone:
            out += [alone.group(1) + part if part else "" for part in table[alone.group(2)].split("\n")]
            continue
        for key in PLACEHOLDER.findall(line):
            if "\n" in table[key]:
                refuse("%s puts the several lines of {{%s}} inside a line" % (name, key))
            breaks = breaking(name, table[key])
            if breaks:
                refuse("{{%s}} holds %r, which breaks %s: %s" % (key, table[key], name, breaks))
        out.append(PLACEHOLDER.sub(lambda m: table[m.group(1)], line))
    return "\n".join(out)


# What a value substituted inside a line must not hold, by the file it lands in.
# Each would still render, and each would hand the feed a file that means
# something else: a quote ends a PowerShell string early, a bracket or an
# ampersand is markup in the nuspec, and a colon followed by a space or a space
# followed by a hash turns the rest of a plain YAML value into a key or a
# comment. The installer source (build_msi.py) is XML, and WiX reads it once
# more after the parser, taking $( as one of its own variables.
BREAKS = (
    (".ps1", "'", "a single quote ends the PowerShell string it sits in"),
    (".nuspec", "<", "the nuspec reads it as markup"),
    (".nuspec", ">", "the nuspec reads it as markup"),
    (".nuspec", "&", "the nuspec reads it as markup"),
    (".yaml", ": ", "YAML reads the rest as a key"),
    (".yaml", " #", "YAML reads the rest as a comment"),
    (".wxs", '"', "a double quote ends the attribute it sits in"),
    (".wxs", "<", "the installer source reads it as markup"),
    (".wxs", "&", "the installer source reads it as markup"),
    (".wxs", "$(", "WiX reads it as one of its own variables"),
)


def breaking(name, value):
    for suffix, text, why in BREAKS:
        if name.endswith(suffix) and text in value:
            return why
    return ""


def check_script(text, name):
    """A package script is read by Windows PowerShell 5.1, which takes a file without a
    byte order mark as the machine's ANSI code page - so a script that is not ASCII
    reaches it changed."""
    for number, line in enumerate(text.split("\n"), 1):
        if any(ord(c) > 127 for c in line):
            refuse("%s line %d is not ASCII: %r" % (name, number, line))


FEEDS = ("winget", "chocolatey")


def templates(kind, feeds=FEEDS):
    """(template path, output path relative to the package) for one kind of package.

    A template named name.<kind>.ext.in belongs to that kind only, and renders to
    name.ext. One named name.ext.in belongs to every package.
    """
    kinds = {p.kind for p in PACKAGES}
    for feed in feeds:
        for base, _, files in os.walk(os.path.join(TEMPLATES, feed)):
            for file in sorted(files):
                if not file.endswith(TEMPLATE_SUFFIX):
                    continue
                parts = file[:-len(TEMPLATE_SUFFIX)].split(".")
                owner = parts[1] if len(parts) > 2 and parts[1] in kinds else None
                if owner not in (None, kind):
                    continue
                target = ".".join(p for i, p in enumerate(parts) if not (i == 1 and owner))
                relative = os.path.relpath(os.path.join(base, target), TEMPLATES)
                yield os.path.join(base, file), relative.replace(os.sep, "/")


def destination(package, relative, version):
    """Where a rendered file goes: WinGet's in the folder layout winget-pkgs uses, so
    the three files can be copied across as they are."""
    feed, _, rest = relative.partition("/")
    if feed == "winget":
        kind = rest[:-len(".yaml")]
        name = package.winget_id + ("" if kind == "version" else "." + kind) + ".yaml"
        parts = package.winget_id.split(".")
        return "/".join(["winget", "manifests", parts[0][0].lower()] + parts + [version, name])
    if rest == "package.nuspec":
        rest = package.choco_id + ".nuspec"
    return "/".join(["chocolatey", package.choco_id, rest])


def check_out(out):
    """--out is outside the repository and empty or absent, or a refusal."""
    out = os.path.realpath(out)
    root = os.path.normcase(ROOT)
    if os.path.normcase(out) == root or os.path.normcase(out).startswith(root + os.sep):
        refuse("--out %s is inside the repository. Rendered packages are not source - put "
               "them somewhere outside it" % out)
    if os.path.exists(out):
        try:
            holds = not os.path.isdir(out) or bool(os.listdir(out))
        except OSError as err:
            refuse("cannot look inside --out %s: %s. Pass a new directory, or one you can "
                   "read and write" % (out, err.strerror or err))
        if holds:
            refuse("--out %s already holds something. Nothing is overwritten - pass an empty "
                   "or new directory" % out)
    return out


def missing_folders(path):
    """The folders of path that do not exist yet, deepest first - what this run
    will have made, and the most a failed run may take away again."""
    made = []
    while not os.path.exists(path):
        made.append(path)
        up = os.path.dirname(path)
        if up == path:
            break
        path = up
    return made


def remove_empty(folders):
    """Remove the folders this run made, deepest first, stopping at the first one
    that is not empty - it then holds something that is not ours."""
    for folder in folders:
        try:
            os.rmdir(folder)
        except OSError:
            return


def build(tag, sums_path, out, feeds=FEEDS):
    """Render every package of the given feeds into out, all or nothing."""
    version = parse_tag(tag)
    out = check_out(out)
    sums = checked_archives(read_sums(sums_path), version, sums_path, feeds)
    if not os.path.isfile(os.path.join(ROOT, ICON)):
        refuse("the icon %s is not in the repository" % ICON)

    parent = os.path.dirname(out)
    made = missing_folders(parent)
    try:
        os.makedirs(parent, exist_ok=True)
        work = tempfile.mkdtemp(prefix=".packages-", dir=parent)
    except OSError as err:
        remove_empty(made)
        refuse("cannot create a working folder in %s: %s. Check that you can write there, "
               "or pass another --out" % (parent, err.strerror or err))
    finished = False
    try:
        # What every template uses, read from all of them whichever feeds are
        # rendered, so a run for one feed does not call the other's values unused.
        used = {key for package in PACKAGES for source, _ in templates(package.kind)
                for key in PLACEHOLDER.findall(read_text(source))}
        known = set()
        for package in PACKAGES:
            table = values(package, version, tag, sums)
            known |= set(table)
            for source, relative in templates(package.kind, feeds):
                text = read_text(source)
                rendered = render(text, table, relative)
                if relative.endswith(".ps1"):
                    check_script(rendered, relative)
                target = os.path.join(work, *destination(package, relative, version).split("/"))
                os.makedirs(os.path.dirname(target), exist_ok=True)
                with open(target, "w", encoding="utf-8", newline="\n") as handle:
                    handle.write(rendered)
        if known - used:
            refuse("no template uses %s any more - take it out of the renderer"
                   % ", ".join(sorted(known - used)))
        if os.path.isdir(out):
            os.rmdir(out)
        os.rename(work, out)
        finished = True
    except OSError as err:
        refuse("cannot write the packages to %s: %s. Check that you can write there, or "
               "pass another --out. Nothing was left behind" % (out, err.strerror or err))
    finally:
        # A refusal is a SystemExit, so it reaches here too: nothing half
        # rendered, and no folder this run made, outlives a run that failed.
        if os.path.isdir(work):
            shutil.rmtree(work)
        if not finished:
            remove_empty(made)
    return out


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    parser.add_argument("--tag", required=True, help="the published release, for example v0.4.0")
    parser.add_argument("--sums", required=True, help="that release's verify-SHA256SUMS.txt")
    parser.add_argument("--out", required=True, help="an empty or new directory outside the repository")
    parser.add_argument("--only", choices=FEEDS,
                        help="render the packages of one feed - Chocolatey needs no installer")
    args = parser.parse_args(argv)
    out = build(args.tag, args.sums, args.out, (args.only,) if args.only else FEEDS)
    for base, _, files in sorted(os.walk(out)):
        for file in sorted(files):
            print(os.path.join(base, file))
    return 0


if __name__ == "__main__":
    sys.exit(main())
