# Testing Files Generator - make real test files at any exact size GUI/CLI + MCP + files tools
<p align="center">
  <b>Follow me:</b>
  &nbsp
  <a href="https://discord.gg/bDTu8HX"><img src="https://cdn.simpleicons.org/discord/5865F2" alt="Discord" height="26" align="absmiddle"></a>
  &nbsp
  <a href="https://facebook.com/donislawdev"><img src="https://cdn.simpleicons.org/facebook/0866FF" alt="Facebook" height="26" align="absmiddle"></a>
  &nbsp
  <a href="https://x.com/donislawdev"><picture><source media="(prefers-color-scheme: dark)" srcset="https://cdn.simpleicons.org/x/FFFFFF"><img src="https://cdn.simpleicons.org/x/000000" alt="X (Twitter)" height="26" align="absmiddle"></picture></a>
  &nbsp
  <a href="https://bsky.app/profile/donislawdev.bsky.social"><img src="https://cdn.simpleicons.org/bluesky/0285FF" alt="Bluesky" height="26" align="absmiddle"></a>
  &nbsp
 <a href="https://store.steampowered.com/developer/DonislawDev"><picture><source media="(prefers-color-scheme: dark)" srcset="https://cdn.simpleicons.org/steam/FFFFFF"><img src="https://cdn.simpleicons.org/steam/000000" alt="Steam" height="26" align="absmiddle"></picture></a>
</p>

[![CI](https://github.com/donislawdev/TestingFilesGenerator/actions/workflows/ci.yml/badge.svg)](https://github.com/donislawdev/TestingFilesGenerator/actions/workflows/ci.yml)
[![Latest release](https://img.shields.io/github/v/release/donislawdev/TestingFilesGenerator?sort=semver)](https://github.com/donislawdev/TestingFilesGenerator/releases/latest)
[![Downloads](https://img.shields.io/github/downloads/donislawdev/TestingFilesGenerator/total)](https://github.com/donislawdev/TestingFilesGenerator/releases)
[![License: GPLv3](https://img.shields.io/badge/License-GPLv3-blue.svg)](LICENSE)
![Platform: Windows](https://img.shields.io/badge/platform-Windows-0078D6)
![Platform: Linux](https://img.shields.io/badge/platform-Linux-FCC624)
![Platform: macOS](https://img.shields.io/badge/platform-macOS-000000)

**Testing Files Generator** is a tool for QA engineers and developers who need real
files to test against - an upload form, a parser, anything that takes a file and
has an opinion about it. You pick one of its 46 formats and the size you want,
and you get **exactly that**: ask for a 10 MB PDF and you get a PDF that a reader
will open, at 10 MB to the byte. Every run also leaves a manifest saying **what
your system should do with each file**, which is the part other generators leave
to you. GUI + CLI

⭐ **If it saved you time, leave a star.** That is how the next tester who
needs it finds out it exists.

## ⚡ What it can do

**Make real files**

- **Hit an exact size, to the byte** - ask for 10485761 bytes and get exactly
  that, never a silently rounded file.
- **Write 46 real formats** - documents, pictures, medical images, text,
  scripts, archives, mail, calendars, subtitles, bank files, data tables,
  telemetry, sound, video and the bodies of upload requests. A generated PNG opens in an image viewer, a DOCX opens in Word, a
  ZIP extracts. Not padded zeros with an extension.
- **Take settings per format** - image dimensions, JPEG quality, spreadsheet
  rows and columns, what goes inside an archive.
- **Make the PDFs people send** - scanned pages, forms, links, attached files,
  a password, mixed paper sizes and blank pages.
- **Fill an archive for real** - a ZIP that holds 200 documents, not a stub with
  the right extension.
- **Draw placeholder pictures** - a flat colour with its size written in the
  middle, for laying out a page before the real pictures exist, as PNG, JPG or
  SVG and as small as the picture allows.
- **Produce ten thousand files at once** - one command, one manifest, and sizes
  drawn from the seed.

**Break files on purpose**

- **Make corrupt test files** - cut the end off a file the way an interrupted
  upload does, overwrite its first bytes with zeros, or add junk after its end.
  Any format, still at the exact size you asked for. See
  [`tfg damage`](#tfg-damage).
- **Break one part of a PDF** - its cross reference table, its end of file
  marker, the length of a stream or its page tree, with every other byte left
  as it was.
- **Send a file under a name no disk stores** - such as `../climbed_out.jpg`,
  to see what your upload does with a path in a file name. The file keeps its
  own name and the manifest says which one to upload it under.

**Answer a testing question in one command**

- **Start from a preset** - ready-made sets for size limits, the upload limits
  of a server, unexpected file names, the PDFs people send, text encodings,
  table imports, picture sizes, the smallest valid files and upload forms.
  Every file says what it is for. See [Presets](#-presets).
- **Build a boundary set** - one byte under a limit, the limit itself, one byte
  over. That is where off by one errors live.
- **Say what should happen to each file** - the manifest carries an expected
  outcome, so your test reads the assertion instead of you writing it out. Where
  the answer depends on how your system is set up, it says so rather than guess.

**Fit into tests and CI**

- **Repeat itself byte for byte** - same recipe and seed, same bytes, on any
  machine. Commit a small recipe instead of large binary fixtures.
- **Plug into your tests** - a pytest plugin, an npm package for Playwright,
  Vitest and `node:test`, a Docker image, and a ready install step for GitHub
  Actions. See [Install](#-install).
- **Fit into CI** - an exit code for every ending, machine readable output, and
  nothing on standard output when a run fails.
- **Send the files to your API** - requests for curl, Postman, Bruno, k6 or
  JMeter that upload the files of a manifest, and a check of each answer
  against what the manifest expects. See [`tfg tool`](#tfg-tool).
- **Clean up after itself** - `verify` tells you nothing moved, `cleanup`
  removes exactly what it wrote and nothing else.

**Check files you already have**

- **Check an archive before unpacking it** - a ZIP, TAR or gzip file is read
  without unpacking anything, and you learn whether it would write outside its
  folder, overwrite a file or fill the disk - the traps known as zip slip and
  zip bomb. See [`tfg tool`](#tfg-tool).
- **Check checksums** - of one file against the one a download page gave you,
  or of a whole folder against its SHA256SUMS, and write one for a folder.

**Your way**

- **Use a window or the command line** - the same engine in both. The window
  has the presets, several batches at once and the tools, opens a recipe file,
  and speaks 19 languages.
- **Ask your AI assistant for the files** - Claude, Copilot, Codex and others
  can plan and make them, or write you a recipe. Off until you allow it, and
  only in the folders you open. See
  [AI assistants](#-ai-assistants-mcp).
- **Work completely offline** - no account, no cloud, no telemetry, no update
  check. The command line binary has no network stack compiled into it at all.
- **Cost nothing and stay out of your way** - GPL-3.0, and the files you
  generate are yours with no strings attached.

![The desktop window of Testing Files Generator setting up a batch of log files and picking a format, then the size-boundaries and filename-handling presets writing their files into a folder beside it](.github/tfg-in-work.gif)

![The Star button at the top of this page, with a cursor pressing it](.github/star-the-repo.gif)

## 🧭 Table of contents

This README is also the manual. The short version is above the line, the full
reference is below it.

- [What it can do](#-what-it-can-do)
- [Install](#-install)
- [Quick start](#-quick-start)
- [Formats it generates](#-formats-it-generates)
- [Presets](#-presets)
- [The problem it solves](#-the-problem-it-solves)
- [What makes it different](#-what-makes-it-different)
- [Reference](#reference)
  - [Commands](#️-commands)
  - [Recipes](#-recipes)
  - [Formats in detail](#-formats-in-detail)
  - [The manifest](#-the-manifest)
  - [The desktop window](#️-the-desktop-window)
  - [AI assistants (MCP)](#-ai-assistants-mcp)
  - [Using it in CI](#️-using-it-in-ci)
  - [Questions](#-questions)
  - [Where this is](#-where-this-is)
  - [Everything inside a generated file is made up](#-everything-inside-a-generated-file-is-made-up)
  - [Licence](#-licence)

## 📦 Install

**Download a binary.** Take the archive for your system from the
[releases page](https://github.com/donislawdev/TestingFilesGenerator/releases),
unpack it and run it. `tfg` is the command line, `tfg-gui` is the desktop
window. The Windows and macOS downloads are signed, so they start without a
warning about an unknown developer. The Linux ones are not, because desktop
Linux has no equivalent to sign them with.

**With the Windows installer.** The `.msi` on the same page installs the
window and the command line for every account on the machine, puts `tfg` on
the `PATH` and the window in the Start menu. It asks for administrator rights.

**With winget or Chocolatey, on Windows.** The window and the command line are
two packages, so install the one you need or both:

| | the window, `tfg-gui` | the command line, `tfg` |
|---|---|---|
| winget | `winget install DonislawDev.TestingFilesGenerator` | `winget install DonislawDev.TestingFilesGenerator.CLI` |
| Chocolatey | `choco install testing-files-generator` | `choco install testing-files-generator-cli` |

Both catalogues review each version, so a new release can take some days to
arrive there.

**With Docker.** The command line also comes as an image for Linux, on x64 and
Arm. It holds the program from the release archive and nothing else, and it
runs with no network:

```
docker run --rm --network none -v "${PWD}:/work" ghcr.io/donislawdev/tfg:0.7.0 generate --format pdf --size 1mb
```

The files land in the current folder. On Linux add
`--user "$(id -u):$(id -g)"`, so the image may write there and the files
belong to you. In Git Bash on Windows put `MSYS_NO_PATHCONV=1` before
`docker`, because Git Bash otherwise turns `/work` into a Windows path and
the folder is not mounted. With no folder mounted the run stops with
exit code 5 instead of writing files that disappear with the container.

**With npm, for tests in Node.** The
[testing-files-generator](npm/testing-files-generator/README.md) package
gives Playwright, Vitest and `node:test` a generated set and what the system
under test should do with each file, and installs the `tfg` of the same
release for your system:

```
npm install --save-dev testing-files-generator
npx tfg version
```

It comes for Windows and Linux on x64 and Arm, and for macOS on Apple silicon.

**With pip, for tests in Python.** The
[testing-files-generator](python/testing-files-generator/README.md) package
gives pytest and unittest a generated set and what the system under test
should do with each file, and installs the `tfg` of the same release for your
system. pytest finds its plugin on its own:

```
pip install testing-files-generator
tfg version
```

If `tfg` is not found, the folder pip puts programs in is not on your
`PATH`, and `python -m testing_files_generator version` runs the same tfg.

It comes for Windows and Linux on x64 and Arm, Alpine among them, and for
macOS on Apple silicon. uv installs it as well.

**From source.** Needs Go 1.27.5 or newer, and nothing else:

```
git clone https://github.com/donislawdev/TestingFilesGenerator
cd TestingFilesGenerator
go build -tags "$(cat .github/build-tags)" ./cmd/tfg
```

**The tag is not optional.** The AVIF encoder has an assembly path that reads
past the end of a buffer and takes the process down on some picture sizes, and
the tag turns it off. Building without it does not compile, and says so. The
files it produces are the same either way.

Go cannot install the program straight from the address of this repository,
because the source carries its own copy of one library. Clone it as above.

The desktop window is a second binary,
`go build -tags "$(cat .github/build-tags)" ./cmd/tfg-gui`. It draws
through OpenGL and reaches it through C, so that one needs a C compiler and is
built natively on each system. Built without one it still compiles, and says on
start that it has no window in it and that everything is on the command line.

The window needs OpenGL 2.1 to draw. On Windows the archive carries a
software renderer for machines whose graphics driver offers none - Mesa
llvmpipe, in an `opengl` folder next to `tfg-gui.exe` - and the window uses it
by itself when the driver refuses: a virtual machine without 3D acceleration,
a remote desktop, a server. Drawn that way it is slower and says so on its
About screen. On a machine with a driver the folder is not touched unless
you ask: `tfg-gui --software-gl` loads the renderer on any Windows machine,
which is the way to see the window as a machine without a driver sees it. Keep
the folder next to the program: without it, and without a driver, the window
says what it looked for in a dialog and on standard error, and exits 1. Linux
has Mesa in the system and macOS has never lacked what the toolkit needs, so
nothing of the kind ships there, and there the flag says so and changes
nothing. The command line needs no graphics driver and does everything the
window does.

## 🚀 Quick start

**1. Make a file.** One PNG, exactly two megabytes:

```
tfg generate --format png --size 2mb --out ./out
```

**2. Make a lot of files.** Ten thousand log files, each between one and eight
kilobytes, with the sizes drawn from the seed so tomorrow gives the same set.
**Give each run its own folder** - the manifest is the only record of what a
run wrote, so the tool refuses to write a second one over it:

```
tfg generate --format log --size-range 1kb-8kb --count 10000 --out ./logs
```

**3. Check them, then remove them.**

```
tfg verify ./logs/manifest.json
tfg cleanup ./logs/manifest.json --yes
```

```
logs matches ./logs/manifest.json: 10000 files checked
```

**4. Make placeholders for a page.** Six pictures of 1200 by 630 that say
`Hero 1` to `Hero 6`, each as small as it can be:

```
tfg generate --format png --size smallest --count 6 --set content=placeholder --set width=1200 --set height=630 --set "text=Hero {index}" --out ./hero
```

**Sizes count in 1024s**, the way your file manager does, so `2mb` means
2097152 bytes. A plain byte count works too: `--size 2097152`.

## 📁 Formats it generates

Every one is a **real file of that format** - it opens in the software that
owns it, at the exact size you asked for:

| group | formats |
|---|---|
| 📄 **Documents** | `pdf`, `docx` (Word), `xlsx` (Excel), `pptx` (PowerPoint), `rtf` (Rich Text Format) |
| 🖼️ **Images** | `png`, `jpg`, `bmp`, `gif`, `ico`, `svg`, `tiff`, `webp`, `avif`, `jxl` |
| 🩻 **Medical images** | `dicom` (CT, MR, X-ray, ultrasound and pictures of a screen) - the patient in every file is made up |
| 📝 **Text and markup** | `txt`, `md`, `csv`, `json`, `xml`, `html`, `log` |
| ⚙️ **Configuration** | `yaml`, `toml`, `ini`, `env` (the variables of a `.env` file) |
| 📜 **Scripts** | `ps1` (PowerShell) - every script only reads the orders written in it and prints a summary, so it is safe to run |
| 🗺️ **Maps** | `geojson` (RFC 7946) |
| ✉️ **Mail** | `eml` (RFC 5322 with MIME, real files attached) |
| 📅 **Calendars and contacts** | `ics` (iCalendar events and tasks), `vcf` (vCard 2.1, 3.0 and 4.0) |
| 💬 **Subtitles** | `srt` |
| 🏦 **Bank files** | `mt940` (SWIFT MT940 account statements), `elixir0` (Polish Elixir-0 payment orders), `nacha` (US ACH payments) - every bank in them is made up, and its number still passes the check programs make |
| 📊 **Data tables** | `parquet` (Apache Parquet) |
| 🧬 **Sequencing reads** | `fastq` |
| 📡 **Telemetry** | `otlp` (OpenTelemetry traces, logs and metrics as OTLP JSON) |
| 📤 **Request bodies** | `multipart` (a form upload with real files inside, as a browser sends it), `json-base64` (one real file in base64 inside JSON) - the file is the whole body of the request, so its size is the size a server's limit counts |
| 🗜️ **Archives** | `zip`, `targz` (`.tar.gz`) |
| 🔊 **Audio** | `wav` |
| 🎞️ **Video** | `webm`, `mp4` (both AV1, no sound) |

Coming next: `7z`, `mp3`.

Most of them take settings of their own - image dimensions, JPEG quality, PDF
page count, rows and columns in a spreadsheet, what goes inside an archive. See
[format settings](#per-format-settings).

## 🧪 Presets

A preset is a ready-made set of files that answers one common testing question,
so you do not have to design the set yourself. Every file in it says what it is
for, and the manifest says how your system should react to it:

| preset | the question it answers |
|---|---|
| `empty-and-minimal` | Does a file that is valid and as small as the format allows get through? |
| `filename-handling` | Will my system store, show and give back a file name it did not expect? |
| `pdf-intake` | Does my system handle the PDFs people actually send? |
| `picture-sizes` | Does my system take pictures at the sizes screens and platforms use? |
| `server-limits` | Does my server refuse a request where its limit says, and does it count the form around the file? |
| `size-boundaries` | Is a size limit enforced exactly where it is declared? |
| `tabular-import` | Does my table import survive what real tools export? |
| `text-encoding` | Does my reader know which encoding a file is in, or is it guessing? |
| `upload-validation` | Does my upload form take what it should and turn the rest away? |

```
tfg preset show size-boundaries
tfg generate --preset size-boundaries --limit 10mb --out ./limits
```

`show` tells you what the set would cost before you build it, and says outright
when a number is a placeholder of ours rather than a limit of yours. Presets are
ordinary recipes underneath - `tfg preset eject size-boundaries` prints the
recipe and you edit it from there. The Presets screen of the window offers the
same ones.

## 🤔 The problem it solves

You are testing software that accepts files from people. Sooner or later you
need:

- a PDF of **exactly** 10 MB, to find out whether the upload limit is real
- the three files that sit either side of that limit, to catch off by one errors
- 10,000 log files, to see what the nightly job does when the folder is big
- a ZIP that genuinely holds 200 documents, not a stub with the right extension
- a 4 GB file, without keeping a 4 GB file in your repository
- the **same** fixtures on your laptop and on the build server, byte for byte

Making one such file by hand is easy. Making them repeatedly, at exact sizes, in
formats that really open in real software, is the tedious part - and that is the
part this replaces.

**Who it is for:** QA engineers, test automation, and anyone whose code has an
upload form, an import routine, a parser or a storage quota behind it.

## ⭐ What makes it different

Other generators stop at the bytes. They hand you a folder, and you are still
the one deciding what each file is supposed to prove.

This one answers the question your test actually asks: **what should happen when
this file arrives?**

Every run writes a `manifest.json` beside the files - a plain list of everything
it produced, and for each entry a declared expectation. Say your upload endpoint
allows 1 MB. Ask for the three files that sit on that line:

```
tfg generate --preset size-boundaries --limit 1mb --spread 1B --format pdf --out ./edges
```

| file | bytes | your system should | because |
|---|---|---|---|
| `1mb_under_1b.pdf` | 1048575 | **accept** it | it is inside the limit |
| `1mb_at_limit.pdf` | 1048576 | **accept** it | the limit itself is allowed |
| `1mb_over_1b.pdf` | 1048577 | **reject** it | `size_limit` |

Three files, three different answers, in machine readable form. Your test reads
the manifest instead of you hand writing the assertions:

```python
import json
import os

directory = "edges"
manifest = json.load(open(os.path.join(directory, "manifest.json")))

for entry in manifest["files"]:
    response = upload(os.path.join(directory, entry["path"]))
    outcome = entry["expected"]["outcome"]
    if outcome == "accept":
        assert response.ok, entry["path"]
    elif outcome == "reject":
        assert not response.ok, entry["path"]
```

A run from a preset also writes `manifest.instructions.md` - the same facts for
a person to read: every file, what your system should do with it and why the
file is in the set.

And where the right answer genuinely depends on your own policy, the manifest
says `unspecified` instead of inventing one. A generator that guesses produces
false failures, and a suite that cries wolf gets switched off.

---

# Reference

Everything the tool does, in one place.

## 🎛️ Commands

```
tfg generate    produce files, from a recipe or from flags
tfg validate    check a recipe and write nothing
tfg verify      check a folder against a manifest
tfg cleanup     remove the files a manifest lists
tfg recipe fmt  print a recipe in its settled shape
tfg preset      build a set of files from a named test question
tfg formats     list the formats this build supports
tfg damage      list the ways this build can break a file on purpose
tfg tool        small things to do with files you already have
tfg mcp         let an AI assistant plan and make files
tfg version     print the tool version
tfg license     print the licence and what it means for generated files
```

### `tfg generate`

```
tfg generate <recipe.yaml> [flags]      settings come from the file
tfg generate --format txt --size 1mb    settings come from the flags
```

| flag | what it does |
|---|---|
| `--format <id>` | format of the files, for example `txt` |
| `--size <size>` | exact size of every file, such as `10mb` or a plain byte count. `smallest` makes each picture as small as it can be at the `width` and `height` you set |
| `--size-range <a-b>` | a size drawn per file from a range, such as `1kb-8kb`. The draw comes from the seed |
| `--boundary <size>` | three files around a limit: one byte under, the limit, one byte over |
| `--count <n>` | how many files to produce. Default `1` |
| `--id <name>` | id of the target. The content of its files follows from it and from the seed, so another id gives other files. Default `files` |
| `--name <template>` | name template, for example `invoice_{index:04}.txt` |
| `--send-as <name>` | the name to give the file to your system, when it is one no disk stores, such as `../climbed_out.jpg`. The file keeps its own name and the manifest carries this one |
| `--out <dir>` | folder to write into. Default `.` |
| `--number-if-taken` | when `--out` already holds an earlier run, add this one beside it: every name of the run, its manifest's too, gets a number such as `-2`, and nothing already there changes. Without it such a run is refused with code `5`. A name the number would make too long for a file name is refused with the same code |
| `--seed <n>` | the number every byte of the run comes from. The same seed gives the same files |
| `--set <k>=<v>` | a format setting, repeatable: `--set width=1920 --set height=1080` |
| `--damage <name>` | break the files on purpose, repeatable and applied in order. Run `tfg damage` for the list |
| `--expected <outcome>` | `accept`, `reject`, `sanitize` or `unspecified` |
| `--expected-reason <r>` | why that outcome, from the closed list below |
| `--preset <id>` | build the set a named test question calls for |
| `--clean` | turn off the self describing label written inside each file |
| `--dry-run` | count and show, write nothing at all |
| `--json` | write the manifest to standard output |
| `--memory <m>` | how much memory the run may use: `auto` (the default, half of what this computer gives the program), a size such as `8gb`, or `off` for no limit. Pictures wait for room rather than all being held at once, and a plan larger than this is refused before anything is written. When a run gets close to this amount, the program frees memory more often, which makes the run slower. A run that needs more memory than this still gets it. Under `auto`, a plan of up to 2.0 GB is never refused. Also on `validate` and `preset show` |

### `tfg validate`

```
tfg validate <recipe.yaml> [--json] [--memory <m>]
```

Checks a recipe and writes nothing. Reports **every** problem at once rather
than the first, and each one names the setting it is about. Prints a hash of the
recipe in its settled shape - the same hash that goes into the manifest.

### `tfg verify`

```
tfg verify <manifest.json> [--against <dir>] [--json]
```

Reports files that are missing, files nobody asked for, and files whose content
has changed. `--against` picks a different folder - by default it checks the
one holding the manifest.

### `tfg cleanup`

```
tfg cleanup <manifest.json> [--yes] [--force] [--with-manifest] [--against <dir>] [--json]
```

Removes what the manifest lists and **nothing else**. Without `--yes` it deletes
nothing and prints what it would remove. A file whose content changed since it
was written is left alone and reported, because it may not be ours - `--force`
removes those too. `--with-manifest` removes the manifest and the instructions
beside it as well, once every file it lists is gone. The list printed without
`--yes` names them too.

### `tfg recipe fmt`

```
tfg recipe fmt <recipe.yaml> [-w] [--check]
```

Prints a recipe in its settled shape, comments kept. `-w` writes it back to the
file, `--check` prints nothing and ends with code `3` when the layout is not
settled - useful in a pre-commit hook. It says nothing about whether the recipe
is **valid**, which is what `tfg validate` is for.

### `tfg preset`

```
tfg preset list [--json]              what this build offers
tfg preset show <id> [--json]         what it takes and what it would produce
tfg preset eject <id> -o my.yaml      the recipe it stands for, to edit
```

`-o` writes the recipe byte for byte as it would be printed, and refuses a file
that is already there. `tfg preset eject <id> > my.yaml` does the same in cmd,
bash and PowerShell 7. Windows PowerShell 5.1 saves it as UTF-16, which `tfg`
refuses to read, so use `-o` there.

### `tfg formats`

```
tfg formats [--json]     every format, with fidelity, determinism and smallest size
tfg formats <id>         what a single format accepts
```

### `tfg tool`

```
tfg tool list [--json]                          the tools this build has
tfg tool show <id> [--json]                     what one tool works on and takes
tfg tool checksum <file> [--algorithm sha256] [--expected <checksum>] [--json]
tfg tool checksum-write <folder> [--algorithm sha256] [--json]
tfg tool checksum-check <checksum_file> [--json]
tfg tool archive-scan <archive> [--unpacked_limit <size>] [--json]
tfg tool duplicates <folders>... [--kind all] [--at_least <size>] [--hidden skip] [--json]
tfg tool photo-fit <photos>... [--limit <size>] [--longest_side <px>] [--save_as same] [--json]
tfg tool api-requests <manifest> --url <address> [--target curl] [--method POST] [--json]
tfg tool api-judge <manifest> <results> [--json]
```

Small things to do with files you already have, beside the generator. Every tool
is also on the Tools tab of the window, with the same settings. The first one
works out the checksum of a file - md5, sha1, sha256, sha512 or crc32, sha256
unless you ask - and compares it with one you were given, telling the algorithm
from its length. A checksum that does not match ends with code 7, the same as
`tfg verify`. crc32 is the one ZIP and PNG use, not the one `cksum` prints.

`checksum-write` writes the checksum of every file in a folder into SHA256SUMS
beside them, the same bytes `sha256sum` writes, and never over one that is
there. `checksum-check` checks every file a checksum file lists, in the folder
the checksum file is in. Files it does not list are not looked at, the same as
`sha256sum -c`, and a path that leaves that folder is refused rather than read.

`archive-scan` looks into a ZIP, TAR, TAR.GZ or gzip file without unpacking it
and says whether unpacking it is safe: no entry written outside the folder, no
link, no device, no two names landing on one file, no name a system cannot
write, nothing built to explode and nothing damaged. Archives inside it - a
ZIP in a ZIP, a JAR in a WAR, a DOCX in a TAR - are read the same way, in
memory, up to 16 deep, and a trap in one of them is a trap in the whole: a
program that unpacks everything inside unpacks those too. An archive inside
larger than 256 MB, or than what is left of it while the archives around it
are held, or one this tool does not read, is reported as not checked.
`--unpacked_limit 500mb` also reports an archive that unpacks to more than
that, counting the archives inside. Safe ends with code 0, anything found with
7. A report lists 100 findings of each kind and counts the rest, and what the
tool holds in memory has a ceiling whatever the archive holds.

`duplicates` looks through folders and shows the files whose content is exactly
the same, whatever they are called, with the space their copies take. A whole
folder that is there twice is one row. It only reads, so removing copies is up
to you. Hidden files, links, empty files and files that are only in the cloud
are left out and counted. A file that cannot be read is named, and the run then
ends with exit code 8. `--kind pictures` looks at pictures alone, and
`--at_least 1mb` shows only the copies that take real space. On a Mac, a copy
made in Finder can share its space with the original, so removing it may free
less than the table says.

`photo-fit` writes a smaller copy of each photo, and the photos stay as they
are. The copy of `holiday.jpg` is `holiday-smaller.jpg` beside it, and the
copies of a whole folder go into `smaller` in that folder. A name that is taken
gets a number, such as `smaller-2`. With no settings each copy is as small as
it goes without a difference you would see. `--limit 2mb` keeps every copy
under a size, for a form or a mailbox that refuses larger ones, and
`--longest_side 1920` keeps its longer side to that many pixels. It reads JPG,
PNG, WebP, AVIF, JPEG XL, TIFF, BMP and GIF, and writes JPG, PNG, AVIF or JPEG
XL, chosen with `--save_as`. The copies carry no location, date or camera.
HEIC, camera RAW and HDR photos, and files with more than one picture, are
refused with what to do instead. A photo that cannot be read is named, and the
run then ends with exit code 8. Nothing leaves your computer.

`api-requests` writes the requests that send the files a manifest lists to
your API, for curl, Postman, Bruno, k6 or JMeter. It sends nothing itself, and
the address only goes into what it writes: one file, or for Bruno a folder with
one file a request. It prints the command that runs them. A file no longer on
the disk, or one the chosen tool cannot send, is left out and named.

With `--method POST`, the default, each file goes in the form field `file`
under the name the manifest gives it, and `--field` names another field. With
`--method PUT` the file alone is the body. Files of the formats `multipart` and
`json-base64` are whole request bodies already, so they go as they are with
either method.

A status of 2xx counts as the file taken, and 400, 413, 415 or 422 as the file
refused. Change them with `--accept` and `--reject`. 401, 403, 404, 429 and 5xx
are failures with their cause named, because they say nothing about the file. A
file whose answer the manifest leaves to the policy of your application is sent
without a check and listed as not judged.

With `--auth bearer` the requests read a token from the environment variable
`TFG_API_TOKEN` when they run, and the token is never written into what this
tool writes. Newman and Bruno take it on their own command line, as `--env-var
TFG_API_TOKEN=<token>`.

Postman, Bruno, k6 and JMeter check every answer in their own report. With curl
and k6, keep what they print and give it to `api-judge`, with the same
`--accept` and `--reject`. It ends with code 7 when a file did not get the
answer the manifest expects.

### `tfg damage`

```
tfg damage [--json]      every damage, with the smallest file it takes and its settings
tfg damage <id>          what one damage does to the bytes, what it takes, and where the
                         outcome depends on your system
```

A damaged file comes out **exactly** the size you asked for. That is the third
question an upload validator asks - does it open - and until damage arrived every
file this tool wrote was well formed by definition. Three damages work with every
format:

| damage | what it does |
|---|---|
| `zero-head` | overwrites the first bytes with zeros (`bytes`, 8 unless you say otherwise) |
| `truncate` | cuts the end off, the way an interrupted upload leaves a file (`missing`, the percent of the whole file that is gone, 50 unless you say otherwise) |
| `append-junk` | writes random bytes after the end (`bytes`, 64 unless you say otherwise) |

Five more break one part of a PDF's structure and change nothing else, so the
file keeps its size and every other byte:

| damage | what it does |
|---|---|
| `pdf-xref-offsets` | moves every entry of the cross reference table one byte further |
| `pdf-startxref` | points the startxref line at the start of the file, where there is no table |
| `pdf-eof-marker` | changes the closing `%%EOF` to `%%EOX` |
| `pdf-stream-length` | makes the length the first stream declares wrong |
| `pdf-missing-pages` | points the catalog at a page tree the file does not have |

They work on PDF files only. `tfg damage` prints `Only for: pdf` under each and
`tfg damage --json` carries `formats`. A run asking for one on another format
is refused before anything is written, with exit code 4 when the damage comes
from `--damage` and 3 when it comes from a recipe. The damage list in the window
shows only the damages the chosen format takes. PDF readers rebuild a
broken cross reference table and read a file with no `%%EOF`, so for the first
four the manifest says the outcome depends on your system. Every reader refuses
a PDF with no pages, so for `pdf-missing-pages` it expects a rejection.

Where the damage breaks the rules of the format, the manifest records the file as
expected to be rejected, with certainty. Where readers differ - a text cut short is
still text, and most viewers skip bytes after the end of a PNG - it says the outcome
is `unspecified` and depends on your system, offers both answers in
`policy_options`, and says why in `detail`. `tfg damage <id>` lists those formats,
and `tfg damage --json` carries them as `policy_dependent`. An entry with
`settings` holds only for files made with those values, and one with
`damage_settings` only for those values of the damage itself: programs do not
look at the first four bytes of a Parquet file, so `zero-head:bytes=4` depends
on your system and more zeros are always refused.

Use them with `tfg generate --damage <id>`, repeatable and applied in the order
given, or with the `damage` key of a target in a recipe:

```
tfg generate --format png --size 20kb --count 10 --damage zero-head:bytes=16 --out ./zero-head-16
tfg generate --format zip --size 5mb --damage truncate:missing=30 --out ./cut
```

In a recipe a damage is its name, or its name under `type` with its settings
beside it:

```yaml
targets:
  - id: cut
    format: zip
    size: 5mb
    damage:
      - type: truncate
        missing: 30
```

A damaged file names its damage in its label, beside the size it has on disk:
`tfg - txt - 10485760 B - damage truncate:missing=50 - seed c2a547b2`. So two
texts cut by different shares can be told apart from their first line, although
the text after it is the same. A picture or a film draws its label without the
size, `tfg - png - damage zero-head:bytes=16 - seed c2a547b2`, so a picture of a
given width and height is the same picture at every size you ask for. A long
list of damages names the first few and how many more there are, and the
manifest lists every one. The label is still
written before the damage, so the damage can overwrite it, and the manifest does
not promise it is there.

`truncate` removes the same percentage of the content as of the file:
`missing=50` leaves about the top half of a PNG's picture, half of a WAV's sound
or half of a text's lines, the way an interrupted upload does. A file of a few
kilobytes cut by 1% or 2% can lose less of its content than that, or none of it
when the cut falls in what the format puts after the content, such as a ZIP's
list of its files. The manifest says where each cut fell: the `truncate` entry
carries `cut`, with `in` (`content`, `padding`, `structure` or `end`) and
`content_kept_bytes`, and with `content_bytes`, how long the content of the whole
file is, where that is known. A cut in the padding also gets the note
`cut_in_padding`.

The smallest file a damage can be given follows its settings, so the column is
measured with the defaults. Ask for less and the run is refused before anything is
written, naming a size that would work. A setting outside what the damage takes,
such as `truncate:missing=95`, is refused before anything is written as well, and
the run ends with code 2.

Asking for `--expected accept` beside a damage that breaks the rules of the
format is refused too, because nothing that follows them accepts the file. Where
the outcome depends on your system, `accept` is allowed and records your policy.
Write `sanitize` if the system under test is meant to repair the file, or
`unspecified` if that is the question you are asking - both of those, and
`reject`, work as they always did. `truncate` placed after `append-junk` is
refused, because it would cut away the bytes that were added, and so is a damage
that changes the length of an archive that takes its size from what it holds. A
PDF damage listed with `truncate` or `zero-head` is refused for the same reason:
either could cut away or write over the part it breaks. So is one PDF damage listed
twice, because the second can put back the bytes the first broke.

## 📜 Recipes

A recipe is a YAML file describing a whole run. Commit it beside your tests and
the fixtures stop being binaries in your repository:

```yaml
# fixtures.yaml
version: 1
seed: 7741

defaults:
  label: true

targets:
  - id: invoices
    format: pdf
    count: 25
    size: 300kb
    name: invoice_{index:04}.pdf
    properties:
      pages: 3
      page_size: a4
    expected: accept

  - id: over_the_limit
    format: png
    count: 2
    size: 12mb
    expected:
      outcome: reject
      reason: size_limit

  - id: bundle
    format: zip
    contains:
      - format: txt
        count: 200
        size: 4kb

output:
  dir: ./fixtures
  manifest: manifest.json
```

```
tfg validate fixtures.yaml
tfg generate fixtures.yaml
```

### Top level keys

| key | meaning |
|---|---|
| `version` | recipe schema version. `1` |
| `seed` | the number that makes a run repeatable. Same seed, same bytes |
| `defaults.label` | write the self describing label inside each file. Default `true` |
| `targets` | the list of things to produce. See below |
| `extends` | a preset to build on, as `preset:size-boundaries`. Its files come first and your `targets` are added after them. See [Building on a preset](#building-on-a-preset) |
| `with` | the preset's parameters, written the way the flags take them: `limit: 5mb`, `spread: 1B,1kb,1mb`, `format: png`. One left out stands in from its default, and the manifest says so |
| `output.dir` | where the files and the manifest go. A relative path is read from the folder you run in, not from the one the recipe sits in |
| `output.manifest` | manifest file name. Default `manifest.json` |

So a recipe kept in `recipes/` with `dir: out` writes into `out` next to you, not
next to the recipe. Give an absolute path, or `--out`, when you want it fixed.

### Target keys

| key | meaning |
|---|---|
| `id` | names the target, and is the anchor its seeds are derived from |
| `format` | one of the formats below |
| `count` | how many files. Default `1` |
| `size` | exact size of every file, or `smallest` for a picture with its `width` and `height` set |
| `size-range` | a size drawn per file from a range, such as `1kb-8kb` |
| `boundary` | three files around a limit: under, at, over |
| `contains` | for archives: entries of `format`, `count` and `size` |
| `name` | name template, such as `invoice_{index:04}.pdf` |
| `send-as` | the name to give these files to your system, when it is one no disk stores, such as `../climbed_out.jpg` |
| `label` | override `defaults.label` for this target |
| `damage` | break the files on purpose, a list applied in order. See [`tfg damage`](#tfg-damage) |
| `group` | a label carried into the manifest, for grouping in reports |
| `purpose` | what the files are for, in your own words. It goes into the manifest and into the instructions written beside it |
| `properties` | the format's own settings. See the table below |
| `expected` | what your system should do with these files |

**Every target needs exactly one of `size`, `size-range`, `boundary` or
`contains`.** Two of them is an error, and so is none.

### Declaring expectations

Short form, when the outcome is enough:

```yaml
expected: accept
```

Long form, when the reason matters:

```yaml
expected:
  outcome: reject
  reason: size_limit
```

**Outcomes:** `accept`, `reject`, `sanitize`, `unspecified`.

**Reasons** are a closed list, so a report can group by them:

`content_malformed`, `count_limit`, `dimensions_limit`, `duplicate`,
`encoding_invalid`, `extension_rule`, `filename_invalid`, `filename_too_long`,
`filename_traversal`, `malware_signature`, `mime_mismatch`, `nesting_depth`,
`none`, `size_limit`, `size_zero`.

A reason names **the rule in play**, not the verdict. That is why the same
reason can sit under either outcome - a file one byte under a limit is
`accept`, and the rule it is about is still `size_limit`.

### Building on a preset

A recipe can start from a preset's set and add its own files:

```yaml
version: 1
seed: 7
extends: preset:size-boundaries
with:
  limit: 5mb
  format: png
targets:
  - id: our-legacy-format
    format: tiff
    count: 1
    size: 3mb
```

This is the same run as `tfg preset eject size-boundaries --limit 5mb --format png`
with the extra target typed under it, byte for byte. The file is shorter, it
says which question the set answers, and the manifest records the preset under
`run.preset` with the parameters you left out listed as `defaulted`. A target
whose `id` the preset already uses is refused, never silently replaced. A
recipe with `extends` and no `targets` of its own is legal, and it is how a
preset run is committed to a repository. The `--limit` and other preset flags
do not apply beside a recipe file, and the recipe's `with` is where they go.

### Not built yet

These keys are recognised and **refused with a message saying so**, never
ignored quietly: `policy`, `engine`, `defaults.fill`, `fill` on a target,
`output.split_threshold`. `extends` names a preset and nothing else yet, so a
recipe cannot build on another file.

## 📁 Formats in detail

The formats are listed near the top of this file. Each is produced at an
exact size and checked against independent readers before it ships - a PNG is
opened and its pixels compared, a DOCX is read back by three separate
libraries, an archive is extracted.

```
tfg formats           # every format, with fidelity, determinism and smallest size
tfg formats png       # what a single format accepts
```

### Per format settings

Set them with `--set key=value` on the command line, or under `properties:` in a
recipe. `tfg formats <id>` prints the allowed range or list for each:

| format | settings |
|---|---|
| `pdf` | `pages`, `page_size`, `orientation`, `rotate`, `pdf_version`, `compression`, the page content `content`, `blank_pages` and `images`, the forms and links `form_fields`, `bookmarks`, `links`, the attached files `attachments`, `attachment_format`, `attachment_size`, the lock `encryption`, `password`, `owner_password`, `permissions`, and the document properties `title`, `author`, `subject`, `keywords`, `creator`, `producer`, `created`, `modified` |
| `png` | `width`, `height`, `content`, `text`, `background`, `foreground`, `guides` |
| `bmp`, `tiff`, `webp` | `width`, `height` |
| `gif` | `width`, `height`, `frames` |
| `jpg` | `width`, `height`, `quality`, `content`, `text`, `background`, `foreground`, `guides` |
| `avif`, `jxl` | `width`, `height`, `quality` |
| `ico` | `width`, `height`, `embed` |
| `wav` | `sample_rate`, `bit_depth`, `channels`, `content` |
| `webm`, `mp4` | `width`, `height`, `duration`, `change_interval`, `frame_rate`, `keyframe_interval`, `quality` |
| `zip` | `entries`, `entry_format`, `entry_size`, `compression`, `depth`, `directory_entries`, `password`, `encryption` |
| `targz` | `entries`, `entry_format`, `entry_size`, `compression`, `depth`, `directory_entries`, `entry_mode`, `entry_owner` |
| `docx` | `paragraphs` |
| `xlsx` | `rows`, `columns` |
| `pptx` | `slides` |
| `rtf` | `characters`, `text_encoding`, `elements`, `nesting`, `links`, `inline`, `inline_format`, `inline_size`, `picture_data` |
| `csv` | `delimiter`, `line_ending`, `header`, `quote_style`, `columns` |
| `log` | `entry_format`, `timestamps`, `rate`, `methods`, `status_mix`, `level_mix`, `ip_version`, `line_ending` |
| `txt`, `md`, `xml` | `encoding`, `bom` |
| `json` | `formatting` |
| `geojson` | `geometry`, `formatting`, `precision`, `altitude`, `vertices`, `holes`, `winding`, `antimeridian`, `unlocated`, `ids`, `bbox` |
| `multipart` | `files`, `file_format`, `file_size`, `field`, `filename_style`, `part_type`, `line_endings` |
| `json-base64` | `file_encoding`, `file_format`, `field`, `name_field`, `type_field` |
| `otlp` | `signal`, `formatting`, `batch`, `start`, `rate`, `depth`, `status_mix`, `level_mix`, `trace_context`, `metric_kind`, `temporality`, `exemplars`, `interval`, `id_encoding`, `enum_encoding`, `key_case`, `large_numbers`, `bom`, `time_order`, `end_before_start`, `empty_envelope`, `body`, `non_finite` |
| `eml` | `body`, `layout`, `text_encoding`, `charset`, `headers`, `recipients`, `line_endings`, `attachments`, `attachment_format`, `attachment_size`, `filename_style`, `message_depth`, `inline`, `inline_format`, `inline_size` |
| `svg` | `width`, `height`, `content`, `text`, `background`, `foreground`, `guides` |
| `html` | `structure`, `nesting`, `characters`, `elements`, `links`, `bom`, `formatting`, `styles`, `inline`, `inline_format`, `inline_size` |
| `ini` | `assignment`, `comments`, `letters`, `line_ending`, `encoding`, `bom`, `pitfall` |
| `env` | `quote_style`, `export`, `letters`, `line_ending`, `bom`, `pitfall` |
| `ics` | `component`, `times`, `recurrence`, `attendees`, `alarm`, `letters`, `line_ending`, `pitfall` |
| `vcf` | `version`, `phones`, `photo`, `letters`, `line_ending`, `pitfall` |
| `srt` | `cue_lines`, `tags`, `letters`, `line_ending`, `encoding`, `bom`, `pitfall` |
| `fastq` | `read_length`, `layout`, `quality_scores`, `read_names`, `trimmed`, `unknown_bases`, `line_ending`, `pitfall` |
| `mt940` | `details`, `envelope`, `currency`, `statement_entries`, `line_ending`, `code_page`, `pitfall` |
| `elixir0` | `orders`, `payment_date`, `line_ending`, `code_page`, `pitfall` |
| `nacha` | `sec_code`, `direction`, `addenda`, `batch_entries`, `payment_date`, `line_ending`, `pitfall` |
| `parquet` | `compression`, `group_rows`, `nulls`, `timestamp_type`, `dictionary`, `letters`, `pitfall` |
| `ps1` | `interaction`, `exit_code`, `run_seconds`, `streams`, `requires`, `letters`, `line_ending`, `encoding`, `bom`, `pitfall` |
| `dicom` | `modality`, `transfer_syntax`, `width`, `height`, `frames`, `study`, `patient`, `letters`, `pitfall` |
| `yaml`, `toml` | none in this build - the document is a fixed shape, and a size is the only thing to ask for |

```
tfg generate --format jpg --size 500kb --set width=1920 --set height=1080 --set quality=85 --out ./photos
```

**Ask for a size a format cannot reach and you get an error, never a file of the
wrong size.** The message names the format, the smallest it can be, the reason
for that floor and what to do instead. `tfg formats` lists every floor.

**A locked archive or PDF is a fixture, not protection.** `password` and `encryption`
produce a file that real readers open with a password, which is what makes it
useful for testing one. It offers no confidentiality: the lock is worked out from
the run seed and the password so that the same recipe gives the same file on every
machine, and the passwords are written into the manifest beside the file so a test
can open it.

## 🧾 The manifest

Written next to the files at the end of every run, including a run that was
interrupted. One entry per file:

```json
{
  "manifest_version": "1.0",
  "tool": { "name": "testing-files-generator", "version": "0.7.0" },
  "run": {
    "id": "run_b359aa8d94",
    "seed": 0,
    "command": "tfg generate --format png --size 2mb --out ./out",
    "platform": { "os": "windows", "arch": "amd64" },
    "complete": true
  },
  "summary": {
    "file_count": 1,
    "total_bytes": 2097152,
    "by_format": { "png": 1 },
    "by_expected": { "unspecified": 1 }
  },
  "files": [
    {
      "path": "files_0001.png",
      "bytes": 2097152,
      "format": "png",
      "fidelity": "full",
      "determinism": "byte",
      "seed": "8dc2d18c",
      "hashes": { "sha256": "1a1f7c..." },
      "properties": { "width": 640, "height": 480 },
      "expected": {
        "outcome": "unspecified",
        "detail": "No expectation was declared for this file.",
        "confidence": "policy_dependent"
      }
    }
  ]
}
```

`recipe_hash` is added when the run came from a recipe, and `preset` and
`overrides` when it came from a preset - so a manifest can always be traced back
to what produced it.

Every entry also carries `target_id`, the id of the target in the recipe that
produced the file, and `summary.by_target` counts the files each target came to.
A recipe with several targets can therefore be checked target by target without
reading file names.

A file whose test is a name no disk stores, such as `../climbed_out.jpg`, is
written under an ordinary name, and its entry carries the other one in
`send_as`. Upload the file under that name. `tfg` never uses it as a path:
`verify` and `cleanup` go by `path` alone.

## 🖥️ The desktop window

The same engine with a window on it, for the testing that is not scripted. It is
not a cut down version: a test compares the two interfaces capability by
capability, and anything only one of them can do has to be declared and
justified rather than quietly drifting apart.

Six screens - one batch, presets, several batches at once, tools, preferences,
and about. It shows what a run would cost before writing anything, reports progress
while it runs, and can be cancelled part way without leaving a half written file
behind. Preferences says what the window keeps between runs, and has the
switches for [AI assistants](#-ai-assistants-mcp).

The window speaks 19 languages: Brazilian Portuguese, Czech, Dutch, English,
French, German, Indonesian, Italian, Japanese, Korean, Polish, Romanian,
Russian, Simplified Chinese, Spanish, Traditional Chinese, Turkish, Ukrainian
and Vietnamese. It opens in the language of your system when that is one of
them, and in English otherwise. Preferences lets you choose another. Only the
window changes language - the files, recipes, manifests and the command line do
not. Japanese, Korean and Chinese are drawn with a font of your system, so a
system without one shows question marks in place of the letters.

A folder dropped onto the window becomes the output folder, and on the
Tools screen a file or a folder dropped onto it goes into the box of the chosen
tool, the same as picking it with Choose... Drop one at a time. Something the
box cannot take is refused with a sentence under the box, and the box keeps
what it had.

You can generate into the same output folder again and again. A run into a
folder that already holds an earlier run is added beside it: every name of
the run, its manifest's too, gets a number, such as `files-2_0001.pdf` and
`manifest-2.json`, and nothing already there changes. The switch for this, Add
beside earlier runs, sits under the output folder and stays on unless you
turn it off. With it off, such a run is refused, the same as on the command line
without `--number-if-taken`.

Copy command, on the Single batch, Presets, Several batches and Tools screens, puts on the
clipboard the `tfg` command that does what the screen would do, so a set you
found in the window can go into a script or a pipeline. On Several batches it
copies two commands: one saves the recipe of the screen as
`tfg-recipe-<12 characters>.yaml` in the folder the terminal is open in, and
the other runs `tfg generate` on that file. The name comes from the recipe
itself, so pasting the same commands again writes the same file. It is written for
PowerShell on Windows and for bash or zsh on macOS and Linux. It starts with
`tfg` when a terminal finds it by that name, with the full path of a `tfg` next
to the window when that is where it is, and the window says so when it finds
neither. A value with a double quote in it needs PowerShell 7.3 or later rather
than Windows PowerShell 5.1, and the window says that too. Settings the window
would refuse are refused here as well, under their boxes, and nothing is
copied.

Open recipe, on the Several batches screen, reads a recipe file into the form,
so you can look a set over, change it and run it. A file the screen cannot
open is refused with the reasons, and the form stays as it was.

<p>
  <img src="web/public/assets/window/single-batch.png" width="49%" alt="The Single batch screen of the window: a format, a size, how many files, a damage and where they go">
  <img src="web/public/assets/window/presets.png" width="49%" alt="The Presets screen of the window, with the question the chosen preset answers and what it typically finds">
</p>
<p>
  <img src="web/public/assets/window/several-batches.png" width="49%" alt="The Several batches screen of the window, where each batch has its own format, size and damage, with the Open recipe button at the top">
  <img src="web/public/assets/window/tools.png" width="49%" alt="The Tools screen of the window, where the checksum of a file matches the one it was compared with">
</p>

## 🤖 AI assistants (MCP)

`tfg mcp` is a local MCP server. Connect it to Claude, Copilot, Codex, Gemini
CLI or another assistant app and say which files your test needs, such as "five
PDF invoices of 300 KB and one PNG just over our 10 MB limit". The assistant
shows you the plan, then makes the files with their manifest, or gives you a
recipe to run yourself.

Nothing works until you allow it. Make a folder for test files, open it, and
add the text for your app:

```
mkdir test-files
tfg mcp allow act --folder ./test-files
tfg mcp config claude-code
```

| command | what it does |
|---|---|
| `tfg mcp allow read [--folder <dir>]` | let assistants ask what can be made, plan it, and read files in the folder |
| `tfg mcp allow act [--folder <dir>]` | let them make files in the folder as well |
| `tfg mcp config <app>` | print the text that adds the server to an app, and where it goes. Without an app it lists the ones it knows |
| `tfg mcp status [--json]` | say what is allowed now |
| `tfg mcp deny [act] [--folder <dir>]` | take it back: everything, only making files, or one folder |
| `tfg mcp` | the server itself, which the app starts |

The window has the same switches under Preferences, AI assistants.

- **It stays on your computer.** The app starts `tfg` there and talks to it
  directly. No port is opened and no connection is made.
- **It works only in the folders you open.** A path or a link that leads out of
  them is refused, and so is opening your home folder or a whole disk.
- **It never writes over a file**, and it can remove only files it made itself
  in the same session, after it has shown the list.
- **What the assistant reads goes to the company that runs it.** File names,
  plans and manifests become part of your conversation, so open a folder with
  test files rather than one with customer data.

[AI assistants on the website](https://testingfilesgenerator.donislawdev.com/docs/mcp/)
lists every tool of the server and the setup of every app.

## ⚙️ Using it in CI

Built for it. Every ending has its own exit code, machine readable output goes
to standard output, and a failed run prints nothing there:

| code | meaning |
|---|---|
| `0` | everything worked |
| `1` | an unexpected error inside the tool |
| `2` | wrong command or flag |
| `3` | the recipe is not valid |
| `4` | the format cannot do what was asked |
| `5` | a read or write failed |
| `6` | not enough disk space |
| `7` | `verify` found a mismatch, or a tool found what it looks for: a checksum that differs, an archive that is not safe to unpack, an answer the manifest does not expect |
| `8` | the run finished but not everything was produced |
| `130` / `143` | interrupted by Ctrl+C, or stopped by a signal |

```yaml
- name: build the fixtures
  run: tfg generate fixtures.yaml --out ./fixtures

- name: run the tests
  run: pytest tests/

- name: nothing moved
  run: tfg verify ./fixtures/manifest.json
```

An invalid recipe writes **no files at all** and reports every problem at once,
each naming the setting it is about. A run stopped with Ctrl+C still leaves a
manifest, and never leaves a half written file behind.

### In GitHub Actions

On a Linux runner the Docker image needs no install step:

```yaml
- name: build the fixtures
  run: docker run --rm --network none --user "$(id -u):$(id -g)" -v "$PWD:/work" ghcr.io/donislawdev/tfg:0.7.0 generate fixtures.yaml --out fixtures
```

Name the version rather than `latest`, so the same recipe gives the same bytes
next month too.

Windows and macOS runners cannot run that image. There, download the archive
for the runner, check it and put it on the path. Every later step, in any
shell, then has `tfg`. The checksum says the archive arrived whole, and the
attestation says this project's release workflow made it. That attestation is
made over the files as published, after signing, which is why the command
names the SPDX predicate. On macOS this needs an Apple silicon runner, such as
`macos-latest`, because that is the only Mac build there is.

```yaml
- name: install tfg
  shell: bash
  env:
    GH_TOKEN: ${{ github.token }}
  run: |
    version=0.7.0
    arch=amd64
    if [ "$RUNNER_ARCH" = ARM64 ]; then arch=arm64; fi
    case "$RUNNER_OS" in
      Windows) archive="tfg_${version}_windows_${arch}.zip" ;;
      macOS) archive="tfg_${version}_macos_arm64.tar.gz" ;;
      *) archive="tfg_${version}_linux_${arch}.tar.gz" ;;
    esac
    cd "$RUNNER_TEMP"
    url="https://github.com/donislawdev/TestingFilesGenerator/releases/download/v$version"
    curl -fsSLO "$url/$archive"
    curl -fsSLO "$url/verify-SHA256SUMS.txt"
    grep " $archive\$" verify-SHA256SUMS.txt | shasum -a 256 -c
    gh attestation verify "$archive" --repo donislawdev/TestingFilesGenerator \
      --predicate-type https://spdx.dev/Document/v2.3
    mkdir tfg
    if [ "${archive##*.}" = zip ]; then unzip -q "$archive" -d tfg; else tar -xzf "$archive" -C tfg; fi
    echo "$RUNNER_TEMP/tfg" >> "$GITHUB_PATH"
```

### A PowerShell script needs one more line

PowerShell does not carry the exit code of a program out of a `.ps1` file. Run
one with `-File` and the script answers `0` even when the tool inside refused
the work, so a build that should be red goes green:

```powershell
tfg generate fixtures.yaml --out ./fixtures
exit $LASTEXITCODE
```

That last line is the whole of it. This is how PowerShell behaves rather than
anything about this tool, which returns the code from the table above either
way. `cmd`, `bash` and `zsh` need nothing extra.

## ❓ Questions

### How is this different from `dd`, `fsutil` or `truncate`?

Those give you a file of the right size full of nothing. A 2 MB file named
`photo.png` made that way is not a PNG, so anything that really parses it
rejects it for the wrong reason - and your test then passes for the wrong reason
too. Here it is a real PNG of exactly 2 MB that opens in an image viewer, and it
arrives with a statement about how your system should treat it.

### Is it free? Can I use it at work?

Yes to both. It is GPL-3.0 and costs nothing.

### Can I use the generated files in a closed source product?

Yes. The licence covers the code of the tool, not what the tool produces.
Generated files, recipes and manifests are output, not derived works, so you can
commit them and ship them with no obligation.

### Do the files contain real personal data?

No. Everything inside is synthesised from a seed. No dataset is read, no service
is contacted, no third party content is embedded.

### Will I get the same files on another machine?

Yes, byte for byte, given the same recipe and seed. The project tests that on
every change, and breaking it requires a major version bump.

### Does it need the internet?

Never. No telemetry, no update check, no cloud client, and the command line
binary does not even have a network stack compiled into it.

The window has two links, Donate and GitHub, and pressing one hands its address
to your browser. Your browser makes that connection, if you ask for it. The
program never opens one.

If you connect an AI assistant to it, the app of that assistant usually works
over the internet, and what `tfg mcp` answers goes into your conversation. That
is off until you allow it.

### Why is a run over thousands of files slower on Windows?

Because Windows charges more for every path it looks at, and a command that
goes over thousands of files looks at thousands of paths.

Measured on the same machine, 3000 files of 1 kB: `verify` takes about
0.9 seconds on Windows and about 0.2 seconds on Linux in a container. How deep
your output folder sits changes the Windows figure - the same 3000 files
verify in about half that from a short path like `C:\fixtures`, because every
folder above them is part of what gets looked at.

If an antivirus watches the folder you generate into, excluding that folder
helps as well. The files this tool writes are made up from a seed and contain
nothing to find.

### What if I ask for something impossible?

You get an error saying why, with a suggestion, and no file. Silence and silent
rounding are the two things this tool will not do.

### Can I generate a file that is deliberately broken?

Yes. Add `--damage zero-head` and the file comes out at exactly the size you
asked for with its first bytes overwritten by zeros, so a reader turns it away,
and the manifest says your system should reject it. `--damage truncate` cuts the
end off and `--damage append-junk` writes bytes after it, still at the size you
asked for, and the manifest says where a cut fell. Five more break one part of
a PDF. [`tfg damage`](#tfg-damage) lists what this build can do, what each
damage takes, and where the outcome depends on your system.

```
tfg generate --format png --size 2mb --damage zero-head --out ./zero-head
```

### Which formats are coming next?

`7z` and `mp3`.

## 🚧 Where this is

Honest scope, because a tool that oversells itself wastes your afternoon.

**Working end to end:** every format, preset, damage and tool above, recipes,
the desktop window, `generate`, `validate`, `verify`, `cleanup`, boundary sets,
archive contents, size ranges, per format settings, manifests and every exit
code above.

**Not there yet:** the formats `7z` and `mp3`, and the recipe keys listed under
[Not built yet](#not-built-yet). The Linux downloads are unsigned.

Found a problem or want a format? The
[issue tracker](https://github.com/donislawdev/TestingFilesGenerator/issues) is
open, and so is the discussion about what gets built next.

Want to help? [CONTRIBUTING.md](CONTRIBUTING.md) says what a change has to
satisfy before it can go in, and how to translate the window into another
language without writing any Go.

## 🔒 Everything inside a generated file is made up

The contents are synthesised from a seed. Names, addresses, e-mail addresses, IP
addresses, timestamps, invoice numbers, log lines and every other value are
produced by an algorithm and describe nobody. No real person, company, account
or system is represented, and any resemblance to a real one is coincidence.

Nothing is copied in from anywhere either. The tool reads no dataset, contacts no
service and embeds no third party content - the vocabulary it draws from is a
short list of ordinary English words written for this project. That is also why
the output is safe to commit: a fixture generated here carries no personal data,
so it does not turn your repository into something a privacy regulation has an
opinion about.

Two things this does not promise. A generated value can collide with a real one
by chance, the same way any random string can, so treat a generated e-mail
address as unusable rather than unused - do not send anything to it. And the
files are built to exercise software, not to look convincing to a reader, so
they are not a substitute for anonymised production data when what you need is
realistic distributions.

## 📄 Licence

Copyright (C) 2026 DonislawDev. The project is built with an AI-assisted workflow.

Released under the GNU General Public License, version 3. The full text is in
[LICENSE](LICENSE). Run `tfg license` for the short version, including what it
means for the files you generate.

Code from other projects is compiled into the binary. Their licences and
copyright notices are in [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md).

**The files you generate are yours.** Using this tool does not place your
project under the GPL.

---

If this saves you an afternoon, a star helps other testers find it - and you can
[support the project](https://donislawdev.com/support/).
