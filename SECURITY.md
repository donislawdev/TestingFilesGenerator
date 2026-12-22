# Security Policy

## Supported versions

Testing Files Generator has a single line of development. Security fixes are made
against the **latest release** and the `main` branch. Please confirm you can
reproduce a problem on the latest version before reporting it.

**Older releases receive nothing.** When a new version is published, the one before
it stops being supported that day: no security updates, no backports, no patched
builds. The supported version is whichever release is currently the latest, for as
long as it is the latest. There is no long-term support line and none is planned,
so the upgrade path for a security fix is always to move to the newest release.

## Reporting a vulnerability

**Please do not open a public issue for security problems.**

Use GitHub's private vulnerability reporting: open the
[Security tab](https://github.com/donislawdev/TestingFilesGenerator/security/advisories/new)
of this repository and choose **Report a vulnerability**. That keeps the report
private until a fix is available.

Please include:

- the version (`tfg version`) and your operating system,
- whether you used the command line (`tfg`) or the window (`tfg-gui`),
- a clear description and the smallest steps to reproduce, ideally one command
  line or one recipe,
- the impact you believe it has.

You can expect an initial response within 14 days or fewer. Once a fix is ready it
ships in the next release, and the advisory is published crediting the reporter
unless you prefer to stay anonymous.

## What this tool does, and what that means for scope

Testing Files Generator writes files. That is the whole product, so a report has to
be about it writing something other than what it was asked to.

**It makes no network connections of any kind.** No telemetry, no update check, no
cloud client, nothing downloaded while it runs. Measured rather than promised: the
command line binary does not link a network package at all. The window binary links
one because the graphical toolkit imports it, and nothing in this project calls it -
a guard refuses a network import inside our own window code, and the `Donate` button
hands a link to your browser rather than fetching anything.

**An AI assistant gets in only when you let it.** `tfg mcp` is a server an
assistant app starts on your computer and talks to through standard input and
output, so it listens on no port. It refuses every request until you run
`tfg mcp allow read --folder ./test-files`, which lets it read in that folder, or
`tfg mcp allow act --folder ./test-files`, which lets it make files there as well.
The window has the same switches under Preferences, AI assistants.
A path or a link out of the folders you opened, a file written over, and a file
removed that it did not make in that session are all reports worth sending. What it
answers goes to the company that runs the assistant, which this program cannot limit.

**It never deletes anything it was not told about.** `tfg cleanup` removes exactly
the files a manifest lists and nothing else.

**It writes only inside the output directory.** A file name is a name rather than a
path, and the manifest name too. Paths that would leave the directory, including
through a symbolic link, are refused. Every file is written under a temporary name
first, and those names are claimed rather than created - so a link left at one of
them by somebody else is a refusal rather than a way out of the directory.

**The Windows and macOS downloads are signed**, and the macOS ones are notarised by
Apple, so they start without a warning about an unknown developer. **The Linux ones
are not signed**, because desktop Linux has no equivalent to sign them with. Verify
any download against `verify-SHA256SUMS.txt` from the same release, and against
its attestation: `gh attestation verify <file> --repo donislawdev/TestingFilesGenerator
--predicate-type https://spdx.dev/Document/v2.3`. That statement is made over the
files as published, after signing, so it fits every download. The build provenance
fits only the unsigned Linux ones, because signing changes the bytes it describes.

**The Windows window archive carries one thing this project did not write:** a
software OpenGL renderer, two files of Mesa llvmpipe in an `opengl` folder next to
the program, for machines whose graphics driver offers no OpenGL 2.1. The release
workflow downloads them from a pinned release of the project that builds them,
checks the archive's SHA-256 and each file's own before unpacking anything, and
signs both files with the same certificate as the program. The sums they were
reviewed at are in `THIRD-PARTY-NOTICES.md`. The program loads them only by their
absolute path under its own directory, and only in two cases: after the driver has
refused, or when asked with `--software-gl`. Never by name from the search path,
and never otherwise.

### In scope

- A way to make the tool write or delete outside the directory it was given.
- A recipe or a manifest that makes it do something other than what it says.
- A crash that corrupts files that were already on disk.
- A way to make `verify` report a file as good when it does not match the manifest.

### Not in scope

- **The content of the files it generates.** Producing a file that some scanner
  dislikes is the purpose of a test file generator, not a vulnerability.
- **Filling a disk when asked to.** The tool refuses a run larger than the free
  space it can see, but a run that fits and then fills the disk did what you asked.
- **A file name your operating system will not store.** That is reported as a
  refusal, on purpose, and is a documented difference between systems.

## Secrets and permissions in this repository

**There are no repository secrets.** Measured again on 2026-09-06: zero. Every
workflow runs on the per-job token GitHub issues for the run, and nothing else is
stored here. Signing happens on the owner's machine, against a key on a card, so
the release workflow never holds one either.

**Access is scoped per workflow.** The main suite, the dependency review and the
release workflow all declare `contents: read` at the top, and the single job that
publishes a release raises `contents: write` on itself. The dependency review
could post a summary comment on a pull request, which would need
`pull-requests: write` - that scope is deliberately not granted, because a failing
check already says what the comment would.

Two workflows hold more. In the one that publishes the website, only the last
job, which deploys what the jobs before it built and uploaded, has `pages: write`
and `id-token: write`. Those jobs have read access only. The workflow runs only for
a push to this repository - a condition added on 2026-08-27 and held by a guard,
because the event it triggers on fires with this repository's permissions. The weekly vulnerability
scan has `security-events: write`, on its one job, to put its results in the
Security tab. It runs on a schedule or by hand, never for a pull request.

**Every action is pinned to a commit** rather than to a tag somebody else can
repoint, and a guard refuses any workflow that names one another way.

**Dependencies are checked on every pull request**, for known vulnerabilities and
for licences. A licence GitHub cannot identify blocks the pull request, because for
a GPL-3.0 project that ships a binary an unidentified licence is the one answer
nobody can act on. A pull request is also blocked when OSV-Scanner finds a known
vulnerability in it that the main branch does not have, in Go modules or in the
Python packages CI installs.

**The main branch is scanned every week** by OSV-Scanner, and what it finds is
listed in the repository's Security tab. A vulnerability published against
something already in use shows up there, even when no pull request touches it.

## Code of conduct

Behaviour in this repository is covered by [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).
