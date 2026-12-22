#!/usr/bin/env python3
"""Sign a release on the two machines that hold its keys, then hand it back.

    python .github/scripts/sign_release.py v0.2.0 --macos-host user@mac
    python .github/scripts/sign_release.py v0.2.0 --dry-run   # everything but sign and upload

Why this is a step a person runs
--------------------------------
The Windows key lives on a cryptographic card in a USB reader and cannot be
exported - that is the whole value of it - so no GitHub hosted runner can ever
reach it. A self hosted runner could, and this is a PUBLIC repository, where a
self hosted runner is a machine strangers can aim a pull request at. So the build
happens where builds belong and the signature happens where the card is, and this
script is the seam between them.

The Apple key is the same problem with a different shape: Apple's notary service
only talks to credentials held in a keychain, and that keychain is on the owner's
Mac. So five of the eight archives are signed here, in two places, and the
checksums are written once at the end over everything.

What it does, in order, and what it refuses
-------------------------------------------
 1. downloads the unsigned build the release workflow produced for this tag;
 2. **verifies that build's provenance** before touching it. Signing something
    you did not check is how a supply chain gets a signature on it;
 3. signs the three Windows programs with the card, each with an RFC 3161
    timestamp - **without a timestamp a signature dies when the certificate
    expires**, and this one expires in 2027;
 4. reads the certificate back OUT of each signed file and refuses to go on
    unless it hashes to the pin in internal/legal. A second code signing
    certificate on the same machine - a renewal, a test one, one from another
    project - signs just as willingly and the release page looks identical;
 5. hands the two macOS archives to the Mac, which signs the .app bundle inside
    each one, notarises it with Apple and staples the ticket on. A bare macOS
    binary cannot be stapled at all, so without this those two archives are
    refused by Gatekeeper even though they are signed;
 6. builds the Windows installer from the two signed amd64 archives, with
    build_msi.py taken from the tree of the TAG rather than from the checkout,
    signs it with the card and reads its certificate back like the programs'.
    A release candidate gets no installer, because Windows Installer reads
    only the three numbers of a version;
 7. writes verify-SHA256SUMS.txt over everything it is about to publish,
    signed and unsigned alike;
 8. uploads the lot to the DRAFT release and asks attest-release.yml for the
    statement about the signed bytes;
 9. waits for that statement and confirms the draft is complete. Until this
    existed in the project this came from, the script ended at "dispatched, go
    look" - and a draft missing one file looks almost exactly like a finished one.

Nothing here publishes. The release stays a draft until a person reads it and
presses the button.
"""
import argparse
import contextlib
import datetime
import hashlib
import io
import json
import os
import re
import shutil
import subprocess
import sys
import tarfile
import time
import zipfile

REPO = "donislawdev/TestingFilesGenerator"
ATTEST_WORKFLOW = "attest-release.yml"
TIMESTAMP_URL = "http://time.certum.pl/"

# The programs that get a signature. Everything else in the build travels
# untouched: a Linux or a macOS archive is the finished article here, and the
# statement the build made about it stays true because its bytes do not move.
SIGNED_ARCHIVES = ("windows_amd64.zip", "windows_arm64.zip")

# The macOS half. These are signed on the owner's Mac rather than here, because
# Apple's notary service only talks to credentials held in a keychain there.
#
# A bare binary cannot carry a notarisation ticket, measured on 2026-08-28, so
# the release workflow wraps both macOS binaries in .app bundles and it is the
# bundle inside each archive that gets signed and stapled.
MACOS_SUFFIX = "_macos_arm64.tar.gz"
NOTARY_PROFILE = "tfg-notary"

# The four files a person uses to CHECK a download, rather than download itself.
#
# The prefix is the only thing that puts them at the end of the release page.
# Measured on 2026-08-28 against a draft release: GitHub orders the download
# list ALPHABETICALLY BY FILE NAME and nothing else moves it - not the upload
# order, not the asset id, not the label, and the sort ignores letter case.
# Without a prefix SHA256SUMS.txt sorts FIRST, above every archive, and the
# .json files land in the middle, between the window archives and the command
# line ones, because a dot sorts before an underscore.
#
# verify- rather than a number, because the word is true: these four are what
# you verify a download with. A number would sort just as well and would say
# nothing.
AUX_PREFIX = "verify-"

# Where the pin lives. Read out of the Go source rather than copied here,
# because two written copies of one digest is exactly the drift this pin exists
# to catch.
PIN_FILE = os.path.join("internal", "legal", "codesign.go")

# The OID, not the display name. Measured on this machine on 2026-08-28:
# filtering certificates by the friendly name "Code Signing" returns NOTHING on
# a Polish Windows, which calls it "Podpisywanie kodu" - and the script would
# then report a missing card while the card was plugged in and working.
CODE_SIGNING_OID = "1.3.6.1.5.5.7.3.3"

# What a tag and the address of the Mac look like. Both go into commands: the
# tag names a folder that is removed here and one that is removed on the Mac,
# and ssh reads an address that starts with a hyphen as an option.
TAG_SHAPE = re.compile(r"v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z][0-9A-Za-z.-]*)?")
HOST_SHAPE = re.compile(r"([A-Za-z0-9_][A-Za-z0-9._-]*@)?[A-Za-z0-9][A-Za-z0-9._-]*")


def run(argv, **kw):
    """Run something and let it print. A failure raises."""
    print("    $ %s" % " ".join(str(a) for a in argv))
    return subprocess.run(argv, check=True, **kw)


def powershell(script, env=None):
    """Run a PowerShell script. Values the script needs go in env, never in
    the script's text: a file name with a quote in it would end the string
    and the rest would run as PowerShell. -LiteralPath does not help, because
    the injected quote is parsed before the parameter is."""
    out = subprocess.run(
        ["powershell", "-NoProfile", "-NonInteractive", "-Command", script],
        capture_output=True, text=True,
        env=None if env is None else {**os.environ, **env})
    if out.returncode != 0:
        raise SystemExit("sign_release: powershell failed:\n%s" % out.stderr.strip())
    # PowerShell errors are NON TERMINATING by default, so a script can print
    # a page of complaints and still exit zero. Reading stderr only on a
    # non-zero code therefore threw away the one sentence that said what went
    # wrong, and left the caller looking at empty output with no reason for it.
    #
    # It cost an hour on 2026-09-09 signing v0.3.0: the certificate lookup came
    # back empty and the script blamed a missing card, while the card was in
    # the reader and readable. The complaint was there the whole time and
    # nothing printed it. O200.
    #
    # A note rather than a failure, because a warning is not a refusal and the
    # caller may have asked something that legitimately produces one.
    if out.stderr.strip():
        print("    powershell also said:")
        for line in out.stderr.strip().splitlines():
            print("      %s" % line)
    return out.stdout


def check_shapes(tag, host):
    """Refuse a tag or an address that a command would read as something else."""
    if not TAG_SHAPE.fullmatch(tag):
        raise SystemExit(
            "sign_release: %r is not a release tag.\n"
            "Give the tag the release was made from, for example v0.2.0 or v0.2.0-rc1." % tag)
    if not HOST_SHAPE.fullmatch(host):
        raise SystemExit(
            "sign_release: %r is not an address of a Mac.\n"
            "Give it as user@host. For anything else ssh takes, such as a port or an IPv6\n"
            "address, name the machine in ~/.ssh/config and give that name." % host)


def pinned_digest(name="CodeSigningSHA256"):
    """A certificate digest this project signs with, read from the Go source."""
    with open(PIN_FILE, encoding="utf-8") as handle:
        body = handle.read()
    found = re.search(r'%s = "([0-9a-f]{64})"' % name, body)
    if not found:
        raise SystemExit("sign_release: no %s in %s" % (name, PIN_FILE))
    return found.group(1)


def find_signtool():
    """The newest x64 signtool.exe from the Windows SDK, or a clear refusal."""
    kits = r"C:\Program Files (x86)\Windows Kits\10\bin"
    if os.path.isdir(kits):
        for version in sorted(os.listdir(kits), reverse=True):
            candidate = os.path.join(kits, version, "x64", "signtool.exe")
            if os.path.isfile(candidate):
                return candidate
    raise SystemExit(
        "sign_release: no signtool.exe under %s - install the Windows SDK "
        "(the Signing Tools component is enough)." % kits)


def expiry_notice(not_after, now):
    """What to say about a certificate that will not last forever."""
    if not not_after:
        return ["  the certificate does not say when it expires"]
    try:
        when = datetime.datetime.fromisoformat(str(not_after).replace("Z", "+00:00"))
    except ValueError:
        return ["  cannot read the expiry date: %s" % not_after]
    if when.tzinfo:
        when = when.replace(tzinfo=None)
    days = (when - now).days
    if days < 0:
        raise SystemExit(
            "sign_release: the certificate expired on %s. Nothing can be signed with it.\n"
            "A renewal is a DIFFERENT certificate, so internal/legal/codesign.go has to "
            "move with it." % when.date())
    if days < 90:
        return ["  %d days left on this certificate." % days,
                "     A renewal is a DIFFERENT certificate, so the pin in "
                "internal/legal/codesign.go goes with it."]
    return ["  %d days left on this certificate" % days]


def signing_thumbprint(pin):
    """The SHA-1 thumbprint of the certificate whose DER bytes hash to the pin.

    Two digests, one source of truth. signtool selects by SHA-1 because that is
    the only selector it takes, and the repository pins SHA-256 because that is
    the digest worth pinning. Resolving one to the other here means the two can
    never drift apart in a configuration file.

    THE STORE IS OPENED THROUGH .NET RATHER THAN THROUGH THE Cert: DRIVE, and
    that is a measurement rather than a preference. The drive is provided by
    Microsoft.PowerShell.Security, which Windows PowerShell 5.1 only loads when
    PSModulePath points at its own module directory - and a 5.1 launched from
    inside pwsh 7 is handed pwsh's PSModulePath instead. Measured 2026-09-09 on
    this machine, from a python started under pwsh:

        Get-ChildItem Cert:\\CurrentUser\\My  ->  0, plus
            "Cannot find drive. A drive with the name 'Cert' does not exist."
        X509Store('My','CurrentUser')         ->  11

    Both ended with code ZERO, because a PowerShell error is non terminating -
    so the script saw empty output and reported a missing card while the card
    was in the reader. It cost an hour signing v0.3.0 and the release went out
    through Git Bash as a workaround. X509Store is in the runtime rather than
    in a module, so it does not depend on which shell started which. O200.
    """
    script = (
        "$out = @(); "
        "foreach ($where in 'CurrentUser', 'LocalMachine') { "
        "  $store = New-Object System.Security.Cryptography.X509Certificates.X509Store('My', $where); "
        "  try { $store.Open('ReadOnly') } catch { continue }; "
        "  foreach ($c in $store.Certificates) { "
        "    $eku = @(); "
        "    foreach ($x in $c.Extensions) { "
        "      if ($x -is [System.Security.Cryptography.X509Certificates.X509EnhancedKeyUsageExtension]) { "
        "        foreach ($u in $x.EnhancedKeyUsages) { $eku += $u.Value } } }; "
        "    if ($eku -notcontains '%s') { continue }; "
        "    $h = [System.Security.Cryptography.SHA256]::Create().ComputeHash($c.RawData); "
        "    $out += [pscustomobject]@{ "
        "      sha256 = (($h | ForEach-Object { $_.ToString('x2') }) -join ''); "
        "      thumb = $c.Thumbprint; subject = $c.Subject; "
        "      notAfter = $c.NotAfter.ToString('s') } }; "
        "  $store.Close() "
        "}; $out | ConvertTo-Json -Compress" % CODE_SIGNING_OID
    )
    entries = json.loads(powershell(script).strip() or "[]")
    if isinstance(entries, dict):
        entries = [entries]
    for entry in entries:
        if entry.get("sha256") == pin:
            # The common name only. The rest of the subject carries the owner's
            # town and region, and printing it into a terminal somebody pastes
            # into a chat helps nobody.
            print("  certificate: %s" % entry.get("subject", "").split(",")[0])
            for line in expiry_notice(entry.get("notAfter"), datetime.datetime.now()):
                print(line)
            return entry["thumb"]
    raise SystemExit(
        "sign_release: the pinned certificate (%s...) is not in the Windows store.\n"
        "Plug in the card reader and check the card manager can see it. If the "
        "certificate was renewed, internal/legal/codesign.go has to move with it."
        % pin[:16])


def certificate_of(path):
    """The sha256 of the certificate that actually signed a file.

    The path reaches PowerShell as an environment variable and never as part
    of the script. Until 2026-09-17 it was interpolated into the text, which
    was harmless while the only file was our own tfg-gui.exe and stopped
    being harmless the day the archive gained files named by somebody else
    - an outside review of the pull request named it."""
    script = (
        "$s = Get-AuthenticodeSignature -LiteralPath $env:TFG_SIGNED_FILE; "
        "if ($s.Status -ne 'Valid') { Write-Error ('signature status: ' + $s.Status); exit 1 }; "
        "$h = [System.Security.Cryptography.SHA256]::Create()"
        ".ComputeHash($s.SignerCertificate.RawData); "
        "(($h | ForEach-Object { $_.ToString('x2') }) -join '')"
    )
    return powershell(script, env={"TFG_SIGNED_FILE": path}).strip()


def sha256_of(path):
    digest = hashlib.sha256()
    with open(path, "rb") as handle:
        for block in iter(lambda: handle.read(1024 * 1024), b""):
            digest.update(block)
    return digest.hexdigest()


def gh_json(*args):
    out = subprocess.run(["gh", *args], capture_output=True, text=True)
    if out.returncode != 0:
        raise SystemExit("sign_release: gh %s failed:\n%s" % (args[0], out.stderr.strip()))
    return json.loads(out.stdout or "null")


# --------------------------------------------------------------------------- #
# the phases
# --------------------------------------------------------------------------- #

def fetch_build(tag, into):
    """The build the release workflow made for this tag.

    A missing artefact is the ordinary case rather than a crash: the tag has
    not been pushed, or the build is still running, or it failed. Saying so
    beats a traceback, because the person reading it is holding a card reader
    and wondering which half of this is broken.
    """
    if os.path.isdir(into):
        shutil.rmtree(into)
    os.makedirs(into)
    try:
        run(["gh", "run", "download", "--repo", REPO, "--name",
             "unsigned-build-%s" % tag, "--dir", into])
    except subprocess.CalledProcessError:
        raise SystemExit(
            "sign_release: there is no build called unsigned-build-%s.\n"
            "Either the tag has not been pushed, or release.yml has not finished, "
            "or it failed. Look at the run before signing anything." % tag)
    names = sorted(os.listdir(into))
    print("  %d file(s): %s" % (len(names), ", ".join(names)))
    return names


def verify_before_touching(directory):
    """Refuse to sign a build whose own statement does not check out.

    This is the step that makes the rest worth anything. Signing something
    you did not check is how a supply chain gets a signature on it - the whole
    attack is to hand the person with the key something that is not what they
    think it is.
    """
    bundle = os.path.join(directory, "build.provenance.sigstore.json")
    if not os.path.isfile(bundle):
        raise SystemExit(
            "sign_release: the build carries no provenance bundle, so there is "
            "nothing to check it against. Do not sign it.")
    archives = [n for n in sorted(os.listdir(directory))
                if n.endswith(".zip") or n.endswith(".tar.gz")]
    if not archives:
        raise SystemExit("sign_release: the build carries no archives at all")
    for name in archives:
        run(["gh", "attestation", "verify", os.path.join(directory, name),
             "-R", REPO, "--bundle", bundle])
    print("  %d archive(s) verified against the build's own statement" % len(archives))


def windows_archives(directory):
    """The archives that get a signature, refusing a surprise in the count."""
    found = [n for n in sorted(os.listdir(directory))
             if any(n.endswith(suffix) for suffix in SIGNED_ARCHIVES)]
    if len(found) != 3:
        raise SystemExit(
            "sign_release: expected three Windows archives to sign and found %d: %s\n"
            "Two command line builds and one window build carry a Windows program. "
            "Signing two of three would publish an unsigned binary next to signed ones."
            % (len(found), ", ".join(found) or "none"))
    return found


def files_under(work):
    """Every file under work, as a path relative to it with forward slashes.

    Recursive, and that is the whole point of it. Until 2026-09-17 the
    archive was put back together from os.listdir, which names a directory
    and none of its contents, and zipfile writes a directory entry for a
    directory and nothing more - so a subdirectory came out of the signing
    EMPTY, with no error and a valid archive. Nothing shipped in a
    subdirectory until the software renderer did, so nothing had noticed.
    """
    found = []
    for base, _dirs, names in os.walk(work):
        for name in names:
            full = os.path.join(base, name)
            found.append(os.path.relpath(full, work).replace(os.sep, "/"))
    return sorted(found)


def sign_archive(path, thumbprint, pin, signtool, dry_run):
    """Sign everything Authenticode can sign inside one archive - the program
    and any library beside it - and put the archive back together whole."""
    work = path + ".unpacked"
    if os.path.isdir(work):
        shutil.rmtree(work)
    os.makedirs(work)
    with zipfile.ZipFile(path) as archive:
        archive.extractall(work)
    inside = files_under(work)
    programs = [n for n in inside if n.endswith(".exe")]
    if len(programs) != 1:
        raise SystemExit("sign_release: %s holds %d programs, expected one"
                         % (os.path.basename(path), len(programs)))
    # The libraries beside the program too: the software renderer in the
    # window's archive. Their bytes are somebody else's and reviewed as such
    # (internal/legal/companions.go), and the signature says this release
    # vouches for exactly these bytes next to its program - a library beside
    # a signed program is otherwise the one file a tamperer would swap.
    signed = programs + [n for n in inside if n.endswith(".dll")]

    for name in signed:
        target = os.path.join(work, name)
        command = [signtool, "sign", "/sha1", thumbprint, "/fd", "sha256",
                   "/tr", TIMESTAMP_URL, "/td", "sha256", "/v", target]
        if dry_run:
            print("    DRY RUN, would run: %s" % " ".join(command))
            continue
        run(command)
        run([signtool, "verify", "/pa", "/v", target])
        actual = certificate_of(target)
        if actual != pin:
            raise SystemExit(
                "sign_release: %s was signed by a DIFFERENT certificate\n"
                "  expected %s\n  got      %s\nNothing has been uploaded."
                % (name, pin, actual))

    os.remove(path)
    with zipfile.ZipFile(path, "w", zipfile.ZIP_DEFLATED) as archive:
        for name in files_under(work):
            archive.write(os.path.join(work, name), name)
    # What went in is what comes out: every file, in every directory. A
    # repack that lost a file would be the quietest defect this script could
    # have, so it is counted rather than trusted.
    with zipfile.ZipFile(path) as archive:
        repacked = sorted(n for n in archive.namelist() if not n.endswith("/"))
    if repacked != inside:
        raise SystemExit("sign_release: %s was repacked with %d file(s) and held %d\nNothing has been uploaded."
                         % (os.path.basename(path), len(repacked), len(inside)))
    shutil.rmtree(work)
    print("    %s: %s signed and repacked, %d file(s)"
          % (os.path.basename(path), ", ".join(signed), len(repacked)))


def macos_archives(directory):
    """The macOS archives, refusing a surprise in the count."""
    found = [n for n in sorted(os.listdir(directory)) if n.endswith(MACOS_SUFFIX)]
    if len(found) != 2:
        raise SystemExit(
            "sign_release: expected two macOS archives and found %d: %s\n"
            "One command line build and one window build carry a macOS program. "
            "Signing one of two would publish an unsigned binary next to a signed one."
            % (len(found), ", ".join(found) or "none"))
    return found


def sign_macos(tag, directory, host, dry_run):
    """Hand the macOS archives to the Mac, and take back signed ones.

    Apple's notary service only talks to credentials in a keychain, and the
    Developer ID key is in one on the owner's Mac. So this half of the signing
    happens over ssh, the same way the Windows half happens at the card.

    -t because the script over there asks for the keychain password on the
    terminal. A password given that way is not in argv, so it is not in ps, and
    it is nowhere in this repository.

    The address of the Mac is an argument rather than a constant. A machine
    address is not something a public repository should carry.
    """
    archives = macos_archives(directory)
    if dry_run:
        print("  DRY RUN, would sign %d macOS archive(s) on %s"
              % (len(archives), host))
        return
    remote = "tfg-signing-%s" % tag
    run(["ssh", host, "rm -rf %s && mkdir -p %s/dist" % (remote, remote)])
    run(["scp", os.path.join(".github", "scripts", "sign_macos.sh"),
         "%s:%s/" % (host, remote)])
    for name in archives:
        run(["scp", os.path.join(directory, name), "%s:%s/dist/" % (host, remote)])
    run(["ssh", "-t", host, "bash %s/sign_macos.sh %s/dist %s %s"
         % (remote, remote, pinned_digest("AppleDeveloperIDSHA256"), NOTARY_PROFILE)])
    for name in archives:
        run(["scp", "%s:%s/dist/%s" % (host, remote, name), directory])
    run(["ssh", host, "rm -rf %s" % remote])
    print("  %d macOS archive(s) signed, notarised and stapled" % len(archives))


def is_candidate(tag):
    """A tag with a hyphen is a release candidate.

    The one rule, in the three places that ask it: release.yml marks such a
    release a pre-release, build_msi.py refuses to build it an installer, and
    this script neither builds one nor expects one on the draft. Windows
    Installer reads only the three numbers of a version, so a candidate's
    installer would carry the release's own version.
    """
    return "-" in tag


def export_tree(tag, into):
    """The tree of the tag, exactly as it was tagged, in a folder of its own.

    The installer is built from what was tagged. Nothing in this script knows
    which commit the checkout stands on, and a template changed on main after
    the tag would otherwise go into a release that never carried it - so the
    script that builds the installer runs from this copy, and reads the
    template, the names and the icon beside it. Beside the work folder, never
    inside it: everything in there gets a checksum and goes on the page.
    """
    if os.path.isdir(into):
        shutil.rmtree(into)
    found = subprocess.run(["git", "rev-parse", "--verify", "--quiet", tag + "^{commit}"],
                           capture_output=True, text=True)
    if found.returncode != 0:
        raise SystemExit(
            "sign_release: this clone has no tag %s, so there is no tagged tree to build "
            "the installer from. Fetch it first:\n    git fetch --tags" % tag)
    archive = subprocess.run(["git", "archive", "--format=tar", tag], capture_output=True)
    if archive.returncode != 0:
        raise SystemExit("sign_release: git archive %s failed:\n%s"
                         % (tag, archive.stderr.decode(errors="replace").strip()))
    os.makedirs(into)
    # Settled, not suppressed: the archive is git's own export of our tag, and
    # the "data" filter keeps every name inside the folder. Measured on Python
    # 3.14.7 on 2026-09-28 with a crafted archive: "../x" and a link pointing
    # out are refused, "/x" lands inside with the slash dropped, and nothing
    # appeared beside the folder in any of the three. The rule reports the
    # with line, so that is the line the comment sits above.
    # nosemgrep: trailofbits.python.tarfile-extractall-traversal.tarfile-extractall-traversal
    with tarfile.open(fileobj=io.BytesIO(archive.stdout)) as tar:
        tar.extractall(into, filter="data")
    print("  the tree of %s: %d file(s) in %s" % (tag, len(files_under(into)), into))


@contextlib.contextmanager
def tagged_tree(tag, into):
    """The tree of the tag for as long as it is needed, and gone afterwards.

    Gone whatever happened inside: a refusal anywhere between the check
    before the card and the installer left the export behind until the next
    run cleared it (outside review of #147). Exported twice rather than kept
    between the two, because the steps in between are the card and the Mac,
    and either can stop the run.
    """
    export_tree(tag, into)
    try:
        yield into
    finally:
        shutil.rmtree(into, ignore_errors=True)


def installer_script(tree):
    """build_msi.py as the tag has it, or a refusal for a tag from before it."""
    script = os.path.join(tree, ".github", "scripts", "build_msi.py")
    if not os.path.isfile(script):
        raise SystemExit(
            "sign_release: the tag has no .github/scripts/build_msi.py - it was tagged "
            "before the installer existed, and the release cannot carry one")
    return script


def product_name(tag, tree):
    """The name the installer carries, as build_msi.py from the tag renders it.

    The installer's signature carries it as its description, which Windows
    shows as the program's name when it asks an administrator to let the
    installer run - the same name Programs and Features lists afterwards.
    Without it that prompt named a string of digits, a temporary copy of the
    file (measured on Windows 11 on 2026-09-29, both copies signed by the
    card). Asked of the tag's own script, so the two cannot disagree.
    """
    said = subprocess.run([sys.executable, installer_script(tree), "--tag", tag, "--product-name"],
                          capture_output=True, encoding="utf-8",
                          env={**os.environ, "PYTHONUTF8": "1"})
    name = said.stdout.strip()
    if said.returncode != 0 or not name:
        raise SystemExit("sign_release: build_msi.py from the tag named no product (exit %d):\n%s"
                         % (said.returncode, said.stderr.strip()))
    return name


def check_installer(tag, tree):
    """Refuse before the card signs anything when the installer cannot be built.

    Stopping after the programs are signed would leave a draft without the
    installer, and the next run signs them all again.
    """
    run([sys.executable, installer_script(tree), "--tag", tag, "--check"])
    print("  its signature will name it %r" % product_name(tag, tree))


def build_installer(tag, tree, work, thumbprint, pin, signtool, dry_run):
    """Build the installer from the signed archives in work, and sign it.

    Signed like the programs, with a timestamp, and its certificate read back
    out of the file and held to the pin. The installer is what an
    administrator runs with the highest rights the machine has, so it is the
    last file to leave unsigned.
    """
    name = product_name(tag, tree)
    run([sys.executable, installer_script(tree), "--tag", tag,
         "--archives", work, "--out-dir", work])
    installers = [n for n in sorted(os.listdir(work)) if n.endswith(".msi")]
    if len(installers) != 1:
        raise SystemExit("sign_release: expected one installer in %s after building it and "
                         "found %d: %s" % (work, len(installers), ", ".join(installers) or "none"))
    path = os.path.join(work, installers[0])
    command = [signtool, "sign", "/sha1", thumbprint, "/fd", "sha256", "/d", name,
               "/tr", TIMESTAMP_URL, "/td", "sha256", "/v", path]
    if dry_run:
        print("    DRY RUN, would run: %s" % " ".join(command))
        return
    run(command)
    run([signtool, "verify", "/pa", "/v", path])
    signer = certificate_of(path)
    if signer != pin:
        raise SystemExit(
            "sign_release: %s was signed by a DIFFERENT certificate\n"
            "  expected %s\n  got      %s\nNothing has been uploaded."
            % (installers[0], pin, signer))
    print("    %s: built from the tagged tree, signed" % installers[0])


def name_for_publication(directory, tag):
    """Give the build's own files the names a person will see, or drop them.

    build.sha256 was the subject list for the statement the runner made. It
    describes archives that no longer exist in that form, so publishing it beside
    the real checksum file would put two lists of checksums on one page and one of
    them would be wrong about half the files.

    The provenance bundle does stay, under a name a person can use: it still
    describes the five archives nothing signed, byte for byte.
    """
    build_sums = os.path.join(directory, "build.sha256")
    # Not renamed and not published: this one names bytes that no longer exist
    # in that form, and it is deleted just below.
    if os.path.isfile(build_sums):
        os.remove(build_sums)
    made = os.path.join(directory, "build.provenance.sigstore.json")
    if os.path.isfile(made):
        os.rename(made, os.path.join(
            directory, "verify-tfg_%s.provenance.sigstore.json" % tag.lstrip("v")))


def write_checksums(directory):
    """The checksum file over what is about to be published, and its own digest."""
    published = sorted(os.listdir(directory))
    lines = []
    for name in published:
        lines.append("%s  %s\n" % (sha256_of(os.path.join(directory, name)), name))
    sums = os.path.join(directory, AUX_PREFIX + "SHA256SUMS.txt")
    with open(sums, "w", encoding="utf-8", newline="\n") as handle:
        handle.writelines(lines)
    print("  %d file(s) listed in %sSHA256SUMS.txt" % (len(published), AUX_PREFIX))
    return sha256_of(sums)


def upload_to_draft(tag, directory, dry_run):
    """Everything a person downloads, onto the draft."""
    files = [os.path.join(directory, n) for n in sorted(os.listdir(directory))
             if not n.endswith(".unpacked")]
    if dry_run:
        print("  DRY RUN, would upload %d file(s)" % len(files))
        return
    run(["gh", "release", "upload", tag, "--repo", REPO, "--clobber", *files])


def ask_for_the_statement(tag, digest, dry_run):
    """Hand the signed bytes back to a workflow, which can sign a statement."""
    if dry_run:
        print("  DRY RUN, would dispatch %s for %s" % (ATTEST_WORKFLOW, digest[:16]))
        return
    run(["gh", "workflow", "run", ATTEST_WORKFLOW, "--repo", REPO,
         "-f", "tag=%s" % tag, "-f", "digest=%s" % digest])


def confirm_draft(tag, wait_seconds, dry_run):
    """Wait for the statement and check the draft is actually complete.

    Without this the script ends at "dispatched, go look" - and a draft
    missing one file looks almost exactly like a finished one.
    """
    if dry_run:
        print("  DRY RUN, not waiting")
        return
    deadline = time.time() + wait_seconds
    while True:
        release = gh_json("release", "view", tag, "--repo", REPO,
                          "--json", "assets,isDraft")
        names = sorted(asset["name"] for asset in release.get("assets", []))
        has_sbom_statement = any(n.endswith(".sbom.sigstore.json") for n in names)
        if has_sbom_statement:
            break
        if time.time() > deadline:
            raise SystemExit(
                "sign_release: the statement about the signed bytes has not arrived after "
                "%d seconds.\nThe draft holds: %s\nLook at the run of %s before publishing "
                "anything." % (wait_seconds, ", ".join(names), ATTEST_WORKFLOW))
        print("    waiting for %s ..." % ATTEST_WORKFLOW)
        time.sleep(10)

    release = gh_json("release", "view", tag, "--repo", REPO, "--json", "assets,isDraft")
    names = sorted(asset["name"] for asset in release.get("assets", []))
    missing = []
    if sum(1 for n in names if n.endswith((".zip", ".tar.gz"))) != 8:
        missing.append("eight archives")
    # One installer for a release, none for a candidate - asked both ways, since
    # an installer on a candidate's page would carry the release's version.
    installers = [n for n in names if n.endswith(".msi")]
    if is_candidate(tag) and installers:
        raise SystemExit("sign_release: %s is a release candidate and its draft holds an "
                         "installer: %s" % (tag, ", ".join(installers)))
    if not is_candidate(tag) and len(installers) != 1:
        missing.append("one installer (it holds %d)" % len(installers))
    # Each of the four is asked for WITH its prefix, not by suffix alone. A
    # suffix would be happy with a file the prefix fell off, and the prefix is
    # the only thing keeping these four at the end of the download list.
    for needed in (AUX_PREFIX + "SHA256SUMS.txt", ".spdx.json",
                   ".sbom.sigstore.json", ".provenance.sigstore.json"):
        if not any((n.startswith(AUX_PREFIX) and n.endswith(needed)) or n == needed
                   for n in names):
            missing.append(needed)
    if missing:
        raise SystemExit(
            "sign_release: the draft is not complete - missing %s.\nIt holds: %s"
            % (", ".join(missing), ", ".join(names)))
    if not release.get("isDraft"):
        raise SystemExit(
            "sign_release: %s is no longer a draft. Nothing here publishes, so "
            "somebody or something else did." % tag)
    print("  the draft holds %d asset(s) and is still a draft" % len(names))


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("tag", help="the release tag, for example v0.2.0")
    parser.add_argument("--dry-run", action="store_true",
                        help="everything except signing, uploading and dispatching")
    parser.add_argument("--wait", type=int, default=300,
                        help="seconds to wait for the statement (default 300)")
    parser.add_argument("--macos-host", default=os.environ.get("TFG_MACOS_HOST"),
                        help="user@host of the Mac that signs the macOS archives, "
                             "or set TFG_MACOS_HOST")
    args = parser.parse_args(argv)

    if not os.path.isfile(PIN_FILE):
        raise SystemExit("sign_release: run this from the root of the repository")
    # Refused here rather than after the Windows half, because stopping halfway
    # would leave a build with three signed archives and two unsigned ones, and
    # a release page cannot say that.
    if not args.macos_host:
        raise SystemExit(
            "sign_release: no Mac to sign the macOS archives on.\n"
            "Pass --macos-host user@host, or set TFG_MACOS_HOST.\n"
            "A bare macOS binary cannot carry a notarisation ticket, so those two\n"
            "archives are rejected by Gatekeeper unless this step runs.")
    check_shapes(args.tag, args.macos_host)
    pin = pinned_digest()
    work = os.path.join("dist", "signing", args.tag)
    tree = os.path.join("dist", "signing", args.tag + ".tree")

    # Asked here, like the Mac above, before the card signs anything: stopping
    # at the installer would leave signed programs and no installer.
    print("\nbefore anything: can this machine build the installer")
    if is_candidate(args.tag):
        print("  %s is a release candidate, so it gets no installer" % args.tag)
    else:
        with tagged_tree(args.tag, tree):
            check_installer(args.tag, tree)

    print("\n[1/9] fetching the build for %s" % args.tag)
    fetch_build(args.tag, work)

    print("\n[2/9] checking it before touching it")
    verify_before_touching(work)

    print("\n[3/9] the card")
    thumbprint = signing_thumbprint(pin)
    signtool = find_signtool()

    print("\n[4/9] signing the Windows programs")
    for name in windows_archives(work):
        sign_archive(os.path.join(work, name), thumbprint, pin, signtool, args.dry_run)

    print("\n[5/9] signing the macOS bundles on %s" % args.macos_host)
    sign_macos(args.tag, work, args.macos_host, args.dry_run)

    print("\n[6/9] the Windows installer")
    if is_candidate(args.tag):
        print("  none for a release candidate")
    else:
        with tagged_tree(args.tag, tree):
            build_installer(args.tag, tree, work, thumbprint, pin, signtool, args.dry_run)

    print("\n[7/9] checksums over what will be published")
    name_for_publication(work, args.tag)
    digest = write_checksums(work)
    print("  %sSHA256SUMS.txt: %s" % (AUX_PREFIX, digest))

    print("\n[8/9] uploading to the draft")
    upload_to_draft(args.tag, work, args.dry_run)
    ask_for_the_statement(args.tag, digest, args.dry_run)

    print("\n[9/9] waiting for the statement and checking the draft")
    confirm_draft(args.tag, args.wait, args.dry_run)

    print("\nDone. %s is a complete DRAFT." % args.tag)
    print("Read it, then publish it from the Releases page.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
