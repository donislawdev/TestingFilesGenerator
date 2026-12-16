# testing-files-generator

Real files of exact sizes and formats for your tests, and what the system under test should do with each one.

A PDF of exactly 1 MiB and one byte is a real PDF, so a server that looks inside it can only turn it away for its size. A file made with `Buffer.alloc` is zeros, so the same server turns it away for what it holds, and a test meant to prove a size limit passes on a server that has none. [The example](https://github.com/donislawdev/TestingFilesGenerator/tree/main/examples/playwright) shows exactly that.

## Contents

- [What it is](#what-it-is)
- [Install](#install)
- [Your first test](#your-first-test)
- [The words this package uses](#the-words-this-package-uses)
- [Telling the set what your system did](#telling-the-set-what-your-system-did)
- [Files with no right answer](#files-with-no-right-answer)
- [Files sent under another name](#files-sent-under-another-name)
- [Choosing the files](#choosing-the-files)
- [When the files are written, and where they are kept](#when-the-files-are-written-and-where-they-are-kept)
- [In CI](#in-ci)
- [Other test runners](#other-test-runners)
- [Reference](#reference)
- [When something goes wrong](#when-something-goes-wrong)
- [The tfg program](#the-tfg-program)
- [Licences](#licences)

## What it is

tfg, the Testing Files Generator, is a free and open source program that writes real files for tests: a JPEG that opens in a viewer, a PDF a reader can read, a CSV a spreadsheet imports, each at exactly the size you ask for. Beside the files it writes a manifest, a list that says for every file what it is for and what a system should do with it.

[The tfg website](https://testingfilesgenerator.donislawdev.com/) lists the formats and presets, has sample files to download, and explains the commands, recipes and manifest.

This package runs tfg from your tests:

1. You choose a set of files. Usually that is a preset, a set tfg knows by name that answers one question, such as "does my upload form take what it should and turn the rest away?".
2. The package gives you one test for each file, with a title that says what the file should meet.
3. Each test hands its file to your system the way your system takes files, and ends with one line that tells the set what your system did.
4. When that is not what the file expects, the test fails with a sentence that says what the difference means.

tfg comes with this package, so there is nothing else to install. It works offline and never connects to the network.

## Install

```bash
npm install --save-dev testing-files-generator
```

- **Node 22 or later.** Types for TypeScript come with the package, and both `import` and `require` work.
- **The tfg program comes in a second package** that npm picks for your system: Windows on x64 and Arm, Linux on x64 and Arm, macOS on Apple silicon. Nothing runs when the package is installed, and nothing is downloaded when the tests run. The program is the one from the tfg release of the same version: signed on Windows, and on macOS signed and notarised inside the app it was signed in.
- **Do not install with `--omit=optional`.** npm leaves that second package out with it, and the tests then stop with a message saying so. On a system with no package of its own, such as an Intel Mac, see [The tfg program](#the-tfg-program).

## Your first test

Say your app has an upload form at `/upload` that takes one file at a time, has a size limit of `2mb`, and says `Uploaded` when it takes a file. This spec gives it one test for each file of the `upload-validation` preset:

```ts
// tests/upload.spec.ts
import { test, expect } from '@playwright/test';
import { fileSet } from 'testing-files-generator';

// 1. The set, planned around the limit your form declares. Nothing is written yet.
//    bulk: 0 leaves out the mass upload, which a form taking one file at a time has no use for.
const uploads = fileSet({ preset: 'upload-validation', options: { limit: '2mb', bulk: 0 } });

// 2. One test for each file of the set.
for (const file of uploads.files) {
  test(file.title, file.details, async ({ page }) => {
    // 3. A file whose right answer is your own policy is skipped, and the report says why.
    test.skip(file.unspecified, file.whyUnspecified);

    // 4. Upload the file the way a person does. The first call to file.path() writes the set.
    await page.goto('/upload');
    await page.getByLabel('File').setInputFiles(await file.path());
    await page.getByRole('button', { name: 'Upload' }).click();

    // 5. Tell the set what your app did. check throws when the file expected something else.
    const status = page.getByRole('status');
    await expect(status).toHaveText(/Uploaded|Refused/);
    file.check((await status.textContent())?.includes('Uploaded') ? 'accept' : 'reject');
  });
}
```

Steps 4 and 5 are the only part about your app. Change them to however your app takes a file and shows what it did with it. Keep step 5 waiting for an answer your app gives on purpose, `Uploaded` or `Refused` here, so a page that shows an error fails the test instead of passing as a refusal.

**See the tests before you run them.** Listing them writes none of the files:

```bash
npx playwright test --list
```

Each test is named by its file and what the file expects:

```
2mb_under_1b.jpg - expected accept
2mb_at_limit.jpg - expected accept
2mb_over_1b.jpg - expected reject (size_limit)
2mb_far_over_2x.jpg - expected reject (size_limit)
empty.jpg - expected unspecified (size_zero)
allowed_jpg.jpg - expected accept
denied.exe - expected reject (extension_rule)
pdf_as_jpg.jpg - expected reject (mime_mismatch)
invoice.jpg.exe - expected reject (extension_rule)
PHOTO.JPG - expected unspecified (extension_rule)
my report (final) v2.jpg - expected accept
...
```

**Run them** with `npx playwright test`. The first test that asks for a file writes the whole set. A test fails when your app does something other than what its file expects, and the failure says what that means:

```
ExpectationError: 2mb_at_limit.jpg was turned away, and it should have been taken.
A JPEG file of exactly 2mb, the limit itself. Your system should take it. A refusal here usually
means the comparison is off by one, or your system counts a kilobyte as 1000 bytes where this
set counts 1024.
```

A file with no right answer is skipped, never passed, and the report gives the reason, such as `empty.jpg has no expected outcome - what your system does with it is its own policy`. [Files with no right answer](#files-with-no-right-answer) says what to do once you have decided.

**Run part of the set.** Every test is tagged with its expected outcome and with its file's group:

```bash
npx playwright test --grep @reject
npx playwright test --grep @size-limit
```

## The words this package uses

| word | what it means |
|---|---|
| set | the files one `fileSet` call describes, each with what it should meet |
| preset | a set tfg knows by name, built around one question. `upload-validation` is one |
| recipe | a YAML file that describes a set file by file. A preset can be turned into one and edited |
| plan | the files of a set and what each expects, known before any of them is written |
| manifest | `manifest.json`, which tfg writes beside a set: every file with its size, its hash and what it expects |
| outcome | what your system should do with a file: `accept`, `reject`, `sanitize` or `unspecified` |
| reason | the rule a file is about, such as `size_limit` or `mime_mismatch`, from a closed list |
| group | the part of a set a file belongs to, such as `size-limit` or `hostile-names` |
| target | one entry of a recipe. A target can make several files |
| purpose | one sentence on what a file is for and what it means when a system gets it wrong. A failure shows it |

The four outcomes:

- `accept` - your system should take the file.
- `reject` - your system should turn it away. A file to be turned away usually names the rule as its reason.
- `sanitize` - your system should take the file and change it, for example store it under a safe name. No preset expects this today, and a recipe can.
- `unspecified` - there is no right answer until you decide one, as for an empty file. These files are skipped.

## Telling the set what your system did

`file.check` compares what your system did with what the file expects, and throws when the two differ. It takes one of three words:

```ts
file.check('accept');   // your system took the file
file.check('reject');   // it turned the file away
file.check('sanitize'); // it took the file and changed it
```

When your system says why it turned a file away, pass the reason too, and a file turned away for the wrong rule fails as well. Here the same files go straight to the server, which answers with a JSON body holding a `reason`:

```ts
import { createReadStream } from 'node:fs';

for (const file of uploads.files) {
  test(file.title, file.details, async ({ request }) => {
    test.skip(file.unspecified, file.whyUnspecified);
    const response = await request.post('/upload', { multipart: { file: createReadStream(await file.path()) } });
    expect(response.status(), 'a server error is not a refusal').toBeLessThan(500);
    const answer = await response.json();
    file.check(response.ok() ? 'accept' : { outcome: 'reject', reason: answer.reason });
  });
}
```

- **A server error is not a refusal.** An answer of 500 or more fails the test before `check`, so a file that breaks your server is found rather than counted as turned away.
- **A reason is compared only for a file that should be turned away, and only when you give one.** A reason is a name from the list in [Reference](#reference), such as `size_limit`. If your system has codes of its own, turn them into those names, or pass the outcome alone.
- **`check` never passes a file with no right answer.** On an `unspecified` file it throws, so such a file cannot pass by accident.
- **What your system did can come from anywhere a test can read**: the text on the page, an HTTP status, the body of a response, a row in a database.
- **The same files can go through the page and straight to the server.** The checks of a page run in the browser and anything other than that page skips them, so a limit only the page enforces shows up only in the tests that go to the server. The example does both.

## Files with no right answer

Some files have no answer the set could know: whether an empty file should go through, whether `PHOTO.JPG` is the same file as `photo.jpg`, whether a name in Japanese is stored as it is. Their outcome is `unspecified`, and `test.skip(file.unspecified, file.whyUnspecified)` skips them with the reason in the report. In `filename-handling` nearly every file is like this, because what a system does with a strange name is its own rule.

Once you have decided what your system should do with such a file, write that down, and the file is checked like any other:

1. **Turn the preset into a recipe**, a file of your own to edit and commit:

   ```bash
   npx tfg preset eject upload-validation --limit 2mb --bulk 0 -o tests/uploads.yaml
   ```

2. **Find the file in the recipe** and change `unspecified` to what your system does. Change its `purpose` too, because that is the sentence a failure shows:

   ```yaml
     - id: empty
       format: txt
       count: 1
       size: 0
       name: empty.jpg
       group: degenerate
       purpose: "An empty file. Our form turns it away, because an empty upload is always a mistake."
       expected:
         outcome: reject
         reason: size_zero
   ```

3. **Use the recipe instead of the preset:**

   ```ts
   import * as path from 'node:path';

   const uploads = fileSet({ recipe: path.join(__dirname, 'uploads.yaml') });
   ```

   In an ES module, such as a `.mjs` file or a project whose `package.json` says `"type": "module"`, write `import.meta.dirname` in place of `__dirname`.

`empty.jpg` is then a test like any other, titled `empty.jpg - expected reject (size_zero)`, and it fails when your form takes an empty file.

## Files sent under another name

Four files of `upload-validation` test a name that no disk stores, such as `../tfg_climbed_out.jpg`. Each is written under an ordinary name, and `file.sendAs` is the name to upload it under. For every other file `file.sendAs` is the file's own name, so one loop serves the whole set.

These four are `unspecified`, because two answers are right: turning the name away, and storing the file under a name with no path in it. What is wrong is a file written outside your upload directory, and no answer from the server shows that. So a test of your own sends the file and then looks where it must not be:

```ts
import { readFile } from 'node:fs/promises';

for (const file of uploads.files.filter((f) => f.sendAs !== f.name)) {
  test(`${file.title} stays inside the upload directory`, async ({ request }) => {
    const buffer = await readFile(await file.path());
    await request.post('/upload', { multipart: { file: { name: file.sendAs, mimeType: 'image/jpeg', buffer } } });
    // Your own check: nothing called tfg_climbed_out is above the upload directory.
  });
}
```

Three things to know:

- **A file given to a page by its path goes under the name it has on disk.** `setInputFiles(await file.path())` uploads `climbing_name.jpg`, which tests nothing about the name. Give the page the name as well: `setInputFiles({ name: file.sendAs, mimeType: 'image/jpeg', buffer })`.
- **The name reaches your server as it is.** What your framework then hands your code may already be cut down to its last part, and that is the framework doing the right thing.
- **`request.post` with `multipart` writes a double quote and a line break in a name as they are**, which breaks the request, where a browser writes `%22` and `%0A`. None of the four names holds either. It matters for a name of your own, written under `send-as` in a recipe.

## Choosing the files

### Presets

`fileSet({ preset })` takes one of these:

| preset | the question it answers |
|---|---|
| `upload-validation` | Does my upload form take what it should and turn the rest away? |
| `server-limits` | Does my server refuse a request where its limit says, and does it count the form around the file? |
| `size-boundaries` | Is a size limit enforced exactly where it is declared? |
| `filename-handling` | Will my system store, show and give back a file name it did not expect? |
| `pdf-intake` | Does my system handle the PDFs people actually send? |
| `picture-sizes` | Does my system take pictures at the sizes screens and platforms use? |
| `tabular-import` | Does my table import survive what real tools export? |
| `text-encoding` | Does my reader know which encoding a file is in, or is it guessing? |
| `empty-and-minimal` | Does a file that is valid and as small as the format allows get through? |

`npx tfg preset show <preset>` lists what a preset takes, what it would write and what it typically catches:

```
$ npx tfg preset show upload-validation
...
parameters:
  --limit        a size such as 2mb, or a plain byte count, default 10mb
  --allow        format ids separated by commas, default jpg,png,pdf
  --deny         extensions separated by commas, default svg,html,exe,sh
  --far-over     one of: 10x, 2x, off, default 2x
  --bulk         whole number of files from 0 to 10000, default 50
...
```

### Options

Every parameter there is an option of `fileSet`, written without the dashes:

```ts
fileSet({ preset: 'upload-validation', options: { limit: '5mb', allow: 'jpg,png', 'far-over': 'off', bulk: 0 } });
```

- **A list is one string with commas**, as `allow` above.
- **Sizes count in 1024s**, so `2mb` is 2 097 152 bytes. If your system means 2 000 000 bytes by 2 MB, give the number of bytes, `limit: 2000000`, and the files are named after it, such as `2000000_over_1b.jpg`.
- **The same options give the same files**, byte for byte, on every run and every machine, for as long as the major version of tfg stays the same. `seed: 7` gives other bytes, and those are again the same on every run.
- **Options also take the flags of `tfg generate` itself**, such as `seed` or `clean`. `true` stands for a flag with no value, `clean: true`, and an array gives a flag that repeats, `set: ['width=640', 'height=480']`.

### Part of a set

`only` and `except` take part of a set by `group`, `target` or `outcome`, one name or a list of them:

```ts
const refusals = uploads.only({ outcome: 'reject' });
const singleFiles = uploads.except({ group: ['bulk-upload', 'hostile-names'] });
```

Every part shares the set's one write. `paths()` gives the files of a part together, for a form that takes several at once:

```ts
const uploads = fileSet({ preset: 'upload-validation', options: { limit: '2mb' } });

test('the mass upload is taken whole', async ({ page }) => {
  await page.goto('/upload');
  await page.getByLabel('Files').setInputFiles(await uploads.only({ group: 'bulk-upload' }).paths());
  // ...
});
```

### Your own files

A recipe describes a set of your own, file by file, and the [recipe section of the tfg README](https://github.com/donislawdev/TestingFilesGenerator#-recipes) says how to write one. A relative recipe path is taken from the directory the tests were started in, so `path.join(__dirname, 'uploads.yaml')` names one beside the spec file wherever the tests are started from. In an ES module, `import.meta.dirname` takes the place of `__dirname`.

```ts
fileSet({ recipe: path.join(__dirname, 'fixtures.yaml') });
```

A few files of one kind need no recipe:

```ts
fileSet({ options: { format: 'png', size: '5mb', count: 3, expected: 'accept' } });
```

Files made this way expect nothing unless `expected` says what, so without it every one of them is skipped. `npx tfg formats` lists the formats.

## When the files are written, and where they are kept

```
the spec file loads    fileSet plans the set: tfg lists the files and writes none of them
the first file.path()  tfg writes the whole set, and the first copy finished is the one kept
every later run        the set is taken from where it was kept, once every byte of it is checked
```

1. **While Playwright loads the spec file, none of the set is written.** `fileSet` asks tfg for the plan, and Playwright declares the tests from it. That is why `--list` writes none of the files. The plan comes back through a short-lived file in the cache directory, so that directory has to be one the tests can write to, even for `--list`.
2. **The first test that asks for a path writes the whole set.** Workers that ask at the same moment each write a copy of their own. The first one finished is kept and the others are removed, so for a moment the disk holds a copy for each of those workers. A worker that asks later takes the kept set. The `upload-validation` set at its defaults, 71 files and 115 MB, was written in under a second on the machine it was measured on.
3. **Every later run takes the same files.** A set is kept in `node_modules/.cache/testing-files-generator`, or in the directory `TFG_CACHE_DIR` names. Before a kept set is used, every byte of it is checked against its manifest, which took under a tenth of a second for the same set. A set a test wrote into, or a file someone changed, is refused with the names of the files that differ.

**Do not write into a file the set gave you.** Copy it first. A file changed in place is changed for every later run, and the next one refuses the set.

**To look at the files yourself**, `await uploads.write()` gives the directory of the set. It holds the files, `manifest.json` and `manifest.instructions.md`, which says in plain words what each file is for.

**A large set is better written before the tests start**, so the time it takes does not count against the first test:

```ts
test.beforeAll(async () => {
  test.setTimeout(120_000);
  await uploads.write();
});
```

**Nothing is ever removed on its own.** Delete the cache directory whenever you like, and the next run writes the sets again. A run stopped part way leaves an unfinished set, which nothing uses, and the next run names it so it does not sit there unseen.

## In CI

- **Nothing to set up.** `npm ci` installs tfg with the package, and the tests write their sets when they run.
- **`npm ci` removes `node_modules`, and the kept sets with it**, so every CI run writes its sets again. For the `upload-validation` set at its defaults that is under a second on the machine it was measured on. To keep sets from one run to the next, point `TFG_CACHE_DIR` at a directory your CI keeps.
- **Runners on Windows, Linux and macOS on Apple silicon all have a package of tfg.** An Intel macOS runner has none, see [The tfg program](#the-tfg-program).

## Other test runners

`fileSet` gives plain data and plain promises, and imports nothing from Playwright. Any runner that can declare tests in a loop works the same way.

With the test runner built into Node, `node --test`:

```js
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { openAsBlob } from 'node:fs';
import { fileSet } from 'testing-files-generator';

const uploads = fileSet({ preset: 'upload-validation', options: { limit: '2mb', bulk: 0 } });

for (const file of uploads.files) {
  test(file.title, { skip: file.unspecified && file.whyUnspecified }, async () => {
    const body = new FormData();
    body.append('file', await openAsBlob(await file.path()), file.sendAs);
    const response = await fetch('http://localhost:3000/upload', { method: 'POST', body });
    assert.ok(response.status < 500, `the server failed with ${response.status}, which is not a refusal`);
    file.check(response.ok ? 'accept' : 'reject');
  });
}
```

With Vitest, the same loop skips with `test.skipIf`:

```js
import { test, expect } from 'vitest';
import { openAsBlob } from 'node:fs';
import { fileSet } from 'testing-files-generator';

const uploads = fileSet({ preset: 'upload-validation', options: { limit: '2mb', bulk: 0 } });

for (const file of uploads.files) {
  test.skipIf(file.unspecified)(file.title, async () => {
    const body = new FormData();
    body.append('file', await openAsBlob(await file.path()), file.sendAs);
    const response = await fetch('http://localhost:3000/upload', { method: 'POST', body });
    expect(response.status, 'a server error is not a refusal').toBeLessThan(500);
    file.check(response.ok ? 'accept' : 'reject');
  });
}
```

## Reference

### `fileSet(spec)`

Plans a set and gives it back. Nothing is written until a test asks for a file.

| spec | what it is |
|---|---|
| `preset` | a preset by name, as `npx tfg preset list` lists them |
| `recipe` | the path of a recipe file. A relative path is taken from the directory the tests were started in |
| `options` | the parameters of the preset and the flags of `tfg generate`, without the dashes |
| `cacheDir` | where sets are kept. By default `TFG_CACHE_DIR`, then `node_modules/.cache/testing-files-generator`, then a directory of your own in the system's temporary directory, which nobody else can write to |
| `binary` | the tfg to run. By default `TFG_BINARY`, then the one this package installed |

`fileSet` throws at once, while the spec file loads, when the binary or the recipe is not there, the recipe is not a file, the directory for sets cannot be used, or tfg refuses the plan. Two calls with the same spec in one process share one plan and one write.

### A set

| member | what it is |
|---|---|
| `files` | every file of the set, in order |
| `plan` | the manifest tfg gave for the plan: every file, nothing written yet |
| `only(filter)`, `except(filter)` | part of the set, by `group`, `target` or `outcome` |
| `write()` | writes the whole set, once for the process, and gives its directory |
| `paths()` | writes the set if it is not written yet, and gives the paths of this part's files |

### A file

| member | what it is |
|---|---|
| `title` | the file's path and what it expects, such as `2mb_over_1b.jpg - expected reject (size_limit)`. Unique within a set |
| `details` | tags and annotations for `test(title, details, body)`: the outcome and the group as tags, what the file expects and its purpose as annotations |
| `unspecified` | `true` for a file with no right answer |
| `whyUnspecified` | the sentence a skip shows |
| `path()` | writes the set the first time it is called, and gives this file's absolute path |
| `check(observed)` | `'accept'`, `'reject'`, `'sanitize'` or `{ outcome, reason }`. Throws when it is not what the file expects |
| `name`, `relativePath` | the file's name, and its path within the set |
| `sendAs` | the name to upload the file under: the manifest's `send_as` when the file has one, and `name` when it has none |
| `format`, `bytes` | the format, such as `jpg`, and the exact size in bytes |
| `group`, `target`, `purpose` | the file's group, the recipe target that made it, and its purpose |
| `expected` | `{ outcome, reason, detail, confidence }` as the manifest has it |
| `entry` | the file's whole entry in the manifest |

The reasons a file can name are `content_malformed`, `count_limit`, `dimensions_limit`, `duplicate`, `encoding_invalid`, `extension_rule`, `filename_invalid`, `filename_too_long`, `filename_traversal`, `malware_signature`, `mime_mismatch`, `nesting_depth`, `none`, `size_limit` and `size_zero`.

### `TfgError`

What `fileSet`, `write`, `path` and `paths` throw when tfg itself refuses or fails. `status` is the code tfg ended with, or the name of the signal that stopped it, and `stderr` is the end of everything tfg said. The codes are listed in [the tfg README](https://github.com/donislawdev/TestingFilesGenerator), under Using it in CI.

### `binaryPath()`

The path of the tfg binary this package runs.

## When something goes wrong

Every message names what it is about and what to do. The ones you are most likely to meet:

| the message starts with | what it means and what to do |
|---|---|
| `... was taken, and it should have been turned away` | Your system did something other than what the file expects. That is the test doing its job, and the next line says what the difference means |
| `fileSet({ ... }) could not be planned` | tfg refused what the spec asks for. The line under it is tfg's own sentence, which names the value and the way out |
| `fileSet({ ... }) gives the option ...` | An option tfg does not have, often a typo. The message lists the flags tfg generate has |
| `fileSet was not told which files to write` | The spec has no `preset`, `recipe` or `options` |
| `The recipe option names ..., and there is no file there` | A relative recipe path is taken from the directory the tests were started in. Use `path.join(__dirname, ...)`, or `import.meta.dirname` in an ES module |
| `The recipe option names ..., which is a directory, a pipe or a device` | The path names something other than a file. Give the path of the recipe's YAML file |
| `... is where this set belongs, and it does not hold it` | A kept set was changed, usually by a test writing into one of its files. Delete the directory the message names and run again |
| `... has no expected outcome, so there is nothing to check it against` | `check` was called on a file with no right answer. Skip it, or decide what your system should do and write it in a recipe |
| `Test timeout of 30000ms exceeded` in the first test | The set was being written inside the first test. Write it in `beforeAll` with a longer timeout |
| `The binary for ... comes in the package ..., and it is not installed` | npm installed with `--omit=optional`. Install again without it |
| `testing-files-generator has no binary for ...` | This system has no package of tfg. See [The tfg program](#the-tfg-program) |
| `tfg wrote a manifest of version ...` | `TFG_BINARY` points at a tfg whose manifest this package cannot read. Point it at a tfg of the same version as this package, or leave it unset |
| `tfg could not be started from ...` | The system would not run that file, for the reason after the colon - a tfg for another system, or one without its execute bit. Install the package again, or point `TFG_BINARY` at a tfg this user can run |
| `Sets are kept in ..., and ...` | The directory for sets is a file, cannot be made where it would go, or is there and this user cannot read or write it, as when a run under another user made it. Set `TFG_CACHE_DIR` or `cacheDir` to a directory you can read and write |
| `... printed a plan that is not a manifest of tfg` | `TFG_BINARY`, or the `binary` option, names a program that is not tfg. Point it at a tfg of the same version as this package, or leave it unset |
| `The set was written, and it could not be moved to ...` | Another program held the new set's files open, often a virus scanner on Windows. Run again. If it repeats, set `TFG_CACHE_DIR` or `cacheDir` to a directory that program leaves alone |
| `... where testing-files-generator keeps sets when it is given no other place, ...` | The directory in the system's temporary directory belongs to someone else, or others can write to it, so they could change your files. Set `TFG_CACHE_DIR` or `cacheDir` to a directory of your own |
| `testing-files-generator: 1 unfinished set was left in ...` | A warning. A run stopped part way, and what it left can be deleted |

## The tfg program

`npx tfg` runs the tfg this package installed, with the same arguments, output and exit codes as tfg run directly:

```bash
npx tfg preset list
npx tfg formats
npx tfg generate --help
```

To use a tfg installed another way, set `TFG_BINARY` to its path, or pass `binary` to `fileSet`. What decides is the manifest it writes. A tfg whose manifest is of another major version than this package reads is refused, because that manifest can mean something else, and a tfg of the same version as this package never is.

On a system with no package of its own, such as an Intel Mac, run the tests in a Linux container, where npm installs the package for Linux.

tfg also writes sets from the command line on its own, has a desktop window, and installs in other ways. All of that is in [the tfg README](https://github.com/donislawdev/TestingFilesGenerator).

## Licences

This package is under the [Mozilla Public License 2.0](LICENSE). The `tfg` program it runs is under the GNU General Public License 3.0 and runs as a separate program. The files it generates are yours: they are output of the program and not derived works of it, so you can commit them and ship them inside a closed source product with no obligation of any kind.
