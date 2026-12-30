# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

Changes that a user of the tool would notice. Written for people who run
`tfg`, not for people who read its source.

A major version bump is also a statement about file hashes. Anything that
changes the bytes of a generated file is listed here as a breaking change,
because it turns other people's test suites red.

## [Unreleased]

### Added

- **A sidebar you can collapse.** The arrows at its top, or Ctrl+B, leave only
  the pictures, so the rest of the window gets more room. The window remembers
  which way you like it.
- **Settings in the window.** Choose one of eight themes, a larger or smaller
  interface, larger letters, how much memory a run may take, and what AI
  assistants may do. Changes work at once. The window also remembers the folder
  you chose and its own size, shows you the file it keeps this in, and forgets
  all of it with one button.
- **Favorite formats.** Press the star on a format you use often, or Ctrl+D on
  the keyboard. Favorites come first whenever you choose a format, a filter
  shows them alone, and they are still there the next time you start the
  program.
- **Make a set again under the same names.** When the output folder already
  holds a run, you can now replace it: its files are deleted first and the new
  ones take their names, so your tests find them where they were. Choose Replace
  it in the window, or add `--replace-last-run` on the command line. Only files
  the last run made and nobody changed are deleted. If one of them was changed,
  is open in another program on Windows or is locked on a Mac, nothing is
  deleted. Keeping both runs is still what happens if you choose nothing.
- **Make files without the mouse.** Open the window, type `pdf`, press Enter,
  type `5 MB` and press Ctrl+Enter. Typing on the list of formats always
  searches, the closest format comes first, and Enter picks the one marked
  with that key. Ctrl+N adds another format to the set, Escape goes back a
  step, Tab goes from box to box, and Shift+F1 explains the setting you are
  on.
- **Change all formats of a set at once.** When a set has two formats or more,
  All formats at once gives them the same size, number of files or damage in
  one step. You can leave some of them out, and Undo brings back what every
  format had before.
- **Save a set and open it again.** Ctrl+S on Create and on Presets writes the
  settings to a file, and Ctrl+O opens it from any screen. The file is a recipe,
  so `tfg generate` makes the same files from it, and recipes you wrote yourself
  open in the window too. Opening one replaces the set on the screen, and Undo
  brings back the one you had. A recipe the window cannot show is never opened
  in part: it says which line it has no place for.
- **Start with your last set.** Turn this on in Settings, and the window opens
  with the set you had when you closed it. It is off until you do, because the
  set is written to a file on your computer, with the passwords you gave to test
  files in it.
- **Start a new set.** One button, or Ctrl+Shift+N, puts the set on the screen
  away, and Undo brings it back.
- **Put your own files beside a preset.** Open in Create starts a set with the
  preset you are looking at. Add other formats to it, or press Change its files
  to change or remove the files of the preset itself.
- **Every mistake is marked at once.** When several formats of a set cannot be
  made in the size you typed, all of them are marked, and one button gives them
  the smallest size that works for each.
- **Search for a format in your own words.** Words such as spreadsheet,
  presentation, music or config now find the format you mean, even when its
  name does not hold them.
- **Help inside the window.** Press F1 on any screen to read about that screen:
  first steps, what each answer means, how to use the files in your tests and
  every key. It works without the internet.
- **One question about support.** After you have used the window on 14 different
  days, it asks once whether you want to support the program, and never again.
  The question comes after something you asked for is done, never at the start.
  It keeps a count for that in a file on your computer and sends nothing.

### Changed

- **The desktop window is new.** Everything you put in a set of files stands on
  one screen, with the list of files you will get beside it. A new Results
  screen shows each file you made with the answer your system should give, and
  deletes a run when you are done with it. The window takes less than half the
  memory it did, draws without a graphics card and needs no extra files for
  that, so `--software-gl` is no longer needed and does nothing. On Linux it
  needs GTK 4.12 or newer, on a Mac macOS 13 or newer.
- **Presets show what you will get.** Choose a ready set of files on the left,
  set it to your system, and see every file with its size and the answer your
  system should give before anything is written. What the preset assumed because
  you did not say is in a box of its own. The copied command now names the
  preset and only the values you changed.
- **Tools answer on a screen of their own.** Choose what you want to do on the
  left, and read what it will show you before you start it. The answer is a
  summary, or a table where every row leads to its file. When a check fails or a
  part could not be done, the reasons come first. A tool now runs beside
  everything else, so you can create files while a large folder is searched for
  duplicates. `tfg tool show` lists what each tool shows you as well.
- **Duplicate files are easier to read.** The answer says how many groups of
  identical files there are and how much space you get back, and in the window a
  line stands between the groups.
- **Commands start faster.** The program used to prepare every format each time
  it started, even to print its version. Now it prepares a format when you use
  it, and a command starts in about a fifth less time. The files it makes are
  the same.

### Fixed

- **`tfg cleanup` deletes a file that stands beside a similar name.** When a
  folder held a made file such as `report.txt` and your own `Report.txt`, the
  made one could be left behind with a message that the two are one file. On a
  system that keeps such names apart, only the made one is deleted now.
- **A size just below the next unit is written in that unit.** A file one byte
  short of 1 MB was shown as 1024.0 KB beside another of 1.0 MB. The exact
  number of bytes was right all along.
- **The preset `text-encoding` says why it leaves two files out in plain
  words.** The sentence held a `{setting}` nobody had filled in.

## [1.0.0] - 2026-12-25

### Breaking

- **A few JPEG XL files made on ARM computers change.** On a Mac with Apple
  silicon, and on ARM machines with Linux or Windows, the same recipe and seed
  could write a JPEG XL that differed from the one made on an Intel or AMD
  machine. It was about one file in seventy, mostly at `quality` above 95. Now
  the files are the same everywhere. Files made on Intel and AMD machines keep
  their bytes. If you keep checksums of JPEG XL files made on an ARM computer,
  make them again.

### Added

- **Six formats made of whole entries: `env`, `ini`, `srt`, `ics`, `vcf` and
  `fastq`.** Settings files, subtitles, calendars, contacts and sequencing
  reads, at the exact size you ask for and with the last entry never cut in
  half. `tfg generate --format ics --size 1mb --set times=zone` writes a
  calendar with a time zone of its own. `tfg formats ics` lists what else you
  can set, and `letters=international` writes names and titles in Polish,
  Greek, Russian and Japanese letters.

- **`pitfall` puts one thing readers disagree about into such a file.** A
  duplicate key in an `.ini`, two events with one UID, a subtitle that ends
  before it starts, a line nobody folded. `tfg generate --format ini --size
  4kb --set pitfall=duplicate-key` writes a file where Windows takes the first
  value, PHP the last and Python refuses the file. `tfg formats ini` names
  each pitfall and says who reads it differently.

- **Three formats of bank files: `mt940`, `elixir0` and `nacha`.** Account
  statements, Polish payment orders and US payments, with balances, totals and
  check digits that add up, and accounts in banks that do not exist.
  `tfg generate --format mt940 --size 1mb --set details=tilde --set
  code_page=cp852` writes a statement the way PKO BP does. NACHA records end
  on a fixed grid, so most sizes end with empty lines, and the run names the
  nearest sizes without them.

- **Data tables: `parquet`.** Real columns, compression and statistics at the
  exact size you ask for. `tfg generate --format parquet --size 10mb --set
  timestamp_type=int96` stores dates the way old Spark and Impala do, and
  `tfg formats parquet` lists the rest.

- **PowerShell scripts: `ps1`.** They read their own text, count it and print
  the result, so running one changes nothing on the computer. `tfg generate
  --format ps1 --size 20kb --set interaction=enter` writes a script that waits
  for the Enter key. Other settings choose the exit code, how long the script
  runs, which streams it writes to and what it requires, to test tools that run
  scripts and filters that should stop them.

- **Medical images: `dicom`.** CT, MR, X-ray, ultrasound films and pictures of
  a screen, plain or compressed without loss, with a patient who does not
  exist. `tfg generate --format dicom --size 500kb --count 20 --set study=head`
  writes twenty slices of one examination. `patient=removed` leaves the
  personal data out, and `pitfall` breaks one thing that archives and viewers
  trip over.

- **`pitfall` works in the bank files and in `parquet` too.** A wrong total, a
  date that does not exist, a transaction taken back, two columns with one
  name. The bank files put it where one entry is wrong and the rest is right.

- **`tfg damage --json` can carry `damage_settings`.** It stands beside
  `settings` in `policy_dependent` and says for which values of the damage
  itself readers disagree. So far one entry has it: `zero-head` with `bytes`
  4 on a `parquet` file.

- **AI assistants can ask for test files: `tfg mcp`.** A local MCP server for
  Claude, Copilot, Codex, Gemini CLI and other assistant apps. You say which
  files your test needs, and the assistant plans them, makes them with their
  manifest, or gives you a recipe to run yourself. It can also check files
  against a manifest and use the tools of `tfg tool`. It is off until you
  allow it: `tfg mcp allow act --folder ./test-files`, then `tfg mcp config
  claude-code` prints the text that adds it to the app.

- **AI assistants can start tfg with `uvx testing-files-generator mcp`.** With
  uv on your computer there is nothing to install first. From this release on
  tfg is also listed in the official MCP Registry, where assistant apps look for
  servers. The entry starts the same program as every other way to install it,
  without the window.

- **What an assistant may do has limits you set.** It works only in the folders
  you open, never writes over a file, and can remove only files it made itself
  in the same session. `allow read` lets it plan and read without making
  anything, and `tfg mcp deny` takes everything back. The server opens no port
  and makes no connection. What it answers goes to the company that runs the
  assistant, so open a folder made for test files.

- **AI assistants in the window.** Preferences has a section with the same two
  switches and the list of open folders. Copy setup puts the text for your app
  on the clipboard and says where it goes.

- **The window in 19 languages.** Beside English and Polish it now speaks
  Brazilian Portuguese, Czech, Dutch, French, German, Indonesian, Italian,
  Japanese, Korean, Romanian, Russian, Simplified and Traditional Chinese,
  Spanish, Turkish, Ukrainian and Vietnamese - the labels, the explanations and
  the messages about what went wrong. It opens in the language of your system,
  and Preferences lets you choose another. The files, recipes, manifests and the
  command line stay as they are. Japanese, Korean and Chinese need a font for
  them on your system, which Windows, macOS and most Linux desktops have.

- **Photos small enough to send: `tfg tool photo-fit`.** It writes a smaller
  copy of each photo, as small as it goes without a difference you would see,
  or under a limit: `tfg tool photo-fit holiday --limit 2mb`. It takes files
  and whole folders, reads JPG, PNG, WebP, AVIF, JPEG XL, TIFF, BMP and GIF,
  and writes JPG, PNG, AVIF or JPEG XL. The originals stay, the copies carry no
  location, and nothing leaves your computer.

- **Files you have more than once: `tfg tool duplicates`.** It looks through
  one folder or several and shows the files whose content is exactly the same,
  with the space their copies take. A folder that is there twice is one row.
  It only reads, so removing copies is up to you.

- **Tools in the window take many files and folders, and show a table.** Drop
  several at once or type their paths, one on a line. The result of
  `duplicates` and `photo-fit` is a table with headings, and Copy all takes
  every row with its whole path.

- **`tfg tool list --json` says whether a tool writes.** Each tool has an
  `effect`, `reads` or `writes`.

- **Requests for Bruno.** `tfg tool api-requests manifest.json --target
  bruno --url http://127.0.0.1:8080/upload` writes a Bruno collection: a
  folder named `manifest-api-bruno` with one file a request. Run `bru run` in
  that folder. Each request checks the answer against what the manifest
  expects, and the run ends with exit code 1 when one does not match. Bruno
  sends a file only under its name on the disk, so a file the manifest sends
  under another name is left out and named, as with Postman. A collection
  holds at most 10 000 requests. Checked with Bruno CLI 4.4.0.

- **Blank pages in a PDF: `blank_pages`.** `tfg generate --format pdf --set
  pages=6 --set blank_pages=even` leaves pages 2, 4 and 6 blank, the way
  one-sided sheets come out of a two-sided scan. `all` leaves every page
  blank and `last` the final page. A blank page keeps its paper size and
  shows nothing, and with `content: scan` it is the picture of an empty
  sheet. The manifest lists the blank pages as `blank_page_numbers`, so a
  test can check which pages your system drops. A setting that no page would
  show, such as a picture when every page is blank, is refused.

- **`pdf-intake` has `duplex_scan_backs.pdf`:** four scanned pages where
  every second one is the blank back of a sheet. The recipe `tfg preset
  eject pdf-intake` prints is one target longer, so a manifest from a run of
  that preset records a different `recipe_hash`. Every file the preset wrote
  before is written as it was, and the files that come after the new one in
  the run take the next `id`.

### Changed

- **The program has a new icon.** A file with our three chickpeas on it and a
  torn red one behind it, because this program makes test files and breaks
  them. Look for it on the taskbar, in the Start menu and in the Dock.

- **Descriptions and messages are easier to read, in English and in Polish.**
  Every text of the window and of the command line was read again, and hundreds
  were rewritten in plainer words. A value that a description names now stands
  between backticks, the way you type it, as in "`minified` puts the whole file
  on one line". The window shows it by the name its list has. Some settings have
  clearer names in the window, such as Response codes instead of Status mix.
  The keys of recipes, manifests and JSON answers stay as they were.

- **`empty-and-minimal` and `text-encoding` hold the new formats too.** Both
  presets take every format that fits their question, so their recipes are
  longer and a run of them records a different `recipe_hash`. Every file they
  wrote before keeps its bytes, and the files after a new one take the next
  `id`. `text-encoding` says `unspecified` for a line ending that is not the
  usual one of its format, such as LF in a calendar.

- **WinGet and Chocolatey say what the program does today.** The description of
  the four packages had stayed the same since 0.4.0. It now names the formats,
  the files broken on purpose, the ready-made sets, the requests for your API,
  the tools for files you already have and the AI assistants, and the tags help
  you find the packages by those words.

- **The limit boxes of `server-limits` say the default of the stack you
  chose.** In the window an empty request, file or file count limit now reads
  `default: 1mb` for nginx and `default: 8mb` once you choose PHP, or
  `default: no limit` where the stack has none. Before, they said "worked out
  from the size", which was not true of a server's limit. `tfg preset show
  server-limits` lists the default of each stack beside each limit, and
  `--json` adds `default_by` with the same values.

- **The window is built with Fyne 2.8.5.** This toolkit release fixes a hole
  in notifications on Windows, where the text of a notification could run a
  PowerShell command (GHSA-558x-h934-5rwc). The window sends no
  notifications, so it was not open to this. The command line tool does not
  contain the toolkit, and no generated file changes.

### Fixed

- **`tfg recipe fmt` no longer uses up the memory of the computer on a broken
  file.** A small file with thousands of opening brackets took over 2 GB. It is
  now refused at once, the way `tfg validate` already refused it.

- **A flag given an empty value is refused.** `--expected ""` made the files
  with no expectation, and `tfg cleanup --against ""` looked in the folder of
  the manifest. A script whose variable is not set now ends with code 2.
  `--id ""` and `--out ""`, refused before with code 3, end with 2 as well.

- **Refusals say what to do.** A wrong number in `--count` or `--seed`, a file
  that is not a manifest and a damaged photo were answered in the words of a
  programming library. Now the message says what was expected. A photo that
  another program holds is no longer called damaged.

- **A large WebP that cannot be saved is reported at once.** When the disk
  filled up in the middle of a WebP picture, the program worked the rest of
  the picture out before it said so: over two seconds for a file of 256 MB.

- **A recipe with a stray `!` no longer stops the program on Windows.** A YAML
  tag where a list belongs, such as `targets: !`, crashed the YAML library.
  Most computers answered with a refusal, and on Windows with some processors
  the whole program stopped. It is refused everywhere now, and the message
  names the line.

- **The presets `empty-and-minimal` and `tabular-import` work with `--clean`.**
  Both were refused every time, because a PPTX and an XLSX without a label
  needed 32 B more than the same file with one. Turning the label off no
  longer raises the smallest size of any format. Files that could be made
  before keep their bytes.

- **A damage chosen in the window reaches the files.** In 0.7.0 the *Several
  batches* and *Presets* screens wrote every file whole and said nothing about
  it. A batch with a damage chosen came out undamaged, and so did the seven
  broken files of `pdf-intake`, such as `broken_page_tree.pdf`. If you made
  such files in the window, make them again. The *Single batch* screen and
  the command line were not affected.

- **`tfg tool api-requests` no longer follows a link out of the folder of its
  manifest.** A manifest from somebody else could name a file elsewhere on
  your disk that way, and the requests would have sent it. The tool now
  refuses such a manifest, as `tfg verify` and `tfg cleanup` do. Links that
  stay inside the folder work as before on Linux and macOS. On Windows a
  symbolic link inside works too, and a junction is refused.

- **A recipe opens again when a text in it starts with a question mark and a
  space.** A purpose such as `? check the limit` was written into the saved
  recipe without quotes, and neither the window nor `tfg validate` could read
  the file. If you have such a recipe, put that text in quotes.

- **A hidden character in a flag or in the path of a recipe is shown.** A
  flag copied from a page can hold a character nobody sees. The answer was
  that `-yes` is not defined, above a help text listing `-yes`. The path of a
  recipe with such a character looked like another path. The character is
  written as `\u200b` now, as the other commands do.

- **The README no longer tells you to run `go install`.** Go has refused that
  command for this program since 0.4.0, because the source carries its own
  copy of one library. To build it with Go, clone the repository and run `go
  build` as the README shows. The README also lists winget, Chocolatey and
  the Windows installer, which it left out.

## [0.7.0] - 2026-12-16

### Added

- **A preset for the upload limits of your server: `server-limits`.** `tfg
  generate --preset server-limits --stack php` writes request bodies at the
  default limits of PHP, and a byte or a file past each: the whole request,
  one file and the number of files. `--stack` takes nginx, php, spring or
  aspnet, and `--body-limit`, `--file-limit` and `--max-files` set your
  server's own limits. A form at the request limit carries files that each
  stay below the file limit, so only the size of the whole request is in
  play. `tfg tool api-requests` writes requests that send them as they are.

- **Request bodies ready to send: `multipart` and `json-base64`.** `format:
  multipart` writes the body of a form upload with files inside it, and
  `json-base64` a JSON body that carries one file in base64. The manifest
  names the Content-Type to send each under, and `tfg tool api-requests`
  writes requests that send them as the whole body of the request. Settings change what servers disagree
  about, such as line endings and how the file name is written, and each one
  says which servers read it differently. With a `size`, the last file inside
  a `multipart` body grows or shrinks to fit.

- **Send the generated files to your API and check the answers.** `tfg tool
  api-requests <manifest> --url <address>` writes requests for curl, Postman,
  k6 or JMeter that upload the files the manifest lists, and names any file it
  leaves out. 2xx counts as taken and 400, 413, 415 or 422 as refused, and
  `--accept` and `--reject` change that.
  `tfg tool api-judge` reads what curl or k6 printed and names every file that
  got an answer the manifest does not expect. Nothing is sent until you run the
  requests. The Tools tab offers both.

- **A preset for the PDF files people send: `pdf-intake`.** `tfg generate
  --preset pdf-intake` writes 20 PDF files: a page of text, a table, a
  picture, mixed paper sizes, a turned page, bookmarks and links, a form, a
  scan, a title in Polish and Japanese, a long document of 500 pages
  (`--pages`), one with an attached file, two locked ones and seven broken
  ones. The manifest says which your system should take, which depend on your
  own rules and which it should refuse. The Presets screen offers it too.

- **PDF documents can carry bookmarks and links.** `bookmarks: pages` gives one
  bookmark a page, and the reader opens with the list of them showing.
  `links: internal` puts a Next page link on every page, the last one leading
  back to the first, and needs at least two pages. `links: external` puts a
  link to `https://example.com/` on the first page, and `links: both` does the
  two. Both settings sit under Forms and links, and a PDF that asks for neither
  is byte for byte the file it was before.

- **PDF documents can carry a form.** `form_fields` puts empty fields on the
  first page: `text`, `checkbox`, `radio`, `choice` or `signature`, or
  one of each with `all`. Each field is drawn the same in every reader before
  anybody clicks it. The signature field is empty and holds no signature.

- **PDF pages can show a table or a print test instead of text.** `content:
  table` gives items with a quantity, a unit price and an amount, and the
  total of the page, with the numbers lined up on the right. `content:
  print-test` gives patches of the four printer inks and of red, green and
  blue, a ramp of greys, lines from 2 pt to 0.1 pt, text from 6 pt to 12 pt and
  a mark at each corner. A page with little room shows fewer rows or parts.

- **PDF pages can show a picture.** `images: jpg` puts a picture on every page
  stored as a JPEG, and `images: png` stores it as the compressed rows of a
  PNG. It is the same grey picture of 360 by 240 pixels in every file, drawn
  under the heading up to 120 pt tall and smaller on a page with little room.

- **PDF documents can carry files of any format.** `attachments`,
  `attachment_format` and `attachment_size` work as they do for EML, and a
  recipe can list several kinds with `contains`. A reader lists them in its
  attachments panel, named like `png_0001.png`. A PDF can point at nothing
  that starts after 9 999 999 999 B, so files that would start the last one
  past that point are refused with what to ask instead.

- **PDF pages can be compressed.** `compression` takes the same words as ZIP
  and TAR.GZ, and `none` stays the default. The text, tables and print tests
  on the pages take about a third of the room, while attached files and
  pictures stay as they are. The smallest size allows for the longest page any
  seed can draw, 20 to 40 bytes a page above what one file needs.

- **PDF pages can be scanned pictures.** `content: scan` makes every page a
  black and white picture of a printed page at 200 dpi, with no text a reader
  can select. The heading, the lines of words and the label are in the
  picture, and the manifest lists them as `ocr_text`, so a test can compare
  what OCR reads with what the page shows. A page of A4 is 484 KB with
  `compression: none` and about 20 KB compressed. Links, form fields and
  pictures are drawn over the scan as usual.

- **PDF documents can be locked with a password.** `encryption` takes
  `rc4-40`, `rc4-128`, `aes-128` or `aes-256`, `password` is what a reader
  asks for, and leaving it empty gives a document that opens without asking
  but keeps its `permissions`: `no-print`, `no-copy`, `no-edit` or `none`.
  Permissions need an `owner_password`, and AES needs `pdf_version: 1.7`. The
  passwords are written into the manifest, as they are for a locked ZIP.

- **Five ways to break the structure of a PDF on purpose.**
  `pdf-xref-offsets`, `pdf-startxref`, `pdf-eof-marker`, `pdf-stream-length`
  and `pdf-missing-pages` each break the part of the file they name and keep
  the size you asked for. `tfg damage` says what each does and where readers
  repair it. They work on PDF files only: another format is refused before
  anything is written, and the damage list in the window shows only what the
  chosen format takes. One listed twice is refused, because the second can undo
  the first.

- **`tfg formats --json` describes when a setting does something and what one
  setting requires of another.** Each setting with a condition carries
  `applies_when`, a list of alternatives, and a format carries `requirements`.
  `only_when` keeps the meaning it had. `tfg formats <format>` prints the same
  as `only when ...` beside the setting and an `and required:` line.

- **Removing a batch on Several batches can be undone.** Where the batch
  stood, a line names it with an Undo button, which puts it back as it was,
  with everything typed in it. The line stays until another batch is added,
  copied or removed.

- **Several batches opens a recipe file.** Open recipe, at the right of the
  screen's title, puts a recipe on the screen: one batch per target, the
  preset it builds on, and its seed, manifest name and label setting. A relative output folder is
  taken from the folder the recipe is in, so the files of a recipe from the
  site land beside it, as they would with `tfg generate` run in that folder.
  Undo puts back the form the recipe replaced.
- **A file the screen cannot open is refused with the reasons, and the form
  stays as it was.** A file that is not a readable recipe is refused with
  what is wrong in it. A readable recipe is refused when the screen cannot
  hold it: more than 100 targets or 200 entries under `contains`,
  `contains: []`, a target with its own label setting, or one that damages
  its files more than one way. `tfg generate` runs such a recipe as it is.
  A size below a format's minimum is opened into its box, and Preview says
  so.
- **Each batch on Several batches can damage its files**, with the same list
  and settings as Single batch. Copy command carries the damage into the
  recipe it saves.

### Changed

- **`empty-and-minimal` now includes `json-base64` and `multipart`.** With
  `formats` left at `all` the preset gains two targets, so the recipe `tfg
  preset eject empty-and-minimal` prints is two targets longer and a manifest
  from a run of that preset records a different `recipe_hash`. Every file the
  preset wrote before is written as it was. The files that come after
  `json-base64` in the run take a later `id`, and a run that names its
  `formats` is untouched.

- **The window shows a format's settings only while they change the file.**
  OTLP listed the settings of spans, log records and metrics together, and one
  chosen for the wrong signal was refused only after Generate. Such a setting
  now appears when it applies, and until then a line under its block names it
  and what brings it back, for example "Available when Signal is traces: Depth
  and Status mix". A value one setting needs because of another is shown under
  its box at once. The PDF metadata and the OTLP block once called Pitfalls,
  now Edge cases, start folded.
- **A refusal about two settings says which one to change.** It reads, for
  example, "depth cannot be "5" - it shapes spans, and it changes nothing while
  signal is logs. Change signal, or leave depth out". A refusal about a pair
  whose product is limited, such as width and height, marks both boxes and ends
  with "Lower width or height".
- **A setting stated at its default is no longer refused where it changes
  nothing.** A recipe giving a placeholder colour equal to its default beside
  the test pattern was refused. A window sends every box it draws, so a default
  is not a choice.
- **In a ZIP, encryption is listed above password**, in the window and in
  `tfg formats zip`, because the password applies only once a method is chosen.
- **The explanation beside Size names every unit**, b, kb, mb, gb and tb, and
  says that a fraction such as 1.5gb works. It gave only 10mb before.
- **Choose and Open recipe use the file chooser of your system**: the File
  Explorer dialog on Windows, the open panel on macOS, and on Linux your
  desktop's chooser through xdg-desktop-portal. It opens in the folder the box
  names, and Open recipe lists `.yaml` and `.yml` files first. On Linux the
  chooser may open behind this window, so a line here says so, with Stop
  choosing to close it. Where the system has no chooser, such as Linux without
  xdg-desktop-portal, the window opens its own, as before.
- **The Windows archive of the window carries Mesa 26.3.1.** The software
  OpenGL renderer in the `opengl` folder, which the window loads only after
  the graphics toolkit could not open a window, or when it is started with
  `--software-gl`, moves from 26.2.4 to 26.3.1, built with LLVM 23.1.6. Its
  licences are the same. `THIRD-PARTY-NOTICES.md` names the new files and
  their sums.
- **The window is built with Fyne 2.8.4.** This toolkit release fixes a
  possible memory leak in windows with their own look and a lot of text, and
  text after a character missing from the font being drawn too far to the
  right. The command line tool does not contain the toolkit, and no generated
  file changes.

### Fixed

- **A refused recipe ends its advice with one full stop.** The advice under a
  refused list of damages, such as `truncate` placed after `append-junk`,
  ended with two, and a refusal with no advice ended with a line holding
  only a full stop.
- **A refused recipe no longer prints the passwords it holds.** A recipe
  setting a password for a PDF or a zip without encryption was refused with
  the password in the message. It now names the setting only.
- **A file inside that is too small for its format is refused as that file.**
  A PNG of 1 B inside a message, a PDF, a page, an RTF document, a zip or a
  tar.gz of a stated size ended with "did not settle in 64 raises" and exit
  code 1, as if the program were at fault. The refusal now names the file
  inside, its smallest size and what to ask for instead, and ends with exit
  code 4. `tfg validate --json` names the file inside in `what`.
- **What the files inside a container left out is in the manifest.** A PNG
  inside a zip, a message, a PDF, a page or an RTF document too small for its
  label said so only when made on its own. The container's entry now carries
  one note for each kind, such as `inside_label_omitted`, with how many files
  inside carry it and the names of the first three. A code without `inside_`
  is always about the container itself.
- **A refused damage setting on Single batch is shown, even with its section
  shut.** Preview opens the damage's settings to mark the box it refused, as
  it already did for the format's settings.
- **Duplicate and Remove on Several batches are off while a run goes**, as Add
  a batch already was. Pressed during a run, they changed the list of batches
  while the run made the files it described.
- **Duplicate on Several batches copies the whole batch.** The copy left the
  format's settings at their defaults and dropped the files inside an archive.
- **Many pictures in an RTF, EML or HTML file too small for them are refused
  at once.** The refusal came only after every picture was made, 38 seconds
  for 1000 of them. With more than 16 pictures it now comes before, naming the
  least the pictures take and asking for more than that. Up to 16 it still
  names the exact smallest size.
- **What a second run into the same folder says fits under the buttons.** The
  room for a run's messages held about two and a third lines, so the line
  saying the new files carry the number 2 was cut through the middle. It now
  holds three whole lines and keeps one height whatever is said. A longer
  message scrolls and is cut between two lines.
- **A password is not repeated in a refusal.** A refusal about the password of
  an archive names the setting and leaves its value out, because the message
  reaches terminals, CI logs and shared screens.

- **A `*` or `?` that the shell did not turn into file names is refused with
  advice.** PowerShell and cmd pass `tfg tool checksum *.txt` to the program as
  it was typed, and so does bash when no file matches. tfg answered "the system
  refused it (system error 123)" with exit code 5. It now says the path is a
  pattern and what to run instead, and ends with exit code 2. The same goes for
  `verify`, `cleanup`, `validate`, `recipe fmt` and the recipe given to
  `generate`.
- **`tfg generate` given a folder instead of a recipe says so.** It answered
  "the system refused it (system error 1)" and ended with exit code 5. It now
  says the path is a folder and shows the recipe file to name instead, and ends
  with exit code 2, as `validate` already did.
- **The `docker run` line in the README and on the install page works in Git
  Bash.** Git Bash turns `/work` into a Windows path, so the current folder was
  not mounted and the run ended with exit code 5. Both now say to put
  `MSYS_NO_PATHCONV=1` before `docker`.

### Security

- **Built with Go 1.27.5.** It fixes a vulnerability in `encoding/json` of the
  Go standard library (GO-2026-7038), which could make reading a crafted JSON
  file use too much memory. `tfg verify` and `tfg cleanup` read a manifest
  this way. The other fixes, in `net/http` and `mime/multipart`, are in code
  only the desktop window links, and the window connects to nothing. Building
  from source now needs Go 1.27.5. No generated file changes.

## [0.6.0] - 2026-11-28

### Breaking

- **The label drawn in a picture no longer states the size of the file.** It
  reads `tfg - png - seed c2a547b2`, with any damage before the seed. A picture
  of a given width and height is then the same at every size you ask for, so
  the smallest size a refusal names is accepted next time. Before, it could be
  refused again. The label also fits narrower pictures than before.
  Labelled pictures and films, and mails, HTML pages and RTF documents with
  pictures, are not byte for byte what 0.5.0 wrote. Text formats still state
  the size.
- **A JPEG XL or a film just above the size where its picture grows gets the
  smaller picture.** A JPEG XL now steps up to 256x256 at 7509 B and to
  320x240 at 10213 B, and a WebM or MP4 film to 320x180 at 8697 B, because
  the label is drawn larger there. A file between the old step and the new one
  is not byte for byte what 0.5.0 wrote.
- **A TIFF of an odd size is not byte for byte what 0.5.0 wrote.** Its
  directory, which says where the pixels are, came last and so started on an
  odd byte, where the TIFF specification has it start on an even one. Every
  reader tried took it, but a strict one may not. It now stands right after
  the eight byte header, and the pixels are the same. A TIFF of an even size is
  unchanged.
- **Some AVIF pictures and WebM and MP4 films are not byte for byte what
  0.5.0 wrote.** The AV1 encoder underneath, gav1d, is now 0.2.6. Where the
  right or bottom edge of a picture cuts through a block, the encoder now
  predicts that block's colour the way every decoder does. Before, a viewer
  showed those pixels along the edge up to 7 of 255 off from the picture that
  was meant. Only pixels along those edges change, and many files do not
  change at all. A test that compares a file with one 0.5.0 generated from the
  same request can fail.
- **A damaged file names its damage in its label.** The label now reads
  `tfg - txt - 10485760 B - damage truncate:missing=50 - seed c2a547b2`: the
  size the file has on disk, then every damage with its settings, in the order
  they were applied. A long list of damages names the first few and how many
  more there are, and the manifest lists every one. A file damaged with
  `zero-head` and carrying a label is therefore not byte for byte what 0.5.0
  wrote. Files with no damage, and files made with `--clean`, are unchanged.
- **An AVIF file just above the size where its picture grows gets the smaller
  picture.** The picture now steps up to 160x120 at 3865 B, to 256x256 at
  6140 B, to 320x240 at 7732 B and to 640x480 at 18722 B, a tenth or more above
  where it did. A file between the old step and the new one is not byte for
  byte what 0.5.0 wrote.
- **A tar.gz 16 KiB to 64 KiB larger than the files inside it now opens in
  Alpine Linux.** busybox, the `gzip` and `tar` of Alpine and many small
  container images, refused these archives as corrupted data - the default
  64 KiB one among them. The gzip header now carries at most 16 KiB of the
  padding, which busybox reads, and the padding file inside the archive takes
  the rest, as it did for larger archives. Those archives are not byte for
  byte what 0.5.0 wrote. Every other tar.gz is unchanged.
- **A JPEG XL now opens in ffmpeg.** ffmpeg 7.1 never finished one, and
  ffmpeg 9 took one below about 3.8 KB for a video and refused it, because of
  the padding box behind the picture. The padding now stands in front of the
  picture, in a box of the kind ffmpeg passes over, and nothing follows the
  picture. Pillow, ImageMagick, Windows, Chrome and libjxl show the same
  picture as before. Sizes are unchanged, but no JPEG XL is byte for byte what
  0.5.0 wrote.

### Added

- **Copy command in the window.** The Single batch, Presets, Several batches
  and Tools screens put on the clipboard the `tfg` command that does what the
  screen would do, so a set you found in the window can go into a script or a
  pipeline. It is written for PowerShell on Windows and for bash or zsh on
  macOS and Linux, and it starts `tfg` the way your computer finds it. On
  Several batches it saves the recipe of the screen as a file in the folder
  the terminal is open in, then runs it.
- **Sample files to download on the website.** One file of every format at
  exactly 1 MB, corrupt PDF, Word, Excel, PowerPoint, JPG, PNG, MP4 and ZIP
  files, CSV, JSON and Excel tables for an import, and placeholder pictures in
  common sizes. Each comes with its SHA-256 and what the manifest expects a
  system to do with it. All of them come from one recipe published beside
  them, so `tfg generate samples.yaml` makes the same bytes on any machine.
- **File upload test cases on the website.** A checklist from the size limit
  to a file name that leaves its folder, each case with the file that tests it
  and the outcome to expect, in every language of the site.
- **A page about the tools on the website.** Checking an archive for zip slip
  and zip bombs before unpacking it, and checking or writing SHA-256 checksums.
- **Documentation on the website, in English.** Install, getting started,
  every command with every flag and its default, every key of a recipe, every
  field of the manifest, every setting of every format, the packages for
  pytest and Node, and the desktop window screen by screen. The lists come
  from the program when the site is built, so they say what the version you
  download does. The documentation page in the other languages leads to them,
  with a line about each page in your language.
- **Recipes to download.** Ready recipes for an image upload, a document
  upload, a spreadsheet import, archives, email, video and sound, a CI smoke
  test and ten thousand files, and every preset as a recipe. Each writes into a
  folder of its own name, so several can run one after another.

- **A preset of picture sizes.** `tfg generate --preset picture-sizes` writes
  a picture at each of 21 common sizes: HD, Full HD, QHD and 4K screens,
  profile pictures, and the covers, posts and thumbnails YouTube, Facebook, X,
  LinkedIn, Instagram and Pinterest ask for, read from their help pages in
  November 2026. Each is as small as it can be and named by its size, such as
  `1920x1080.jpg`. `--groups` picks screens, avatars or social,
  `--content placeholder` draws the size on each picture, and `--format` takes
  any picture format. A size the format cannot draw is left out and named.

- **Placeholder pictures.** `--set content=placeholder` on `png`, `jpg` and
  `svg` draws a flat colour with words in the middle, for laying out a page
  before the real pictures exist. The words are the picture's size unless
  `text` says otherwise, and `{width}`, `{height}`, `{index}` and
  `{index:04}` in it become each file's size and number. `background` and
  `foreground` take a colour such as `cccccc`, and `guides` draws a frame,
  both diagonals and a circle. In a recipe write a colour without the `#` or
  in quotes. The window shows these four once Content is placeholder. The
  test pattern is unchanged.

- **`tfg formats` says when a setting changes nothing.** A setting that
  changes a file only while another setting has a certain value ends its line
  with that, such as `only when content is placeholder`, and `tfg formats
  --json` gives it as `only_when`. Such a setting is refused while it would
  change nothing, as before.

- **`smallest` as a size.** `--size smallest`, or `size: smallest` in a
  recipe, makes each picture as small as it can be at the `width` and
  `height` you set, in all ten picture formats, and `--dry-run` still says the
  size to the byte. The file is the picture alone, with nothing added to reach
  a size, whether the label is drawn in it or not. In the window it is
  Smallest under How the size is given, on Single batch and Several batches,
  for pictures, greyed out until the width and height are set.

- **Generate into the same folder again.** A run into an output directory
  that already holds an earlier run is added beside it: every name of the run,
  its manifest's too, gets a number, such as `files-2_0001.pdf` and
  `manifest-2.json`, and nothing already there changes. In the window this is
  Add beside earlier runs under the output directory, on unless you turn it
  off. On the command line it is `--number-if-taken`. When the number would
  make a name too long for a file name, the run is refused with code `5`.

- **Drop a folder or a file onto the window.** A folder dropped onto Single
  batch, Presets or Several batches becomes the output directory. On the Tools
  screen it goes into the box of the chosen tool when the tool takes that
  kind: a file for `archive-scan`, `checksum` and `checksum-check`, a folder
  for `checksum-write`. A file where a folder goes, several things at once or
  a path that is not there is refused under the box, and the box keeps its
  value. An empty path box says it takes a drop.

- **A new format: `otlp`, OpenTelemetry traces, logs and metrics as OTLP
  JSON.** `tfg generate --format otlp` writes them to an exact size, one batch
  on each line as the OTLP file exporter does (`.jsonl`), or one request for
  an OTLP endpoint (`.json`), as `formatting` says. Metrics are what a Java
  service reports every `interval`: gauges, sums, histograms, exponential
  histograms and summaries, with sums and histograms cumulative or delta. A
  file of one batch on each line comes back from the OpenTelemetry Collector
  byte for byte, and no line passes 1 MiB, where the Collector's file receiver
  silently drops it.

- **`otlp` can write the mistakes OTLP readers disagree about.** Ten
  settings, each off unless chosen: ids in capitals or base64, enums by
  name, keys in snake case, 64-bit numbers without quotes, a byte order mark,
  times out of order, spans ending before they start, an empty batch, every
  kind of log body, and NaN in a metric. Each description says what the
  OpenTelemetry Collector does with it, measured: ids in base64 and an empty
  batch vanish without a word, and a byte order mark costs the first batch.

- **A file can be sent under a name no disk stores.** `send-as` in a recipe,
  `--send-as` on the command line and Send as in the window take a name such
  as `../climbed_out.jpg`. The file keeps an ordinary name on disk and the
  manifest carries the other one in `send_as`, for a test to upload it under.
  `upload-validation` gains four such files: a step up with either separator,
  an absolute path and a drive letter. The npm and PyPI packages give the
  name as `file.sendAs` and `file.send_as`. A path in `name` is still refused.

- **Two more ways to break a file on purpose: `truncate` and `append-junk`.**
  `--damage truncate` cuts the end off a file, the way an interrupted upload
  leaves it, and `--damage append-junk` writes random bytes after its end.
  Both keep exactly the size you asked for and work with every format. Where
  readers differ - a text cut short is still text - the manifest says the
  outcome is `unspecified`, offers both answers in the new `policy_options`
  field and says why. `tfg damage <id>` lists those formats.
- **A file cut short says where the cut fell and how much of its content is
  left.** A file of a few kilobytes cut by 1% or 2% can lose less of its
  content than that, or none of it. The `truncate` entry in
  the manifest's `damage` now carries `cut`: `in` (`content`, `padding`,
  `structure` or `end`) and `content_kept_bytes`, and `content_bytes` where
  the length of the content is known. A cut in the padding also gets the
  note `cut_in_padding`.
- **`truncate` cuts the picture of a PNG, a GIF, a JPEG or an icon by the
  percentage you set.** `--damage truncate:missing=90` on a 1 MB PNG or GIF
  used to cut only padding and leave the whole picture, and on a JPEG or a
  large icon it removed the whole picture whatever percentage you set. Now it
  removes 90% of the picture's content, so a viewer that shows what is left
  shows the part of the picture that arrived, the way an interrupted upload
  leaves it. Files nothing cuts are unchanged.
- **`truncate` cuts the files inside a ZIP, and the parts of a Word, Excel or
  PowerPoint document, by the percentage you set.** `--damage
  truncate:missing=50` on a 1 MB ZIP used to cut only padding. Now it removes
  half of the files' content, so `tar -xf` gets back the first half of the
  file inside. In a small file a cut of a few percent can fall in the index at
  its end, and then every file inside is kept - the manifest says `in: end`.
  Files nothing cuts are unchanged.
- **`truncate` cuts the files inside a tar.gz by the percentage you set,
  compressed or not.** `--damage truncate:missing=50` on a 1 MB tar.gz used
  to cut only padding. Now it removes half of the files' content, so
  `tar -xzf` gets back the first part of the file inside and then stops at
  the unexpected end. When the cut is shorter than the end of the archive -
  1% of 64 KiB - it falls there and every file is kept, and the manifest says
  `in: end`. Files nothing cuts are unchanged.
- **`truncate` cuts the pages of a PDF by the percentage you set.**
  A cut used to take only padding, leaving every page. Now
  `--damage truncate:missing=50` removes half of the document and its closing
  index, as an interrupted download does. pdf.js (Firefox), PDFium
  (Chrome, Edge), Poppler and the Windows PDF viewer refuse it, and MuPDF and
  Ghostscript show the part that arrived. Two cuts keep every page, and the
  manifest says so: a few percent of a small PDF, falling in the index, and
  one keeping 10 billion bytes or more, which the index cannot reach. Files
  nothing cuts are unchanged.
- **`truncate` cuts the picture of an AVIF or a JPEG XL by the percentage you
  set.** A cut used to take only padding, leaving the whole picture. Now
  `--damage truncate:missing=50` removes half of the coded picture, as an
  interrupted download does. Chrome, Firefox, Windows, libavif and Pillow
  refuse the cut AVIF. Half of a JPEG XL still shows the whole picture at
  lower detail in Chrome and in libjxl with partial files allowed, because the
  format sends a coarse picture first. A cut of 90% shows nothing. An AVIF
  nothing cuts is unchanged. Every JPEG XL changes (see Breaking).
- **`truncate` cuts the pictures of an MP4 or a WebM film by the percentage
  you set.** A cut used to take only padding, leaving every frame. Now
  `--damage truncate:missing=50` removes half of the coded pictures, as an
  interrupted download does, and ffmpeg gives back the frames in front of the
  cut. Chrome and Firefox stop a cut MP4 with an error and end a cut WebM
  without one. The manifest of a cut WebM now says how long its pictures are,
  where it said nothing. Films nothing cuts are unchanged.
- **`truncate` cuts the picture of a BMP, a TIFF or a WebP by the percentage
  you set, also when you set its width and height.** With a small picture in a
  large file, a cut used to take only padding and leave a WebP whole, or take
  the whole picture of a BMP or a TIFF. Now `--damage truncate:missing=50`
  removes half of the pixels. Pillow shows the rows left of a cut BMP or TIFF,
  and Preview on a Mac opens a cut TIFF without a warning. Files nothing cuts
  are unchanged.

- **tfg is on npm, for tests in Node.**
  `npm install --save-dev testing-files-generator` gives Playwright, Vitest
  and `node:test` a generated set of files, and says what the system under
  test should do with each one. A test written for a file fails with that
  file's own sentence on what the difference means. The package installs the
  `tfg` of the same release for Windows and Linux on x64 and Arm and for macOS
  on Apple silicon, and `npx tfg` runs it. [The example](examples/playwright)
  is an upload form with four mistakes, and the generated set finds all four.

- **tfg is on PyPI, for tests in Python.** `pip install
  testing-files-generator` gives pytest a test for each file of a generated
  set, named by what the file should meet, and a file with no right answer is
  skipped with the reason. A test fails with the file's own sentence on what
  the difference means. The package installs the `tfg` of the same release
  for Windows and Linux on x64 and Arm, Alpine among them, and for macOS on
  Apple silicon, and pip and uv both install it.

- **How much memory a run may use is yours to set.** `--memory` on
  `generate`, `validate` and `preset show`, and Memory on the window's
  Preferences screen: `auto` (half of this machine or container), a size
  such as `8gb`, or `off`. Near that amount the program frees memory more
  often and runs slower, but a run that needs more still gets it. A plan
  above it is refused, and under `auto` never below 2 GiB. In a container of
  1 GB, 500 000 text files are written where 400 000 were killed. Files come
  out byte for byte the same.

- **A run that will hold more memory than its setting gives it says so before
  it starts.** The note names both sizes and comes before the first file is
  written on the command line, and after Preview or the run in the window, so
  a run the system ends still leaves the reason in its log. In a container of
  1 GB, 600 000 text files were ended after fifteen minutes with nothing said.
  The same run finished where the container had swap, so it is warned rather
  than refused.

- **`tfg verify` and `tfg cleanup` take `--memory`**, the setting `generate`
  takes. A manifest listing more files than it lets them check is refused
  before any file is looked at, with the number of files and how much memory
  checking them takes.

- **A Docker image.** `ghcr.io/donislawdev/tfg` holds the Linux command line
  of a release and nothing else, for x64 and Arm, and runs with no network. It
  is made from the published archive once its checksum and attestation check
  out, and it writes the same files as that archive's program. Files go to the
  directory mounted at `/work`, and on Linux the run needs
  `--user "$(id -u):$(id -g)"` to write there. README also shows a step that
  installs `tfg` on Windows and macOS runners in GitHub Actions.

- **npm, PyPI and the Docker image get stable releases only.** A release
  candidate stays a prerelease on GitHub, so `npm install`, `pip install` and
  the image never give you one.

### Changed

- **The README says what the tool can do in full**: presets, damaged files, a
  name no disk stores, the tools, and the packages for pytest and Node.
- **After a run, Open folder, Open manifest and Open instructions get a line of
  their own** under Preview and Generate in the window, when they do not fit
  beside them. Preview and Generate stay where they were, and the next run
  starts without the form moving.

- **Working out the smallest file of a picture takes half the time.** A
  picture with its width and height set and `smallest` as its size was
  compressed twice while the run worked out how small it can be, and is now
  compressed once. `tfg preset show picture-sizes` and a dry run of the set
  take about 0.7 s rather than 1.2 to 1.3 s. The files are the same.
- **Many pictures are ready to write several times sooner.** Before the
  first file is written, every file is worked out, and a picture is drawn to
  do it - now on every processor at once. On 16 threads,
  `--dry-run` of 2000 PNG pictures of 640x480 takes 2.6 s rather than 16 s,
  and a size too small for them is refused in 6.5 s rather than 33 s. Ranges
  of sizes, PDF and Office files gain too, and text is as fast as before. The
  files are the same, and pictures worked out at once stay inside the memory
  setting.
- **Adding or copying a batch on the Several batches screen folds the
  batches above it.** The batch you just made is open under them, and each
  folded batch shows in one line what it holds. Click a batch's title to open
  it again. If Generate or Preview is refused because of a box in a folded
  batch, that batch opens by itself. Batches below a copy stay as they were.
- **Scrolling a long list on the Several batches screen is smoother.** Folded
  batches cost almost nothing to scroll past. With forty batches open, each
  turn of the mouse wheel takes the window about 8 to 11 ms rather than 15 to
  20 ms, inside the time of one screen refresh.
- **A value to type stands out from the words describing it.** In the
  explanation behind a field, each value you type as it is - the choices and
  the default of a setting, its examples, and values such as `screens` and
  `all` for the groups of `picture-sizes` - is drawn in a code typeface and
  its own colour. The site shows them as code. The command line prints them
  between backticks in `tfg formats`, `tfg preset show` and the list of a
  preset's flags.
- **The mouse wheel scrolls the window as far as the system says.** One notch
  moves three lines of text, or as many as Windows is set to under Mouse,
  Lines to scroll at a time, where it moved about half as far before. A
  setting of one screen at a time is followed too. On Linux a notch is three
  lines, and on macOS scrolling is unchanged.

- **The window names list values and settings in words.** An English list
  shows test pattern rather than test, rising tone rather than sweep and file
  count limit rather than count_limit. Settings such as PDF version, Bounding
  box and Records per line are no longer spelled out of their keys, and the
  note under Width and Height calls them that. A recipe and the command line
  write values and keys as before. The sentences `tfg formats` prints under
  these settings use the same words, and a box for the format of the files
  inside reads `such as png or csv`.
- **The window's own sentences say what the screen shows.** Single batch no
  longer promises one size. The explanations behind Seed, Label in each file,
  Size, Limit to test, Expected outcome and Preset say what each does without
  words from inside the program, and About names the tabs and buttons it
  means. A switch reads on or off rather than true or false, in the line of a
  folded section and behind its button. The memory setting on Preferences is
  described in plain words.
- **A refusal in the window names settings and list values as the screen
  does.** In English it read "level_mix and entry_format" and "the
  apache-combined shape", and now reads "Level mix and Entry format" and "the
  Apache combined shape". In Polish the same refusal at the bottom of the form
  left the setting's name out entirely. The command line prints every refusal
  as before. The Polish label of Entry format now suits a log as well as an
  archive.
- **A refusal in the window speaks of batches and boxes, not of a recipe.**
  It read "target 1 has no Size ... add size: 2mb, size-range: 1kb-8kb", and now
  reads "Batch 1 has no Size ... type a size such as 2mb, or choose another way
  under How the size is given". Hints name a box, a list or a tab rather than
  a line of a recipe or a `tfg` command. The command line keeps its words,
  except a few reasons that spoke of a recipe, such as "so the same settings
  give the same files everywhere".

- **On Windows, a path picked with Choose... has backslashes.** It is written
  the way Windows writes paths, the same text a drop of that folder or file
  puts in the box. It came with forward slashes before.

- **`empty-and-minimal` now includes `otlp`.** The preset builds the smallest
  file of every format this build has, so with `formats` left at `all` it
  gains an `otlp` target of 1266 B, and the recipe `tfg preset eject
  empty-and-minimal` prints is one target longer. A manifest from a run of
  that preset records the hash of that recipe, so its `recipe_hash` differs
  from one written before. Every file the preset wrote before is written as
  it was. The files that come after `otlp` in the run take the next `id`,
  and a run that names its `formats` is untouched.

- **`zero-head` on a log no longer promises a refusal.** A reader that takes
  a log line by line fails on the first line and reads the rest, so the
  manifest of such a file now says the outcome depends on the reader. The
  file itself is written as before.

- **`upload-validation` is four files longer.** The files sent under a name
  that leaves the upload directory are four targets more in the recipe
  `tfg preset eject upload-validation` prints. A manifest from a run of that
  preset records the hash of that recipe, so its `recipe_hash` differs from
  one written before. Every file the preset wrote before is written as it
  was and keeps its `id`, because the new four come last in the run.

- **`expected: accept` beside a damage is allowed where the outcome depends
  on your system.** It used to be refused beside every damage. It is still
  refused where the damage breaks the rules of the format, because nothing
  that follows them accepts the file, and both the command line and a recipe
  answer the same.

- **The Windows archive of the window carries Mesa 26.2.4.** The software
  OpenGL renderer in the `opengl` folder, which the window loads only after
  the graphics toolkit could not open a window, or when it is started with
  `--software-gl`, moves from 26.2.0 to 26.2.4, built with LLVM 23.1.2. Its
  licences are the same. `THIRD-PARTY-NOTICES.md` names the new files and
  their sums.
- **A recipe past the ceiling of a million files ends with code 3 even when a
  target also asks for a size its format cannot make.** That size used to be
  refused first, with code 4, and the ceiling came out only once it was
  fixed. The ceiling is now found while the recipe is read, and like every
  problem found there it comes first.

- **`tfg verify` and `tfg cleanup` refuse a manifest that names a key twice
  or has anything after it but white space.** This tool never writes either.
  A manifest with two lists of files used to be acted on by the second one,
  and now nothing in it is acted on. The refusal names the key, and ends with
  exit code 5 like any manifest that cannot be read.

### Removed

- **The warning that a manifest will be too large to read back**, on the
  command line and in the window, and `summary.too_large_to_read_back` in new
  manifests. `tfg verify` and `tfg cleanup` read a manifest of any size now.
  The field was optional, and `manifest_version` does not change.

### Fixed

- **`tfg tool checksum-write` no longer promises to notice any change in the
  folder.** Its question is now "How will I know later that none of these files
  changed?". `checksum-check` checks the files the checksum file lists, so a
  file added to the folder later is not noticed.
- **The examples in the README and on the documentation page each write into a
  folder of their own.** Run one after another, the second used to stop at the
  manifest the first had left in the same folder.

- **The title bar of the window is dark on Windows set to light apps.** The
  window is always dark, and on a Windows set to light apps its title bar was
  white. It is now dark there too, and stays dark when the Windows setting is
  changed while the window is open. On macOS and Linux the title bar still
  follows the system.
- **The smallest size a refusal names is one every file of the batch takes.**
  Three 320x240 PNGs asked for at 1 B named the smallest size of the first
  file, and that size was refused again, because each picture needs its own.
  The refusal now names the smallest size every file can have, and the button
  under it in the window puts that size in the box. Refusing a large batch
  takes about as long as planning it. Several pictures with a width and height
  also get a second button, for `smallest`, each at its own size.
- **Several batches shows a format's settings the way Single batch does.**
  The settings of a PDF stand under their headings there too, and a setting
  that is a size, such as Entry size of a ZIP, shows its count of bytes under
  the box. The same goes for the settings of a preset a batch builds on.
- **Choose... is off while files are being made.** The output directory box
  was frozen during a run and the button beside it was not, so a folder picked
  mid run went into the box while the run went on writing into the old one.
- **An AVIF file asked for just above the size where its picture grows is
  written.** In 0.5.0 about a quarter of the files asked for at 16389 or
  16439 B were not written at all, and the run ended with "1 file could not be
  produced" although a preview had accepted them. The same happened, less
  often, at the smaller steps.
- **A damage setting outside its range is refused on the command line and in
  the window.** `--damage truncate:missing=95` cut the default half, wrote the
  file, ended with code 0 and recorded `missing: 95` in the manifest, and
  `--damage zero-head:bytes=99999999999` zeroed 8 bytes. A setting the damage
  does not take, such as `truncate:foo=1`, went through as well. Now the run
  ends with code 2 before anything is written and says what the setting takes,
  and the window shows that under the field. A recipe was already refused.
- **An AVIF picture wider than 4096 px, or larger than 4096 x 2304 px, opens
  now.** Every release since AVIF arrived in 0.3.0 wrote such a picture as a
  file no viewer reads: Pillow, ImageMagick and libaom all refused it as
  corrupt, and tfg said nothing. The picture is now cut into the tiles AV1
  requires at that size, and all three read it. A picture of 8000 x 5000 px is
  also written about three times faster on a machine with several cores.
  Smaller pictures and films were never affected.
- **A damaged file no longer claims to carry its label.** Its manifest entry
  said `label_embedded: true`, although the damage comes after the label is
  written and can overwrite it. On a text file, `zero-head` zeroes the start of
  the label itself. A damaged file now says `false`, in its `properties` too,
  with a `label_not_guaranteed` note saying why. An undamaged file is
  described as before, and `manifest_version` does not change.
- **A recipe asking for more than a million files in all is refused before
  it takes the memory.** Targets were held to a million each and the run only
  once all their sizes were laid out, so `tfg validate` took 2.5 GB to refuse
  fifty targets of a million, and the recipe screen spent 40 MB a key on each
  such batch. The total is now counted as the recipe is read, beside its other
  problems, and `validate --json` places it at the file's own target in a
  recipe built on a preset. Reading takes a fifth of the memory.
- **Cancel answers at once, and closing the window during a run no longer
  freezes it.** Both used to wait for the write in progress with the window
  standing still, which on a slow or network disk could last long enough for
  Windows to offer to end the program in the middle of a file. Cancel now
  switches itself off and says the run is stopping until it has. Closing the
  window shows that it closes once the work has stopped, and then it does.
  Nothing is left half written either way, and the manifest still describes
  what was.
- **A run of many files no longer runs out of memory while it saves its
  manifest.** The manifest was put together in memory in one piece, about
  ten times its own size, after the last file. In a container with 1 GB a
  run of 200 000 text files was killed at that moment and left its files
  with no manifest, so `tfg cleanup` could not remove them. The manifest is
  now written entry by entry, with the same bytes, and that run finishes.
  Planning a large run also takes less memory.
- **Ctrl+C stops a run that draws its sizes from a range.** With
  `--size-range`, every file was tried at its drawn size before anything else,
  and that part did not look at Ctrl+C - three thousand JPG files went on for
  about fifteen seconds after it. It now stops at once, `--dry-run` and
  `validate` included.
- **Ctrl+C stops a large DOCX, PPTX or XLSX at once.** The padding of a large
  Office file is generated twice, once to sum it and once to write it, and the
  first pass did not look at Ctrl+C - about half a second for a 2 GB file. It
  now stops in the middle of it.
- **A file whose name differs from a planned one only in case is never
  written over.** On Windows and macOS `FILES_0001.TXT` and `files_0001.txt`
  are one file, and `--dry-run` said nothing was in the way while the run
  wrote the other files before it stopped with code 8. Such a run is now
  refused with code 5 before anything is written, naming the file that is
  there. Where names keep case apart, both are written as before.
- **A size with a decimal point is read to the byte.** A fraction finer than
  the arithmetic behind it was rounded without a word, so
  `--size 255.99999999999999B` made a file of 256 B and `9007199254740993.0B`
  planned one a byte smaller than asked. Such a size is now refused with the
  two whole numbers around it, wherever a size is written - flags, recipes,
  presets and the window. A size that lands on a whole byte gives the same
  file as before.
- **`upload-validation` and `size-boundaries` refuse a limit too large for
  their set.** The file far over the limit is the limit times `--far-over`,
  and nothing asked whether that fitted, so a limit of 1844674407370955264B at
  10x made a file of 1024 B the manifest still expected to be refused. A limit
  with no room above it got advice to raise it in `upload-validation` and
  ended with code 1 in `size-boundaries`. Both presets now refuse such a limit
  with code 4 and say how large it can be.
- **An EML message above 1 EiB is refused at once.** With its text in base64,
  a message near the largest size there is never finished planning, and in
  the other encodings it was planned at 9 EiB, past what the format counts
  in. Above 1152921504606846976 B the format now refuses with code 4, a dry
  run included.
- **`tabular-import` no longer promises that a spreadsheet wider than 16384
  columns is read whole.** A spreadsheet shows 16384 columns and drops the
  rest without a word, and the set still expected such a workbook to be
  accepted, certain. Past that width `sheet.xlsx` is now `unspecified` for
  `count_limit`, like the wide CSV beside it. Up to it, nothing changes.
- **A picture whose label cannot be read no longer says it carries one.**
  The label is drawn as large as the width allows, so a low picture cuts it
  off, and a BMP 512 px wide and 1 px tall said `label_embedded: true` with
  no text in it. A low, wide film of one second drew its moving square over
  the label. Every image format and both film formats now say `false` with a
  `label_omitted` note when no picture shows the whole text. The pixels are
  the same as before.
- **`tfg cleanup --yes` keeps a file that changed after it was checked.**
  Cleanup checks every file before it removes any, and a file changed in that
  time was removed without `--force`. It now looks again just before it
  removes each file and keeps one that was written to or replaced, saying so.
  A write that keeps the length and lands within the same tick of a coarse
  clock can still go unseen - FAT32 counts in two seconds.
- **`tfg verify` and `tfg cleanup` stop part way through a large file on
  Ctrl+C**, never wait on a pipe put where a listed file was, and read no more
  than the size the manifest records. `verify` now reports a file it could not
  even look up, for want of permission or a name too long for the system, as
  `unreadable` with the reason rather than as `missing`.
- **`tfg verify` and `tfg cleanup` read the manifest of a run of any size.**
  They refused one larger than 16 MB, about 20 000 files, so `tfg cleanup`
  could never remove the files of a larger run. One value in it, such as one
  file's entry, may still take at most 16 MB. In a container of 1 GB both
  read the manifest of 600 000 files holding at most about 280 MB. Ctrl+C
  while it is read stops at once. The files of a large run sharing the
  directory are no longer called `extra`.
- **`generate --json` no longer holds a second copy of the manifest in memory
  to print it.** It is written out a part at a time, the same bytes as the
  saved manifest.
- **The free space check counts the manifest and the instructions.** A disk
  with room for the files and not for the manifest took the files and then
  refused the manifest, which left files `tfg cleanup` cannot remove. The
  refusal now says how much the run needs with its manifest.

### Security

- **Built with Go 1.27.4.** It fixes vulnerabilities in `crypto/x509` and
  `net/http` of the Go standard library, which only the desktop window links.
  The command line tool was not affected. Building from source now needs
  Go 1.27.4. No generated file changes.
- **The window is built with `golang.org/x/net` 0.62.0.** The version before
  had two published vulnerabilities in the package that reads and writes HTML.
  The window uses the package only to read the SVG pictures it draws. Neither
  vulnerability is in code the window reaches, and the command line tool does
  not contain the package at all. No generated file changes.

## [0.5.0] - 2026-10-20

### Breaking

- **An HTML page with no label has a title that says Page.** The smallest page
  and every page written with `--clean` carried an empty title, which the HTML
  standard does not allow. They now carry `<title>Page</title>`, a word that
  says nothing about this tool. Pages with a label are unchanged. The smallest
  HTML page grows from 118 B to 122 B, so 118 B to 121 B are now refused, and
  a manifest from a run of the `empty-and-minimal` preset records a different
  `recipe_hash`.

### Added

- **Is this archive safe to unpack?** `tfg tool archive-scan <archive>`, and
  the same on the Tools tab, reads a ZIP, TAR, TAR.GZ or gzip file without
  writing anything and says what unpacking it would do: entries written
  outside the folder, links, devices, names that collide on Windows or
  macOS, names a system cannot write, archives built to explode. Archives
  inside it are read too, up to 16 deep. Safe ends with code 0 and anything
  found with 7. `--unpacked_limit` sets how much it may unpack to. 7z and
  RAR are recognised but not read yet.
- **Documents: the `rtf` format.** A Rich Text Format document at the exact
  size you ask for, read by LibreOffice, pandoc, Windows RichEdit, striprtf
  and Apache Tika. It holds headings, paragraphs, lists, tables and quotes.
  `characters=international` adds text in Polish, Russian, Japanese and
  Arabic, `text_encoding` writes those letters four ways, `elements=every`
  adds every place a document keeps text a reader may show or leave out, and
  `nesting` goes up to 10 000 000 groups deep. Each setting says where the
  readers differ. The smallest document is 65 B. At 100 MiB pandoc took 95 s
  to read it.
- **Documents: pictures and links in `rtf`.** `inline`, `inline_format` and
  `inline_size` put real `png` or `jpg` files into the document, the same
  settings a page and a mail message have. `picture_data` writes their bytes
  as `hex`, the way LibreOffice does, or as `binary`, which makes the document
  no longer text - pandoc loses such pictures and can refuse the document.
  `links` adds up to 1 000 000 links of 17 kinds, and every reader makes
  something different of them. The manifest records the pictures,
  `picture_data` and `links`.
- **Films: the `webm` format.** A WebM video with an AV1 picture and no sound,
  at the exact size you ask for, with its length set on its own: `duration`,
  `change_interval`, `frame_rate`, `keyframe_interval`, `width`, `height` and
  `quality`. A clock in the picture moves on every `change_interval`, so a
  player that freezes shows a stopped clock. An hour at 30 frames a second
  fits in about 1 MB, and the picture goes up to 8192x4352. The manifest
  records the length, the frame counts and the picture size. A player that
  expects H.264 may refuse AV1, which is a test worth having.
- **Films: the `mp4` format.** The same films in an MP4 file, with the same
  settings, picture and manifest keys as `webm` - a WebM and an MP4 made from
  the same settings carry the same AV1 frames. The index comes first in the
  file, so a browser starts playing before the whole file is in. Every size
  from the smallest film up can be made, 5 GB and more included. The smallest
  film at the default settings is 3312 B. A pipeline that expects H.264 in an
  MP4 may refuse AV1.
- **Maps: the `geojson` format.** A GeoJSON FeatureCollection (RFC 7946) at
  the exact size you ask for, read by GDAL and QGIS. Every feature has a
  geometry and properties of every JSON type, and the seven geometry types
  take turns unless `geometry` picks one. Set `formatting`, `precision`,
  `altitude` and `vertices`, up to a million points in one outline.
  `winding=reversed` and `antimeridian` make files that are valid and still
  hard for a reader. The smallest file at the default settings is 875 B.
- **Mail: the `eml` format.** A mail message (RFC 5322 with MIME) at the exact
  size you ask for, with real files of any other format attached -
  `attachments`, `attachment_format` and `attachment_size`, or `contains` for
  a mix. `body` gives a text part, an HTML part or both. `text_encoding`,
  `headers` and `filename_style` write letters outside ASCII in the ways the
  standards allow, and readers do not agree on all of them. `line_endings`
  gives `crlf` or `lf`. The manifest records the subject and Message-ID a test
  can find the message by. The smallest message is 289 B.
- **Mail: pictures in the text, messages inside messages, many recipients,
  base64 text and two more character sets.** `inline`, `inline_format` and
  `inline_size` add pictures the HTML shows through `cid:`.
  `attachment_format=eml` attaches a message the way mail is forwarded, and
  `message_depth` puts up to 2000 messages inside each other - Python's email
  package gives up at around 490. `recipients` puts up to 100 000 addresses in
  To. `charset` writes the text in `iso-8859-2` or `windows-1250`,
  `text_encoding=base64` writes it in base64, and `filename_style=none` writes
  no file name.
- **GeoJSON: holes, features with no place, both types of id, and bbox.**
  `holes` gives every polygon up to 100 000 holes. `unlocated` writes every
  fifth feature (`some`) or every one (`all`) with a null geometry. `ids`
  makes ids numbers, strings, both in turn (`mixed`) or leaves them out
  (`none`) - GDAL keeps only the numbers of a mixed file. `bbox` gives the
  collection and every feature the box their coordinates lie in, with west
  greater than east across the antimeridian. Files made with the earlier
  settings keep their bytes.
- **HTML: deep pages, text in other scripts, every element, and a byte order
  mark.** `nesting` puts the content up to 100 000 elements deep - Chromium
  keeps 511 levels, and some parsers run out of stack from about 2 000.
  `characters=international` adds Polish, Russian, Japanese and Arabic text,
  the Arabic right to left. `elements=every` uses every element of the HTML
  standard but script, and the page fetches nothing. `bom` puts a byte order
  mark in front, which can get it past a filter that recognises HTML by its
  first bytes. Files made with the earlier settings keep their bytes.
- **HTML: pictures inside the page.** `inline`, `inline_format` and
  `inline_size`, the same settings as in `eml`, write real pictures of any
  picture format into the page as `data:` URLs, so opening it fetches nothing.
  Chromium shows every format but `tiff`. lxml and BeautifulSoup leave out a
  picture past about 7.1 MB unless told to read huge trees. Files made without
  pictures keep their bytes.
- **HTML: a page on one line, and styles.** `formatting=minified` puts the
  whole page on one line, the way a bundler writes it, so a program reading
  line by line gets one long line - Go's `bufio.Scanner` refuses one past 64
  KB. `styles=embedded` puts CSS rules in a style element and `styles=inline`
  puts them in style attributes. DOMPurify with its defaults drops the style
  element without saying so, and some parsers count the rules as text of the
  page. Files made with the earlier settings keep their bytes.
- **HTML: links, and an indented page.** `links` puts that many links above
  the content, going through 18 kinds in turn - relative, absolute, without a
  scheme, an international domain, `mailto:`, `data:` and more - each saying
  which kind it is, all on domains kept for examples. DOMPurify with its
  defaults takes out the `data:` address and the target that opens a new
  window. `formatting=indented` indents every line by the elements it sits in,
  so with `nesting` 1000 a page is at least 1.9 MB. Files made with the
  earlier settings keep their bytes.
- **EML: a newsletter.** `layout=newsletter` puts the text in the frame a
  mailing list sends - a title, a Read more button and a footer with an
  unsubscribe link - with the `List-Id`, `List-Unsubscribe` and
  `List-Unsubscribe-Post` headers, and the manifest gives the address as
  `unsubscribe_url`. The page says its language, and nothing in it is fetched
  when the message is opened. There is no DKIM signature, so a mail program
  that follows RFC 8058 offers no one-click unsubscribe. Messages made with
  the earlier settings keep their bytes.
- **A length of time as a setting.** `duration`, `change_interval` and `keyframe_interval` take
  `10s`, `1m30s`, `1h`, `500ms` or `59.9s`, to the millisecond. A bare number
  is refused rather than read as seconds, and so is a length that does not
  land on a whole millisecond.
- **The website in twenty-two languages.** Beside English and Polish it now
  reads in Simplified and Traditional Chinese, Japanese, German, French,
  Spanish, Brazilian Portuguese, Italian, Indonesian, Russian, Turkish, Czech,
  Vietnamese, Hindi, Korean, Arabic, Romanian, Dutch, Ukrainian and Thai, with
  the same facts on every page, because the numbers come from the program. A
  menu in the header lists the languages, and a search engine is told where
  each translation is. The window and the command line are not part of this.
- **Two guides on the website.** How to make a corrupt file for testing, with
  the damages listed from the program itself, and how to generate test files in
  a CI pipeline, with a GitHub Actions workflow, a GitLab job and the
  PowerShell catch. Both are in every language of the site.
- **A Tools tab, and `tfg tool`.** Small things to do with files you already
  have, in the window and on the command line with the same settings. The
  first works out the checksum of a file - md5, sha1, sha256, sha512 or
  crc32 - and compares it with one you were given: `tfg tool checksum
  file.iso --expected <checksum>`. A checksum that does not match ends with
  code 7, the same as `tfg verify`. `tfg tool list` and `tfg tool show <id>`
  say what there is, both with `--json`.
- **Checksums of a whole folder.** `tfg tool checksum-write <folder>` writes
  SHA256SUMS beside the files, byte for byte what GNU `sha256sum` writes, so
  `sha256sum -c` checks it later. It never writes over a checksum file that is
  there. `tfg tool checksum-check <SHA256SUMS>` checks every file a checksum
  file lists, reading what `sha256sum` and `shasum` write. Files that cannot
  be read, links and anything else that is not a file are named and never
  opened. Both are on the Tools tab.
- **The window in Polish, and a Preferences tab.** The window speaks the
  language your system is set to when it has that language, and English
  otherwise. Preferences lets you choose another, and Restart now applies it
  at once. In Polish everything the window says is Polish, from the settings
  of every format to the menus, and a size reads 10,0 MB. The command line,
  recipes and manifests stay in English. Preferences also shows what the
  window keeps between runs and where, and Forget clears it. `tfg-gui
  --pseudo-language` shows how a translation will fit before one exists.
- **A Windows installer, `tfg-setup_<version>_windows_amd64.msi`, beside the
  zip archives.** It installs the window and the command line for every
  account on the machine in `Program Files\Testing Files Generator`, puts that
  folder on the `PATH` and the window in the Start menu, and asks for
  administrator rights. Upgrading does not stop a running `tfg` command.
  Uninstalling removes the folder from `PATH` and leaves any file the
  installer did not put there.
- **Eleven new PDF settings.** `orientation` lays pages upright, wide or both
  in turn, `page_size=mixed` goes through five paper sizes, and `rotate` asks
  the reader to turn every page while the page itself stays upright, so a
  reader that ignores it shows something else. `pdf_version` writes 1.4
  instead of 1.7. And the document properties a reader shows: `title`,
  `author`, `subject`, `keywords`, `creator`, `producer`, `created` and
  `modified`. A file made without these settings has the bytes it had in
  0.4.0.
- **The window groups the settings of a format** when there are enough of
  them to need it. PDF shows its document properties under a heading of
  their own, and `tfg formats pdf` prints the same heading in the same place.
- **A GitHub button beside Donate.** It opens the project's page in your
  browser - the source code, the releases and the place to report a
  problem. It stands on every screen Donate stands on, and About has it in a
  card of its own with the address written out, for a desktop that opens
  nothing.

### Changed

- **`empty-and-minimal` now includes `rtf`.** The preset builds the smallest
  file of every format this build has, so with `formats` left at `all` it
  gains an `rtf` target of 65 B, and the recipe `tfg preset eject
  empty-and-minimal` prints is one target longer. A manifest from a run of
  that preset records the hash of that recipe, so its `recipe_hash` differs
  from one written before. Every file the preset wrote before is written as
  it was, the `rtf` file is the only new one, and a run that names its
  `formats` is untouched.

- **The `eml` settings say what Thunderbird and MimeKit do with them.**
  Measured with Thunderbird 157.0.1 and MimeKit 4.18.1. `charset` says that
  MimeKit with no code page provider tries UTF-8 and then Latin-1, and reads
  Latin-2 and Windows-1250 right once one is registered. `message_depth` says that Thunderbird shows 32 levels in full,
  and past that shows only the headers of the 32nd message inside, without a
  word. `filename_style` says that Thunderbird calls an attachment with no
  name Part 1.2, Part 1.3 and so on.
- **`empty-and-minimal` now includes the films, GeoJSON and mail.** The preset builds the
  smallest file of every format this build has, so with `formats` left at
  `all` it gains a `webm`, an `mp4`, a `geojson` and an `eml` target, and the recipe
  `tfg preset eject empty-and-minimal` prints is four targets longer. A manifest from a run of that preset records the
  hash of that recipe, so its `recipe_hash` differs from one written before.
  No generated file changes, and a run that names its `formats` is untouched.
- **An empty text box in the window reads "not set"** instead of "worked out
  from the size" when leaving it empty means going without - the password
  of an archive, the author of a PDF. What that means for the file is in the
  sentence beside the box.
- **The Tools tab names each tool and says more after a run.** The menu
  starts every line with the tool's name on the command line, such as
  `checksum-write`. A result that matches is green. Copy all puts the whole
  result on the clipboard, every file of a long list included, and Open
  folder shows the folder the tool worked in.

### Fixed

- **The window called the byte order mark setting "Bom".** It reads "BOM" now,
  on `txt`, `md`, `xml` and `html` alike.

- **Ctrl+C waited for a file that holds thousands of files to be planned.**
  A zip, a tar.gz, a mail message or a page with ten thousand small pictures
  inside took over a minute to plan, and a run stopped in that minute went
  on until the end of it - in CI long enough for the grace period to run
  out. Planning now stops between one file inside and the next, and says
  it stopped rather than that a file could not be made.

- **A stopped run went on writing a WebP picture to its last row.** A
  600 MB picture took five more seconds to stop. It now stops within a few
  rows, as the other picture formats do. Files that are not stopped keep
  their bytes.

- **Choosing another tool on the Tools tab left the boxes in the wrong
  place.** The section kept the height of the tool chosen before, so a
  setting could stand under it with its list hidden, or an empty band was
  left. The screen is now laid out again each time.

- **The FAQ on the website said a deliberately broken file was not possible
  yet.** `tfg damage` has been in the tool since 0.3.0, and the answer still
  called it a planned feature. It now says how to make one, in every language.
- **The window no longer offers to write into a folder it cannot or should not
  write into.** Started from Finder on macOS it offered the read-only
  `/tfg-out`, and started from a shortcut in its own folder it offered a
  folder under Program Files or in a package manager's folder. Started in the
  root of a disk or in its own folder, the window now offers `tfg-out` in your
  home folder. Started anywhere else, from a terminal for example, nothing
  changes, and neither does the command line.

- **A file put under a name while this tool is writing that name is no longer
  written over.** Each generated file, the manifest and a recipe written by
  `tfg preset eject -o` go under a temporary name first, and the last step now
  refuses a name somebody else took in the meantime. Their file stays, and the
  run ends with code 8 for a generated file or 5 for a manifest or recipe.
  While a run goes, its manifest is reserved as `manifest.json.tfg-writing`,
  so the next run into a folder where a run was killed names the file to
  remove.

- **Ctrl+Enter, Ctrl+P and Escape act on the tab you are looking at.** With
  About on show, Ctrl+Enter used to run Generate on the last work tab you had
  left, which you could not see, and Escape could stop a run there. On a tab
  with nothing to run the three keys now do nothing.

### Security

- **Built with Go 1.27.2.** It fixes ten vulnerabilities in the Go standard
  library, in `net/http`, `net/textproto`, `crypto/tls` and `html/template`,
  that the desktop window could reach through its toolkit. The command line
  tool does not use the network and was not affected. Building from source
  now needs Go 1.27.2.
- **The window is built with Fyne 2.8.2 and `golang.org/x/net` 0.60.0.** The
  version of `golang.org/x/net` before had five published vulnerabilities.
  The window uses the package only to read the SVG pictures it draws, none
  of the five is in code it reaches, and the command line tool does not
  contain the package at all. No generated file changes.

## [0.4.0] - 2026-09-25

### Changed

- **`tfg preset eject` writes a `purpose` line for every target, so an
  ejected recipe and the `recipe_hash` of every run from a preset differ from
  0.3.0.** The recipe carries the purposes so that an ejected preset still
  produces exactly what the preset does. The bytes of every generated file
  are unchanged. A pipeline comparing `recipe_hash` across tool versions will
  see a new value once.

- **A file name longer than 255 bytes is refused before anything is written,
  on every system.** Linux stores at most 255 bytes in a name, while Windows
  and macOS count characters, so a name of 200 Chinese or Japanese characters
  used to be written on two systems and fail on the third with no reason
  given. The refusal says how long the name is and how long it may be. A
  letter outside ASCII takes two to four of those bytes.

- **The window's look, after a review of every screen.** An open list and the
  explanation beside a field stand on a card with an edge and a shade instead
  of a flat grey block, and a list opened under its box shrinks to what the
  filter left. Every list shows its tick at the end of the row. Controls
  switched off for a run are never drawn brighter than at rest, and a ticked
  switch keeps its tick while it is off - it showed an empty square for the
  length of every run. `Donate` carries a red heart, and it and `Add a batch`
  stand on the form's left edge. In a narrow window the run buttons move right
  instead of making the window wider, so it can be narrowed further. Two
  refusals in one row stand one under the other from the row's edge rather
  than as a staircase. `Remove` is written in red, the rails beside groups of
  settings are one grey, `Choose...` is as tall as the box beside it, and the
  About screen's sentence sits under its title like the other screens'.

- **The list of formats is grouped by kind and can be filtered.** The open
  list stands under headings - Archives, Documents, Pictures, Sound, Text and
  data - each saying how many formats are under it, and a box at its top
  narrows it to the formats whose identifier holds what is typed, or whose
  kind or full name has a word that starts with it (`gz` finds `targz`,
  `pict` every picture, `data` every text and data format, `excel` finds
  `xlsx`). Every format stands beside its full name, `jxl` beside JPEG XL, so
  the open list is wider than the `Format` box, which keeps its width. The
  letters that matched are drawn in bold, in the identifier and in the name,
  the arrows step over the headings, and typing at the shut `Format` menu
  opens the list with those letters in the box, so `jxl` typed there ends on
  `jxl`. When nothing matches, the list says `No format matches - clear the
  box to see all`. The shut menu draws the kind of the format it holds, and
  archives are drawn as a folder rather than as three bars that looked like
  text. The command line lists the formats in one alphabetical order as
  before.

- **The window lays its forms out in columns.** A field now takes as many
  columns of the form as its value needs and no more, so `Format`, `Size`,
  `How many files` and `Damage` stand in one row instead of one under another,
  and a box for a number is no longer as wide as a box for a path. The window
  opens at the height of the form it shows, and an open list is as wide as
  the menu it drops from.

- **Every section of a form folds away, and the settings of a format and of a
  damage stand in groups of their own.** Each group is framed, with a line
  down its left edge in the colour of what it is about - blue for a format's
  settings, amber for a damage's, grey for notes to the manifest - so opening
  both no longer runs them into the fields above them and into each other. A
  refusal about a field inside a folded section opens that section.

- **A refusal about a field is written under its row, across the form.** It
  used to wrap inside the width of the field, three lines deep for one
  sentence.

- **A size below what a format can make comes with a button that uses the
  smallest size that works.** The refusal names that size to the byte, and
  the button puts it in the box. Nothing is filled in by itself.

- **When a run will not write because a file, a manifest or another run is
  already in the output directory, the refusal stands under `Output directory`
  with a button that opens it.** It used to be one line at the foot of the
  window, scrolled, with no way to the directory but a file manager.

- **A menu shows its arrow in the accent colour**, so it can be told from a
  box to type in and from a button, which it matched to the pixel.

- **A box to tick carries its name beside it**, and pressing the name ticks the
  box. The sentence about building on a preset says "with the box ticked"
  instead of "with the switch on".

- **A grey value in an empty box says it is a default**, as in `default: 60`,
  because a grey `60` read as a value somebody had typed.

- **Smaller things:** `Preview` and `Generate` stand apart, and so do
  `Duplicate` and `Remove`. `Donate` is quieter, and on `About` it stands in
  the Support card instead of a bar of its own. The line at the foot counts
  formats past three instead of naming all twenty-six. What a preset typically
  finds and how to use the program are written in ordinary text instead of
  the smallest grey. The licence on `About` wraps to the window, and the code
  carried in the program is listed as a table. A menu holding the keyboard is
  marked with a ring instead of being filled blue.

- **`Generate` means the same thing on every screen.** The `Several batches`
  screen used to open with `Batch name` and `Size` empty under a red star
  each, so the button that works straight away on `Single batch` turned you
  down on the third tab. The first batch now arrives with the same two values
  the single batch screen has always had, `files` and `10mb`, and the summary
  at the foot of the screen says what the run would come to instead of only
  where it would go. Nothing else on that screen is filled in: a count, a kind
  of case and an expected outcome left alone still reach the run unstated,
  which is what lets the manifest record that you did not state them. A batch
  you add yourself still arrives empty, because two batches under one name is
  refused.

- **The first screen says what this tool gives you that a file generator does
  not.** The sentence under `Single batch` read "Files of one format and one
  size, as many as you need", which describes the mechanism. It now names the
  manifest and what it is for.

- **The window is painted from one system rather than from colours chosen one
  at a time.** Every surface and every piece of text now comes from a single
  ladder: one hue, an even step between one surface and the next, and one
  lightness shared by the accent and the three colours that carry meaning.
  What you see is a window that reads the same way it did, with the things
  that were nearly the same colour no longer nearly the same colour - the list
  that drops down from the format box stands clear of the form behind it,
  where it used to sit almost exactly as light as the box it came from. No
  generated file changes in any way. The old values met every contrast
  threshold and the new ones meet the same thresholds, checked the same way.

- **The window opens on a preset that was chosen rather than sorted.** The
  Presets tab, and the "Build on a preset" section of the batches screen,
  used to start on whichever preset came first alphabetically - so what you
  saw when you opened the tab changed whenever a preset was added. A preset
  says now whether it is the one to start on, and `empty-and-minimal` is it:
  pressing Generate without touching anything writes 32 667 B rather than the
  73 MB the size-boundaries defaults come to, and its set means something
  without a number from you first.
- **A recipe this program writes for you reads like one written by hand.**
  Where the tool composes a recipe - the batch screen, and `tfg preset eject`
  - a count and a size are now written as bare numbers (`size: 1024`) rather
  than quoted (`size: "1024"`), and the entries of `targets` are indented
  under their key. Both are what every example in the documentation looks
  like, which matters because the header of an ejected recipe invites you to
  edit it: a target pasted in from the documentation used to land at a
  different indent and the file stopped parsing. A name made of digits stays
  text, so a file called `007` keeps its name. The files a recipe produces are
  unchanged to the byte. What does change is the `recipe_hash` recorded in the
  manifest of a run started from the batch screen, because that hash is taken
  from the text of the recipe.
- **The line before the second start says what was checked, not what was
  guessed.** When the window's first attempt gives no window and the program
  starts again with the software renderer shipped beside it (Windows), the
  line on standard error used to state that the graphics driver offers no
  OpenGL 2.1. That is the usual cause and the one measured, but the only
  thing the program has checked at that point is that the first attempt did
  not succeed. The line now says that, names the usual cause as usual rather
  than as fact, and then says what is being done about it.
- **Two names are compared with a corrected Unicode normaliser.** The
  library that decides whether two file names are one name spelled two ways,
  `golang.org/x/text`, moves from 0.41.0 to 0.42.0, and that release fixes how
  a few rare sequences compose - a combining mark after a Hangul syllable,
  and a mark that an earlier letter should have kept apart. A recipe naming
  such a pair is now refused as a collision, where an older build wrote two
  files that macOS would have stored as one. No generated byte moves: the
  normaliser only compares names and never rewrites the one written to disk.
  The window's `golang.org/x/image` (0.46.0, no code change) and
  `golang.org/x/sys` (0.48.0) move with it, and the third-party notices name
  the new numbers.
- **The window says where things begin and end.** Every field's name now
  stands above its box rather than beside it, in a lighter ink than the
  value under it, so a form reads as a column of named boxes. A section
  draws a line round its edge again. Preview, Choose, Duplicate and Add a
  batch stand on a surface of their own, brighter than a box to type in, so
  a button no longer looks like a field. A folded block of settings inside
  a section is titled at the rank of a subheading rather than a section, and
  the pointer lights only its words rather than the whole row. A field's
  explanation opens with an edge and a shadow, so it reads as something laid
  over the form rather than a patch of it.
- **Nine things the owner saw in the running window.** A field's
  explanation opens on the same raised surface as an open list, so it no
  longer lies flat on the section it covers. A list of formats keeps its
  tick in front of the picture and the word, the shape it had before the
  tick moved to the end of every row. A list opens downward whenever a few
  rows fit under its box, shorter and scrolling, and turns upward only for
  a box standing just over the bar at the foot. A menu no longer opens
  marked as holding the keyboard when the window comes to the front, which
  is what made the first menu on the first screen blue and every other one
  grey - the mark is drawn for the keyboard alone, as it always was meant to
  be. A box for a name, a template, a file name, a password or a list of
  sizes is the width of two number boxes rather than of the whole row, and
  only a path still takes the row. The tick in a checked box fills its
  square. The first start is sized for the first screen rather than the
  tallest one - see the entry on the window's height further down. Preview,
  Choose, Duplicate and Add a batch have a raised
  face rather than an outline round nothing. And the busy face - the frozen
  form, Cancel, the bar - waits a moment before it appears, so a preview
  that is over in a blink no longer flashes it and takes it back, and the
  run buttons stand where they stood once the work is done.

- **The window draws its own buttons, switches and choosers.** A button now
  has one filled face for the action that does the work and an outline for the
  ones beside it, lightens under the pointer, darkens when pressed, and shows a
  clear ring in the accent colour when the keyboard is on it - where the
  toolkit's own button blended that ring into the fill so it could not be seen
  on the filled one, and had no pressed look at all. Enter presses a button as
  well as the space bar. The three ways of stating a size are one segmented
  switch instead of three circles: one keyboard stop the arrow keys step
  through. A tick-box switch stands under its name in the column like every
  other field rather than carrying its own words, and a caption under a field
  now recedes to the same quiet grey as a hint rather than sitting a shade
  brighter.

- **The window lays every form out as a grid.** A field is one row now: its
  name in a column of names, its box beside it, and every box on a screen
  starting on the same edge. Until now the name stood over the box, so each
  field cost two rows, and the small button that opens a field's explanation
  was the tallest thing on the name's line - the name of a box floated 13 px
  above the box's middle. Names are regular weight, the one bold thing on a
  screen is the title of a section, and the count of bytes a size comes to
  stands right after the size box instead of at the far end of the line.

  Underneath it, every distance in the window is one of six steps and every
  number about the look lives in one file, so the gaps between things are the
  ones somebody chose. The settings a format declares stand one to a row -
  two of them no longer share a line - and the three ways of stating a size
  on the batch screen keep their switch above one box, in the column of
  controls.

- **The line under the buttons says what the run comes to, before anything
  is pressed.** How many files, how many bytes, what kinds and where, on one
  line, worked out from the form as it is typed - with no disk read and no
  planning. A range says "between" its two ends until Preview draws the
  sizes, a container sized by its contents says so, and a form that cannot
  be added up yet names only the destination. After Preview the line is exact
  and the destination carries the room left on its disk. A change of the
  form puts the summary back over whatever a press said, where until now the
  line named the destination until the first press and never again.

  The refusal about a run as a whole now scrolls inside the same room as the
  run's other messages, so the bar no longer grows when a run is refused, and
  choosing from a menu reaches the live check the way typing in a box does.

- **The tabs across the top stand on the same edge as the screen under them,
  and a screen has one name.** The strip is drawn by the tool now rather than
  by the toolkit: its words start where the title and every field name start,
  the chosen one carries a 2 px mark in the accent colour, and a word lights up
  under the pointer. The title of a work screen is the word on its tab -
  Single batch, Presets, Several batches - and under it a quiet sentence says
  what the screen is for, where until now each screen had one name on the tab
  and another over the form.

- **An open list is as tall as half the window, not eight rows.** The list a
  menu drops down stopped at eight rows in every window - 224 px at 800x600
  and at 1100x1300 alike - so a third of the twenty-four formats showed
  however tall the window was. It now covers up to half the window's height,
  in whole rows: ten rows in a window 600 px tall, eighteen in one 1025 px
  tall, and the rest under a scroll. It still opens upward when there is more
  room above the box than below it, and is still cut to the room on whichever
  side it lands.

- **The window is set in Inter.** The window was drawn in Noto Sans, the
  toolkit's own face. It is set in Inter 4.1 now, Regular and Bold, embedded
  in the window binary under the Open Font License - the licence notice and
  `tfg-gui`'s About screen name it beside the other bundled work. The window
  binary is about 800 kB larger for it. The command line binary carries no
  font and is unchanged.

- **The window opens as tall as the screen it opens on needs, and no taller
  than a 1080p screen.** A first start used to open at a height measured
  against the forms of an earlier version, and left a band of nothing under
  the form once the forms grew shorter. It now opens exactly tall enough for
  the first screen to show whole - today that is 851 px - and never taller
  than fits a 1080p screen with its taskbar. The taller screens scroll a
  little on arrival, which the batch screen does from the second batch on in
  any case. A window you have resized still comes back at the size you left
  it.

- **The files inside an archive are a table with one row of headings.** The
  table on the batch screen named every column again in every row, so two
  files read as six names. The names stand once over the first row now, and
  the Remove button is centred on the row it removes.

- **Every menu is one width.** The format menu was 152 px on two screens and
  140 px on the third, and in a table with two rows the first row's menu was
  wider than the second's - a menu measured after it had been drawn once came
  out wider than the same menu measured before. Every menu is now as wide as
  its values need and never narrower than the boxes beside it, the same on
  every screen.

- **A title too long for its room ends in an ellipsis instead of running past
  the panel.** No title in the window is that long today, and a check keeps
  it so under every format, so the ellipsis only ever appears in a window
  made narrower than a title needs.

- **The switch between the three ways of stating a size is drawn as one
  shape.** The chosen way was a sharp rectangle under a rounded border, with
  a hairline against its edge and the keyboard ring outside - three
  geometries at once. The fill is rounded and sits inside the border now, and
  a line stands only between two ways neither of which is chosen.

- **The words in an open list start where the word in the box does.** Every
  row kept a column for the tick in front of its words, whether or not
  anything in the list was ticked, so the words of a list with nothing chosen
  floated a column to the right of the box. The tick stands at the end of the
  row now, and the picture of a file kind stays in front where it was.

### Added

- **Every preset now says what each of its files is for.** A run from a
  preset writes `manifest.instructions.md` beside `manifest.json`: the
  question the preset answers, how to read accept, reject, sanitize and
  unspecified, and then every file - its name, format and size, what your
  system is expected to do with it and one or two sentences on why it is in
  the set. Many files of one kind, such as the fifty of a mass upload, are
  one entry. The file is named after the manifest, so `run2.json` gets
  `run2.instructions.md`, and it is written only when some file has a
  purpose - a plain `tfg generate --format png` writes none. `generate`
  prints `instructions:` under `manifest:`, `verify` does not count the file
  as extra, and `cleanup --with-manifest` removes it with the manifest - only
  when it is named after that manifest, so an edited or renamed manifest
  never takes instructions that may belong to another run. A
  run into a directory that already holds instructions of that name is
  refused before anything is written. If the file cannot be written, the run
  says so and does not fail over it, because the manifest was saved and
  holds the same facts.

- **A `purpose` for every target of a recipe.** One or two sentences on what
  the files are and why they are in the set. They reach `files[].purpose` in
  the manifest and the instructions beside it, and change no byte of any
  file. The batch screen has a `Purpose` box among the manifest notes of each
  batch, and the window offers `Open instructions` beside `Open manifest`
  after a run that wrote them.

- **`tfg preset eject <id> -o my.yaml` writes the recipe to a file itself.**
  The help used to say `> my.yaml`, and Windows PowerShell 5.1 saves that as
  UTF-16, which `tfg` then refused to read. Piping through
  `Out-File -Encoding utf8` was no way round it: PowerShell 5.1 first reads
  the output in the console's code page, which changes letters outside ASCII,
  so a name in Polish or Korean arrived different or not at all. `-o` writes
  byte for byte what would have been printed, in every shell. A file already
  at that name is refused and left as it is, because it may be a recipe you
  edited. `> my.yaml` still works in cmd, bash and PowerShell 7.

- **A preset for unusual file names: `filename-handling`.** It answers "will
  my system store, show and give back a file name it did not expect?" with
  fifty names in seven groups: scripts from Polish to Korean, names that look
  like other names, leading spaces and dots, shell and SQL metacharacters,
  names that mean something to a web server or a desktop, names read as
  values, and names at the length limits. Every one is written byte for byte
  on Windows, Linux and macOS - measured on NTFS, ext4 and APFS. On another
  file system a name may be refused, and the run then ends with code 8 and
  names it. The files are `txt` unless `--format` says otherwise, and the
  names about length count the format's extension in. Four names are
  expected to be accepted, the rest are left to your system's policy with a
  reason.

- **Every format has its full name.** `tfg formats` has a `NAME` column
  (`jxl` is JPEG XL, `png` Portable Network Graphics), `tfg formats jxl`
  gives it on a `name` line, and `tfg formats --json` carries it under the new
  key `name`. No key already there changes, and no generated file changes.
  The formats table on the website has the same column. Names are proper
  names and stay in English on every page.

- **The window says where the manifest went, and opens it.** A finished run
  used to say `3 files written.` and nothing else, while the same run from the
  command line printed the path of the manifest beside the count. The line now
  names the file - `3 files written. Manifest: manifest.json` - and a second
  button, `Open manifest`, stands beside `Open folder` for as long as there is
  a record to open. The manifest is what carries the expected outcome of every
  file, its hash and the seed it was made from, so it is the part of a run a
  test suite reads. Neither button appears after a preview, because a preview
  writes nothing.

- **The About screen says what to do with the program, in three steps.** It
  opened with one sentence about what this tool is and ran straight into the
  licence notice. A short section above the licence now says how to get from
  an empty window to files and a manifest a test can read.

- **The switch that chooses how a batch states its size has a name.** On
  `Several batches` the row of `One size | A range | Around a limit` stood
  between two fields with nothing over it, so what it was about had to be
  guessed from its neighbours. It reads `How the size is given` now, with the
  same explanation button every other setting has - and that explanation says
  what each of the three does, including `Around a limit`, which makes three
  files: one byte under the limit, one on it, one over.

- **The palette is something you can open.** `tfg --catalogue`, the hidden
  screen that shows every control the window is built from, now ends with the
  palette itself: every colour, what it is for, the value it holds and the
  measurement that decides whether it is doing its job - the contrast ratio
  for anything read, the distance in lightness for a surface. The light
  palette is shown beside it and labelled: it is worked out and held to the
  same thresholds, and the window does not use it, because this program has
  one look.

- **Two more formats, both for configuration: `yaml` and `toml`.** A config
  file at an exact size is what a size-limited upload is for a picture, and
  neither format had a way to ask for one. Run `tfg formats` for all twenty
  six, or `tfg formats yaml` for what one takes.

  Both write records: a `records` block of entries carrying an id, a name, an
  email, an amount, a flag, a list of tags, a nested address and a note. YAML
  comes out in block style rather than flow style, so it reads like a YAML
  file rather than like JSON with a different extension. TOML comes out as an
  array of `[[records]]` tables.

  **The smallest yaml is 241 B and the smallest toml is 212 B**, each one
  whole record. An empty file is legal in both - and it stays something you
  ask for by shape rather than by byte count, the same answer `json` gives
  about an empty array.

  **The label rides in a comment**, which is new: these are the first record
  formats whose label sits inside the file without touching the data being
  tested. `csv` and `json` label from the outside because an extra field
  changes the very structure under test, and a comment is not data. Ask for a
  file at exactly the minimum and there is no room for it beside a whole
  record, so it is left out and the run says so.

  **TOML takes no `encoding` or `bom` setting and says why rather than
  calling it an unknown option.** TOML is UTF-8 by its own specification, and
  both readers tested refuse a TOML file that opens with a byte order mark.

- **Three more presets: `upload-validation`, `text-encoding` and
  `tabular-import`.** Run `tfg preset list` for all five, or
  `tfg preset show <id>` for what one takes and what it would produce before
  it writes anything.

  **`upload-validation`** answers "does my upload form take what it should and
  turn the rest away?" - 71 files in eight groups at its defaults, 115 MB. A
  file a byte under your limit, one at it, one a byte over and one twice it. A
  real file of every type you allow, which is the positive control. A file for
  every extension you deny, an SVG and an HTML among them, because both are
  routinely taken for a picture and for plain text. A PDF named `.jpg`. A file
  with no extension, one named `PHOTO.JPG` and one named `invoice.jpg.exe`. A
  name 204 characters long, a name outside ASCII, and a name with spaces and
  brackets that is perfectly legal. And fifty files at once.

  `--limit` is the size your form declares, and the run says out loud when you
  did not give one, because a set built around our placeholder says nothing
  about your form. `--allow` and `--deny` are lists with commas. An extension
  in `--deny` that this build has no format for - `exe`, `sh` - still gets a
  file under that name, holding plain text, and the run says so: it tests a
  form reading the end of a name, not one reading what is inside.
  `--far-over 10x` asks for a file ten times the limit rather than twice it,
  `--far-over off` leaves it out, and `--bulk 0` leaves the mass upload out.
  Anything a setting empties is named in the output rather than quietly
  missing. What this set does **not** do is put a path in a file name:
  `../../etc/passwd` is not a name this tool will write, deliberately.

  **`text-encoding`** answers "does my reader know which encoding a file is
  in, or is it guessing?" - 20 files, 80 kB. TXT, MD and XML in UTF-8,
  UTF-16LE and UTF-16BE, each with and without a byte order mark, plus CSV and
  LOG with LF and with CRLF endings. UTF-8 expects `accept` with or without a
  mark. UTF-16 expects `unspecified`: whether your system handles it at all is
  your policy, and the manifest does not invent it. Two combinations are left
  out and said out loud, because XML in UTF-16 has to open with a mark. No
  format in this build carries an encoding and a line ending at once, so the
  two halves are separate files rather than one grid - the run says that too.
  `--sample` sets how big each file is, and refuses an odd number, because a
  file in UTF-16 always has an even number of bytes.

  **`tabular-import`** answers "does my table import survive what real tools
  export?" - 13 files, 2.9 MB. One CSV per dialect: comma, semicolon, pipe and
  tab, LF and CRLF, with and without a header row, and three quoting styles,
  one setting at a time against a base so a failure names its cause. A CSV
  with more columns than a spreadsheet will show, which expects `unspecified`
  with `count_limit`. A spreadsheet of `--rows` by `--columns`, written at
  exactly the size that many cells package to. And the same JSON records
  written indented, minified and one to a line.

- **A second preset: `empty-and-minimal`.** It answers "does a file that is
  valid and as small as the format allows get through?" and builds the
  smallest legal file of every format this build has, plus a file of nought
  bytes for every format that has a legal empty form. The whole set is 28
  files and 32 667 B, so it checks twenty-six paths through your reader for
  the price of thirty-two kilobytes. Run it with `tfg generate --preset
  empty-and-minimal`, or pick it on the Presets screen.

  The set comes in two groups, because two different answers are honest. Every
  file in `minimal` is valid, so it expects `accept` - those are the positive
  control, and if they are turned away the refusals in any other set mean
  nothing. Every file in `empty` is legal and nought bytes long, so it expects
  `unspecified` with the reason `size_zero`: whether an empty file should be
  kept or turned away is your policy, and the manifest does not invent it.

  `--formats` narrows the set, written as a list with commas - `--formats
  png,jpg,gif` for an image pipeline. It takes `all` on its own for every
  format. Two things to expect from a run: several lines about files too small
  to carry the label this tool writes into them, which is the tool saying so
  rather than going quiet, and, for a set built only from formats that cannot
  be empty, a line saying it has no empty files and naming the formats that
  can.

- **A recipe can build on a preset.** Two keys the recipe reader used to
  refuse as not built yet now work: `extends: preset:<id>` names the preset
  and `with:` fills its parameters, written the way the flags take them
  (`limit: 5mb`, `spread: 1B,1kb,1mb`, `format: png`). The preset's files
  come first and the recipe's own `targets` are added after them, so the
  file is the same run as `tfg preset eject` with the extra targets typed
  under it, byte for byte, and shorter. A target whose `id` the preset
  already uses is refused rather than replaced, `with` without `extends` is
  refused, and `extends` names a preset and nothing else yet - not another
  file. A recipe with `extends` and no `targets` of its own is legal, which
  is how a preset run is committed to a repository. The manifest records the
  preset under `run.preset` with the parameters left out listed as
  `defaulted`, as a `--preset` run does, and `run.recipe_hash` is the hash
  of the file as written. `tfg validate --json` carries the same `preset`
  block. On the desktop window, the batch screen has a section "Build on a
  preset": a switch, the preset, and its parameters drawn under it. A preset
  flag beside a recipe file (`tfg generate r.yaml --limit 5mb`) is refused
  with a sentence saying the value goes under `with`.
- **The batch screen's "Label in each file" switch starts on.** It started
  off, while the single batch screen and a recipe file with no `defaults`
  section both have the label on - so the same recipe run from that screen
  gave different bytes. All three now agree.
- **Every control shows where the keyboard is and answers the pointer.** Every
  place the keyboard can land - a box, a menu, a switch, a button, the
  segmented switch, a word on the tab strip - draws the same 2 px ring when a
  key put it there and not when a press did, and every control you can click
  lights up under the pointer. Buttons gain a pressed look. This closes the
  gap where some stops drew a focus mark too faint to see and one drew none at
  all.

- **The tabs can be worked from the keyboard.** Tab reaches each word on the
  strip, Enter or Space opens its screen and puts the keyboard on the first
  field with its mark showing, and the arrow keys move along the strip without
  opening anything. The toolkit's tabs answered the mouse only.

- **`tfg-gui --catalogue` opens a catalogue of every part of the window in
  every state it has.** A hidden screen for anybody changing the window's
  look: each button, box, menu, switch, list, tab and rank of text, at rest,
  under the pointer, holding the keyboard, refused, disabled and given a
  sentence too long for it - sixteen entries and ninety-three states, drawn
  at the widths a form gives them. `--catalog` is accepted too. Any other
  argument is ignored, as every argument was until now.

- **On Windows the window opens without a graphics driver.** The Windows
  archive of the window carries a software OpenGL renderer, Mesa llvmpipe
  26.2.0, in an `opengl` folder next to the program. When the first attempt
  at a window fails - typically a graphics driver with no OpenGL 2.1: a
  virtual machine without 3D acceleration, a remote desktop, a server - the
  window starts itself again with the renderer and opens, drawn in software:
  slower, and it says so on its About screen and on standard error. On a
  machine with a driver the renderer is not touched
  unless asked for: `tfg-gui --software-gl` loads it on any Windows machine,
  which is the way to see the window as such a machine sees it. If the folder
  is missing, the refusal says which file it looked for, and if a file is
  there but cannot be read, it says that instead. Measured on Windows Server
  2025 under VirtualBox without 3D acceleration, where the window refused
  until now. Both files are signed like the program, named in
  `THIRD-PARTY-NOTICES.md` with the sums they were reviewed at, and listed in
  the bill of materials. Nothing changes for Linux or macOS, where nothing of
  the kind is shipped - there the flag says so and changes nothing.

### Fixed

- **`tfg cleanup --with-manifest` says before it acts that the manifest goes
  too.** The list printed without `--yes` named only the files the manifest
  lists, and `--yes` then removed the manifest as well. It now ends with the
  manifest and the instructions beside it, or says why they would stay, and
  the run with `--yes` names them once they are gone. With `--json` both
  reports carry them in a new `record` list. `files`, `removed`, `kept` and
  `would_remove` still count only what the manifest lists.

- **A recipe saved as UTF-16 is refused with the reason and the way round
  it.** The refusal told you to save the file as UTF-8, when the usual way to
  get UTF-16 is not saving at all but `>` in Windows PowerShell 5.1. It now
  says the file is UTF-16, where that comes from, and to use
  `tfg preset eject <id> -o my.yaml` or `>` in PowerShell 7, cmd or bash.
  The exit code is still `3`, and such a file is still not read: by then
  PowerShell may already have changed its letters outside ASCII.

- **A report shows a character nobody can see in a file name as an escape.**
  `verify`, `cleanup`, the notes of a run, every error message and the
  refusals in the window printed such a character as it was, in a file name
  and in the name of a folder. A right to left override then made the terminal draw
  another name than the one on the disk, and a zero width space made two
  names look the same. Such a character is printed as an escape now, such as
  `\u202e` for a right to left override. A name without one is printed
  as before. The manifest and every `--json` report still carry the
  exact name.

- **A recipe the tool writes shows a character nobody can see as an escape.**
  `tfg preset eject` wrote a right to left override, a zero width space or a
  line separator into the recipe as it was, so the file read as something
  other than what it held, and a YAML 1.1 reader such as PyYAML refused it at
  the line separator. Such a value is written in double quotes now, with the
  character as an escape that every YAML reader turns back into the same
  character. Every other value is written as before. A run started in the
  window records a different recipe hash only when a value holds such a
  character.

- **A space from outside ASCII at the start or the end of a recipe value is
  kept.** A file name beginning with an ideographic space or a no break space
  lost it, and the file was written under a different name than the recipe
  asked for, with nothing said. A plain space or a tab at the ends of an
  unquoted value is still not part of it, as in any YAML file.

- **A file name from 238 to 255 bytes long is written.** Every system stores
  such a name, and none of them got one: each file is written under a longer
  temporary name first, and that one was over the limit. The same held for a
  manifest named that long and for `tfg recipe fmt -w` on a recipe file named
  that long.

- **The window uses far less memory, and rebuilding a screen or opening a
  list no longer adds to it.** Every quiet line on a screen - a subtitle, a
  caption, the count of bytes beside a size, the line a folded section keeps,
  the message under a field - parsed its own copy of the fonts, and parsed
  another each time the screen was rebuilt and the line said something new.
  The open list of formats did the same every time it opened, and more with
  every letter typed into its filter - ten openings kept about 160 MB. After
  visiting the four tabs the window held about 290 MB and it now holds about
  120 MB. Nothing on the screen looks different.

- **The `Several batches` screen no longer slows down the longer it is
  used.** Every batch added, removed or copied, every format chosen and every
  press of `Start from a preset` made each box on the screen report a change
  one more time, so the switch took 0.7 seconds at its first press and 6
  seconds at its twentieth. With a preset switched on, every key typed took
  about 0.4 seconds, because the smallest file of every format was worked out
  again for each one. Both are now done once, and the window uses less memory
  while you type.

- **The window gives memory back once it has been left alone.** After a
  spell of work it used to keep about 200 MB for as long as it stood idle.
  About a minute and a half after the last setting changed or the last press
  of Preview or Generate, the window now gives back what it no longer uses -
  215 MB down to 129 MB in one measurement. Scrolling does not count, and
  while Preview or Generate is running it waits. Nothing on the screen moves
  when it does. A minimised window gives back less, because the toolkit only
  lets go while it draws.

- **Changing a setting of a preset is about four times faster.** With
  `upload-validation`, changing one of its settings held the window for
  about 0.15 seconds, and so did every key typed on `Several batches` built
  on it. Both now take about 0.03 seconds. Switching the base preset on
  `Several batches` to `upload-validation` went from about 0.3 to 0.07
  seconds. The sets the presets build are byte for byte the same as before.

- **Typing on the `Presets` screen no longer lags.** With `upload-validation`
  chosen, every key typed into a box held the window for about 0.3 seconds,
  and about 0.07 seconds with `tabular-import`, because the preset was worked
  out twice for each key. Typing the seed or the output folder now takes no
  noticeable time, and changing a setting of the preset itself takes half as
  long as before. On the `Several batches` screen with a preset switched on,
  a key typed into a box now works the preset out once rather than twice.

- **Choosing a format, switching the base or choosing a base preset on
  `Several batches` works the form out once instead of twice.** Switching
  the base to `upload-validation` took half as long as before.

- **A preview or a run refused while it was being planned no longer leaves
  "Working out what this would cost..." standing over the refusal.**

- **A refusal about two settings that bound each other now says how far over
  you are.** Asking for a picture of 20000 by 2001 pixels was turned down with
  "together they come to 40 megapixels and the limit is 40" - the same number
  twice, because the counts were rounded to whole megapixels and the request
  is 40.02 of them. The limit had no unit after it either. Both counts are
  written out exactly when rounding would put them on one number ("together
  they come to 40 020 000 pixels and the limit is 40 000 000 pixels"), and the
  readable form is kept where it still tells you something ("400 megapixels
  and the limit is 40 megapixels"). The same sentence is used by every format
  with a rule of this kind: `avif`, `gif`, `jpg`, `jxl`, `png` and `xlsx`.

- **The whole head row of a section opens and closes it.** Until now only the
  small arrow after a section's title was the target, so a click on "Notes
  for the manifest" or on "Settings for png" did nothing and the section
  stayed shut. The row is one control now: the title, the arrow, the line a
  closed section shows about its contents, and the room to the right of them
  all open and close it, the row lights under the pointer, and it is one stop
  for the keyboard, where Space and Enter open and close it. The Duplicate and
  Remove buttons in a batch's head keep doing their own job. Section titles
  stay exactly where they were.

- **A window the graphics toolkit could not create is a refusal that says
  why, not a process with no window in it.** On a Windows machine whose
  graphics driver offers no OpenGL 2.1 - a virtual machine without 3D
  acceleration, measured on Windows Server 2025 under VirtualBox - the
  window binary opened nothing, said nothing, and stayed in the task list
  until the session ended. It now says what did not happen, quotes the
  driver's reason as the toolkit reported it, points at the command line
  (which needs no graphics driver), and exits 1 - on standard error and in
  a system dialog, because the window that would have carried the message
  is what failed.

- **The switch between the three ways of stating a size freezes with the
  rest of the form while a run is going.** It stayed live: during a run,
  choosing another way rebuilt the size boxes under a form drawn as frozen.
  A frozen switch also kept no sign of which way was chosen. Both are
  fixed, and the switch thaws with the form when the run ends.

- **The explanation beside a field opens on the first hover, and opens and
  closes from the keyboard.** Pointing at the information mark in a fresh
  window showed nothing until something else on the screen happened to
  repaint, and Space on the mark with the keyboard drew nothing at all. The
  window's controls now tell the canvas about each piece they change, and the
  sheet the explanation is drawn on says so when a box is put on it or taken
  off.

- **A refused preset no longer carries the note of the preset before it.** A
  limit of 512 B was refused with "no limit was given" under it - a note left
  over from the last expansion that worked.

- **A preview asks the disk how much room it has from the worker, not from
  the interface thread.** The rest of a preview moved off that thread on
  2026-08-26 and this one read stayed behind, so a directory on a slow share
  could still stop the window from drawing for as long as the share took.

- **Asking for damaged files and declaring they will be accepted is now refused
  on the command line too.** A damaged file is one a reader was measured to
  refuse, so `--expected accept` beside `--damage` asks for something nothing
  can deliver.

  A recipe saying the same thing has always been refused. The command line was
  not: it wrote the files and recorded in the manifest that a deliberately
  broken file should be accepted, which is the one place this tool must not say
  something untrue. `tfg generate --damage zero-head --expected accept` now
  ends with exit code `2` and writes nothing, and a recipe still ends with `3`
  and names the target the problem is in.

  Only `accept` is refused. `reject` is what damage already means, and
  `sanitize` and `unspecified` are both real questions to ask about a broken
  file - a system under test may be meant to repair it, or that may be the
  point of the test - so all three still work, as does `--expected accept` on
  files that are not damaged.

- **The documentation website lists every command the tool has.** `tfg damage`
  arrived in 0.3.0 and the page describing the commands still showed the other
  nine, because that list was written out by hand. The page now takes the list
  from the program itself, so a command added later cannot go missing from it,
  and the site has a section explaining how to produce a file that is broken on
  purpose.

- **The window spells a byte count the way the command line does.** The count
  under a size box said `10485760 B` while `tfg` said `10 485 760 B` about the
  same number - the window had a spelling of its own that the grouping of
  digits in 0.3.0 never reached. There is one spelling now.

## [0.3.0] - 2026-09-09

### Breaking

- **WAV files asking for 24 or 32 bit audio have slightly different bytes.** A
  steady tone repeats, so it is now worked out once for a single cycle and read
  back for the rest of the file instead of being calculated again for every
  sample.

  Reading it back is not quite identical to calculating it - the two answers
  differ far below the step between one sample value and the next. At the
  default 16 bit depth that difference never reaches the file, and 16 bit WAVs
  are byte for byte what they were. At 24 and 32 bits it does reach the file, in
  roughly one sample in twenty thousand.

  Nothing audible changes, and neither the size nor the structure of the file
  changes. If you record hashes of 24 or 32 bit WAVs, they will not match.

  This is what makes producing a WAV cheaper. Measured on a 256 MB file, runs
  interleaved: **2.0 times less processor time and 1.7 times less wall clock.**
  `silence`, `noise` and `sweep` are untouched - a sweep never repeats, so there
  is nothing to read back.

- **ZIP, TAR.GZ and WAV files have different bytes.** The padding these three
  formats write is now drawn from the random generator eight bytes at a time
  instead of one byte at a time. For a ZIP or a TAR.GZ that padding is almost
  the whole file, so almost every byte changes.

  Nothing a reader can see is different. The size is the same to the byte, the
  structure is the same, the same tools open the same files. What changes is the
  content of the padding, so a hash you recorded from an earlier version will
  not match one you generate now.

  This is what makes large archives faster to produce. Measured on 64 MB files,
  runs interleaved: ZIP 2.8 times faster, TAR.GZ 2.7 to 3.3 times faster.

  WAV is on this list for consistency rather than for speed. Its padding is at
  most a few bytes per file, so only those bytes differ and the time to produce
  one is unchanged.

  Every other format keeps exactly the bytes it had. Twelve of them share the
  same new code and were checked against their recorded hashes and across every
  format at five sizes and two seeds.

- **A generated `.csv` quotes only the fields that need it, so its bytes are
  different.** Sizes are unchanged. Every size that worked before still works,
  every reader that took these files still takes them, and the file is still
  RFC 4180.

  The description column used to be quoted on every row. It is quoted now only
  when it carries the separator, which is the one thing that makes a quote
  necessary. The description is three to seven words and drops a separator
  every third one, so a short one carries none - measured on a 4 kB table,
  **9 of its 44 rows** lost their quotes.

  This arrives as a new setting, `quote_style`, which takes `minimal`, `all` or
  `none`:

  - `minimal` is the new default and is what a spreadsheet writes.
  - `all` wraps every field on every row, the header included.
  - `none` wraps nothing. It also stops the description carrying the separator,
    because an unquoted field cannot hold one without ending early - so this
    value changes what the file says and not only how it is punctuated.

  **The smallest `.csv` is 115 B rather than 117**, because the shortest row
  has an empty description and an empty field needs no quotes. With
  `quote_style=all` the smallest is 139 B. `tfg formats` prints the current
  numbers.

  **A suite pinning `.csv` hashes will go red once and then stay green.** There
  is no switch back to the old bytes: they were not any of the three styles RFC
  4180 describes, and carrying a fourth name for them forever costs more than
  the one red run.

- **Six formats have different bytes, because the tool is built with Go 1.27
  now.** Sizes are unchanged. Every size that worked before still works, every
  reader that took these files still takes them, and the same sizes are
  reachable. What changed is the compressed data inside them.

  Affected: `targz`, `png`, `docx`, `xlsx`, `pptx`, `ico` when it holds a png,
  and `zip` when you ask for compression. `zip` left alone is untouched,
  because its default stores rather than compresses. The other seventeen
  formats are byte for byte what they were.

  Go 1.27 changed `compress/flate`, which is what all of those run through.
  Below the default compression level the change is only how a stream is
  closed, and above it the compressor itself behaves differently.

  Two minimums moved with it. The smallest `png` is **74 B** rather than 73,
  and sizes 75 to 82 and 85 are the ones it cannot produce. The smallest
  `targz` is **1049 B** rather than 1052, the next size up is 1051, and 1050 is
  the one it cannot produce. `tfg formats` prints the current numbers.

  **A suite pinning hashes for those formats will go red once and then stay
  green.** There is no switch back: staying on the old compiler was not a
  choice this tool can offer, since the compiler comes from whoever builds it.

- **`.tar.gz` could not be produced at all under Go 1.27 until this release.**
  Every size was refused with an error saying the generator produced three
  bytes fewer than planned. The size of a `.tar.gz` is worked out rather than
  measured - compressing twice to learn a length would make a preview cost what
  the run costs - and that arithmetic carried a number that turned out to
  describe one release of Go.

  It measures that number now, at first use, and checks its own answer before
  trusting it. A later Go release can move these bytes again, but it can no
  longer stop the format from being written.

- **A generated `.tar.gz` has different bytes, because a lot of them could
  not be opened by a Go program.** Sizes are unchanged, every size that
  worked before still works, and every reader that took these files still
  takes them. What moved is where the padding sits inside the header.

  The padding used to ride in the gzip header comment. Go's own
  `compress/gzip` reads that field into a fixed buffer and refuses a comment
  of 512 bytes or more, so **4134 of the 11 260 reachable sizes produced an
  archive no Go program could open** - and the message it gives,
  `gzip: invalid header`, reads like a corrupt file rather than like a field
  the reader will not take. 7-Zip, GNU tar, bsdtar, Python and node all took
  those files without a word, which is why it was not noticed sooner.

  The padding now rides in the gzip extra field, which Go reads to the end
  of. After the change: 11 260 sizes reachable, none unreachable, none
  unreadable.

  **There is no way back to the old bytes**, and that is the difference
  between this and the other two entries here. The old bytes are the ones a
  Go program cannot read, so keeping a switch for them would be keeping a
  switch for the fault. A suite pinning `.tar.gz` hashes will go red once
  and then stay green.

- **A generated log now advances through time, so its bytes are different.**
  Every entry used to carry the same instant. Ten thousand requests all landing
  at one moment is not a log anybody can test a time window, a rate alert or a
  rotation against, and it was obvious the moment you looked at a file.

  Entries are now one second apart by default, and `rate` sets how many arrive
  a second. The bytes of every log change, so a suite pinning their hashes will
  go red.

  **The way back is `--set timestamps=fixed`**, or `timestamps: fixed` on a
  target in a recipe. That holds the clock still and writes the same bytes this
  tool wrote before, to the byte - there is a pinned hash proving it.

- **A generated GIF now moves, so its bytes are different.** A GIF is the one
  picture format here that can hold more than one frame, and a still one told
  you nothing about how the system under test treats an animation - whether it
  keeps it, flattens it to the first frame, or re-encodes it. Every GIF now
  carries a marker that travels across the picture in three frames, and the
  manifest says `animated` and `frame_count` for each file.

  Two things change with it. The smallest GIF this tool will write goes from
  41 B to 114 B, because the number a format announces as its minimum has to be
  a number a plain run accepts, and a plain run animates. And the bytes of every
  GIF change, so a suite pinning their hashes will go red.

  **The way back is `--set frames=1`**, or `frames: 1` on a target in a recipe.
  That takes the plain encoder and writes the same bytes this tool wrote before,
  to the byte - there is a pinned hash proving it.

- **A setting value is spelled the way the format declares it.** `--set
  page_size=A4` and `--set directory_entries=TRUE` used to be accepted and now
  refuse with exit 4, naming the setting and the value. Write `a4` and `true`.

  Nothing else changes: the bytes of every file are what they were, and a
  recipe writing `header: true` is unaffected, because a YAML boolean arrives
  as `true` either way. Only a value quoted into another case is refused.

  It is a breaking change for a fourth of a reason and a fix for the rest. A
  value the declaration did not contain used to pass the check and land on the
  format, which then did one of four things with it: refuse in its own words,
  understand it anyway, **quietly ignore it and produce the default file**, or
  read it as something else entirely. `--set entry_owner=USER` on a `targz`
  wrote an archive owned by nobody and reported success. Now nothing gets that
  far.

### Added

- **A new command says what this build can break: `tfg damage`.**

  ```
  tfg damage                  every damage, and what each one does to the bytes
  tfg damage zero-head        what one of them takes
  tfg damage --json           the same, for a script
  ```

  The window already drew the settings of a chosen damage. The command line named
  them and stopped there, so the only way to learn that `zero-head` takes `bytes`,
  and that `bytes` runs from 4 to 4096, was to type a wrong value and read the
  refusal.

  Each one is listed with the smallest file it can be given. That number follows
  the settings - for `zero-head` it is the number of bytes you asked it to zero - so
  the column is measured with the defaults and says so.

  Asking about a damage that does not exist ends with 2, the code that means the
  invocation was mistyped, and it is the same code `--damage` already gave for the
  same mistake. Asking about two at once is refused rather than answered about the
  first.

- **Files can be broken on purpose.** A target takes `damage`, and the files it
  produces are ones a reader refuses:

  ```yaml
  targets:
    - id: broken-uploads
      format: png
      size: 20kb
      count: 10
      damage: [zero-head]
  ```

  or from the command line, repeatable and applied in the order given:

  ```
  tfg generate --format png --size 20kb --damage zero-head:bytes=16
  ```

  Until now every file this tool wrote was well formed, so the third question
  an upload validator asks - "does it open" - was one nothing here could put to
  it.

  The file still comes out **exactly** the size you asked for. What changes is
  the content, and the manifest records what was done to it and says the file
  is expected to be rejected.

  There is one damage in this release, `zero-head`, which overwrites the
  opening bytes with zeros. It was chosen because all twenty four formats have
  something that refuses the result - measured, not assumed - and because it
  does not change the length. `tfg formats` is unchanged and no existing file
  moves a byte: a run that does not ask for damage goes down the path it always
  did.

  Two things it refuses rather than doing quietly. A file smaller than the
  damage is refused before anything is written, naming a size that would work.
  And a damage that would leave the bytes untouched stops the run, because a
  whole file described as broken is worse than no file at all.

- **HTML files can be a fragment instead of a whole page.** A new setting on
  `html`: `structure`, which takes `document` or `fragment`. It defaults to the
  whole page these files have always been, so a recipe that says nothing gets
  the same bytes it got before.

  A fragment is the same blocks without the skeleton - no doctype, no `html`
  element, no head and no body. It is what a content field, an email body or a
  partial render really holds, and it is what a system under test is handed when
  something else owns the page around it.

  Two things follow from carrying less. The smallest fragment is 8 B rather than
  118 B, because there is no skeleton to pay for. And the label, which a page
  carries twice - once in the title for the tab and once in a heading for the
  reader - rides in the heading alone, since a fragment has no head to put a
  title in. It is still visible.

- **XML documents can be written in UTF-16.** Two new settings on `xml`:
  `encoding`, which takes `utf-8`, `utf-16le` or `utf-16be`, and `bom`, which
  says whether the file opens with a byte order mark. Both default to what
  these documents have always been, so a recipe that says nothing gets the same
  bytes it got before.

  The declaration at the top of the file names the encoding the bytes are
  really in, so a reader is never told one thing and handed another.

  Two things are worth knowing before you use it. A UTF-16 file stores two
  bytes for every character, so it always has an even number of them and an odd
  size is refused - the refusal names the nearest size above and below that it
  can write. And the smallest XML file grows from 264 B to 532 B, because the
  declaration, the root element and one whole record all cost twice as much.

  `encoding=utf-16le` and `encoding=utf-16be` need `bom=true`. The XML
  specification requires a mark on a UTF-16 document, and asking for one
  without it is refused rather than written.

- **SVG drawings can be any size you ask for.** Two new settings on `svg`:
  `width` and `height`, both a whole number of pixels from 1 to 20000. They
  default to the 800 by 600 these drawings have always been, so a recipe that
  says nothing gets the same bytes it got before.

  ```
  tfg generate --format svg --size 20kb --set width=1920 --set height=1080
  ```

  There is no joint limit on the two, unlike the picture formats, because
  nothing is drawn into pixels here - the file only says how big it is. That
  makes a small file that claims to be enormous, which is the point: a 3 kB
  drawing declaring 20000 by 20000 asks whether whatever opens it has a limit
  on picture size and not only on file size. Pillow, for one, refuses to open
  the result.

  A drawing shorter than 57 pixels has no room for the label along its bottom
  edge. It is still produced and still named, and the run says which files
  those were.

- **Text and Markdown files can be written in UTF-16, with or without a byte
  order mark.** Two new settings on `txt` and `md`: `encoding`, which takes
  `utf-8`, `utf-16le` or `utf-16be`, and `bom`, which is `true` or `false`.
  Both default to what these formats have always produced, so a recipe that
  says nothing gets the same bytes it got before.

  ```
  tfg generate --format txt --size 4kb --set encoding=utf-16le --set bom=true
  ```

  **In UTF-16 an odd number of bytes is refused.** Every character takes two
  bytes, so only an even size can be a whole file, and asking for 4001 B gets
  an error naming 4000 B and 4002 B rather than a file that is one byte out.
  Three readers were measured on a UTF-16 file cut to an odd length: Python,
  Node and .NET all reject it when asked strictly, and all three repair it in
  silence otherwise, which is why this is an error and not a rounded size.

  The self describing label costs twice as much in UTF-16, so it needs a file
  of at least 66 B rather than 33 B to fit. Below that the file is still
  produced and the manifest says the label was left out.

  Single byte encodings such as Windows-1252 are deliberately not offered. The
  generated text is English, so a file written in one would be byte for byte
  the same file as UTF-8 - a setting that changes nothing.

- **JSON documents can be minified or indented.** A `formatting` setting on
  `json` taking `record-per-line`, `minified` or `indented`. It defaults to the
  one record per line this format has always written, so a recipe that says
  nothing gets the same bytes.

  ```
  tfg generate --format json --size 1mb --set formatting=minified
  ```

  Every reader accepts all three, which is the point: what changes is
  everything around the parser. A minified document of any size is one single
  line and ends without a newline, and an indented one holds roughly a third
  fewer records in the same number of bytes. The smallest document each layout
  can produce differs too, and asking for less names the layout it is about.

- **`csv` takes `columns`, so a table can be as narrow or as wide as the thing
  you are testing.** Two to 32768, and six by default - which is the six
  columns this tool has always written, so a `.csv` you already generate does
  not change by a byte.

  Fewer than six drops them from the middle: `id` stays first and
  `description` stays last, because that is the field stretched to reach the
  exact size you asked for. More than six adds `field_7`, `field_8` and so on
  in front of the description.

  **Above 16384 columns a spreadsheet quietly keeps the first 16384 and drops
  the rest.** Measured with LibreOffice Calc: 16384 comes back whole, 16385
  comes back with one column missing and no warning anywhere. The ceiling here
  is deliberately past that, so you can build the set either side of the line
  rather than only the last file that survives it.

  The smallest file moves with the setting, the way it already does for row
  endings and quoting - 36 B at two columns, 115 B at six, 5017 B at 256.
  `tfg formats csv` prints what a given table needs.

- **A `targz` manifest says what its entries claim about themselves.** Two new
  keys on the file entry, `entry_mode` and `entry_owner`, written every run
  rather than only when you ask for them, so a harness never has to read a
  missing key as "nobody owns this". The manifest schema version is unchanged.

- **A CSV can be written in the dialect you were handed.** `--set
  delimiter=semicolon`, `--set line_ending=crlf` and `--set header=false` on a
  `csv`, separately or together. Separators are named rather than typed, so
  `tab` and `pipe` need no escaping: the four are `comma`, `semicolon`, `tab`
  and `pipe`.

  These are the three ways a real CSV differs before its contents do. A
  European spreadsheet exports with semicolons, anything written on Windows
  ends its rows with CRLF, and a table dumped straight out of a database has no
  header. All three are CSV and all three break a reader that assumed the other
  thing.

  The description column keeps carrying the separator, so a semicolon file
  still exercises quoted fields rather than quietly testing less than a comma
  one does.

  Two things worth knowing. The smallest file changes with the dialect, because
  a CRLF row is a byte longer and a header is a whole line - the tool tells you
  the floor for the settings you gave it. And the manifest records the
  separator as the character that is in the file, where the recipe names it as
  a word.

  The defaults are `comma`, `lf` and a header, which is what this tool has
  always written, so **no existing file changes by a byte**.

- **A log can be made quiet, or full of errors.** `--set level_mix=errors` on
  a `log`, with `realistic`, `quiet`, `errors` and `debug` to choose from. It
  decides which severities appear, the way `status_mix` already decides which
  response codes do.

  Only the `plain` and `json-lines` entry formats carry a severity at all. Ask
  for a mix beside one of the other four and the tool says so and stops,
  naming both settings, rather than accepting a setting that would do nothing.

  One thing worth knowing before you pick `quiet`: it draws only `INFO`, which
  is a shorter word than `ERROR`, so the smallest log it can write is one byte
  smaller than the other mixes. The tool tells you the floor for the settings
  you gave it.

  The default is `realistic`, the mix these logs have always had, so **no
  existing file changes by a byte**.

- **An archive can compress what it holds.** `--set compression=best` on a
  `zip` or a `targz`, with `none`, `fast`, `default` and `best` to choose from.

  The archive still comes out **exactly the size you asked for**. What changes
  is how much of it is your files and how much is padding: at `best` a
  megabyte archive holding four 32 KB text files carries the same four files
  deflated, and the padding entry grows to make up the difference. A reader
  sees real deflated entries, which is what a tool under test has to cope with.

  The default is `none`, which is what archives from this tool have always
  been, so **no existing file changes by a byte**.

  Two combinations are refused rather than half-supported, and the message
  says which two settings to choose between. Compression with a size taken
  **from the contents**: the archive's length would then be whatever the
  contents compress to, which is only knowable by compressing them, and that
  would make a preview cost as much as the run. Compression with a
  **password**: a locked entry has to state its length before its data is
  written, so a compressed one would have to be held in memory whole.

  Compressing costs time at write, not at preview. A 10 MB archive takes about
  25 ms at `fast` and 140 ms at `default`, against 8 ms stored, and a `.tar.gz`
  pays that twice because gzip compresses the whole stream and the size has to
  be measured before it can be hit.

- **An archive can hold its files in directories.** `--set depth=3` puts every
  file three levels down, and `--set directory_entries=true` also makes the
  archive list the directories themselves. Both work on `zip` and on `targz`.

  Two settings rather than one, because they are two questions. Depth is about
  the paths inside. Directory entries are about whether the archive names the
  directories at all - and extractors differ there: some create a directory
  when they meet a path that needs one, and some create only what the archive
  names. An archive is the one format where you can test both.

  The default is flat, which is what archives from this tool have always been,
  so **no existing file changes by a byte**. Asking for `directory_entries`
  without a depth is refused rather than quietly ignored: a flat archive has no
  directories to name, and the message says so and names both settings.

  Depth goes up to 50. The limit is measured rather than picked: a `.tar.gz`
  writes USTAR headers, which carry a path in a 155 byte prefix and a 100 byte
  name split on a slash, and past a certain length no split works. Directories
  cost 512 bytes each in a `.tar.gz` and about 76 plus the path in a `.zip`.
  The size you order is still the size you get, to the byte.

  The padding entry stays at the top of the archive rather than moving into the
  directories, so you can always tell it apart from the files you asked for.

- **A zip can be locked with ZipCrypto, the old scheme.** `--set encryption=zipcrypto`.

  It is here for what it does to a reader rather than for what it protects. Measured: .NET's own `ZipFile` opens one of these, reports the entry at its true length, hands back a stream and fills it with the ENCRYPTED bytes - and never says the entry was encrypted at all. An application built on that library processes noise and calls it data. AES fails loudly in the same library, which is the safer defect and the less interesting one.

  So this is the fixture for finding out whether something in a pipeline waves an encrypted archive through.

  **It is not protection and it is not offered as any.** ZipCrypto has been broken for decades. Use `aes-256` when the point is that the contents are hard to read.

- **A zip can be locked with a password.**

      tfg generate --format zip --size 30kb --set entries=3 \
        --set password=Secret123 --set encryption=aes-256

  writes an archive of exactly 30720 B that 7-Zip opens with that password
  and refuses without it. The methods are `aes-128`, `aes-192` and
  `aes-256`.

  **The password goes into the manifest in plain text.** A locked fixture
  nobody can open is worth nothing, so the manifest records it exactly as
  you typed it - that is the point rather than a leak. Do not use a password
  you use anywhere else.

  Both settings are needed together. A password with `encryption=none`, or
  an encryption with no password, is refused rather than guessed at, and the
  refusal names both of them.

  **Limits worth knowing before you build a fixture.** Some readers cannot
  open AES archives at all - .NET's own `ZipFile` lists the entries and then
  fails on reading one. Nothing in this build writes the older ZipCrypto
  scheme yet, so an archive meant for a reader that only speaks that is not
  something this can make. And `tar.gz` cannot be locked at all - neither
  tar nor gzip has any encryption in it, and asking for one there is refused
  with that reason rather than ignored.

- **A tar.gz can say what permissions its files have and who owns them.**
  `--set entry_mode=755` and `--set entry_owner=root`. The modes are the
  ones chmod takes, from `000` through `777`, and the owners are `unset`
  (the default, and what this tool has always written), `root` and `user`.

  The useful cases are the ones nobody makes by accident: `000` is a file
  nothing can read after unpacking, `777` is one a scanner should have
  something to say about, and an archive claiming root owns everything is
  what a careless extractor turns into a privilege problem.

  It changes no bytes unless you ask for it, and the size of the archive is
  the same either way.

- **A log can now be six shapes rather than one, and seven settings shape it.**
  `tfg generate --format log --set entry_format=nginx` writes an nginx access
  log. The others are `apache-combined` (the default, and what this format has
  always written), `apache-common`, `syslog`, `plain` and `json-lines`.

  Every template was taken from a real file rather than from a specification
  remembered: a real nginx and a real Apache, and rsyslog on a real machine. Two
  of them would have been wrong otherwise. An nginx line carries one more
  quoted field than "combined" does, and Apache's own default is `common`, with
  no referrer and no agent at all.

  The rest of the settings: `timestamps` and `rate` for the clock, `methods` for
  which verbs appear, `status_mix` for which response codes, `ip_version` to put
  IPv6 addresses in front of a reader that may not expect them, and
  `line_ending` for a log written by a Windows service.

  **A setting that could not do anything is refused rather than ignored.**
  Asking for `methods` beside `entry_format=syslog` is an error naming both,
  because a syslog line carries no request - and a setting that silently does
  nothing is worse than one that is not offered.

  Every shape still hits the size to the byte, and every line is still a whole
  entry. `tfg formats log` lists all of it.

- **JPEG XL, the twenty fourth format.** One frame, 8 bit, RGB.
  `tfg generate --format jxl --size 300kb` writes a JPEG XL picture in the
  container the format defines for it. `width`, `height` and `quality` can be
  set, and the picture goes up to 40 megapixels, so Full HD and 4K are both in
  reach. Left alone, the picture is the largest of a fixed set that fits the
  size asked for, up to 640x480 - the same as JPG and AVIF, so the picture
  formats answer the same request with the same sized picture.

  **Every size from its minimum of 147 B upwards is reachable, with no gaps.**
  The padding travels in a `free` box, which is the box the container sets aside
  for space that means nothing, and it takes any length at all.

  The second format here whose pixels are coded by somebody else's encoder. It
  is pinned, so raising it is a breaking change like any other, and it is pure
  Go: no C compiler, no shared library and no socket. The files were read back
  by two independent decoders, one of them libjxl, and both refuse a file that
  has been truncated or corrupted.

- **AVIF, the twenty third format.** One frame, 8 bit, 4:2:0.
  `tfg generate --format avif --size 300kb` writes an AV1 picture in an ISO base
  media container. `width`, `height` and `quality` can be set, and the picture
  goes up to 40 megapixels, so Full HD and 4K are both in reach. Left alone, the
  picture is the largest of a fixed set that fits the size asked for, up to
  640x480 - the same as JPG.

  **Every size from its minimum of 311 B upwards is reachable, with no gaps.**
  The padding travels in a `free` box, which is the box the format sets aside
  for space that means nothing, and it takes any length at all.

  This is the first format here whose pixels are coded by somebody else's
  encoder rather than by code in this repository. AV1 is too large to write by
  hand for one format - the coefficient tables alone in the nearest
  implementation are fourteen times the size of this project's whole WebP
  encoder. The encoder is pinned, so raising it is a breaking change like any
  other, and it is pure Go: no C compiler, no shared library and no socket.

- **WEBP, the twenty second format.** Lossless, one frame, no alpha.
  `tfg generate --format webp --size 300kb` writes a picture worth 300 kB rather
  than a thumbnail followed by filler, because the encoder measures out three
  bytes a pixel and the size is therefore arithmetic - the same shape as BMP and
  TIFF. `width` and `height` can be set, and naming one lets the other be worked
  out from the size. The smallest WEBP this produces is 148 B.

  **Every size from that minimum upwards is reachable, with no gaps.** No other
  format here manages that. A WebP is made of RIFF chunks and a chunk always
  costs an even number of bytes, so the padding is in two parts: a private chunk
  for the bulk, and up to seven bytes after it for the rest.

  There is no lossy variant and no `quality`. Lossy WebP is VP8, which is a
  different codec rather than a setting, and `tfg formats webp` says what this
  build writes rather than implying more.

- **`frames` on GIF**, from 1 to 60, default 3. How many frames the animation
  has. Set it to 1 for a still picture.

- **TIFF, the twenty first format.** Uncompressed, RGB, one page, little-endian.
  `tfg generate --format tiff --size 300kb` writes a picture worth 300 kB rather
  than a thumbnail followed by filler, because TIFF stores its pixels
  uncompressed and the size is arithmetic - the same shape as BMP. `width` and
  `height` can be set, and naming one lets the other be worked out from the
  size. The smallest TIFF this produces is 183 B.

### Security

- **On Windows, the desktop window loads the library it uses for dark menus from
  the system directory rather than by name.** Asking for `uxtheme.dll` by name
  goes through the standard Windows search order, and the directory the program
  was started from comes before the system one in that order - so a file of that
  name left beside a downloaded `tfg-gui.exe` would have been loaded into the
  program and run.

  Nothing about the window changes. The menu is still dark, which was checked by
  asking Windows on a real machine rather than by reading the code.

- **The password of a locked archive is no longer repeated in the recorded
  command line.** It appeared twice in the manifest: under the file's own
  `properties`, where it is written on purpose because a locked fixture nobody
  can open checks nothing, and again inside `run.command`, which records the
  whole command line as typed.

  The second one was a side effect. `run.command` is the line people copy - into
  a bug report, into a README, into a commit beside a set of fixtures - and it
  reads like metadata rather than like fixture data, so it was not treated with
  the same care. It now reads `--set password=***`. The deliberate copy is
  untouched, so nothing that opens these archives changes.

  **If you compare `run.command` between runs, that string is different now.**

  A manifest that carries a password is also written `0600` rather than `0644`,
  so it is readable by its owner rather than by every account on the machine.
  Every other manifest, and every generated file, keeps the mode it had - this
  tool exists to produce files somebody else's CI will read. Windows has no
  permission bits, so nothing changes there.

- **Building the program yourself now needs the build tag, and says so if you
  leave it out.** The AVIF encoder has an assembly path that reads past the end
  of a buffer and takes the process down on some picture sizes. Every workflow
  here has passed the tag that turns it off since the encoder arrived - and
  none of the three ways `README.md` offered for building it yourself did, so
  `go install`, a distribution package and a build from a checkout all got the
  path this project describes as reading outside its buffer.

  A build without the tag now stops at the compiler with a message naming it,
  rather than producing a binary that works until it meets the wrong picture
  size. Install with:

  ```
  go install -tags noasm github.com/donislawdev/TestingFilesGenerator/cmd/tfg@latest
  ```

  The files the program produces are the same either way, so nothing you have
  generated changes.

- **A recipe that nests lists deeply is refused before it is read, whichever way
  it is written.** The check that already refused deeply nested brackets counted
  only brackets, and the same nesting written as `- - - - x` costs two bytes a
  level and carries none.

  Measured against the previous build. A 500 kB recipe of nothing but dashes ran
  for 88 seconds and ended in `fatal error: out of memory` with a page of Go
  internals on standard error, leaving with the exit code a mistyped flag gets.
  At 1 MB - the largest recipe the size limit allows - it ran for 70 seconds and
  said nothing at all. The same file is now refused in under a second, with a
  message naming the depth and the limit.

  The limit counts how deeply lists and mappings nest, in either style, and it
  is 32. An ordinary recipe reaches one, and an archive declaring what it
  contains reaches two.

- **A file is never written under a name something else already holds.** Every
  file this tool writes goes to a temporary name first and is renamed into
  place. Three of those temporary names were created in a way that follows a
  link, so a link left at one of them by somebody else sent the bytes wherever
  it pointed - outside the directory you gave - and the run still reported
  success.

  Reproduced against the previous build. A link at the manifest's temporary name
  put the manifest onto a file outside the output directory and exited 0, after
  which `verify` called that run a match and `cleanup` reported it removed. The
  same shape made `recipe fmt -w` write your recipe onto somebody else's file
  and leave your recipe itself as a link. On Windows none of this needs a
  privilege, because a hard link is enough.

  Every one of those names is now claimed rather than created, and a name
  something else holds is a refusal that says which name and what to do.
  Pointing `--out` at a directory reached through a link keeps working, which is
  the setup this was measured against.

  **What changes for an ordinary run: nothing.** The one case you can meet
  without somebody working against you is a leftover `.tfg-writing` file from a
  run that was killed part way through. That used to be written over in silence.
  It is now a refusal naming the file, so remove it and run again.

### Changed

- **Two commands now refuse a name they cannot answer about, instead of
  quietly answering about a different one.**

  ```
  tfg formats png svg          described png and said nothing about svg, ending with 0
  tfg preset list some-name    printed the whole list and ignored the name, ending with 0
  ```

  Both now end with 2 and name the word they could not use. A script that
  asked about the wrong thing was getting a confident answer about something
  else, which is worse than being told no.

  `tfg preset list` takes no name at all, so anything after it was always a
  mistake - most likely somebody reaching for `tfg preset show`.
  The refusal says so.

  Nothing changes when you pass the right number of names, and no generated
  file moves a byte.

- **A spreadsheet can now be built wider than a spreadsheet can open.** The
  `columns` setting of `xlsx` used to stop at 64. It now reaches 32768, which is
  the ceiling `csv` already had.

  The number matters because of where a reader stops. Excel and LibreOffice
  Calc both hold 16384 columns. Measured with Calc: a sheet of 16384 columns
  opens whole, and a sheet of 16385 opens as 16384 - the last column is dropped
  and nothing is said about it. At a ceiling of 64 there was no way to build a
  file that asks a spreadsheet about its own limit, which is the kind of file
  this tool exists to produce.

  `rows` times `columns` still cannot pass 2 million cells, so a sheet 16385
  columns wide holds up to 122 rows. Nothing about a sheet of 64 columns or
  fewer changes, and the default is still one column.

- **Byte counts are grouped in threes.** A total used to print as
  `2516582400 B`. It now prints as `2 516 582 400 B`, in every message that
  names a number of bytes - `tfg formats`, the summary a run prints, what a
  preset says its budget is, and what `tfg validate` reports.

  Grouped with a space rather than a comma, because a comma is a thousands mark
  in some countries and a decimal point in others, and this tool is read in
  both.

  Machine output is untouched. `--json` and the manifest carry numbers rather
  than sentences, so nothing that parses those sees any of this. If you have a
  script reading a byte count out of the human output, it needs to take the
  spaces out.

- **Notes are reported once per thing they say, not once per file.** A run of
  25 000 one-byte text files used to print 25 001 `note:` lines, every one of
  them the same sentence about the label not fitting. It now prints one, with
  the count and the first three names:

  ```
  note: 25000 files: The label needs 32 B and the file is 1 B, so this file
  carries no label. Its name and the manifest still identify it. Named:
  files_0001.txt, files_0002.txt, files_0003.txt. 24997 files not named here.
  ```

  A note about a single file still leads with that file's name, unchanged.

  The reason this matters beyond tidiness: a run whose manifest will be too big
  for this build to read back warns you first, in a line that looked exactly
  like the 25 000 that followed it. That warning is the only thing standing
  between you and a directory that `verify` and `cleanup` can never read.

  **Nothing in the manifest changes.** Every entry still carries its own note,
  where a machine reads it and nothing scrolls.

- **Building from source now needs Go 1.27.0.** It used to say 1.26.5, and that
  sentence was true of compiling and false of the product. Go 1.27 changed
  `compress/flate`, so a copy built on 1.26 answers the same version number,
  writes that number into every manifest, and produces different bytes for PNG,
  DOCX and TAR.GZ than the release of that name. The compiler now refuses that
  build instead of producing one that quietly disagrees with everybody else's.

  If you are pinned to Go 1.26 you can no longer build from source. The
  downloadable binaries are unaffected, and so is `go install`.

  A manifest already records which Go produced it, under `tool.go`, so two runs
  that disagree can be told apart after the fact as well.

- **The `encryption` setting now says that a locked archive is a fixture rather
  than protection.** Nothing about the files changes - the sentence `tfg formats
  zip` prints, and the one the window shows beside the field, gained the two
  facts that were missing: the key is worked out from the run seed, so the same
  recipe gives the same archive on every machine, and the password is written
  into the manifest beside the file.

  Both are deliberate and both are what makes these archives useful for testing
  a reader. `aes-256` means something else everywhere else it is written, which
  is why it is now said out loud. `README.md` says it too.

- **Files are written over several threads, so a run of many files is several
  times faster.** They used to be written one after another.

  Nothing about what you get changes. The files are byte for byte identical,
  the manifest lists them in the same order, `verify` and `cleanup` behave
  exactly as before, and every refusal says what it said.

  Measured on an eight core machine, variants interleaved and their order
  reversed between repetitions. 240 `.png` files of 200 kB went from 2.03 to
  0.44 seconds, which is **4.6 times faster**. 80 `.zip` files of 2 MB, 2.9
  times. 240 `.docx` files of 200 kB, 2.0 times. Two thousand `.txt` files of
  4 kB, 1.4 times - with files that small the time goes into what a run does
  once rather than into writing them.

  A single file is unchanged whatever its size, and the measurement says so
  rather than the reasoning: at one 20 MB `.png` the two ranges overlap, so no
  difference is claimed. There is nothing to write beside a single file.

  The gain follows the number of cores you have and the kind of file. Work the
  processor does - drawing a picture, compressing an archive - scales best. A
  run held up by the disk gains less. A handful of files was already quick and
  is unaffected.

  **One thing changes if you stop a run part way.** Ctrl+C used to leave behind
  the files finished so far, which were always a consecutive run of them.
  Several threads means one file can be cut off while a later one is already
  finished, so what survives can have a gap in it. The manifest names exactly
  what is on the disk either way, which is what `verify` and `cleanup` work
  from, so neither is affected.

  The progress bar counts the whole run rather than one file at a time, so its
  file counter can move by more than one between redraws.

- **Producing `.png` and `.gif` files is about twice as cheap.** Working out
  what a file will contain used to draw the whole picture and compress it, only
  to throw the result away and do it again when the file was actually written.
  It now does that once.

  Measured on 300 files of 200 kB: `.png` takes **2.0 times less processor time
  and 1.8 times less wall clock**. For `.gif`, 1.8 and 1.6.

  **The files are byte for byte identical.** This changes only how the work is
  ordered, and it was checked that way - across sizes either side of every step
  in the picture ladder, for several seeds, with the label on and off.

  A preview (`--dry-run`) of a large run gets the bigger share of this, since
  previewing was almost entirely the work now removed.

  `.jpg` is unchanged and cannot get the same treatment: it writes its padding
  in front of the picture, so it has to know how large the picture is before it
  starts.

- **A recipe is parsed once instead of twice.** Reading a recipe checked it
  for a stray second document and then handed the whole file to the decoder,
  which parsed it again from scratch. The decoder now works from what was
  already parsed.

  Measured on the largest recipe the size limit allows, 900 kB and 20 000
  targets: `validate` went from 839 ms to 754 ms. An ordinary recipe of a few
  kilobytes was already instant. Where it shows is the batch screen, which
  re-reads the recipe on every keystroke.

  **Every refusal says exactly what it said before** - 48 malformed recipes
  through two commands, compared character for character including the exit
  code.

- **A password protected archive allocates once per entry instead of once per
  block written.** Producing a 128 MB locked `.zip` used to make the collector
  run 48 times. It runs 6. The files are identical and the wall clock barely
  moves, so this is headroom rather than a speed-up you will notice.

- **Nesting files deep inside an archive costs almost nothing to name.** The
  directory chain in front of every entry was rebuilt for each one, though it
  depends only on the depth. At the deepest setting with 10 000 entries that was
  82 ms of naming, and it is now close to nothing. Archives left flat, which is
  the default, never paid it either way.

- **`verify` and `cleanup` read the files over several threads, so checking a
  large run is several times faster.** Nothing about what they report changes -
  the same differences, in the same order, with the same exit codes.

  Measured on 6.1 GB in 96 files: `tfg verify` went from 4.28-4.30 seconds to
  0.54-0.56 seconds on an eight core machine. The gain follows the number of
  cores you have, up to the point where the disk becomes the limit. On a set of
  files too large to sit in memory, where every byte has to come off the disk,
  it is about 1.6 times faster rather than nine.

  Small runs are unaffected either way. A handful of files was already
  instant and still is.

- **Starting a run of many files no longer spends most of its time deciding
  whether it may start.** Before writing anything, `tfg` checks that it is not
  about to write over something of yours. That check asked the filesystem two
  questions for every file it planned. It reads the folder once instead.

  Measured on a run of 100 000 files: `--dry-run` went from 15.7-19.7 seconds to
  0.49-0.56 seconds. The check was 97% of it.

- **A name held by a shortcut that points at nothing now counts as taken.** The
  check followed the shortcut, found nothing at the other end, and replaced it
  without a word. It asks what the folder holds now, so anything already sitting
  under a name your run wants is refused, whatever it points at.

### Fixed

- **A size range no longer fails on sizes the format cannot write.** Some
  formats cannot produce every byte count. A file written in UTF-16 always has
  an even number of bytes, so half of any range was unreachable, and a picture
  cannot use the handful of byte counts just above its encoded size, because the
  smallest padding it can add costs more than that.

  Until now a size drawn onto one of those was refused, and the whole run
  stopped. Whether that happened depended on the seed and the number of files,
  so the same recipe worked one day and not the next.

  A range asks for some size between two ends rather than for a number, so a
  drawn size the format cannot write is now moved to the nearest one it can,
  inside the range that was asked for. Files that moved carry a `size_moved`
  note in the manifest, and the run says so once.

  Two things are deliberately unchanged. A range that starts below what the
  format can produce at all is still refused, naming the smallest size it can
  write, because that is a recipe worth correcting rather than a run worth
  quietly filling with identical files. And `--size 1001` still refuses, because
  that named a number.

  Runs that worked before are byte for byte what they were.

- **The window now warns when a run's record will be too big for this build to
  read back.** The command line has said this since the ceiling was measured.
  The window said nothing at all, so somebody who generated 25 000 files from it
  was left with a directory that `tfg verify` and `tfg cleanup` both refuse -
  and the manifest is the only authority over what may be removed, so those
  files could never be cleaned up by this tool again.

  It appears in two places, because the window cannot speak in the middle of a
  run: under Preview, which is the window's answer to `--dry-run`, and again
  when a run finishes. The second is the one that matters, since Preview is a
  button somebody may never press. It comes straight after the line saying what
  the run did, ahead of any other note.

  The run itself still works and is still not refused. What was missing was that
  nobody was told.

- **`tfg verify` no longer calls another run's files "extra".** A directory is
  allowed to hold more than one run - that is what `output.manifest` is for -
  and verifying one of them reported every file the other had written as a file
  nobody asked for, then called the directory a mismatch. Measured with two runs
  into one directory whose file names do not collide, both ending `0`: three
  differences against one manifest and four against the other, every one of them
  the neighbour's work.

  They are reported as `another-run` now, each one naming the record that lists
  it, and they no longer make the directory a mismatch. `tfg verify` on a shared
  directory ends `0`, and `matched` in `--json` is `true`. A real disagreement
  is unaffected - a missing or changed file is still a mismatch and still exits
  `7`.

  **Nothing is hidden.** Every file is still in the report: one entry each in
  `--json`, and in the prose one line per neighbouring record rather than one
  per file. A directory holding a neighbour's ten thousand files used to print
  ten thousand and one lines and exit `7`. It now prints one line and exits `0`.

  Two limits worth knowing. A neighbour's record is recognised only when its
  name ends in `.json`, because opening every unlisted file was measured and was
  too expensive - a record under another name is reported the way it was before.
  And a file that no manifest in the directory lists is still `extra`, so
  leaving a manifest in a directory does not account for everything in it.

- **Two runs writing into one directory can no longer write over each other's
  files.** A run holds the directory it is writing into for as long as it is
  writing. A second run that starts meanwhile is refused before it writes a
  byte, with exit code `5` and a message saying so.

  That protection was already there and was attached to the wrong thing. A run
  takes its manifest name at the start and keeps it until it ends, so two runs
  both writing `manifest.json` into one directory have always been refused. A
  recipe that points `output.manifest` at a name of its own had nothing holding
  it. Measured with two runs started on the same instant, eight times: twice
  both ended `0`, both reported sixty files produced, and sixty files existed -
  every one of the first run's replaced by the second run's, without either run
  saying anything. `tfg verify` against the first manifest then reported sixty
  changed files for a run that had been told it succeeded.

  What holds the directory is a file called `.tfg-run-lock`. The run removes it
  when it ends, including when you stop it with Ctrl+C. A run killed outright
  cannot remove it, so it stays behind and the next run into that directory is
  refused until you delete it - the refusal names the file and says exactly
  that. `tfg verify` also names it, as a leftover of ours rather than as a file
  somebody else put there, and `tfg cleanup` will not remove it, because it
  removes only what a manifest lists.

  Taking the name at the start has a second effect, on a run nothing else is
  competing with. A run that filled the disk part way through used to lose its
  manifest as well, because the manifest asked for its name after the last file
  and by then there was no room left for it. Such a run ended with exit code
  `5`, printed the files it had not produced, and said that clearing the
  directory was a job by hand. The name is now taken before the first file, so
  the manifest is written whatever happens to the disk afterwards, `tfg cleanup`
  can remove what the run left, and the run ends with the partial exit code `8`
  instead. Measured in a container with room for twelve names: 0.2.0 and
  0.3.0-rc1 both ended `5` and wrote no manifest, and this release ends `8` and
  writes one.

  The cost is worth stating plainly: two runs can no longer fill one directory
  at the same time, even when the files they write have different names. For
  every run that does not set `output.manifest` that was already true.

- **The About screen now shows the support address, so the Donate button is no
  longer the only way to reach it.** Pressing Donate asks your desktop to open
  the page. On a machine with no browser registered that quietly does nothing,
  which was the intended behaviour - a message about a button somebody pressed
  out of curiosity is worse than none - except that the address itself appeared
  on no screen at all, so there was nothing to fall back to.

  It is on the About screen now, under Support, on a line of its own so it can
  be copied in one go.

- **A manifest too big for this build to read back now says so in the report a
  script reads.** A run of 25 000 files writes a manifest of about 25.9 MB
  against a 16 MB reading limit, so `tfg verify` and `tfg cleanup` both refuse
  it - and the manifest is the only authority over what may be deleted. The run
  still ends `0`, because the files are correct and complete.

  Until now the only warning was a sentence on standard error. `--json` carried
  no trace of it, so a CI job had no way to learn that the directory it had just
  filled could never be verified or cleaned up by this build. The manifest now
  carries `summary.too_large_to_read_back`.

  The field is **absent** on an ordinary run rather than `false`, so every
  manifest already written is byte for byte what it was, and
  `manifest_version` stays `1.0`.

- **A stopped run says what happened and what survived, instead of `context
  canceled`.** Pressing Ctrl+C, or a CI job running out of time, printed six
  characters of Go vocabulary and left you to work out whether the directory was
  safe to reuse. It now reads:

  ```
  tfg: stopped before it finished. 897 files written, and the manifest describes
  exactly those.
  manifest: /out/manifest.json
  ```

  So `tfg cleanup` can take exactly those away again. The window has said this
  since it had a progress bar - only the command line was silent about it.

  Exit codes are unchanged: `130` for a cancel, `143` for a signal that says
  time is up. A run whose deadline ran out says that rather than that it was
  cancelled.

- **A refusal about a size now names the setting you actually wrote.** A target
  using `size-range` was refused at `targets[1].size`, a key that recipe does
  not have, so `validate --json` sent a script - and the window sent a person -
  to a box that was not there. It now reads `targets[1].size-range`. Targets
  using `size` are unchanged.

  The wording of every refusal is byte for byte what it was. Only the address
  moved.

- **`verify` no longer calls a half-written manifest a file it knows nothing
  about.** A run killed outright can leave `<manifest>.tfg-writing` behind.
  `verify` reported it as `extra`, the word it uses for a file somebody else put
  in the directory, so the reader was told their fixtures were polluted by
  something the tool had written itself.

  It is now reported as a leftover, with the sentence that case needs: the run
  was saving the list of what it produced, so the directory may hold finished
  files that nothing lists - and `cleanup` cannot remove those, because it
  removes only what a manifest names. That is the one case worth looking at
  rather than just deleting.

  Half-written files from the same run were already reported this way. This was
  the second marker, and nothing on the reading side had been told about it.

- **`verify` and `cleanup` read each file in larger pieces**, which takes about
  a fifth off the time spent hashing.

- **Every run used to pause twice to tidy memory**, however small it was. It
  pauses once. Nothing about what a run produces changes.

- **A run of a few files is now weighed against the memory ceiling too.** The
  ceiling that stops a run from planning more than it can hold only started
  counting once a run asked for sixty four files, so a smaller run had no
  ceiling at all - and it counted files across the whole run, so a recipe of
  sixty four one file targets began counting after sixty three of them were
  already planned.

  That was reachable with ordinary settings rather than with a contrived one. A
  zip of ten thousand entries costs about 75 MB to plan, so twenty nine of them
  come to 2.17 GB, past the ceiling and without a single check. Such a run is
  now refused before anything is written, and the refusal says how far it had
  got and what the ceiling is.

  Runs this tool was designed around are orders of magnitude under the ceiling
  and are unaffected. Nothing about the files that are produced changes.

- **A crash inside a generator now costs one file instead of the whole run.**
  Until this release a defect in one of them ended the process, and it left the
  file it was writing on the disk under its temporary name - a name `cleanup`
  will not remove, because `cleanup` only removes what the manifest lists, and a
  file that never finished never reached one. `verify` then reported it for
  good.

  Such a crash is now an ordinary failure of one file: the rest of the run
  carries on, the manifest says which file it was and what happened, the
  temporary file is removed, and the run ends with the partial exit code. A
  crash while planning ends the run instead, with the exit code that means this
  tool has a defect rather than the recipe does.

  This is a safety net, not a licence. A crash is still a defect worth
  reporting, and the message says so.

- **Ctrl+C now stops `generate`, `validate` and `preset show` while they are
  still planning.** Until this release they finished planning first and noticed
  the key only afterwards, so a large batch could look frozen: ten thousand
  pictures is about a minute and a half of planning before the first byte is
  written, and all of it ignored the key. Under a CI timeout the grace period
  ran out and the job was killed rather than shutting down.

  Writing was never affected. A run interrupted while producing files already
  stopped promptly, saved its manifest and left no partial files behind.

- **A recipe can no longer use up all the memory on the machine.** A document
  of 40 kB that nested brackets twenty thousand deep took most of a gigabyte
  before it was refused, and the size limit did not help - forty kilobytes is a
  small fraction of what a recipe is allowed to be.

  Recipes now refuse to nest brackets and braces more than thirty two deep.
  Nothing anybody writes comes close: a list such as `[1B, 1kb, 1mb]` is one
  deep, and so is a target written out with braces. Brackets inside a quoted
  value are text and are not counted.

- **A compressed `zip` is now either produced at the size you asked for or
  refused, never quietly written at the wrong length.** Two sizes did the
  second thing, and both passed `--dry-run` first.

  Asking for a compressed zip at exactly the smallest size the tool reports
  produced no file at all. That size is now refused, and the smallest
  compressed zip is a little larger than the smallest stored one - the padding
  entry a compressed archive needs costs a few bytes of its own. `tfg formats`
  is unchanged, because it reports the stored floor and compression is off by
  default.

  Asking for a zip whose contents are already compressed - other zips, Office
  documents, pictures - could also land in a narrow band of sizes that could
  not be produced. Deflate makes such data slightly larger rather than smaller,
  and the padding could not shrink far enough to make up for it. Those sizes
  are now refused with the smallest size that does work.

  Sizes that worked before are unaffected, byte for byte.

- **A `validate --json` that is stopped no longer says the recipe is invalid.**
  It never finished reading the recipe, so it has no verdict to report. The
  exit code says what happened instead.

## [0.2.0] - 2026-08-28

### Breaking

- A file name holding `<`, `>`, `"`, `|`, `?`, `*` or a control character is now
  refused while the run is being planned, on every system. Windows will not
  store such a name, so on Windows the file was never written anyway - it was
  reported as one file that could not be produced, at the end, in the operating
  system's words. On Linux and macOS the same recipe wrote the file, which is
  the part that changes: a recipe is meant to mean one thing everywhere, and a
  path separator has been refused on every system for that reason since the
  start. If you want such a name on purpose, that is a test case rather than an
  accident and it belongs inside an archive, where the name survives whatever
  the host filesystem thinks of it.

  Two things get better on Windows as well. `--dry-run` used to report success
  for a run that would then fail, and the refusal now says which character is
  the problem and what to do instead, instead of quoting a system error that
  named an internal temporary file.

- Two file names that a Mac stores as one file are now refused while the run is
  being planned, even where the letters are different ones. A name written with
  the German sharp s and the same name written with a double s used to be
  accepted, because Windows and Linux really do keep them apart. macOS does not:
  on a default APFS volume they are one file, so the same recipe wrote two files
  on one machine and one on another, and the manifest described two either way.
  The long s against a plain s, and a typographic ligature against the letters
  inside it, behave the same way there.

  This is the rule that already refuses a path separator and the characters
  Windows will not store, applied to the last case where a recipe still meant
  different things on different machines. The refusal says which two targets are
  involved and what the names have in common, and nothing is written.

  One pair stops being refused, which is the same change facing the other way: a
  dotted capital I and a plain lower case i were treated as one letter and are
  two on every filesystem we measured. If you were working around that, you no
  longer have to.

- A file named exactly `nul` is refused as well, for a worse reason: on Windows
  that is the null device, so writing to it succeeds and the bytes go nowhere.
  The run was already stopped, but by a check that then told you to remove a
  file you cannot remove. `nul.txt` is an ordinary name and still works, and so
  do `con`, `con.txt`, `prn`, `aux`, `com1` and the rest of the names people
  expect to be reserved - they were each tried on Windows 11 and on Windows
  Server 2025, and every one of them is an ordinary file there now.

### Added

- **Windows binaries are signed.** The signature sits on the program inside the
  zip, carries an RFC 3161 timestamp, and names an Open Source Developer
  certificate issued by Certum. Windows checks it when you run the program, so
  the SmartScreen warning that used to greet every download is gone.

  macOS and Linux binaries are not signed yet and the release notes say so.

  A release is now made in two halves. A tag builds everything and opens an
  empty draft. A person with the signing card runs one script, which checks the
  build's own provenance before touching it, signs, writes the checksums over
  what it made, and asks a workflow for the statement about the signed bytes.
  Nothing is published until somebody reads the draft and presses the button.

- Every file in a release now carries two statements made while it was built:
  where it came from, and what is inside it. Both are signed by the build with
  a short lived identity and written to a public log, so anybody can check a
  download without having to trust this page:

  ```
  gh attestation verify <the file you downloaded> -R donislawdev/TestingFilesGenerator
  ```

  A release also carries `tfg_<version>.spdx.json`, a bill of materials naming
  every library and every font compiled into these binaries, with its licence.
  The statements themselves are published beside the downloads, so the command
  above works offline with `--bundle` as well.

  The binaries are still not signed and the notes still say so. Provenance
  answers a different question from a signature: which source and which build
  produced a file, rather than who vouches for it. It does not stop Windows or
  macOS from warning about an unsigned program.

- `tfg license` now lists what the binary in front of you actually carries:
  every module compiled into it, with its version and its licence, and the
  fonts and drawings that arrive inside those modules. It used to point at
  THIRD-PARTY-NOTICES.md, which is no help at all when what you downloaded is
  one file and that file is the binary.

  The list is read out of the build's own record, so it describes the binary
  being asked rather than a source tree somewhere else. The command line
  answers with three entries. The window answers with thirty.

  The window shows the same names and licences on its About screen, which
  scrolls now. Versions are on the command line's answer and in
  THIRD-PARTY-NOTICES.md, because the screen is rendered in places where a
  build record cannot be read.

- Every manifest entry now says which target the file came from, under
  `target_id`, and the summary counts the files each target produced under
  `by_target`. Nothing else answered that question. The `id` on an entry is
  numbered across the whole run, so two targets in one recipe produce `f_0001`
  to `f_0005` with nothing marking where one ends. `format` is shared the moment
  two targets ask for one format, `group` is optional, and the file name only
  carries the target while nobody supplies a name template of their own - which
  is exactly when somebody would want to ask. Counting files per target meant
  parsing file names, which is the work a manifest exists to remove.

  `manifest_version` stays at `1.0`. These are added fields, and a reader
  written against `1.0` is unaffected by keys it never looks at.

- The manifest records which Go toolchain built the binary that wrote it, as
  `tool.go`. Alongside `tool.version` and `tool.generators`, this is what makes
  a hash mismatch diagnosable: without it, a hash that moved because somebody
  rebuilt with a newer Go looks exactly like a hash that moved because the
  recipe changed.

  `manifest_version` stays at `1.0`. The schema grows by adding fields, and a
  reader is expected to ignore fields it does not recognise.

- A run large enough that this build could not read its own manifest back now
  says so before it writes anything, and on `--dry-run` too. A manifest is read
  into memory to be compared against a directory, so there is a ceiling on how
  big one may be - and above roughly twenty thousand files a run wrote a
  manifest past it. From that point neither `tfg verify` nor `tfg cleanup` would
  read it, and since the manifest is the only thing that says which files may be
  removed, those files had nothing able to remove them. The run still happens:
  what was missing was being told.

- Keyboard shortcuts: `Ctrl+Enter` generates, `Ctrl+P` previews, `Esc` stops a
  run that is going. They work while you are typing in a box, which is when you
  are most likely to want them, and they do nothing when the button they press
  is out of use - so `Ctrl+Enter` cannot start a second run during the first.
- The keyboard starts on the first field of whichever screen you are on, and
  moves with you between screens. No reaching for the mouse to begin.
- A finished run offers **Open folder**, which opens the directory the files
  actually went into. It appears when there is something to open and goes away
  when the next run starts.
- The window folds away what a format decides for itself and the notes that
  describe the case, so the batch screen fits without scrolling for the first
  time. Both open with a click, and a run refused because of a setting inside
  one of them opens it and marks the box - you never have to go looking.
- A folded section says what is in it, so a value you typed is never hidden
  without a word.

### Changed

- **The four files you check a download against now sit together at the bottom
  of the release page, and their names say so.** `SHA256SUMS.txt` is now
  `verify-SHA256SUMS.txt`, and the `.spdx.json` and two `.sigstore.json` files
  gained the same `verify-` prefix.

  Nothing about what they contain changed. What changed is where they appear:
  GitHub orders a release's download list alphabetically by file name and by
  nothing else, so the old names put the checksums file at the very top, above
  every program, and dropped the three statement files into the middle of the
  list between the desktop archives and the command line ones. Now the programs
  come first and the things you check them with come last.

  If you have a script that fetches `SHA256SUMS.txt` by name, it needs the new
  name from the next release on. The release notes carry it too.

- **macOS downloads are signed by the owner and notarised by Apple, and macOS
  opens them without argument.** They used to be refused on the first try, with
  a note here telling you to open them from the right click menu instead. That
  note is gone because the reason for it is gone, and it works with the network
  off as well - the notarisation travels inside the file rather than being
  looked up.

  The archive has a different shape because of it. The program now lives inside
  `tfg.app` or `tfg-gui.app`, with a link called `tfg` or `tfg-gui` beside it,
  so `./tfg` still works exactly as before. Keep the two together: a copy of the
  program lifted out of the bundle on its own is refused, because the signature
  covers the bundle rather than the file.

  One thing this takes away, and it is written down rather than left to be
  discovered. The build's own statement about where a file came from no longer
  answers for the macOS archives, because signing them changes their bytes. It
  still answers for Linux. What answers for macOS is the signature itself, and
  the release notes say which two commands read it.

- The window no longer offers to put files inside a format that holds none.
  "Add files inside" now appears under ZIP and TAR.GZ, and nowhere else. It used
  to appear under every batch, so a PNG batch carried a button whose only
  destination was a refusal. Rows you already filled in stay on screen if you
  change the format afterwards, so nothing you typed disappears and the refusal
  still has a field to point at.

- Every list of file formats in the window now draws the same small picture
  beside each value. One of the three lists had them and two did not, so the
  same twenty formats looked like different kinds of list depending on which tab
  you were on.

- A setting chosen from a list now opens on its own default instead of on an
  extra entry reading "not stated - pdf". The extra entry existed so that a
  default nobody picked could be told from a value somebody chose. Measured on
  both surfaces, nothing downstream ever read that difference for a setting
  drawn as a list: a run leaving an ICO's embed alone and a run asking for
  embed=bmp produce the same bytes and the same manifest, and the preset block's
  defaulted list is built from a preset's own parameters, which the format is
  not one of. Boxes you type into are unchanged - leaving a preset's limit empty
  still records it as ours rather than yours.

  One visible consequence: a run started from the Presets tab now records the
  format in the manifest's preset parameters, because the screen states it. The
  files are the same.

- Four fields explain themselves better. The format list dropped its second
  sentence, which described the list you were already looking at. "File names"
  and "Batch name" say what they are for and what they change. The seed says
  what 0 means - it is the seed a run uses when nobody asks for another one, and
  it is not a request for random files, which this tool never produces.

- Two refusals are worded differently. Nothing about what is accepted has
  changed - only the sentences.

  The refusal for an empty output directory used to end "or leave it out to use
  the current one". That is true when you write a recipe file, and it is advice
  you cannot take in the window, where leaving the box empty is exactly what was
  just refused. It now says "Name a directory, for example ./fixtures" and stops
  there.

  A size setting given something that is not a size used to be answered with
  different words from the ones shown under the empty field - "a size written
  the way any size is, such as 2mb or a plain byte count" against "a size such
  as 2mb, or a plain byte count". Both now say the second. Every other kind of
  setting already said the same thing in both places.

- A refusal about a format setting in a recipe now says which target it is
  about, and says what to do instead: `target "photos": width cannot be
  "99999"` rather than `bmp: width cannot be "99999"`. With twenty batches of
  the same format, the old wording did not tell you which one to fix. The
  machine readable report carries the address too, as
  `targets[2].properties.width`.

- The window marks the fields you have to fill in with a red star beside their
  name. Until now the only way to find out that a box could not be left empty
  was to press Generate and read the refusal - and on the batch screen a
  setting the run will not do without looked exactly like one nobody need ever
  touch.
- A box holding a size says what that size comes to, beside the field's name
  and updated as you type: `10mb` shows `10485760 B`. This tool counts in
  1024s, and the count is the only place on the screen that says so without
  being asked.

- A run refused for asking too many files, or for a total too large to measure,
  now says which batch took it over the line. Both limits are about the whole
  run, so the message always was - but the box you can change belongs to one
  batch, and on a form with twenty of them "this run asks for 1000001 files"
  with nothing marked left you to work out which. The window marks it and
  `validate --json` carries `"at": "targets[2].count"`.
- `tfg validate --json` now splits every refusal into `what`, `why` and `fix`,
  the way it already did for the ones the recipe reader produced. Before this, a
  refusal from a format, a preset or the engine arrived as one sentence and a
  script grouping by reason had to take prose apart to do it.
- Twelve refusals the engine produces read slightly differently as a result. The
  punctuation moved and nothing else: a full stop or a colon between what is
  wrong and why becomes a dash, the dash before what to do becomes a full stop,
  and that last part now starts with a capital letter. So `... holds the
  character "<". Windows refuses ... everywhere - take the character out` reads
  `... holds the character "<" - Windows refuses ... everywhere. Take the
  character out`. Nothing was added or removed, and if you match on these
  messages in a script, match on `at` and the three fields instead.
- **Exit code:** a recipe asking for a format setting the format will not take
  now ends with `3` (the recipe is wrong) rather than `4` (the format cannot do
  it). The check moved into the recipe reader so the refusal could name its
  target, and it now arrives with every other problem that recipe has, in one
  report. `--set` on the command line is unaffected and still ends with `4`.
  If your CI compares the exact number, this is the line to read.
- Every box you may leave alone now shows what happens if you do. Two on the
  batch screen said nothing at all - the class of a batch, and the seed - so
  they were indistinguishable from boxes that have to be answered.
- The foot of a form that has more content below it fades into a shadow rather
  than into the page, and carries a small arrow. The old fade was obvious where
  the last thing on screen was text and nearly invisible where it was empty
  space, which is the case where a reader has nothing else to go on.

- The window went through a design review and came out of it looking like one
  program rather than four screens. Nothing it does has changed and no
  generated file is different. What changed is what it looks like:

  - Space now says what belongs together. A field's own name, box and
    explanation sit close, two fields sit further apart, and two sections
    further still. Before this, all three distances were the same and the form
    read as a wall of text.
  - Everything a person reads on a screen starts on one left edge.
  - A finished run is drawn in green and a run that skipped files in amber.
    Until now, "3 files written." was in exactly the same grey as every other
    line on the screen, while a refusal was in red - so the window shouted
    about mistakes and whispered about success.
  - A progress bar at nothing no longer looks like one at everything. The empty
    part is a groove rather than a paler version of the fill.
  - A box switched off during a run no longer looks like an empty box with a
    hint in it. They were the same colour.
  - A box is as wide as what goes in it. A whole number from 1 to 20000 used to
    get a box running the width of the window, and two of those took a row each.
  - Settings a format declares are labelled the way every other field is -
    "Bit depth" rather than `bit_depth`. The key to write in a recipe is on the
    small letter i beside the label, and a refusal about that box now names it
    the way the screen does.
  - A refusal gets the full width of the form to say its four parts in, instead
    of the column its field sits in.
  - The format menu shows what kind of file each format is, so twenty
    three-letter names are not the only thing to go on.
  - The tab you are on is the one that stands out.
  - A form with more below the fold says so, instead of stopping at the window
    edge as though that were the end of it. The single batch screen now fits
    the window it opens at.

- `verify` and `cleanup` are much faster over large runs on Windows. Checking
  that an entry stays inside the output directory used to work the directory
  out again for every single file, and working it out is expensive on Windows -
  more so the deeper the directory sits. It is now worked out once per command.
  Measured on 3000 files of 1 kB: `verify` went from about 17 seconds to about
  0.9 seconds from a deep path, and from about 2.4 seconds to about 0.5 seconds
  from a short one. Linux was already fast and is unchanged.

  Nothing about what the two commands accept or refuse has changed. A file that
  leaves the directory through a link or a junction is still refused, and a
  directory reached through a link still works.

- The answer in the README about slow runs on Windows said the cost was the
  antivirus opening each file. That was wrong, and it is corrected.

- In the window, the form no longer shifts under the pointer when a run has
  more than one line to say. The bar at the foot keeps one height now and a
  longer message scrolls inside it, instead of growing and pushing every field
  upward at the moment you are reading the buttons.

- What a run says now comes above the notes about settings you did not fill in,
  rather than below them. With the bar keeping one height, the first line is
  the one you are sure to see, and "7 files written." is more use there than a
  note explaining a default.

### Fixed

- On macOS the program now has an icon. It is a `.app` bundle since the release
  before this one, and a bundle with no icon in it is drawn by the Finder and
  the Dock as a blank sheet of paper - which is what a program the system knows
  nothing about looks like. The icon is the same drawing the other two systems
  use, on the rounded square macOS puts every icon on, at every size from 16 px
  to 1024.

- In the window, a menu is now the same width wherever it appears, and always
  wide enough for the words in it. The menu for choosing a format was 140 px
  wide on the single batch screen and 98 px on the presets screen and in a row
  of an archive's contents, for the same twenty formats. In that narrow box the
  toolkit's own "(Select one)" was cut off mid word, so a row of an archive's
  contents offered "(Select ..." until a format was picked. No menu is drawn
  narrower than the boxes standing beside it any more.

- In the window, the Remove button ending a row of an archive's contents is the
  size of a button. It was taking a quarter of the form's width and the height
  of a label and a control together, which drew it as a panel with a word in
  the middle rather than as something to press.

- The notices that travel with a release now name the fonts and drawings the
  window binary carries. Seven font files and ninety-seven images are compiled
  into `tfg-gui` from inside the graphics toolkit, under the SIL Open Font
  License, the Bitstream Vera licence and MIT, and `THIRD-PARTY-NOTICES.md`
  named none of them. It described modules, and a font is a file inside a
  module rather than a module of its own, so nothing that asked about modules
  could see them. Those licences ask for their notices to travel with the
  bytes, so the full texts are in that file now.

  `tfg`, the command line binary, embeds none of this and never did. The file
  says so as well, rather than leaving it to be assumed.

  The same file also stated that `golang.org/x/text` was version 0.40.0 while
  every binary linked 0.41.0. Both numbers are now compared with the build.

- `verify` and `cleanup` no longer contradict each other about a file stored
  under a different case. On Windows and on a Mac, `REPORT.TXT` and `report.txt`
  are one file, and `verify` used to call such a file `extra` - the word it uses
  for somebody else's file - while `cleanup`, given the same directory and the
  same manifest, deleted it and reported a clean sweep.

  `verify` now says `respelled` and names what the manifest calls the file, so
  the report says what happened instead of sending you looking for a stranger's
  file. `cleanup` refuses to remove it and ends with the partial exit code,
  because it removes the names the manifest lists and that name is not one of
  them. Rename the file back, or verify against a manifest written for the names
  you have.

  Nothing changes where the filesystem keeps the two spellings apart, as Linux
  does: there they are two files, and both commands always agreed.

- The window no longer slows down as a recipe grows. Every keystroke on the
  batches screen re-reads the whole recipe, and the cost of doing that used to
  rise with the square of its size: a hundred batches took a quarter of a
  second per key, which reads as the window stalling while you type. It now
  takes about a sixtieth of that, and the cost rises in step with the recipe
  rather than ahead of it. Files, hashes and every message are unchanged.

- A run whose manifest could not be written no longer leaves an empty
  `manifest.json` beside the files it wrote.

  The name is taken before the first file, as an empty file, so that two runs
  into one directory cannot both claim it. When the manifest then failed to be
  written - a full disk, a permission, something already sitting under the
  temporary name - that empty claim stayed. `tfg cleanup` and `tfg verify` both
  refused it with "unexpected end of JSON input", so the files it should have
  described could not be removed by the one thing allowed to remove them. Worse,
  the next run into that directory was refused with a sentence saying the file
  "is the only record of what an earlier run wrote" - true every other time it
  is printed, and here about a file that recorded nothing.

  The claim is now given back when the write fails, so the next run is refused
  about a file that really is in the way, and names it. A manifest with anything
  in it is never removed.

- A run that could not save its manifest now says what that leaves behind. The
  message about the manifest was about the manifest, and the problem is the
  files: they are on the disk, nothing records them, and cleanup works from a
  manifest. That is now said in the run rather than discovered later.

- Working out what a run would cost no longer freezes the window, and can now be
  stopped. Pressing Preview or Generate used to work the whole plan out on the
  thread that draws, on the reasoning that planning is fast. It is fast for text:
  measured across formats at two thousand files, a text run plans in about 0.4 s
  and a PNG run in 16 to 23 s, because a picture is encoded while it is planned.
  Ten thousand pictures was a minute and a half of a window that did not redraw,
  with both buttons still looking pressable. It now happens off that thread, with
  Cancel offered while it goes.

- Closing the window during a preview no longer waits for the whole preview. The
  check that a preview runs asks the filesystem about every planned file, twice
  each, and could not be interrupted - so on a large set or a directory on a
  network share, closing the window sat there until it finished.

- An archive or an Office file asked for four gigabytes or more is now refused
  while it is planned. Above that line a ZIP needs extra records to describe
  itself, and the arithmetic this tool uses to work out an archive's size before
  writing it cannot account for them - so the file came out 112 bytes longer than
  planned, which the tool then caught and reported as a fault in itself, after
  writing four gigabytes and removing them. TAR.GZ is unaffected and keeps
  working at those sizes.

- `tfg cleanup --json` now reports counts that add up. A run of four files with
  one already deleted reported three removed, none kept, and four files - because
  the kept count only counted files that were still there and blocked, while the
  list called every file it did not remove "kept". Adding the two numbers lost an
  entry with no way to tell which.

- A WAV asked for more than about four gigabytes is now refused instead of being
  written with a length field that does not match the file. A RIFF file states
  its own length in a four byte field, and nothing checked it, so a request for
  eight gigabytes produced a file of exactly that size whose header announced
  four - and every part of this tool agreed the file was fine. The size was
  right, so the run succeeded, the hash went into the manifest, and `tfg verify`
  called it a match. A file that is broken and certified as sound is worse than
  one that fails loudly, which is why this is a refusal.

  The ceiling is 4294967303 B rather than four gigabytes exactly, and the
  difference is deliberate: the length field counts everything after itself, so
  a file eight bytes over four gigabytes still describes itself correctly.

- A refusal about a size that is too large now says so. BMP, ICO and PNG already
  refused sizes they cannot describe, but all three said "cannot be smaller than
  N B" about a request that was larger - a sentence that contradicts itself and
  offers, as the way out, the very ceiling the request had just passed.

- An archive asked through `contains` to hold more files than the format allows
  is now refused, with the same sentence and the same exit code as asking for
  the same number through the `entries` setting. The two ways of saying it
  disagreed: `entries: 50000` was refused as being outside 0 to 10000, while a
  `contains` list asking for fifty thousand files validated cleanly, passed
  `--dry-run`, and then built a plan for every one of them.

- A run whose plan would not fit in memory is now refused while the plan is
  being built, rather than ending as an out of memory kill with no message.
  There was a ceiling on the number of files, but how much a file costs to plan
  depends on its format - a PDF of a thousand pages costs about six thousand
  times what a text file costs - so `--format pdf --set pages=1000 --count
  10000` passed every check and then asked for around fifty gigabytes before
  writing a byte. The ceiling is now on the memory, which is the thing that runs
  out.

- The `size-boundaries` preset now answers a limit with no room above it the way
  `--boundary` already did. A limit at the largest number there is used to be
  refused with a sentence about a file that "cannot be smaller than nothing",
  and advice to raise the limit - an answer about the bottom of the range to a
  question about the top.

- On the batch screen, a refusal about one batch now marks that batch's box. A
  batch asking for a size its format cannot deliver, or a name your system will
  not store, used to stop the run and mark nothing at all - with twenty batches
  on screen there was nothing to say which one to change. Those are the two
  refusals you meet most.
- A bad name for the manifest marks the manifest box rather than nothing. It
  was reported as though it were the name of a file.
- `tfg validate` now checks the name of the manifest, so it stops calling a
  recipe valid that `tfg generate` refuses a second later. If you run validate
  in a pre-commit hook, that is one fewer way for a broken recipe to get past
  it.
- A run whose files would take the name of its own manifest is now refused
  before anything is written. It used to write every file, put one of them where
  the manifest was going, and then stop with "file already exists" - leaving the
  files on disk with no manifest, which means `tfg cleanup` could never remove
  them again. It happened whenever a target produced a file named exactly what
  the manifest is called, including the `manifest.json` a run uses when the
  recipe does not name one. `tfg validate` and `--dry-run` both called such a
  recipe fine, so there was no way to find out before the files were on disk.
  All three now give the same refusal, and it says which target to change.
- `tfg verify` no longer calls a file extra because the manifest spells its path
  the long way round. A manifest listing `./report.txt` for a file called
  `report.txt` used to report `extra report.txt` - one difference rather than
  the pair a real mismatch shows, so it read as a directory somebody had put a
  file into rather than as two spellings of one name. Both spellings were
  already accepted everywhere else in the tool. Nothing about which files are
  looked at changed, only which spellings count as the same name.
- The manifest and `tfg recipe fmt -w` now flush their work to the disk before
  putting it in place. Both are written beside the target and renamed over it,
  and a rename can reach the disk before the bytes do - so a power cut at the
  wrong moment could leave an empty file under the name of your manifest, or of
  the recipe you had just formatted. Generated files are still not flushed, on
  purpose: that is ten thousand of them against one of these.
- A machine readable report that could not be written whole no longer ends with
  a zero exit code. `tfg verify --json | head` on a large report used to hand
  you half a document and say the run was fine, so a script parsing it failed on
  the syntax and blamed itself. A run that had already failed keeps the code it
  failed with - a broken pipe is not why your recipe was wrong.
- A recipe is now refused for being too large however that size is discovered.
  The check used to ask the directory entry before reading, which is a look
  rather than a limit: a file can grow between the look and the read, and
  `tfg recipe fmt` would then have formatted the first megabyte of a longer file
  and reported success. The message and the exit code are unchanged, including
  the size it reports. The same applies to reading a manifest.
- Files whose format writes them in many small pieces are written much faster.
  The worst shape the settings allow - a BMP one pixel wide and twenty thousand
  tall - went from 3.660 s to 0.138 s for sixty files. An ordinary 1 MB BMP is
  about a third faster, plain text and PNG a little. The bytes are identical, so
  nothing that checks a hash sees a change.
- `Ctrl+C` during `tfg verify` now stops while it is still listing the
  directory. On a tree with hundreds of thousands of files it used to finish the
  listing first, which on a slow disk is a long time to keep pressing it.
- The refusal for a boundary limit below 1 B now reads the same from the command
  line and from a recipe. Both took it from their own sentence, and the two had
  already drifted apart by a comma. The wording is the four part shape the rest
  of the tool uses: what is wrong, why, and what to do instead.

## [0.1.0] - 2026-08-20

Initial release.

[Unreleased]: https://github.com/donislawdev/TestingFilesGenerator/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/donislawdev/TestingFilesGenerator/compare/v0.7.0...v1.0.0
[0.7.0]: https://github.com/donislawdev/TestingFilesGenerator/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/donislawdev/TestingFilesGenerator/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/donislawdev/TestingFilesGenerator/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/donislawdev/TestingFilesGenerator/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/donislawdev/TestingFilesGenerator/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/donislawdev/TestingFilesGenerator/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/donislawdev/TestingFilesGenerator/releases/tag/v0.1.0
