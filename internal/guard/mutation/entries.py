"""The mutation entries. Each one breaks one behaviour on purpose and names
the guard that has to notice.

A green suite is not evidence. The evidence is the sentence "this test would be
red if I broke that", and the only way to get it is to break it on purpose.

An entry is five strings, in this order:

  - what breaks, in a sentence
  - the file, relative to the root of the repository
  - the exact text to find, which has to occur exactly once in that file
  - the text that takes its place
  - the name of the guard that has to go red

What belongs here is a break of a promise to the user: the engine, the files
and the data it writes, the formats, the commands, the presets, and what guards
the network, secrets and the signing of a release. Every entry costs a lasting
anchor in the code, rewritten at each refactor, and a build a week on CI, so a
guard has ONE entry at most - the break that matters most. A guard of anything
else carries a canary of its own instead (provenbyprobe_test.go).

Three entries only Windows can judge, and the weekly run on Linux says UNJUDGED:
two about a junction that leads out of the directory (internal/core/filename.go)
and one about a file under two spellings of its name (internal/audit/cleanup.go).
They stay because they keep the files of a user from being deleted. After a
change to either file, run them on Windows.

mutate.py next to this file runs them, once a week and by hand. The guard
TestEveryGuardIsEitherProvenByMutationOrListedAsNotProven reads this file too:
it holds every guard to being named here, proven by a probe, proven by an entry
that has been retired (retired.txt) or written down as not proven, and refuses
a second entry for one guard.
"""
MUTATIONS = [
    (
        "the forecast of a run's record counts a hash one character short, so it drifts from what the run writes",
        "internal/engine/recordsize.go",
        "strings.Repeat(\"0\", 64)",
        "strings.Repeat(\"0\", 63)",
        "TestTheRecordARunIsToldBeforehandIsTheRecordItWrites",
    ),
    (
        "the neighbour's files go back to being called extra",
        "internal/audit/audit.go",
        "if by, ok := neighbours.claimedBy[p]; ok {",
        "if by, ok := neighbours.claimedBy[p]; ok && false {",
        "TestVerifyNamesTheFilesOfAnotherRunRatherThanCallingThemExtra",
    ),
    (
        "the neighbour's record itself goes back to being called extra",
        "internal/audit/audit.go",
        "if neighbours.records[p] {",
        "if false && neighbours.records[p] {",
        "TestTheJSONReportCarriesTheOtherRunsFilesAndStillSaysItMatched",
    ),
    (
        "every file nobody claims is handed to the neighbour, so a polluted directory reads as a shared one",
        "internal/audit/audit.go",
        'return Extra, ""',
        'return AnotherRun, ""',
        "TestAStrayFileBesideAnotherRunsRecordIsStillExtra",
    ),
    (
        "the neighbour's files count as disagreements again, so a shared directory is permanently red",
        "internal/cli/verify.go",
        "if d.Kind != audit.AnotherRun {\n\t\t\tn++",
        "if d.Kind != audit.Extra {\n\t\t\tn++",
        "TestADirectorySharedWithAnotherRunStillMatchesThisManifest",
    ),
    (
        "nothing counts as a disagreement, so a missing file is called a match",
        "internal/cli/verify.go",
        "return n",
        "return 0",
        "TestARealDifferenceIsStillAMismatchInASharedDirectory",
    ),
    (
        "the attribution stops naming which run, so the reader is told somebody else's and not whose",
        "internal/audit/neighbours.go",
        "found.take(claims, filepath.Base(rel))",
        'found.take(claims, "a run")',
        "TestTheSentenceAboutAnotherRunNamesTheRecordThatClaimsTheFile",
    ),
    (
        "every unclaimed file is opened and parsed, which is the design that was measured out",
        "internal/audit/neighbours.go",
        'return strings.EqualFold(filepath.Ext(rel), ".json")',
        'return true || strings.EqualFold(filepath.Ext(rel), ".json")',
        "TestARecordUnderAnotherExtensionIsStillExtra",
    ),
    (
        "the check goes, so a second run walks into a directory another run is filling",
        "internal/engine/preflight.go",
        "\tif path := RunLockPath(opt.OutDir); core.PathExists(path) {",
        "\tif path := RunLockPath(opt.OutDir); false && core.PathExists(path) {",
        # Named at the dry run rather than at the real one, and the first
        # attempt got that wrong. The real run is protected twice - this check
        # and the claim itself - so removing one leaves the other, and the
        # guard for a refused run stayed green while the mutation was in. What
        # only this check covers is the preview: the claim comes after the dry
        # run has already returned, so without this a preview would promise a
        # run into a directory somebody else is filling.
        "TestADryRunNeitherTakesTheDirectoryNorIgnoresIt",
    ),
    (
        "the lock name carries the process id, so two runs never meet on it",
        "internal/engine/runlock.go",
        "return filepath.Join(outDir, core.RunLockName)",
        "return filepath.Join(outDir, core.RunLockName+string(rune('a'+os.Getpid()%26)))",
        "TestTheRunLockIsSpelledInOnePlace",
    ),
    (
        "verify calls our own run lock a file somebody else put there",
        "internal/audit/audit.go",
        "core.IsRunLockName(base)",
        "false && core.IsRunLockName(base)",
        "TestVerifyNamesTheRunLockAsOursRatherThanAsSomebodyElses",
    ),
    (
        "the refusal stops naming the file to remove, so a stale lock is a dead end",
        "internal/engine/errors.go",
        "core.A(\"Dir\", core.Shown(e.Dir)), core.A(\"Lock\", core.Shown(e.Path)))",
        "core.A(\"Dir\", core.Shown(e.Dir)), core.A(\"Lock\", \"\"))",
        "TestASecondRunIntoADirectoryARunIsHoldingIsRefusedBeforeItWritesAnything",
    ),
    (
        "the whitelist on a spread value goes, so a space reaches a file name",
        "internal/preset/sizeboundaries.go",
        'if bad := firstUnusable(piece); bad != "" {',
        'if bad := firstUnusable(piece); false && bad != "" {',
        "TestEveryPresetEndingHasTheCodeItShould",
    ),
    (
        "the locking setting stops saying where the key comes from",
        "internal/format/archive/archive.go",
        "the key comes from the seed of the run, so the same recipe gives the same archive on any computer, and the password ",
        "the key comes from the password you gave, and the password ",
        "TestTheLockingSettingSaysItIsAFixtureRatherThanProtection",
    ),
    (
        "the recorded command repeats the password again",
        "internal/cli/cli.go",
        'return prefix + name + "=" + redactedValue',
        "return arg",
        "TestTheRecordedCommandDoesNotRepeatACredential",
    ),
    (
        "the archive password stops being declared a credential",
        "internal/format/archive/archive.go",
        "Text:     format.TextSecret,",
        "Text:     format.TextPlain,",
        "TestTheRecordAndTheRegistryAgreeOnWhatIsACredential",
    ),
    (
        "a cancelled run goes back to printing Go's own vocabulary",
        "internal/describe/errors.go",
        'return "stopped before it finished."',
        "return err.Error()",
        "TestAStoppedRunSaysSoInOurOwnWords",
    ),
    (
        "a run that ran out of time reads the same as one somebody cancelled",
        "internal/describe/errors.go",
        'return "stopped before it finished, because the time allowed for it ran out."',
        "return err.Error()",
        "TestARunThatRanOutOfTimeSaysThatRatherThanThatItWasCancelled",
    ),
    (
        "a range target is addressed to a size key it does not have",
        "internal/engine/errors.go",
        "if setting == core.SettingSize && t != nil && t.Range.Used {",
        "if setting == core.SettingSize && t != nil && t.Range.Used && false {",
        "TestASizeRefusalIsAddressedToTheKeyTheRecipeCarries",
    ),
    (
        "every file gets its own note line again, the way it did until 2026-09-06",
        "internal/manifest/manifest.go",
        '\tg := n.byDetail[detail]\n\tif g == nil {\n\t\tg = &noteGroup{}\n\t\tn.byDetail[detail] = g\n\t\tn.order = append(n.order, detail)\n\t}',
        '\tg := n.byDetail[detail+name]\n\tif g == nil {\n\t\tg = &noteGroup{}\n\t\tn.byDetail[detail+name] = g\n\t\tn.order = append(n.order, detail)\n\t}',
        "TestNotesAreGroupedByWhatTheySayRatherThanOneLinePerFile",
    ),
    (
        "a note about one file stops leading with that file's name",
        "internal/manifest/manifest.go",
        "\tif g.Count == 1 {\n",
        "\tif g.Count == 1 && false {\n",
        "TestANoteAboutOneFileStillNamesThatFileFirst",
    ),
    (
        "the unnamed remainder loses its plural",
        "internal/manifest/manifest.go",
        "core.A(\"Hidden\", core.SaysN(\"manifest.Files\", \"%d file\", \"%d files\", core.A(\"Count\", hidden))))",
        "core.A(\"Hidden\", core.Says(\"manifest.Files\", \"%d files\", core.A(\"Count\", hidden))))",
        "TestTheUnnamedRemainderCarriesTheRightNoun",
    ),
    (
        "the reading side forgets the second marker, so a half written record is an extra again",
        "internal/audit/audit.go",
        # One line of the case rather than the whole of it: the list grew a
        # third marker on 2026-09-07 and moved onto three lines.
        "core.IsWritingName(base)",
        "core.IsWritingName(base) && false",
        "TestAHalfWrittenRecordIsNamedForWhatItIs",
    ),
    (
        "the claim believes os.Stat, so a link pointing at nothing is refused in the system's words rather than as a name in use",
        "internal/core/createnew.go",
        "_, lookErr := os.Lstat(path)",
        "_, lookErr := os.Stat(path)",
        "TestCreateNewCreatesOnlyWhenTheNameIsFree",
    ),
    (
        "recipe fmt -w writes its temporary copy with a plain create again",
        "internal/core/replace.go",
        "f, err := CreateNew(path, mode)",
        "f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)",
        "TestAHeldTemporaryNameStopsTheWriteRatherThanGoingThroughIt",
    ),
    (
        "a writer creates its own file again, so the one claim stops being the only door",
        "internal/engine/parallel.go",
        "fh, err := core.CreateNew(tmp, 0o666)",
        "_ = core.CreateNew; fh, err := os.Create(tmp)",
        "TestEveryFileThisToolWritesIsCreatedThroughOneClaim",
    ),
    (
        "an Office package goes back to writing its sizes after the data instead of in the header",
        "internal/format/opc/opc.go",
        "entry, err := zw.CreateRaw(head)\n\tif err != nil {\n\t\treturn err\n\t}\n\tif err := zm.MarkEntry(",
        "entry, err := zw.CreateHeader(head)\n\tif err != nil {\n\t\treturn err\n\t}\n\tif err := zm.MarkEntry(",
        "TestEveryFormatSurvivesItsReferenceTool",
    ),
    (
        "the filler text of an Office document stops being a fixed width, so the floor moves with the seed",
        "internal/format/opc/opc.go",
        "\treturn Fixed(b.String(), LineWidth)",
        "\treturn b.String()",
        "TestOurOwnGeneratorsHaveNotDrifted",
    ),
    (
        "the smallest Office file is worked out with the full line of filler",
        "internal/format/opc/document.go",
        "Measure(parts(Lead{Tight: true}))",
        "Measure(parts(Lead{}))",
        "TestSizeBelowTheMinimumIsRefused",
    ),
    (
        "a BMP grows its picture one row past what the request pays for",
        "internal/format/pixels/stored.go",
        "max(room/s.Row(width), smallest)",
        "max(room/s.Row(width)+1, smallest)",
        "TestEveryFormatHitsTheOrderedSizeExactly",
    ),
    (
        "a JPEG takes its floor from one seed instead of the worst of them, so the minimum it prints walks",
        "internal/format/jpg/jpg.go",
        'for off := uint64(0); off < 256; off++ {',
        'for off := uint64(0); off < 1; off++ {',
        "TestTheMinimumThisToolPrintsStandsWhateverTheSeedIs",
    ),
    (
        "the engine gains a capability nobody classified for the window",
        "internal/format/imagedim/imagedim.go",
        '\tSettingHeight = "height"',
        '\tSettingHeight = "depth"',
        "TestEveryEngineCapabilityIsClassifiedForBothSurfaces",
    ),
    (
        "composing stops refusing characters a document cannot carry",
        "internal/recipe/compose.go",
        "if err := refuseUnwritable(d); err != nil {",
        "if err := refuseUnwritable(d); err != nil && false {",
        "TestEveryCharacterIsEitherCarriedThroughAComposedRecipeOrRefused",
    ),
    (
        "a composed target quietly loses its group",
        "internal/recipe/compose.go",
        'add("group", t.Group)',
        'add("group", "")',
        "TestARecipeComposedFromTypedTextSurvivesAnythingTypedIntoIt",
    ),
    (
        "a composed target never carries an expectation, so a bad one is never refused",
        "internal/recipe/compose.go",
        "if e := expectationEntry(t); e != nil {",
        "if e := expectationEntry(t); e != nil && false {",
        "TestAnEmptyOrHalfFilledScreenComposesIntoARefusalThatNamesSomething",
    ),
    (
        "a refusal stops naming the setting and points at the target as a whole",
        "internal/recipe/errors.go",
        'return s.key + "." + setting',
        "return s.key",
        "TestEveryRecipeRefusalSaysWhichSettingItIsAbout",
    ),
    (
        "a refused recipe stops opening into its problems, so all of it lands in one spot",
        "internal/recipe/errors.go",
        "func (e *ValidationError) Unwrap() []error {",
        "func (e *ValidationError) unwrapWithdrawn() []error {",
        "TestARefusedRecipeArrivesAsItsProblemsEachKnowingItsField",
    ),
    (
        "the machine readable report drops the address on the way out",
        "internal/cli/recipecmd.go",
        "Fix: p.Fix.String(), At: p.At})",
        "Fix: p.Fix.String()})",
        "TestTheMachineReadableReportCarriesTheAddressOfEachRefusal",
    ),
    (
        "the machine readable list goes back to carrying names alone",
        "internal/describe/format.go",
        "Unit: p.Unit, Choices: p.Choices, Default: p.Default, Detail: p.Detail,",
        "Unit: \"\", Choices: nil, Default: \"\", Detail: \"\",",
        "TestTheMachineReadableListCarriesTheWholeDeclaration",
    ),
    (
        "a property value is no longer checked against its declaration",
        "internal/format/stated.go",
        "if why := p.Allows(value); !why.IsZero() {",
        "if why := p.Allows(value); !why.IsZero() && false {",
        "TestABadPropertyValueIsTheCallersMistakeNotOurs",
    ),
    (
        "tfg formats ignores the format it was asked about, as it did until 2026-08-03",
        "internal/cli/formats.go",
        "if wanted != \"\" {",
        "if wanted != \"\" && false {",
        "TestFormatsAnswersAboutOneFormat",
    ),
    (
        "the declared range stops bounding the value",
        "internal/format/format.go",
        "if p.Min != 0 || p.Max != 0 {\n\t\tif n < p.Min || n > p.Max {",
        "if p.Min != 0 || p.Max != 0 {\n\t\tif (n < p.Min || n > p.Max) && false {",
        "TestTheRefusalComesFromTheDeclaration",
    ),
    (
        "a size starts counting in thousands like a boundary",
        "internal/core/size.go",
        '{"mb", []string{"m", "mb", "mi", "mib"}, 1 << 20},',
        '{"mb", []string{"mi", "mib"}, 1 << 20},',
        "TestASizeKeepsCountingIn1024s",
    ),
    (
        "every group is named by boundary role, not just a boundary set",
        "internal/engine/rendername.go",
        "case t.BoundaryLimit > 0 && index < len(boundaryRoles):",
        "case index < len(boundaryRoles):",
        "TestAnOrdinaryGroupIsStillNumbered",
    ),
    (
        "a boundary set goes back to plain numbering",
        "internal/engine/rendername.go",
        "case t.BoundaryLimit > 0 && index < len(boundaryRoles):",
        "case t.BoundaryLimit > 0 && index < len(boundaryRoles) && false:",
        "TestABoundarySetSaysWhichFileIsWhich",
    ),
    (
        "a name template stops winning over the boundary roles",
        "internal/engine/rendername.go",
        "	case tmpl != \"\":",
        "	case tmpl != \"\" && false:",
        "TestABoundarySetStillObeysANameTemplate",
    ),
    (
        "progress is reported only between files, so a big file stays silent",
        "internal/engine/parallel.go",
        "if c.report != nil {",
        "if c.report != nil && false {",
        "TestProgressArrivesWhileOneFileIsStillBeingWritten",
    ),
    (
        "the running total restarts at every file",
        "internal/engine/parallel.go",
        "\tg.bytesDone += bytes\n\tg.workDone += work\n\tg.say()\n}\n\n// finished",
        "\tg.bytesDone = bytes\n\tg.workDone += work\n\tg.say()\n}\n\n// finished",
        "TestProgressCountsTheWholeRunNotOneFile",
    ),
    (
        "the bar is drawn even when nothing is watching",
        "internal/cli/progress.go",
        "if err != nil || info.Mode()&os.ModeCharDevice == 0 {",
        "if err != nil || info.Mode()&os.ModeCharDevice == 0 && false {",
        "TestProgressStaysOffWhenNothingIsWatching",
    ),
    (
        "the run protects a manifest name other than the one it writes",
        # Aimed at manifestNameOf rather than at either check, and that is the
        # whole point. Two layers protect this name - the collision check in
        # preflight and the claim that follows it - and each covers the other,
        # so switching off either one on its own leaves the guard green and
        # proves nothing. Both ask this function what the name is, so it is the
        # one place a single mutation can reach both. Measured 2026-08-04:
        # disabling the collision check alone was NOT CAUGHT.
        "internal/engine/preflight.go",
        "	return opt.ManifestName\n}",
        '	return opt.ManifestName + ".other"\n}',
        "TestASecondRunNeverWritesOverAnEarlierManifest",
    ),
    (
        "a dry run skips the checks and promises a run that would be refused",
        "internal/engine/preflight.go",
        "\treturn opt, preflight(ctx, files, opt, record, names)\n",
        "\tif opt.DryRun {\n\t\treturn opt, nil\n\t}\n\treturn opt, preflight(ctx, files, opt, record, names)\n",
        "TestADryRunReachesTheSameVerdictAsTheRealRun",
    ),
    (
        "a run bigger than the disk is allowed to start",
        "internal/engine/preflight.go",
        "if available < needed {",
        "if available < needed && false {",
        "TestADryRunSeesAFullDiskAndStillWritesNothing",
    ),
    (
        "asking for help is not recognised, so it falls through as a mistake",
        "internal/cli/opening.go",
        "\t\tcase \"-h\", \"-help\", \"--help\":\n\t\t\treturn true",
        "\t\tcase \"-h\", \"-help\", \"--help\":\n\t\t\treturn false",
        "TestAskingForHelpIsNotAMistake",
    ),
    (
        "the top level answers a request for help on the complaint channel",
        "internal/cli/commands.go",
        # io.Discard rather than errOut, which was the first version and came
        # back BROKEN: the help entry names its error writer "_", so errOut is
        # not a thing there and the mutant did not compile. Sending the answer
        # nowhere breaks the same promise - it is not on stdout - and builds.
        "\t\t\t\tusage(out)\n\t\t\t\treturn ExitOK",
        "\t\t\t\tusage(io.Discard)\n\t\t\t\treturn ExitOK",
        "TestTheTopLevelTellsAskingApartFromTyping",
    ),
    (
        "a mistyped command is called an option, as it was in the source project",
        "internal/cli/cli.go",
        'unknown command %q',
        'unknown option %q',
        "TestAMistypedCommandIsStillAMistake",
    ),
    (
        "a flag nobody wrote is treated as written",
        "internal/cli/generate.go",
        'if given["seed"] {',
        "if true {",
        "TestAFlagNobodyWroteDoesNotOverrideTheRecipe",
    ),
    (
        "a flag that was written is ignored",
        "internal/cli/generate.go",
        'if given["seed"] {',
        "if false {",
        "TestAFlagThatWasWrittenWinsAndIsRecorded",
    ),
    (
        "the formatter drops comments",
        "internal/recipe/canonical.go",
        "parser.ParseBytes(src, parser.ParseComments)",
        "parser.ParseBytes(src, 0)",
        "TestFormattingARecipeSettlesAndKeepsWhatAPersonWrote",
    ),
    (
        "the declared expectation is dropped on the way to the manifest",
        # Aimed at a line with no column alignment in it. A pattern inside an
        # aligned struct literal goes stale the moment gofmt moves a column,
        # and a stale pattern is reported as SKIP rather than passing quietly.
        "internal/engine/entry.go",
        "switch f.Target.Expected {",
        'switch "" {',
        "TestAnExpectationFromTheRecipeReachesTheManifestUnchanged",
    ),
    (
        "validation stops at the first problem",
        "internal/recipe/errors.go",
        "func (p *problems) add(at string, what, why, fix core.Said) {\n",
        "func (p *problems) add(at string, what, why, fix core.Said) {\n\tif len(p.list) > 0 {\n\t\treturn\n\t}\n",
        "TestAllTheProblemsInARecipeAreReportedAtOnce",
    ),
    (
        "an invalid recipe is generated from anyway",
        "internal/recipe/recipe.go",
        "if err := p.err(); err != nil {\n\t\treturn nil, err\n\t}",
        "if err := p.err(); err != nil {\n\t\t_ = err\n\t}",
        "TestARecipeThatFailsValidationWritesNothing",
    ),
    (
        "an unknown key is accepted in silence",
        "internal/recipe/recipe.go",
        "yaml.NodeToValue(body, raw, yaml.Strict())",
        "yaml.NodeToValue(body, raw)",
        "TestATypoInARecipeKeyIsRefused",
    ),
    (
        "a file holding two documents is run anyway",
        "internal/recipe/canonical.go",
        "if n := recipesIn(f); n > 1 {",
        "if n := recipesIn(f); n > 99 {",
        "TestAFileHoldingTwoRecipesIsRefusedRatherThanHalfRun",
    ),
    (
        # The regression this replaced: signal.NotifyContext does not say which
        # signal arrived, so every stop came out as Ctrl+C and the 143 in the
        # frozen table was unreachable. CI could not tell a timeout from a
        # person cancelling.
        # Untouchable rule 4. Padding octets to three digits made the line
        # length trivial to predict and produced addresses no real log holds -
        # and a leading zero is read as octal by some parsers. Caught by the
        # structural checker written to the format, not to our output.
        "log addresses go back to padded octets",
        "internal/format/logfile/address.go",
        "dst = strconv.AppendInt(dst, int64(a.parts[i]), 10)",
        "dst = strconv.AppendInt(append(dst, '0'), int64(a.parts[i]), 10)",
        "TestEveryLineOfALogIsAWholeEntry",
    ),
    (
        # A preview and a real run have to be distinguishable in the report,
        # or a script cannot tell whether anything was deleted.
        "the cleanup report stops saying whether it applied anything",
        "internal/cli/cleanup.go",
        "report := cleanupReport{Manifest: run.path, Directory: run.dir, Applied: true}",
        "report := cleanupReport{Manifest: run.path, Directory: run.dir, Applied: false}",
        "TestCleanupAndValidateReportAsJSON",
    ),
    (
        "a stop by signal is reported as Ctrl+C again",
        "internal/cli/cli.go",
        "if s == syscall.SIGTERM {",
        "if s == syscall.SIGTERM && false {",
        "TestAStopBySignalIsToldApartFromCtrlC",
    ),
    (
        "two endings collapse onto one exit code",
        "internal/cli/cli.go",
        "ExitTerminated = 143",
        "ExitTerminated = 130",
        "TestTheExitCodeConstantsMatchTheFrozenTable",
    ),
    (
        # The whole point of MD over TXT is the structure. A document that
        # stopped emitting blocks would still be the right size and would
        # still be valid Markdown, so size and determinism see nothing.
        "markdown stops emitting structure and becomes plain prose",
        "internal/format/md/md.go",
        "switch rng.IntN(6) {",
        "switch 6 + rng.IntN(6) {",
        "TestAMarkdownDocumentCarriesRealStructure",
    ),
    (
        # SVG is case sensitive, so a lowercase viewbox is simply not the
        # attribute - and the substitution is the SAME LENGTH, so the file does
        # not move by one byte. Measured: size and determinism both stayed
        # green, and the drawing still opens.
        #
        # The pattern moved on 2026-09-08, when the root element stopped being
        # a constant with 800 and 600 written into it and became a function of
        # the two dimensions. Same mutation, same guard, new place to make it.
        "the svg viewBox loses its capital letter and stops being an attribute",
        "internal/format/svgfile/svg.go",
        'viewBox="0 0 %d %d"',
        'viewbox="0 0 %d %d"',
        "TestAnSVGDrawingCarriesRealShapes",
    ),
    (
        # A list left open runs to the end of the document, where it collides
        # with the tag that closes the body. HTML readers recover from this by
        # design, which is exactly why it needs a guard written to the format
        # rather than a guard that asks whether a parser complained.
        "an html list is never closed, so the document stops being balanced",
        "internal/format/htmlfile/blocks.go",
        'return append(dst, m[ulClose]...)',
        'return dst',
        "TestAnHTMLDocumentIsBalancedAndCarriesBlocks",
    ),
    (
        # A run that produced nothing still writes a manifest, and somebody's
        # script reads it. Left uninitialised the file list renders as null
        # while every empty collection beside it renders as {}, so a reader
        # looping over the entries meets a value that is not a list. Found by
        # the Ctrl+C probe on 2026-08-01, which crashed on exactly that.
        "the manifest file list renders as null instead of an empty list",
        "internal/manifest/manifest.go",
        "Files: []File{},",
        "Files: nil,",
        "TestAManifestWithNoFilesRendersAnEmptyListNotNull",
    ),
    (
        # Untouchable rule 2: seeds are derived, never drawn from a shared
        # stream. This is the shape that rule exists to forbid - the file seed
        # starts depending on how many files the run has already planned, so
        # adding one target at the top shifts the bytes of everything below it
        # and every hash in somebody's CI goes red at once.
        #
        # The regression surface claimed this was proven by mutation and it was
        # not: no entry here named a locality test. Found 2026-08-01 by the
        # coverage guard, not by reading.
        # Repointed 2026-11-18 (#252): the seed is worked out once, in batchWalk.planAt, and travels with the plan. The target's place stands in for the files before it
        "the file seed comes from a stream shared by the whole run",
        "internal/engine/batchminimum.go",
        "seed := core.FileSeed(w.targetSeed, idx)",
        "seed := core.FileSeed(w.targetSeed, idx+w.position)",
        # Reordering only. Checked one test at a time: the same substitution
        # leaves the other three locality guards green, because a target
        # appended at the end shifts nothing before it. Naming a test that
        # stays green would have reported this mutation as uncaught.
        "TestReorderingTargetsChangesNothing",
    ),
    (
        # Adding a target anywhere changes every other target, because the seed
        # starts depending on how many targets the run has.
        "the number of targets reaches the seed of each of them",
        "internal/engine/plan.go",
        # totalFiles was tried here first and proved nothing: it is added to
        # after this line, so the targets already planned keep the seed they
        # had and a target appended at the end changes nothing before it. The
        # count of targets is the value that reaches every one of them.
        "targetSeed := core.TargetSeed(opt.Seed, t.ID)",
        "targetSeed := core.TargetSeed(opt.Seed+int64(len(targets)), t.ID)",
        "TestAddingATargetLeavesTheOthersUntouched",
    ),
    (
        # Raising a count rewrites the files that were already there, which is
        # the failure somebody meets after generating a fixture set twice.
        # Repointed 2026-11-18 (#252): the seed is worked out once, in batchWalk.planAt, and travels with the plan.
        "the file seed depends on how many files the target holds",
        "internal/engine/batchminimum.go",
        "seed := core.FileSeed(w.targetSeed, idx)",
        "seed := core.FileSeed(w.targetSeed, idx+len(w.t.Sizes))",
        "TestRaisingTheCountLeavesTheEarlierFilesIdentical",
    ),
    (
        # The sentence an operating system hands back is opaque whatever
        # language it is in, and Go falls back to the language of the machine
        # when the English resource is missing. Ours replaces it and carries the
        # number, which is the part that means the same thing everywhere.
        "the system's own sentence reaches the terminal instead of ours",
        "internal/core/system.go",
        'if !errors.As(err, &errno) || errno.Error() == "" {',
        'if !errors.As(err, &errno) || errno.Error() == "" || true {',
        "TestASystemErrorReachesTheUserInOurWords",
    ),
    (
        # Pointing a command at a directory is the mistake somebody makes, and
        # left alone it surfaces as "Incorrect function." from Windows.
        "a command pointed at a directory falls through to the system error",
        "internal/cli/errors.go",
        "if !info.IsDir() {",
        "if !info.IsDir() || true {",
        "TestPointingACommandAtADirectorySaysSo",
    ),
    (
        # The other half of untouchable rule 2: the identity of a target is what
        # its seed is derived from. Drop it and two targets produce the same
        # files, so renaming one changes nothing when it has to change
        # everything of that target.
        "the target id stops reaching the seed, so every target draws the same",
        "internal/engine/plan.go",
        "targetSeed := core.TargetSeed(opt.Seed, t.ID)",
        "targetSeed := core.TargetSeed(opt.Seed, t.ID[:0])",
        "TestChangingATargetIdChangesThatTargetOnly",
    ),
    (
        # The shared rule for every record based format: whole records, then a
        # closing record built to the byte. Break the loop and the padding value
        # swallows the whole file - one row with a hundred kilobyte field. The
        # size stays exact, the run stays repeatable, and the file still parses.
        # Measured 2026-08-01: this is what topples the Python csv reader at its
        # default settings, which is the reader a tester has nearest.
        "the padding swallows the file instead of going through whole records",
        "internal/core/records.go",
        "if remaining-int64(len(buf)-mark) < shortest {",
        "if remaining-int64(len(buf)-mark) < shortest || true {",
        "TestEveryRowOfACSVHasTheSameColumns",
    ),
    (
        # The same defect on the other format, and pointed at the other layer on
        # purpose: one entry proving the structural check and one proving the
        # guard that reads the bytes directly. A thing protected twice does not
        # move when one layer is mutated, which is how NOT CAUGHT ends up being
        # a sentence about the guard rather than about the code.
        "a yaml record number is not handed back, so the ids skip",
        "internal/format/customers/customers.go",
        "func (r *Records) Discard() { r.next-- }",
        "func (r *Records) Discard() {}",
        "TestRecordNumbersRunFromOneWithoutAGap",
    ),
    (
        # A JSON fixture exists so a parser meets every value type. Drop one and
        # the document is still valid JSON of exactly the right size - only a
        # guard that knows which types were promised notices.
        "a json record loses its null, so one value type never reaches a parser",
        "internal/format/customers/customers.go",
        "dst = append(dst, s.Null...)",
        "dst = append(dst, s.Null[:0]...)",
        "TestAJSONDocumentIsAnArrayOfRecordsWithEveryType",
    ),
    (
        # A bare ampersand is the classic way a generated document stops being
        # well formed while staying exactly the right size. Both the hand
        # written structural check and the strict decoder refuse it.
        "the xml ampersand stops being escaped, so the document is not well formed",
        "internal/format/xmlfile/xml.go",
        'dst = append(dst, "&amp;"...)',
        "dst = append(dst, '&')",
        "TestAnXMLDocumentIsWellFormedAndCarriesRecords",
    ),
    (
        "contains is ignored, so the archive holds the default instead",
        "internal/format/archive/archive.go",
        "if r.Contains != nil {\n\t\treturn fromContains(id, r, stated, door)",
        "if false {\n\t\treturn fromContains(id, r, stated, door)",
        "TestTheMembersOfAnArchiveAreRealFilesOfEveryFormatAsked",
    ),
    (
        "a format that holds nothing accepts contains anyway",
        "internal/engine/plan.go",
        "if len(t.Contains) > 0 && desc.Container == nil {",
        "if false {",
        "TestContentsThatCannotBeHonouredAreRefusedWithTheRightCode",
    ),
    (
        # The size stated in the recipe has to win, or an archive comes out a
        # different size than the recipe says - the one promise this tool makes.
        "the contents override a size the recipe stated",
        "internal/recipe/target.go",
        "case rt.Size != nil:",
        "case rt.Size != nil && rt.Contains == nil:",
        "TestASizeStatedBesideContentsWinsAndPaddingClosesTheGap",
    ),
    (
        # An empty contains says "hold nothing" and no contains says nothing at
        # all. Collapsing the two turns a legal empty archive into a refusal.
        "an empty contains is read as no contains",
        "internal/format/archive/archive.go",
        "if r.Contains != nil {\n\t\treturn fromContains(id, r, stated, door)",
        "if len(r.Contains) > 0 {\n\t\treturn fromContains(id, r, stated, door)",
        "TestAnArchiveHoldingNothingIsLegal",
    ),
    (
        "cleanup walks the directory instead of the manifest",
        "internal/manifest/read.go",
        "func (f File) claimed() bool { return !f.Failed && f.Materialized }",
        "func (f File) claimed() bool { return true }",
        "TestCleanupDoesNotRemoveAFileTheRunNeverPutOnTheDisk",
    ),
    (
        # The condition is kept and disabled rather than replaced by a
        # constant. Replacing it orphans the flag variable, the tree stops
        # compiling, and the run reads as caught while proving nothing - which
        # is exactly what the build check now refuses.
        "cleanup deletes without being asked",
        "internal/cli/cleanup.go",
        "if !*yes {",
        "if !*yes && false {",
        "TestCleanupWithoutYesRemovesNothing",
    ),
    (
        "cleanup removes a file whose content it does not recognise",
        "internal/audit/cleanup.go",
        "return c.Disposition == Ready || (force && c.Disposition == Changed)",
        "return true",
        "TestCleanupLeavesAChangedFileAloneUnlessForced",
    ),
    (
        # The direction that breaks a script rather than a disk: a file that
        # was already gone counted as a leftover makes the second run fail.
        "a file already gone counts as left behind",
        "internal/audit/cleanup.go",
        "Blocked: c.Disposition != Absent,",
        "Blocked: true,",
        "TestCleanupRunTwiceIsNotAnError",
    ),
    (
        # Removing a name is not destroying a file, and a hard link is the case
        # that tells the two apart. Emptying the file first leaves the name gone
        # either way, so every other cleanup test stays green while somebody's
        # data disappears through a second name the tool never looked at.
        "cleanup empties a file instead of only unlinking it",
        "internal/audit/cleanup.go",
        "if err := os.Remove(full); err != nil {",
        "if err := os.Truncate(full, 0); err != nil {",
        "TestCleanupUnlinksOurNameWithoutDestroyingWhatIsBehindAHardLink",
    ),
    (
        # Nothing read the history until 2026-08-04. Commit messages, branch
        # names and every version of every file are as public as the code, and
        # deleting a file does not take it back.
        "the scan for private content stops looking for an account path",
        "internal/guard/privatecontent_test.go",
        '{"a path inside somebody\'s Windows profile", regexp.MustCompile(`(?i)[A-Za-z]:[\\\\/]{1,2}Users[\\\\/]`)},',
        '{"a path inside somebody\'s Windows profile", regexp.MustCompile(`(?i)ZZnevermatchesZZ`)},',
        "TestTheScanForPrivateContentCanActuallyFindIt",
    ),
    (
        # The scan has to reach the whole repository. Run from the directory
        # the test lives in, git ls-files answers about that directory alone -
        # measured 2026-08-04, it read a handful of files and called the tree
        # clean.
        "the file scan reads only the directory the test sits in",
        "internal/guard/privatecontent_test.go",
        "cmd.Dir = repoRoot(t)",
        "cmd.Dir = \".\"",
        "TestNoTrackedFileCarriesPrivateContent",
    ),
    (
        # The rule used to be about dashes and semicolons alone, and two things
        # walked past it: the red circle this project marks warnings with in its
        # own documents, which had reached a comment in internal/core, and a
        # typographic ellipsis in internal/guard. Both found 2026-08-04 by
        # pulling all 5532 comment lines out of the tree and looking for
        # anything above ASCII - a question no rule was asking.
        "a symbol from the project's own notes reaches a comment that ships",
        "internal/core/records.go",
        "// The cut lands on a character boundary, not on a byte.",
        "// The cut lands on a character boundary \U0001f534, not on a byte.",
        "TestProseInTheRepositoryUsesFlatHyphensAndNoSemicolons",
    ),
    (
        # Asking is not a mistake. The same class as --help ending with 2: the
        # exit code guard stays green either way, because it asks whether a
        # code is in the table and not whether it is the right one.
        "asking for the licence is treated as a mistyped command",
        "internal/cli/commands.go",
        'Aliases: []string{"--license", "--licence", "licence"},',
        'Aliases: []string{"--license", "--licence"},',
        "TestAskingForTheLicenceIsAnsweredAndEndsWithZero",
    ),
    (
        "the manifest goes even though a file it lists is still there",
        "internal/cli/cleanup.go",
        "if blocked > 0 {\n\t\tfor i, p := range run.record {",
        "if false {\n\t\tfor i, p := range run.record {",
        "TestCleanupRemovesTheManifestOnlyWhenAskedAndOnlyWhenEverythingElseWent",
    ),
    (
        "the manifest is removed without being asked for",
        "internal/cli/cleanup.go",
        "if *withManifest {",
        "if *withManifest || true {",
        "TestCleanupRemovesWhatTheManifestListsAndNothingElse",
    ),
    (
        "verify never looks at content, so an edited file passes",
        "internal/audit/audit.go",
        "if got.sum != f.SHA256 {",
        "if false {",
        "TestVerifyCatchesAMissingAnExtraAndAChangedFile",
    ),
    (
        # A failed entry describes a file the run reported as not produced.
        # Claiming it would turn the manifest's own honesty into a false alarm.
        "verify counts a file that was never written as missing",
        "internal/manifest/read.go",
        "func (f File) claimed() bool { return !f.Failed && f.Materialized }",
        "func (f File) claimed() bool { return f.Materialized }",
        "TestVerifyDoesNotGoLookingForFilesTheRunSaidItNeverWrote",
    ),
    (
        "verify treats the manifest itself as a file nobody asked for",
        "internal/audit/audit.go",
        "if seen[p] || filepath.Base(p) == skip || (c.Instructions != \"\" && filepath.Base(p) == c.Instructions) {",
        "if seen[p] || (c.Instructions != \"\" && filepath.Base(p) == c.Instructions) {",
        "TestVerifyDoesNotReportTheManifestAsAnExtraFile",
    ),
    (
        "a manifest from an unreadable schema is acted on anyway",
        "internal/manifest/manifest.go",
        "if got != want {",
        "if got != want && false {",
        "TestVerifyRefusesAManifestFromASchemaItCannotRead",
    ),
    (
        # Found on 2026-08-03, after the textual containment check was already
        # in place. "jn/VICTIM.txt" holds no climb, so the text passed - and a
        # junction called "jn" took cleanup --yes --force one directory up,
        # exit code 0. docs/SECURITY.md section 2.4 carried the rule already,
        # marked NOT VERIFIED, and it was right.
        "a link inside the directory is followed out of it again",
        "internal/audit/audit.go",
        "if b.Escapes(full) {",
        "if b.Escapes(full) && false {",
        "TestCleanupDoesNotFollowALinkOutOfTheDirectory",
    ),
    (
        # Named against the linked-directory guard rather than against an
        # escape guard, and the first attempt got that wrong. Resolving the
        # base only changes the answer when the output directory is itself a
        # link: without it, Rel compares a link against its target and every
        # ordinary file in that directory reads as an escape. The escape guards
        # use a plain directory, so they stayed green and the runner said so.
        #
        # Re-pointed on 2026-08-20 when the boundary stopped being resolved per
        # entry. The named test had to change with it, and the reason is worth
        # keeping: the quick reading now answers a plain file in a linked
        # directory without ever consulting the resolved boundary, so
        # TestADirectoryReachedThroughALinkStillWorks stayed green under this
        # mutation. The resolved boundary is only load bearing where the quick
        # reading declines - a redirection below a directory that is itself
        # reached through a link - and that is the shape the guard below builds.
        "the directory is compared as written instead of as it resolves",
        "internal/core/filename.go",
        "	r, err := resolveAsFarAsItExists(dir)",
        "	r, err := filepath.Abs(dir)",
        "TestALinkInsideTheDirectoryPointingBackInsideItIsNotAnEscape",
    ),
    (
        # Measured on Windows 2026-08-03: two targets asking for report.txt and
        # REPORT.TXT ended with exit 0, one file on the disk and two entries in
        # the manifest, and verify then failed on the tool's own output.
        "two names differing only in case stop counting as one",
        "internal/core/foldname.go",
        "return cases.Fold().String(norm.NFC.String(name))",
        "return norm.NFC.String(name) + cases.Fold().String(\"\")",
        "TestTwoFilesDifferingOnlyInCaseAreRefused",
    ),
    (
        # The other direction. Comparing without case is not comparing without
        # looking - report_a and REPORT_B are two files everywhere.
        "the collision check starts refusing names that are not the same",
        "internal/core/foldname.go",
        "return cases.Fold().String(norm.NFC.String(name))",
        "return cases.Fold().String(norm.NFC.String(name[:1]))",
        "TestNamesThatDifferByMoreThanCaseStillWork",
    ),
    (
        # Measured on macOS 26.5.1, APFS, arm64, 2026-08-04: two targets asking
        # for cafe.txt with the accent composed and decomposed ended with exit
        # 0, one file on the disk, two entries in the manifest, and verify then
        # failing on the tool's own output. The same shape as the case defect,
        # reached by spelling a letter the other way.
        #
        # The replacement keeps norm referenced. Dropping the call outright
        # orphans the import, Go refuses to build, and a mutation that does not
        # compile proves nothing - it reports BROKEN.
        "two spellings of one accented name stop counting as one",
        "internal/core/foldname.go",
        "return cases.Fold().String(norm.NFC.String(name))",
        "return cases.Fold().String(name) + norm.NFC.String(\"\")",
        "TestTwoNamesDifferingOnlyInUnicodeNormalizationAreRefused",
    ),
    (
        # The other direction. An accent is ordinary input - only a pair that
        # collides is a problem, and refusing every accented name would satisfy
        # the rule above while making the tool worse.
        "the collision check starts refusing accented names that do not collide",
        "internal/core/foldname.go",
        "return cases.Fold().String(norm.NFC.String(name))",
        "return cases.Fold().String(norm.NFC.String(name[:1]))",
        "TestAccentedNamesThatDoNotCollideStillWork",
    ),
    (
        # Measured on 2026-08-04: a recipe saved as cp1250 was accepted and the
        # file arrived with four replacement characters in its name.
        "a recipe in any encoding is read as best it can be",
        "internal/recipe/recipe.go",
        "if !utf8.Valid(src) {",
        "if !utf8.Valid(src) && false {",
        "TestARecipeThatIsNotUTF8IsRefused",
    ),
    (
        # And the other way: refusing everything would satisfy that guard.
        "the encoding check refuses files that are perfectly good UTF-8",
        "internal/recipe/recipe.go",
        "if !utf8.Valid(src) {",
        "if utf8.Valid(src) {",
        "TestARecipeInUTF8KeepsItsLetters",
    ),
    (
        # Measured on 2026-08-04: "a:b.txt" accepted on Linux, refused on
        # Windows, from one recipe - and "AB:c.txt" left an empty file called
        # AB behind while reporting the file as not produced.
        "a colon in a name is left to the local machine to interpret",
        "internal/engine/filename.go",
        'case strings.Contains(name, ":"):',
        'case strings.Contains(name, ":") && false:',
        "TestANameIsJudgedTheSameWayOnEverySystem",
    ),
    (
        "the manifest records a local time, so two machines describe one run differently",
        "internal/manifest/manifest.go",
        "GeneratedAt:     time.Now().UTC().Format(time.RFC3339),",
        "GeneratedAt:     time.Now().Format(time.RFC3339),",
        "TestTheRecordedTimeDoesNotDependOnTheLocalZone",
    ),
    (
        # O45. The rule binding width and height lived in the generator and in
        # a sentence of prose, so "tfg formats png" offered 20000 by 20000 and
        # the run refused the pair. A window builds its fields from the machine
        # readable list, which had nothing in it to build from.
        "the joint limit stops reaching anything that is not prose",
        "internal/describe/format.go",
        "Properties: PropertiesOf(d.Properties), JointLimits: jointsOf(d),",
        "Properties: PropertiesOf(d.Properties),",
        "TestTheJointLimitReachesMachineOutput",
    ),
    (
        # Found on 2026-08-03 by asking for exactly what the tool printed.
        # pdf, wav and zip advertised a minimum they then refused, because the
        # registry number is the structural floor with no label and the label
        # is on unless it is turned off.
        "the minimum on screen goes back to a number the tool refuses",
        "internal/cli/formats.go",
        "\t\td.ID, d.Fidelity, d.Determinism, core.ExactBytes(describe.SmallestAccepted(d)))",
        "\t\td.ID, d.Fidelity, d.Determinism, core.ExactBytes(d.MinBytes()))",
        "TestTheMinimumThisToolPrintsIsASizeItAccepts",
    ),
    (
        # The other direction. A number well above the real floor would satisfy
        # the guard above while telling somebody they cannot ask for a file
        # they can have.
        "the minimum on screen sits above the smallest size that works",
        "internal/format/format.go",
        "\t\treturn d.MinBytes()\n\t}\n\treturn p.Bytes\n}",
        "\t\treturn d.MinBytes()\n\t}\n\treturn p.Bytes + 1\n}",
        "TestTheMinimumThisToolPrintsIsTheSmallestItAccepts",
    ),
    # Not listed: weakening the shape counter in TestAnSVGDrawingCarriesRealShapes
    # back to counting an empty text element. The runner reported NOT CAUGHT and
    # was right - every size that guard now walks holds real text, so the
    # weakening changes no verdict. The input that would expose it was 193 B,
    # and that size stopped existing with the fix above. Same shape as O25: the
    # runner proving a repair rather than finding a hole.
    (
        # Found by audit on 2026-08-03. "--size 1e5" quietly meant 100000 bytes
        # while a recipe refuses "1_000" for the opposite reason, and the
        # difference fell out of ParseFloat being permissive rather than out of
        # a decision.
        "a size goes back to accepting any spelling ParseFloat takes",
        "internal/core/size.go",
        "if !plainDecimal(digits) {",
        "if !plainDecimal(digits) && false {",
        "TestASizeIsWrittenTheWayAPersonWritesIt",
    ),
    (
        "the recorded command splits an argument that holds a space",
        "internal/cli/cli.go",
        "out = append(out, quoteArg(withoutSecret(a, afterSet, secrets)))",
        "out = append(out, withoutSecret(a, afterSet, secrets))",
        "TestTheRecordedCommandCanBeRunAgain",
    ),
    (
        # The temporary file is created with os.Create, which truncates, and
        # the collision check only ever looked at the name a file ends up with.
        "the name a file is written through is not checked for a collision",
        "internal/engine/preflight.go",
        "if hit, onDisk := taken.holds(temp, tempNameFor(f.Name)); hit {",
        "if hit, onDisk := taken.holds(temp, tempNameFor(f.Name)); hit && false {",
        "TestAFileUnderTheTemporaryNameIsNotWrittenOver",
    ),
    (
        # "tfg generate --json | head" is the ordinary way this happens, and
        # the error was dropped on the floor.
        "a manifest that never reached standard output is reported as a success",
        "internal/cli/record.go",
        "\tcase err == nil:\n\t\treturn ExitOK\n",
        "\tcase err == nil || sent.err != nil:\n\t\treturn ExitOK\n",
        "TestAManifestThatCannotReachStandardOutputIsNotASuccess",
    ),
    (
        # What this proves and what it does not, because the difference matters
        # here. It proves the guard is live: with a mapping accepted as a single
        # value, a wrong shape stops being refused as a recipe problem and gets
        # judged as content instead, and the guard says so.
        #
        # It does NOT reproduce the original defect, and no compiling mutation
        # can. That defect was the parser answering for a typed field, so
        # recreating it means changing a field back from scalar to string - and
        # that does not compile, which the runner reports as BROKEN and which
        # proves nothing. Measured on 2026-08-20 rather than assumed.
        "a mapping passes as a single value, so a wrong shape is judged as content",
        "internal/recipe/scalar.go",
        'if !s.single() {\n\t\treturn "", false',
        'if !s.single() && false {\n\t\treturn "", false',
        "TestNoRecipeKeyAnswersWithTheWordsOfTheParser",
    ),
    (
        # The formatter writes through a temporary name so that a process
        # ending mid write does not leave a recipe at half its length.
        "settling a recipe leaves the temporary file beside it",
        "internal/core/replace.go",
        "if err := os.Rename(tmp, path); err != nil {",
        "if err := error(nil); err != nil {",
        "TestSettlingARecipeLeavesNothingBesideIt",
    ),
    (
        # Found by audit on 2026-08-03. "--count -5" was reported as "asks for
        # 0 files", because anything below one built an empty list and the
        # planner then described the list rather than the request.
        "a count below one is described by the empty list it produces",
        "internal/cli/generate.go",
        'if given["count"] && g.count < 1 {',
        'if given["count"] && g.count < 1 && false {',
        "TestACountBelowOneIsReportedWithTheNumberThatWasWritten",
    ),
    (
        # Two messages for one fault, the first saying "there is nothing at
        # that path" about a path with something at it.
        "pointing the output at a file falls through to the system message",
        "internal/engine/preflight.go",
        "if info, err := os.Stat(opt.OutDir); err == nil && !info.IsDir() {",
        "if info, err := os.Stat(opt.OutDir); err == nil && !info.IsDir() && false {",
        "TestOutPointingAtAFileSaysSoOnce",
    ),
    (
        # The same class closed for declared ranges on 2026-08-03, surviving one
        # layer deeper: the declaration bounds each side on its own and cannot
        # express a limit on the two multiplied, so this ended with 1.
        # This one targets the sentence rather than the type. Wrapping the
        # error to change its class does not compile - the struct literal
        # cannot be closed by a swap of one line - and the runner reported
        # BROKEN, which proves nothing. The exit code half of that guard rides
        # on the classify mutation listed further up, which turns every
        # PropertyValueError back into a RUNTIME ending.
        "the refusal stops saying which limit the two settings ran into",
        "internal/format/png/png.go",
        'Unit: "megapixels", Per: 1_000_000,',
        'Unit: "", Per: 1_000_000,',
        "TestAPictureTooLargeToHoldIsTheCallersRequest",
    ),
    (
        "the format list stops admitting the limit on two settings at once",
        "internal/cli/formats.go",
        "for _, j := range d.JointLimits {\n\t\tfmt.Fprintf(out,",
        "for _, j := range d.JointLimits[:0] {\n\t\tfmt.Fprintf(out,",
        "TestTheFormatListAdmitsTheLimitOnTwoSettingsAtOnce",
    ),
    (
        # The command line could not state a reason at all, so a run driven by
        # flags could never fill the category the closed list exists to count.
        "the reason a flag states never reaches the manifest",
        "internal/cli/generate.go",
        "\t\tNotes:         g.notes,",
        "\t\tNotes:         engine.Notes{SendAs: g.notes.SendAs, Expected: g.notes.Expected},",
        "TestTheCommandLineCanStateWhyAnOutcomeIsExpected",
    ),
    (
        "the command line stops checking the reason against the closed list",
        "internal/cli/generate.go",
        'if g.notes.ExpectedReason != "" && !recipe.KnownReason(g.notes.ExpectedReason) {',
        'if g.notes.ExpectedReason != "" && !recipe.KnownReason(g.notes.ExpectedReason) && false {',
        "TestAReasonNobodyRecognisesIsRefusedOnBothSurfaces",
    ),
    (
        "a reason with no outcome is carried into the manifest describing nothing",
        "internal/cli/generate.go",
        'if g.notes.ExpectedReason != "" && g.notes.Expected == "" {',
        'if g.notes.ExpectedReason != "" && g.notes.Expected == "" && false {',
        "TestAReasonWithNoOutcomeIsRefused",
    ),
    (
        # Found by fuzzing on 2026-08-03, by a target written that day. The
        # printer in the dependency is not faithful for everything the parser
        # takes: "*0000000 : 000" prints as something that does not parse. With
        # this check gone, "recipe fmt -w" replaces the user's file with it and
        # reports success.
        "the formatter hands back a shape it never read back",
        "internal/recipe/canonical.go",
        "again, err := oneDocument(withoutBOM(out), name)",
        "again, err := oneDocument(withoutBOM(src), name)",
        "TestTheFormatterNeverWritesAFileItCannotReadBack",
    ),
    (
        # The other direction. A check that refuses everything would satisfy
        # the guard above and stop the formatter working at all.
        "the formatter refuses every file it is given",
        "internal/recipe/canonical.go",
        "if again.String() != string(out) {",
        "if again.String() == string(out) {",
        "TestAnOrdinaryRecipeStillSettlesAndStaysSettled",
    ),
    (
        # Found by tools/probes/hard-kill-probe.py on 2026-08-03. Three runs
        # killed with taskkill /F left one of these every time, and verify
        # called it "extra" - a word that says nothing about a file this tool
        # wrote itself, in a directory cleanup will never touch.
        "our own leftover is reported as a file we know nothing about",
        "internal/audit/audit.go",
        # Same reason as the entry about the second marker: the case list moved
        # onto three lines on 2026-09-07, so this takes the first of them.
        "core.IsPartialName(base)",
        "core.IsPartialName(base) && false",
        "TestALeftoverFromAKilledRunIsNamedForWhatItIs",
    ),
    (
        # The other direction. Calling everything a leftover would satisfy the
        # guard above and tell somebody their own file was ours.
        "somebody else's file is described as our leftover",
        "internal/audit/audit.go",
        'return Extra, ""',
        'return Leftover, ""',
        "TestAFileNobodyAskedForIsStillReportedAsExtra",
    ),
    (
        # The junction is the case the symbolic link guard could not see.
        # EvalSymlinks returns a junction unchanged and reports no error, so the
        # comparison said "inside" while the filesystem went elsewhere - and the
        # suite was green while the escape still worked. Measured 2026-08-03.
        "an unresolved reparse point is walked through rather than refused",
        "internal/core/filename.go",
        "if fi.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {",
        "if fi.Mode()&os.ModeSymlink != 0 {",
        "TestCleanupDoesNotFollowAJunctionOutOfTheDirectory",
    ),
    (
        "verify walks through a junction instead of refusing it",
        "internal/core/filename.go",
        "return crossesUnresolvedLink(b.resolved, rel)",
        "return false",
        "TestVerifyDoesNotFollowAJunctionOutOfTheDirectory",
    ),
    (
        "verify reports a clean directory instead of refusing an entry that leaves it",
        "internal/audit/audit.go",
        "p, err := resolved(b, f.Path)\n\t\tif err != nil {\n\t\t\treturn nil, err\n\t\t}",
        "p, err := resolved(b, f.Path)\n\t\tif err != nil {\n\t\t\treturn full, nil\n\t\t}",
        "TestVerifyDoesNotFollowALinkOutOfTheDirectory",
    ),
    (
        # The quick reading added on 2026-08-20 can only ever answer "inside".
        # That is the safety property the whole change rests on: it cannot
        # wrongly refuse, only wrongly accept - so this is the mutation that
        # matters, and it makes it accept a junction.
        "the quick reading accepts a redirection below the directory",
        "internal/core/filename.go",
        "&& !crossesUnresolvedLink(b.resolved, rel) {",
        "&& true {",
        "TestTheDirectoryMayBeNamedWithARelativePath",
    ),
    (
        "the quick comparison uses the directory as typed rather than its absolute spelling",
        "internal/core/filename.go",
        "filepath.Rel(b.abs,",
        "filepath.Rel(b.named,",
        "TestTheCheapComparisonUsesTheAbsoluteSpellingOfTheDirectory",
    ),
    (
        # Same class: right answers, cost back. Resolving the boundary inside
        # the loop is what observation O117 measured at two thirds of a verify
        # on Windows. The mutation keeps "boundary" in use so the package still
        # compiles - a mutation that does not build proves nothing.
        "the boundary is worked out again for every entry",
        "internal/audit/audit.go",
        "		p, err := resolved(b, f.Path)",
        "		p, err := resolved(core.NewBoundary(b.Dir()), f.Path)",
        "TestTheBoundaryIsWorkedOutOncePerPassAndNotOncePerEntry",
    ),
    (
        # The other direction, and it matters more here than usual: people keep
        # fixtures on redirected paths, so refusing every link would break an
        # ordinary setup. Two things had to be right for this to pass - the
        # walk resolves its root, and the manifest claim survives Go's O_EXCL
        # lying on a reparse point.
        "the walk stops resolving the directory it was pointed at",
        "internal/audit/walk.go",
        "if resolved, err := filepath.EvalSymlinks(dir); err == nil {",
        "if resolved, err := filepath.EvalSymlinks(dir); err != nil {",
        "TestADirectoryReachedThroughALinkStillWorks",
    ),
    (
        # Found by audit on 2026-08-03. "--name trailing." finished with exit 0,
        # the file landed as "trailing", and verify then reported the tool's own
        # output as wrong.
        "a name the system stores differently is accepted again",
        "internal/engine/filename.go",
        'case strings.HasSuffix(name, ".") || strings.HasSuffix(name, " "):',
        'case (strings.HasSuffix(name, ".") || strings.HasSuffix(name, " ")) && false:',
        "TestANameTheSystemWouldNotStoreVerbatimIsRefused",
    ),
    (
        # The other direction. Refusing every name holding a dot would satisfy
        # the guard above and refuse invoice.txt.
        "the name rule spreads from the last character to the whole name",
        "internal/engine/filename.go",
        'strings.HasSuffix(name, ".") ||',
        'strings.Contains(name, ".") ||',
        "TestAnOrdinaryNameWithADotOrASpaceStillWorks",
    ),
    (
        "Load holds a manifest of any size whole",
        "internal/manifest/manifest.go",
        "if int64(len(raw)) <= MaxBytes {",
        "if len(raw) >= 0 {",
        "TestLoadKeepsTheCeilingOnAWholeDocumentAndReadClaimsHasNone",
    ),
    (
        # Found by audit on 2026-08-03. Measuring an archive meant building it,
        # and building it meant running every generator inside, two or three
        # times over - so --dry-run on a 256 MB archive cost 960 ms against a
        # 56 ms baseline, and one with large declared contents never returned.
        #
        # This mutation restores that path, so it is one of the slower entries
        # here. It has to run to completion to be caught.
        #
        # Recorded honestly: the size guards go red on it as well, because
        # generating the contents while also adding them arithmetically counts
        # them twice. So this proves the cost guard runs, not that it is the
        # only thing standing between us and the defect. What it alone would
        # catch is a future change that keeps the sizes right and adds a second
        # full pass - and no single swap expresses that.
        "measuring an archive generates everything inside it again",
        "internal/format/zip/zip.go",
        "\t\tif withContents {\n\t\t\tif err := c.Desc.Generator.Write(ctx, entry, c.Plan); err != nil {",
        "\t\tif true {\n\t\t\tif err := c.Desc.Generator.Write(ctx, entry, c.Plan); err != nil {",
        "TestPlanningAContainerDoesNotGenerateWhatItHolds",
    ),
    (
        # Found by audit on 2026-08-03. Before the ceiling existed this reached
        # make([]int64) and panicked with a Go stack trace under exit code 2.
        "the flag path stops asking whether the count can be planned",
        "internal/cli/generate.go",
        "if int64(g.count) > core.MaxFilesPerRun {",
        "if int64(g.count) > core.MaxFilesPerRun && false {",
        "TestAnImpossibleFileCountIsRefusedRatherThanAllocated",
    ),
    (
        # The recipe reader took the worse of the two failures: it grew the list
        # one entry at a time and reached a 13 GB allocation. Since O302 the
        # mutated count reaches no allocation - the run's ceiling turns the same
        # recipe away and builds no list - so the guard asks which refusal it got.
        "the recipe reader stops asking whether the count can be planned",
        "internal/recipe/target.go",
        # Carries the line under it since 2026-08-20. The container entry gained
        # the same ceiling that day, so this pattern stopped being unique - and
        # an ambiguous pattern is how a mutation quietly starts proving a
        # different guard than the one it names. The two are told apart by which
        # address they build: `where` for the target, `at` for the entry.
        "case n > core.MaxFilesPerRun:\n\t\tp.add(where.of(\"count\")",
        "case n > core.MaxFilesPerRun && false:\n\t\tp.add(where.of(\"count\")",
        "TestAnImpossibleFileCountInARecipeIsRefused",
    ),
    (
        # Expected verdict: CAPPED, for the same reason its sibling above is -
        # the mutation removes the refusal, so the reader does the thing the
        # refusal existed to prevent and allocates until the runner stops it.
        # Measured on 2026-08-20 with try-one.py: stopped at 4.1 GB. Without the
        # mutation the same recipe is refused in milliseconds, and that
        # difference is the proof this entry carries.
        "the container entry stops asking whether its count can be planned",
        "internal/recipe/contains.go",
        "case n > core.MaxFilesPerRun:\n\t\t\t\tp.add(at.of(\"count\")",
        "case n > core.MaxFilesPerRun && false:\n\t\t\t\tp.add(at.of(\"count\")",
        "TestAnImpossibleFileCountInsideAContainerIsRefused",
    ),
    (
        # Asked of the engine directly since O302. The recipe reader counts the
        # run first, so the guard asking validate about pieces never reached
        # this line again.
        "the ceiling is applied per target, so writing the number out in pieces gets past it",
        "internal/engine/plan.go",
        "totalFiles += len(t.Sizes)",
        "totalFiles = len(t.Sizes)",
        "TestTheEngineCountsTheWholeRunOfTargetsHandedToItDirectly",
    ),
    (
        # The same break on the reader's side (O302): the targets before this
        # one are forgotten, so twelve of 90 000 pass one at a time.
        "the recipe reader counts each target against the run's ceiling alone",
        "internal/recipe/recipe.go",
        "planned = min(planned+files, core.MaxFilesPerRun+1)",
        "planned = min(files, core.MaxFilesPerRun+1)",
        "TestTheCeilingCountsTheWholeRunNotOneTarget",
    ),
    (
        # Asked beside another problem of the recipe, so the engine never runs
        # and cannot stand in for the reader - which it does for every guard
        # asking validate about the ceiling alone.
        "the recipe reader stops refusing a run past the ceiling",
        "internal/recipe/recipe.go",
        "if room >= 0 && files > room {",
        "if false && room >= 0 && files > room {",
        "TestARunPastTheCeilingIsReportedBesideTheRecipesOtherProblems",
    ),
    (
        "the run's ceiling refuses a run of exactly a million",
        "internal/recipe/recipe.go",
        "if room >= 0 && files > room {",
        "if room >= 0 && files >= room {",
        "TestTheRunCeilingSitsExactlyAtAMillion",
    ),
    (
        # The engine's address: the merged list, preset's targets first.
        "the run's ceiling names the target by the merged list rather than the file",
        "internal/recipe/recipe.go",
        "crossedAt = at(t.ID).of(KeyCount)",
        "crossedAt = targetSpot(i, t.ID).of(KeyCount)",
        "TestTheTargetThatCrossesTheRunCeilingIsPlacedInTheFile",
    ),
    (
        "the run's ceiling marks the size of the batch that crossed it rather than its count",
        "internal/recipe/recipe.go",
        "crossedAt = at(t.ID).of(KeyCount)",
        "crossedAt = at(t.ID).of(KeySize)",
        "TestARefusalAboutTheWholeRunMarksTheBatchThatCausedIt",
    ),
    (
        # Review of #219: the running total where the run crossed is what both
        # layers said, and ten targets of a million were told two million.
        "the run's ceiling says the files up to the target that crossed it rather than the whole run's",
        "internal/recipe/recipe.go",
        "p.add(crossedAt, core.TooManyFilesInRun(asked, len(raw.Targets)),",
        "p.add(crossedAt, core.TooManyFilesInRun(int64(planned), len(raw.Targets)),",
        "TestTheRunCeilingSaysWhatTheWholeRunAsksFor",
    ),
    (
        "a target past the run's ceiling has its list built before it is refused",
        "internal/recipe/target.go",
        "\tif count > room {\n\t\tbuilt = 0\n\t}",
        "\tif false {\n\t\tbuilt = 0\n\t}",
        "TestATargetPastTheRunCeilingIsNotBuilt",
    ),
    (
        # In core since the review of #219, which named the reader's own copy of
        # engine.Uniform. Both now take this one.
        "a target's list of sizes is grown one file at a time again",
        "internal/core/size.go",
        "\tout := make([]int64, n)\n\tfor i := range out {\n\t\tout[i] = bytes\n\t}",
        "\tvar out []int64\n\tfor range n {\n\t\tout = append(out, bytes)\n\t}",
        "TestATargetsListOfSizesIsReservedAtItsLength",
    ),
    (
        # The other direction. A ceiling low enough to refuse ordinary work
        # would satisfy every guard above and break the tool for everybody.
        "the ceiling drops to something a real run would meet",
        "internal/core/limits.go",
        "const MaxFilesPerRun = 1_000_000",
        "const MaxFilesPerRun = 10",
        "TestAnOrdinaryFileCountStillWorks",
    ),
    (
        # This one never crashed, which is why it is the dangerous one: the sum
        # wrapped negative, the free space check found the disk big enough, and
        # the run started writing.
        "the byte total may wrap again and satisfy the free space check",
        "internal/core/limits.go",
        "if total > math.MaxInt64-size {",
        "if total > math.MaxInt64-size && false {",
        "TestATotalThatDoesNotFitIsRefused",
    ),
    (
        "a boundary set with no room above the limit wraps instead of being refused",
        "internal/core/size.go",
        "if limit == math.MaxInt64 {",
        "if limit == math.MaxInt64 && false {",
        "TestABoundaryThatCannotHoldItsOwnSetIsRefused",
    ),
    (
        # Found by audit on 2026-08-03. Before the check existed, an entry with
        # the path "../VICTIM.txt" and cleanup --yes --force removed a file
        # above the output directory and ended with exit code 0.
        "a manifest entry may climb out of the directory again",
        "internal/core/filename.go",
        'strings.HasPrefix(cleaned, "../"):',
        'strings.HasPrefix(cleaned, "../") && false:',
        "TestTheTextualContainmentCheckCatchesEveryWrittenClimb",
    ),
    (
        "the manifest is read without asking where its entries point",
        "internal/manifest/manifest.go",
        "\tif escaped != nil {\n\t\treturn escaped\n\t}\n",
        "\tif escaped != nil && false {\n\t\treturn escaped\n\t}\n",
        "TestLoadingAManifestRefusesAnEntryThatClimbsOut",
    ),
    (
        # Measured on Windows before the fix: an absolute path came out as
        # "unreachable" because filepath.Join mangled it, which is the right
        # outcome reached by accident and only while the volume differs.
        "an absolute path in a manifest is resolved rather than refused",
        "internal/core/filename.go",
        "if hasVolumeName(unified) {",
        "if hasVolumeName(unified) && false {",
        "TestAManifestPathIsNeverAbsolute",
    ),
    (
        # The other direction. Refusing every path with a separator would
        # satisfy the three guards above and quietly break grouped output,
        # which nobody would notice until somebody used it.
        "the containment check starts refusing paths that stay inside",
        "internal/core/filename.go",
        'case cleaned == ".":',
        'case cleaned == ".", strings.Contains(cleaned, "/"):',
        "TestAManifestPathMayStillNameASubdirectory",
    ),
    (
        # The other direction of the door, so shutting it on everything is not
        # a way to pass.
        "the door refuses a manifest naming a file in a subdirectory",
        "internal/manifest/manifest.go",
        "problem := core.ContainmentProblem(p)",
        "problem := core.ContainmentProblem(\"../\" + p)",
        "TestLoadingAManifestAcceptsAnEntryInASubdirectory",
    ),
    (
        # And of the textual check itself. The prefix is emptied rather than
        # shortened to a dot: none of the ordinary names in that guard begins
        # with one, so shortening it refused nothing and proved nothing.
        "the textual check starts refusing paths that stay inside",
        "internal/core/filename.go",
        'case cleaned == "..", strings.HasPrefix(cleaned, "../"):',
        'case cleaned == "..", strings.HasPrefix(cleaned, ""):',
        "TestTheTextualContainmentCheckLetsOrdinaryPathsThrough",
    ),
    (
        "a path before the flags stops being accepted",
        "internal/cli/opening.go",
        "case leading != \"\" && o.NArg() == 0:",
        "case false:",
        "TestAPathIsAcceptedBeforeOrAfterTheFlags",
    ),
    (
        "a byte order mark is left in, so the first key reads as a typo",
        "internal/recipe/canonical.go",
        "for strings.HasPrefix(out, bom) {",
        "for strings.HasPrefix(out, bom) && false {",
        "TestARecipeCarryingAByteOrderMarkIsRead",
    ),
    (
        # The regression this replaced: counting raw documents makes a document
        # out of a comment before a leading "---", so one recipe reads as two
        # and a file somebody had every reason to write is turned away.
        "documents are counted raw again, so one recipe reads as two",
        "internal/recipe/canonical.go",
        "if d.Body == nil || d.Body.Type() == ast.CommentType {",
        "if (d.Body == nil || d.Body.Type() == ast.CommentType) && false {",
        "TestOneRecipeIsAcceptedWhateverSeparatorsSurroundIt",
    ),
    (
        # The sharp one: the reader keeps its check, only the formatter loses
        # it. That is the exact shape of the bug this replaced - fmt laid out a
        # two recipe file and ended 0, and --check then called it clean.
        "the formatter stops checking and drifts away from the reader",
        "internal/recipe/canonical.go",
        "f, err := oneDocument(withoutBOM(src), name)",
        "f, err := parser.ParseBytes(withoutBOM(src), parser.ParseComments)",
        "TestTheFormatterRefusesTheSameFileTheReaderRefuses",
    ),
    (
        "a boundary gives three identical sizes instead of consecutive ones",
        "internal/core/size.go",
        "return []int64{limit - 1, limit, limit + 1}, nil",
        "return []int64{limit, limit, limit}, nil",
        "TestABoundaryGivesThreeConsecutiveSizesAroundTheLimit",
    ),
    (
        "a boundary beside a size is accepted",
        "internal/recipe/target.go",
        "case rt.Boundary != nil && rt.Size != nil:",
        "case rt.Boundary != nil && rt.Size != nil && false:",
        "TestABoundaryBesideASizeOrACountIsRefused",
    ),
    (
        "a boundary set never reaches below the limit",
        # The guard puts a boundary where WAV cannot deliver the lower edge -
        # once below its minimum, once in the unreachable gap just above it. A
        # set that quietly started at the limit would produce three valid files
        # and the test would never learn that its lower edge was gone.
        "internal/core/size.go",
        "return []int64{limit - 1, limit, limit + 1}, nil",
        "return []int64{limit, limit, limit + 1}, nil",
        "TestABoundaryTheFormatCannotDeliverIsRefusedBeforeAnyFile",
    ),
    (
        "a name carrying a path is accepted, so files land outside the run",
        "internal/engine/filename.go",
        "case strings.ContainsAny(name, `/\\`):",
        "case false:",
        "TestANameThatIsAPathIsRefusedAndNothingEscapes",
    ),
    (
        "the manifest name is not checked, so a manifest lands elsewhere",
        "internal/engine/plan.go",
        "if err := checkFileName(SettingOutputManifest, core.Says(\"engine.TheManifest\", \"the manifest\"), opt.ManifestName); err != nil {",
        "if err := error(nil); err != nil {",
        "TestAManifestNameThatIsAPathIsRefused",
    ),
    (
        "an unknown placeholder is left in the file name",
        "internal/engine/rendername.go",
        'if strings.Contains(name, "{") {',
        "if false {",
        "TestAnUnknownPlaceholderInANameIsRefused",
    ),
    (
        "the declared reason is dropped on the way to the manifest",
        "internal/engine/entry.go",
        "Reason:     f.Target.ExpectedReason,",
        'Reason:     "",',
        "TestTheDeclaredReasonReachesTheManifest",
    ),
    (
        "a reason off the closed list is accepted",
        "internal/recipe/target.go",
        "} else if !reasons[s] {",
        "} else if false {",
        "TestAReasonOffTheClosedListIsRefused",
    ),
    (
        "recipe fmt --check passes whatever it is given",
        "internal/cli/recipecmd.go",
        "if *check {\n\t\tif settled {",
        "if *check {\n\t\tif true {",
        "TestFormattingCommandSettlesAndLeavesASettledFileAlone",
    ),
    (
        "the canonical form gains a stray blank line",
        "internal/recipe/canonical.go",
        "out := []byte(f.String())",
        'out := []byte(f.String() + "\\n")',
        "TestTheCanonicalFormOfARecipeHasNotDrifted",
    ),
    (
        "the closing label shares a baseline with the identity label",
        "internal/format/svgfile/svg.go",
        "`<text x=\"16\" y=\"%d\" font-size=\"13\" fill=\"#333333\">`, h-34",
        "`<text x=\"16\" y=\"%d\" font-size=\"13\" fill=\"#333333\">`, h-16",
        "TestNothingIsPaintedOverTheSVGLabel",
    ),
    # Removed 2026-08-02: "the vocabulary stops being ASCII and the filler cuts
    # a character in half". It was caught before core.AppendFiller learned to
    # cut on a character boundary, and it is NOT CAUGHT after - which is the
    # runner proving the fix rather than a hole. Breaking the guard now needs
    # two changes at once, a non ASCII vocabulary and a byte cut, and that is
    # not one substitution. It moved to provenByProbe with both measurements.
    (
        # Set takes a color.Color interface, so every pixel boxes a colour onto
        # the heap. This is what the code did until 2026-08-02: 786443 objects
        # for one 16 MiB image, while the byte budget beside it stayed green
        # because the boxes are small and short lived.
        "a colour is boxed onto the heap for every pixel",
        "internal/format/pixels/pixels.go",
        "img.SetRGBA(x, y, color.RGBA{",
        "img.Set(x, y, color.RGBA{",
        "TestNoGeneratorHoldsTheWholeFileInMemory",
    ),
    (
        "a goroutine appears outside the files that declare concurrency",
        "internal/core/records.go",
        "shortest := rec.Shortest()",
        "shortest := rec.Shortest()\n\tgo func() {}()",
        "TestConcurrencyStaysWhereItWasPutOnPurpose",
    ),
    (
        # Base 0 asks Go to infer the base from the prefix, which is exactly the
        # rule YAML applied and exactly the defect this type was written to
        # remove: 010 becomes 8 again. Sizes stay right and the exit code stays
        # zero, so nothing but the fidelity guard notices.
        "a padded number is read in the base its prefix suggests",
        "internal/recipe/scalar.go",
        "n, err := strconv.ParseInt(s.text, 10, 64)",
        "n, err := strconv.ParseInt(s.text, 0, 64)",
        "TestANumberInARecipeMeansWhatItLooksLike",
    ),
    (
        # Guessing instead of refusing. A spelling we cannot read becomes zero
        # and the run goes ahead, which is the same silence in the other
        # direction - seed 0x10 would quietly become seed 0.
        "a spelling we cannot read is guessed at instead of refused",
        "internal/recipe/scalar.go",
        "if err != nil {",
        "if err != nil && false {",
        "TestASpellingThatOnlyYAMLCallsANumberIsRefused",
    ),
    (
        # Every file of a target then draws the same size. That still hits the size
        # to the byte and still repeats across runs, so the exact size guard and
        # the determinism guard both stay green while the feature is useless.
        "every file of a range draws the same size",
        "internal/engine/drawsizes.go",
        "r := core.NewRand(core.SizeSeed(targetSeed, i))",
        "r := core.NewRand(core.SizeSeed(targetSeed, 0))",
        "TestARangeIsRepeatableAndStaysInsideItsEnds",
    ),
    (
        # Sizes that depend on how many files were asked for. This is rule 2
        # broken, and it stays invisible until somebody raises a count and every
        # hash below it moves for no reason they can see.
        "the size of a file depends on how many files were asked for",
        "internal/engine/drawsizes.go",
        "r := core.NewRand(core.SizeSeed(targetSeed, i))",
        "r := core.NewRand(core.SizeSeed(targetSeed, i+len(t.Sizes)))",
        "TestRaisingTheCountOfARangeLeavesTheEarlierFilesAlone",
    ),
    (
        # Judged at the wrong end of the range. A range whose low end the format
        # cannot deliver then passes planning, and whether the run works at all
        # depends on what the seed happened to draw.
        "a range is judged at its high end instead of its low end",
        "internal/engine/drawsizes.go",
        "\t\tfirst.Bytes = t.Range.Min",
        "\t\tfirst.Bytes = t.Range.Max",
        "TestARangeIsJudgedByItsLowEndRatherThanByWhatWasDrawn",
    ),
    (
        # Two ways of stating a size then stop being an error and one of them wins
        # in silence. The recipe still produces files of an exact size, so only a
        # guard that asks about the pairing itself notices.
        "two size declarations in one target stop being an error",
        "internal/recipe/target.go",
        "case rt.SizeRange != nil && rt.Size != nil:",
        "case rt.SizeRange != nil && rt.Size != nil && false:",
        "TestTwoSizeDeclarationsInOneTargetAreRefused",
    ),
    (
        # Every archive of the target comes out at the low end of its range. The
        # sizes are still exact, still inside the range and still repeatable, so
        # the only thing that gives it away is that nothing varies.
        "a container range collapses onto its low end",
        "internal/engine/drawsizes.go",
        "span := uint64(t.Range.Max - t.Range.Min)",
        "span := uint64(0)",
        "TestAContainerTakesARangeAndStillHoldsItsContents",
    ),
    (
        # The flag stops drawing and gives every file the low end instead. Both
        # surfaces still work on their own, and they quietly disagree - which is
        # the failure that makes a copied command line untrustworthy.
        "the range flag stops meaning what the range key means",
        "internal/cli/generate.go",
        "lo, hi, err := core.ParseSizeRange(g.sizeRange)",
        "hi, lo, err := core.ParseSizeRange(g.sizeRange)",
        "TestTheRangeFlagAndTheRangeKeyAgree",
    ),
    (
        # Three files at the limit rather than one either side of it. The count is
        # right, the sizes are exact and the whole point of a boundary set is
        # gone.
        "a boundary set from the flag is three files at the limit",
        "internal/cli/generate.go",
        "sizes, err := core.BoundarySizes(limit)",
        "sizes, err := core.BoundarySizes(limit + 1)",
        "TestTheBoundaryFlagGivesTheThreeSizesAroundTheLimit",
    ),

    # TAR.GZ. Its size comes from arithmetic rather than from measuring the
    # structure the way every other format here does, so most of these break the
    # arithmetic in a different place. Each one leaves the tree compiling and
    # the file looking ordinary.
    (
        # The stream closes with an empty stored block that costs five bytes.
        # Drop it from the sum and every archive is five bytes longer than the
        # plan said.
        "the closing stored block is counted twice",
        "internal/format/targz/size.go",
        "return f.base + f.perBlock*blocks + tarLen",
        "return f.base + f.perBlock*(blocks+1) + tarLen",
        "TestTarGzSizeArithmeticSurvivesEveryShape",
    ),
    (
        # One byte above the floor is unreachable without a label, because Go
        # will not emit a zero length comment. Accept it and a file comes out a
        # byte short of what was ordered.
        "the size one byte above the floor stops being refused",
        "internal/format/targz/size.go",
        "\t\tcomment, withExtra, extra, ok := place(label, want)\n\t\tif !ok {",
        "\t\tcomment, withExtra, extra, ok := place(label, want)\n\t\tif !ok && false {",
        "TestTarGzHasExactlyOneGapAboveItsFloor",
    ),
    (
        # When contains decides the size, the label states a measurement of the
        # archive the label is inside, so the two settle against each other.
        # Stop at the first round and the size is whatever the first guess was.
        #
        # Aimed first at the starting value of that loop, by adding one to it,
        # and that stayed GREEN - measured 2026-08-04. The loop converges from
        # any starting point, so it corrects the mutation. Worth knowing about
        # the design rather than about the guard.
        "an archive sized by its contents stops settling with its own label",
        "internal/format/archive/members.go",
        "if measured == size {",
        "if measured == size || true {",
        "TestATarGzDeclaringItsContentsNeedsNoSizeAndTheDryRunIsExact",
    ),
    (
        # Members are numbered per format so two groups of the same format do
        # not both start at 0001. Freeze the number and they collide inside the
        # archive - tar takes two entries under one name without complaint, so
        # nothing but a name check notices.
        "two members of an archive are written under one name",
        "internal/format/archive/members.go",
        "Name: prefix + fmt.Sprintf(\"%s_%04d%s\", g.Format, numbered[g.Format], desc.Extension),",
        "Name: prefix + fmt.Sprintf(\"%s_%04d%s\", g.Format, 1, desc.Extension),",
        "TestTheMembersOfATarGzAreRealFilesOfEveryFormatAsked",
    ),
    (
        # The real defect, put back. ZIP declared entry_size as 8kb and used
        # 4096, so tfg formats printed one answer and generating without the
        # setting gave the other. Both numbers were written by hand in two
        # places and nothing compared them - the declaration is only read for
        # printing. This is that drift, reintroduced by hand.
        "a container goes back to ignoring the default it advertises",
        "internal/format/archive/archive.go",
        "sizeProperty(id, r.Properties, keys.Size, defaultSize)",
        "sizeProperty(id, r.Properties, keys.Size, 4096)",
        "TestADeclaredDefaultIsTheOneTheFormatUses",
    ),
    (
        # The class a file belongs to stops reaching the manifest. Nothing
        # about the file changes, so every other guard stays green and the
        # assertion somebody wanted to write about a whole class has nothing
        # to stand on.
        "the group of a file never arrives in the manifest",
        "internal/engine/entry.go",
        "Group:         f.Target.Group,",
        'Group:         "",',
        "TestAGroupInTheRecipeReachesTheManifest",
    ),
    (
        # The drift that was found on 2026-08-04, put back. validate used to
        # build its own engine targets and left this out, so it planned the
        # numbered names for a boundary set instead of under_1b, at_limit
        # and over_1b - and refused recipes generate accepts.
        "validate goes back to imagining the wrong names for a boundary set",
        "internal/fromrecipe/fromrecipe.go",
        "BoundaryLimit:    t.BoundaryLimit,",
        "BoundaryLimit:    0,",
        "TestValidateAgreesWithGenerateAboutBoundaryNames",
    ),
    (
        # The other half of that pair. Teaching validate to stop imagining
        # names must not turn into teaching it to accept everything, so the
        # reverse case needs its own break: the collision check itself, seen
        # from the command that exists to run it before a commit.
        "two targets heading for one name stop being a collision",
        "internal/engine/names.go",
        "if !clash {",
        "if !clash || true {",
        "TestValidateStillCatchesARealBoundaryCollision",
    ),
    (
        # A preset expanding into something this build will not read. It is
        # the same bytes that eject prints and a run consumes, so a preset
        # that produces an unreadable recipe is one nobody can run and nobody
        # can edit either.
        "a preset expands into a recipe the parser refuses",
        "internal/preset/limitset.go",
        "\t\t\tFormat: s.desc.ID,\n",
        '\t\t\tFormat: s.desc.ID + "x",\n',
        "TestEveryPresetExpandsIntoARecipeThisBuildAccepts",
    ),
    (
        # The flip moved off the limit. Seven files still appear, all of them
        # the right size, and the one statement the preset exists to make is
        # wrong - the file ON the limit is the one people argue about.
        "the file on the limit is expected to be rejected",
        "internal/preset/limitset.go",
        "accept: true})",
        "accept: false})",
        "TestSizeBoundariesPutsTheFlipExactlyAtTheLimit",
    ),
    (
        # PR7 and the rule against silence. A limit too small for the files
        # below it produces part of a set instead of a refusal, and the part
        # that fits is never the part the run was about.
        "a set that cannot be completed is delivered in part",
        "internal/preset/limitset.go",
        "if one.size >= floor {",
        "if one.size >= floor || true {",
        "TestSizeBoundariesRefusesASetItCannotCompleteRatherThanPartOfIt",
    ),
    (
        # The budget somebody plans disk space around. A figure typed beside the
        # code was wrong by a factor of three and a half for three days, so this
        # one is counted from the plan - and an off by one in the counting puts
        # it right back to being a number nothing checks.
        "the budget counts all but one of the files it would write",
        "internal/describe/preset.go",
        "Bytes: engine.TotalBytes(planned), Formats: formats,",
        "Bytes: engine.TotalBytes(planned[:len(planned)-1]), Formats: formats,",
        "TestTheBudgetShownIsTheBudgetWritten",
    ),
    (
        # PR5, in the form that cannot be a promise: eject and a run consume the
        # same bytes. Expanding on the declared defaults instead of what the
        # caller gave makes eject print a recipe for a different set than the one
        # the same command line would produce.
        "eject expands on the defaults rather than on what was given",
        "internal/cli/presetcmd.go",
        "expanded, err := preset.Expand(id, givenPresetArgs(fs.FlagSet, p))",
        "expanded, err := preset.Expand(id, nil)",
        "TestEjectingAPresetAndRunningItGivesTheSameRunBackDefaultsIncluded",
    ),
    (
        # Untouchable rule 5. A limit we invented and a limit somebody measured
        # produce files that look identical and mean opposite things, and the
        # manifest is the only place that outlives the sentence saying which.
        "the manifest stops saying which numbers were ours",
        "internal/fromrecipe/fromrecipe.go",
        "Defaulted:  slices.Clone(e.Defaulted),",
        "Defaulted:  slices.Clone(e.Defaulted[:0]),",
        "TestTheManifestSaysWhichNumbersWereOursRatherThanTheCallers",
    ),
    (
        # "tfg preset eject x > my.yaml" has to give a file that is a recipe.
        # Prose on the data channel puts a sentence about our placeholder limit
        # inside a file somebody is about to commit.
        "the note about an invented limit lands inside the ejected recipe",
        "internal/cli/presetcmd.go",
        # Anchored on the write that follows, because the run path prints the
        # same note and the pattern alone would match both.
        "sayNotes(expanded.Notes(), errOut)\n\tif to.set {",
        "sayNotes(expanded.Notes(), out)\n\tif to.set {",
        "TestEjectPutsTheRecipeOnStandardOutputAndTheRestBesideIt",
    ),
    (
        # CLI.md section 6: a parameter clashing with a global flag is a mistake
        # in the preset, caught at startup. The flag package answers a name
        # registered twice with a panic, so this one has to be caught before it
        # ships rather than reported by somebody hitting it.
        "a preset declares a parameter that is already a global flag",
        "internal/preset/sizeboundaries.go",
        'Name: "spread", Kind: format.PropertyText,',
        'Name: "seed", Kind: format.PropertyText,',
        "TestNoPresetDeclaresAParameterThatIsAlreadyAFlag",
    ),
    (
        # The message listing the ways to say what to produce named two of them
        # for as long as there were two. A preset is the third, and it is the one
        # somebody reaching for this tool first would want.
        "the message about producing nothing goes back to naming two ways out",
        "internal/cli/generate.go",
        "name a recipe file, or pick a preset with --preset.",
        "or name a recipe file.",
        "TestNothingToProduceNamesAllThreeWaysOut",
    ),
    (
        # Which flags exist depends on which preset was named, so the scan that
        # finds it has to handle every spelling the flag package accepts. Missing
        # one turns a documented invocation into "flag provided but not defined".
        "the preset written with an equals sign is not found before parsing",
        "internal/cli/preset.go",
        "\t\tif hasValue {\n\t\t\treturn value\n\t\t}",
        "\t\tif hasValue && false {\n\t\t\treturn value\n\t\t}",
        "TestReadingThePresetOutOfTheArgumentsHandlesBothSpellings",
    ),
    (
        # A parameter that parses and never reaches the plan is the worst shape
        # of this: the run succeeds, the files are the right size, and the set is
        # built around a number nobody asked for.
        "a parameter the caller gave never reaches the expansion",
        "internal/cli/preset.go",
        'if names[f.Name] && f.Value.String() != "" {',
        'if names[f.Name] && f.Value.String() != "" && false {',
        "TestAPresetParameterBecomesAFlagAndAnUnknownOneDoesNot",
    ),
    (
        # D16 and untouchable rule 8. The toolkit brings net/http and the
        # command line must not inherit it - a build for a server carrying a
        # socket cannot demonstrate the promise to anybody auditing it.
        # Breaks the subject rather than the judge. Shortening the guard's own
        # list of network packages changes nothing while the binary links none
        # of them - it proves the list, not the binary. This puts a socket in
        # the command line, which is the thing that must never happen.
        "the command line binary gains a socket, as it would from one careless import",
        "cmd/tfg/main.go",
        '\t"context"\n\t"os"',
        '\t"context"\n\t_ "net/http"\n\t"os"',
        "TestTheCommandLineBinaryCannotReachTheNetwork",
    ),
    (
        # Same shape one layer up: the toolkit's own imports are outside our
        # control and written down as such, ours are not. A window that fetches
        # something itself is the case this watches, and it would be invisible
        # to the scan beside it, which excludes the whole gui tree.
        "our own window code starts reaching for the network",
        "internal/gui/window/about.go",
        '\t"fyne.io/fyne/v2"\n',
        '\t"fyne.io/fyne/v2"\n\t_ "net/http"\n',
        "TestOurOwnWindowCodeDoesNotReachTheNetwork",
    ),
    (
        # "text" is a word where a description should be. Seen on screen as
        # "text, default 1B,1kb,1mb" for a setting that wants a list of sizes -
        # the declaration knew that and had nowhere to put it.
        "a text setting goes back to describing itself as text",
        "internal/format/allowed.go",
        "\t\twhat = p.Shape",
        '\t\twhat = "text"',
        "TestNoTextSettingDescribesItselfAsText",
    ),
    (
        # The sweep found twelve of these by hand and the guard found three
        # more the same minute, in files nobody had thought to look in. The
        # defect is the dashes rather than which word follows them, so the
        # guard asks about the syntax and this puts one back. O79.
        "a message below the surfaces goes back to flag spelling",
        "internal/format/wav/wav.go",
        ', or drop the label"',
        ', or drop the label with --clean"',
        "TestNoMessageBelowTheSurfacesIsWrittenInFlagSpelling",
    ),
    (
        # The preset screen names its settings from the preset's own parameters
        # rather than from the recipe keys the engine uses, so the two screens
        # share the mechanism and not the vocabulary. This was the half left
        # undone when the generate screen's refusals were moved. O73.
        "a preset refusal stops saying which parameter it is about",
        "internal/preset/limitset.go",
        "\t\t\tSetting: s.setting,\n\t\t\tDetail:  what,",
        "\t\t\tSetting: \"\",\n\t\t\tDetail:  what,",
        "TestARefusalAboutAPresetSettingAppearsUnderIt",
    ),
    (
        # Without the setting on the error the window has nothing to place the
        # message by, and it falls back to the foot of the form - which is
        # where it sat, 748 px below the field it named. O73.
        "a refusal stops saying which setting it is about",
        "internal/engine/plan.go",
        "&RecipeError{Setting: SettingCount,\n\t\t\tDetail: core.Says(\"engine.NoFiles\",",
        "&RecipeError{\n\t\t\tDetail: core.Says(\"engine.NoFiles\",",
        "TestARefusalAboutOneSettingAppearsUnderIt",
    ),
    (
        # Everything else about this writer is a refusal, and a writer that
        # refuses correctly while putting the wrong bytes down would pass all of
        # them. This is the plain case, broken plainly.
        "the replacement writes something other than what was asked for",
        "internal/core/replace.go",
        "\tif _, err := f.Write(content); err != nil {",
        "\tif _, err := f.Write(content[:0]); err != nil {",
        "TestReplacingPutsTheContentThatWasAskedFor",
    ),
    (
        # The real defect, put back. A rename asks for permission on the
        # DIRECTORY rather than on the file, so read only stops a replacement on
        # Windows and does not stop it on Linux - measured on both with
        # tools/probes/atomic-replace. Refusing everywhere is the same rule this
        # project applies to file names that only work on one system.
        "a read only file stops being protected",
        "internal/core/replace.go",
        "\tif mode&0o200 == 0 {",
        "\tif mode&0o200 == 0 && false {",
        "TestAReadOnlyFileIsLeftAlone",
    ),
    (
        # The half written copy sits in somebody's repository, because a rename
        # across volumes is not one operation and it has to be beside the target.
        # The version this replaced cleaned up after a failed rename and not
        # after a failed write.
        "a failed replacement leaves its half written copy behind",
        "internal/core/replace.go",
        "\tif err := os.Rename(tmp, path); err != nil {\n\t\t_ = os.Remove(tmp)",
        "\tif err := os.Rename(tmp, path); err != nil {",
        "TestReplacingLeavesNoHalfWrittenCopyBehind",
    ),
    (
        # The arrangement the guard above rests on. A test that sets up a failure
        # it never triggers reports a clean directory because nothing happened in
        # it, which is the same shape as a guard that never reaches the code.
        "replacing onto a non empty directory stops failing",
        "internal/core/replace.go",
        "\tif err := os.Rename(tmp, path); err != nil {\n\t\t_ = os.Remove(tmp)\n\t\treturn &ReplaceError{Path: path, Err: err}\n\t}",
        "\tif err := os.Rename(tmp, path); err != nil {\n\t\t_ = os.Remove(tmp)\n\t\t_ = err\n\t}",
        "TestTheRenameFailureThatGuardIsBuiltOnReallyHappens",
    ),
    (
        # The real defect, put back. Of the four fields on those two rows the
        # size was the only one with nowhere for its refusal to land, and it is
        # the one most likely to get one - every format has a minimum. The
        # message appeared at the foot of the form, 900 px under the box.
        "a refusal about the size goes back to the foot of the form",
        "internal/format/format.go",
        "func (e *BelowMinimumError) AboutSetting() string { return SettingSize }",
        'func (e *BelowMinimumError) AboutSetting() string { return "" }',
        "TestARefusalAboutTheSizeAppearsUnderIt",
    ),
    (
        # The real defect, put back. The set named its files after the DISTANCE
        # from the limit and never after the limit, so "at_limit.pdf" from a
        # 10mb run and from a 5mb run are one name for two different claims.
        # Reported from use on 2026-08-11. The full suite stayed green when the
        # names changed, which is why the guard had to be written.
        "the limit disappears from the names of a boundary set",
        "internal/preset/limitset.go",
        "\t\t\tName:    s.limitText + \"_\" + one.id + s.desc.Extension,\n",
        "\t\t\tName:    one.id + s.desc.Extension,\n",
        "TestEveryBoundaryFileNamesTheLimitItWasBuiltAround",
    ),
    (
        # Registration stops putting a closed set in order, so the order is
        # whatever the declaration was typed in - which is where the pdf paper
        # sizes were a4, a3, a5, letter, legal.
        "a closed set is registered in whatever order it was written",
        "internal/format/registry.go",
        "\t\tSortChoices(d.Properties[i].Choices)",
        "\t\t_ = i",
        "TestEveryClosedSetIsRegisteredInOrder",
    ),
    (
        # Numbers sorted as words. The WAV bit depths come out 16, 24, 32, 8,
        # which is alphabetical and is the reason this is not a plain sort.
        "numbers in a closed set are sorted as words",
        "internal/format/registry.go",
        "if numeric(choices) {",
        "if numeric(choices) && false {",
        "TestAClosedSetOfNumbersIsInNumericOrder",
    ),
    (
        # The registry hands its ids back in map order, which is deliberately
        # random in Go. Both menus are built straight from this.
        "the list of formats comes back in whatever order the map likes",
        "internal/core/registry.go",
        "\treturn slices.Sorted(maps.Keys(r.known))",
        "\treturn slices.Collect(maps.Keys(r.known))",
        "TestTheFormatAndPresetMenusAreInOrder",
    ),
    (
        # The real defect, put back: a counted noun with brackets round the
        # plural. Fourteen lines across seven files wrote this until
        # 2026-08-13, while the window had stopped a day earlier - so one run
        # was described two ways and the owner read the worse one off a screen.
        # Chosen in an archive rather than in the command line because this
        # guard is about the whole tree: a mutation inside internal/cli would
        # pass on a guard that only watched internal/cli, and that was the
        # narrower guard worth refusing.
        "a counted noun goes back to dodging the plural",
        "internal/format/archive/members.go",
        "core.SaysN(\"format.GroupOf\", \"%d %s file of %d B\", \"%d %s files of %d B\",",
        "core.SaysN(\"format.GroupOf\", \"%d %s file(s) of %d B\", \"%d %s file(s) of %d B\",",
        "TestNoMessageDodgesThePluralWithBrackets",
    ),
    (
        # A spelling that can mean two things stops meaning the one this tool
        # means everywhere else, which is the whole of the rule the owner set
        # on 2026-08-18.
        "a boundary spelled in units stops counting in 1024s",
        "internal/core/size.go",
        "func ParseBoundary(s string) (int64, error) {\n\treturn ParseSize(s)",
        "func ParseBoundary(s string) (int64, error) {\n\treturn ParseSize(s + \"x\")",
        "TestABoundarySpelledInUnitsIsTakenAsTheOneWeUseEverywhere",
    ),
    (
        # The run stops saying which number it built around. This is what makes
        # accepting an ambiguous spelling safe: the rare reader whose system
        # meant the other number sees it in a dry run, before a byte is written.
        "a boundary run stops saying the number it built around",
        "internal/cli/generate.go",
        "\t\tfmt.Fprintf(errOut, \"boundary %q around %s:\\n\", t.ID, core.ExactBytes(t.BoundaryLimit))",
        "\t\tfmt.Fprintf(errOut, \"boundary %q:\\n\", t.ID)",
        "TestABoundaryRunSaysTheNumberItBuiltAround",
    ),
    (
        # The recipe key and the flag stop reading a spelling the same way,
        # which is a recipe and a command line disagreeing about one word.
        "the recipe boundary key reads units its own way",
        "internal/recipe/target.go",
        "\tlimit, err := core.ParseBoundary(text)",
        "\tlimit, err := core.ParseBoundary(text + \"b\")",
        "TestTheRecipeBoundaryKeyReadsUnitsLikeTheFlag",
    ),
    (
        # A slot is machinery rather than a word. A refusal that carries one and
        # is never asked to render it puts "{setting}" in front of somebody, and
        # from the side that writes the sentence that is invisible - it compiles,
        # it passes vet and it reads correctly in the source.
        "a refusal keeps its slot instead of putting a name in it",
        "internal/recipe/errors.go",
        "	return core.InTheWordsOf(",
        "	return (func(m, n string) string { return m })(",
        "TestNoRefusalEverShowsASlotToAPerson",
    ),
    (
        # The article rule answers from the first written letter, which is right
        # for every name either surface uses and is not the whole of English.
        # Losing a vowel gives "a id", which reads as a typo rather than as a
        # mechanism coming apart.
        "the article in front of a setting stops matching the name after it",
        "internal/core/setting.go",
        "	case 'a', 'e', 'i', 'o', 'u', 'A', 'E', 'I', 'O', 'U':",
        "	case 'a', 'e', 'o', 'u', 'A', 'E', 'O', 'U':",
        "TestEveryNameARefusalCanBeGivenTakesTheArticleThisRuleGivesIt",
    ),
    (
        "a doc comment opens by naming a different exported declaration of the same package",
        "internal/core/size.go",
        "// BoundarySizes turns a limit into the three sizes a boundary set means: one",
        "// ParseSizeRange turns a limit into the three sizes a boundary set means: one",
        "TestNoDocCommentOpensByNamingADifferentDeclaration",
    ),
    (
        "the rule about characters the host cannot store stops being asked",
        "internal/engine/filename.go",
        "\tcase firstForbidden(name) != 0:",
        "\tcase false && firstForbidden(name) != 0:",
        "TestANameTheHostCannotStoreIsRefusedBeforeAnythingIsWritten",
    ),
    (
        "the name rule grows to refuse a character the host stores perfectly well",
        "internal/engine/filename.go",
        'const forbiddenChars = `<>"|?*`',
        'const forbiddenChars = `<>"|?*-`',
        "TestAnOrdinaryNameIsStillAccepted",
    ),
    (
        "progress stops being serialised, so two reports run at once",
        "internal/engine/parallel.go",
        "\tg.report(Progress{",
        "\tgo g.report(Progress{",
        "TestNoTwoProgressReportsArriveAtOnce",
    ),
    (
        "a writer tops the bar up by the whole file instead of what it had left to say",
        "internal/engine/parallel.go",
        "\t\tp.gate.finished(plan.Bytes-p.reported, plan.Bytes+plan.Work-p.worked)",
        "\t\tp.gate.finished(plan.Bytes, plan.Bytes+plan.Work-p.worked)",
        "TestProgressOverSeveralWritersStillReachesTheEndAndNeverGoesBack",
    ),
    (
        "a stopped run goes back to recording a prefix, so a file that finished is left unnamed",
        "internal/engine/engine.go",
        "\t\tcase r.ok:",
        "\t\tcase r.ok && stopped == nil:",
        "TestARunStoppedPartWayNamesEveryFileThatFinished",
    ),
    (
        "the report stops carrying the address of a refusal from below the reader",
        "internal/cli/recipecmd.go",
        "entry := validateProblem{What: err.Error(), At: addressOf(err)}",
        "entry := validateProblem{What: err.Error()}",
        "TestEveryAddressTheReportCarriesSaysWhereItIs",
    ),
    (
        "an address that names no target starts being cut like one",
        "internal/core/setting.go",
        '\treturn strings.HasPrefix(address, KeyTargets+"[")',
        "\treturn true",
        "TestARefusalAboutTheRunItselfKeepsItsWholeAddress",
    ),
    (
        "a refusal from below stops carrying the position of its target",
        "internal/engine/errors.go",
        "\treturn &addressedError{err: err, at: core.TargetAddress(position, setting)}",
        "\treturn err",
        "TestOneRefusalMarksItsBoxOnBothScreens",
    ),
    (
        "the manifest name goes back to calling itself a file name",
        "internal/engine/plan.go",
        "if err := checkFileName(SettingOutputManifest, core.Says(\"engine.TheManifest\", \"the manifest\"), opt.ManifestName); err != nil {",
        "if err := checkFileName(SettingName, core.Says(\"engine.TheManifest\", \"the manifest\"), opt.ManifestName); err != nil {",
        "TestARefusalAboutTheManifestNameMarksTheManifestBox",
    ),
    (
        "validate stops looking at the name of the manifest",
        "internal/cli/recipecmd.go",
        "\t\tManifestName: rec.Output.Manifest,",
        "",
        "TestValidateRefusesWhatGenerateWouldRefuse",
    ),
    (
        "a refusal from below stops handing out its reason",
        "internal/format/format.go",
        "func (e *BelowMinimumError) Why() string { return e.Reason.String() }",
        'func (e *BelowMinimumError) Why() string { return "" }',
        "TestARefusalFromBelowTheReaderArrivesInItsThreeParts",
    ),
    (
        "the manifest stops holding its own name, so a target can take it",
        "internal/engine/plan.go",
        "names[collisionKey(manifestNameOf(opt))] = nameOwner{",
        'names[collisionKey("")] = nameOwner{',
        "TestNoTargetCanTakeTheNameTheManifestNeeds",
    ),
    (
        "verify goes back to comparing a manifest path as it was written",
        "internal/audit/audit.go",
        "seen[comparablePath(f.Path)] = true",
        "seen[f.Path] = true",
        "TestVerifyMatchesAPathSpelledTheLongWayRound",
    ),
    (
        "the copy replacing somebody else's file stops reaching the disk",
        "internal/core/replace.go",
        "if err := f.Sync(); err != nil {",
        "if err := error(nil); err != nil {",
        "TestWhatIsRenamedIntoPlaceIsOnTheDiskFirst",
    ),
    (
        # A folder kit gives up by removing what it wrote and then the folder
        # only while it is empty - somebody's file put into it stays (rule 7).
        "a folder that gives up removes everything in it, somebody else's files included",
        "internal/core/writefolder.go",
        "\t_ = os.Remove(f.dir)\n}",
        "\t_ = os.RemoveAll(f.dir)\n}",
        "TestAFolderIsWrittenWholeOrNotAtAll",
    ),
    (
        "a report that could not be written goes back to being a success",
        "internal/cli/cli.go",
        "if err := enc.Encode(v); err != nil {",
        "if err := enc.Encode(v); err != nil && false {",
        "TestAReportThatCouldNotBeWrittenWholeIsNotASuccess",
    ),
    (
        "a recipe past the ceiling goes back to being a fault of the tool",
        "internal/cli/errors.go",
        "{is[*recipe.TooLargeError], ExitRecipe},",
        "{is[*recipe.TooLargeError], ExitRuntime},",
        "TestARecipeTooLargeToBeWrittenByHandIsRefused",
    ),
    (
        "a boundary limit stops being refused at the low end",
        "internal/core/size.go",
        "if limit < 1 {",
        "if limit < 1 && false {",
        "TestABoundaryLimitIsRefusedAtBothEnds",
    ),
    (
        "the walk of the directory stops asking whether it was cancelled",
        "internal/audit/walk.go",
        "\t\tif err := ctx.Err(); err != nil {\n\t\t\treturn err\n\t\t}\n\t\t// The directory walked is",
        "\t\t// The directory walked is",
        "TestACancelledVerifyStopsInTheWalkToo",
    ),
    (
        "the refusal for too many files names a number the rule does not use",
        "internal/core/limits.go",
        "A(\"Most\", MaxFilesPerRun))",
        "A(\"Most\", MaxFilesPerRun+1))",
        "TestTheRefusalForTooManyFilesNamesTheCeilingItEnforces",
    ),
    (
        "the buffered write is never flushed, so the file on disk is short",
        "internal/engine/parallel.go",
        "\tif writeErr == nil {\n\t\twriteErr = buffered.Flush()\n\t}\n",
        "",
        "TestTheFileOnTheDiskIsTheSizeThatWasOrdered",
    ),
    (
        "a second file introduces the package as well",
        "internal/cli/cleanup.go",
        "// Part of package cli. See cli.go.",
        "// Package cli is the command line.",
        "TestNoPackageIntroducesItselfTwice",
    ),
    (
        # Both sentences describing a setting come from the declaration, and
        # for size they used to be written out separately - so what a person
        # read depended on whether they had already typed something wrong. O64.
        "a size setting goes back to being described two ways",
        "internal/format/allowed.go",
        "\t\twhat = sizePhrase\n",
        "\t\twhat = \"a size written the way any size is, such as 2mb or a plain byte count\"\n",
        "TestASettingIsDescribedTheSameWayEmptyOrRefused",
    ),
    (
        # The way out this refusal used to offer is one the window refuses:
        # leaving the directory out is exactly what the person just did. O125.
        "the empty directory refusal offers leaving it out again",
        "internal/engine/errors.go",
        "core.Says(\"engine.NoOutDirFix\", \"Name a folder, for example ./fixtures\")",
        "core.Says(\"engine.NoOutDirFix\", \"Name a folder, for example ./fixtures, or leave it out to use the current one\")",
        "TestTheEmptyDirectoryRefusalDoesNotOfferAWayOutThatIsRefused",
    ),
    (
        # A recipe naming both spellings writes two files on Windows and ONE on
        # macOS - measured on a Mac Mini, see engine/names.go and
        # tools/probes/apfs-case.py. That is the split D10 exists to close.
        #
        # 🔴 The replacement carries "_ = cases.Fold" and that line is the whole
        # point of it. The faithful revert is the lowercasing that was here
        # before, and on its own it leaves the cases import unused, so the tree
        # stops compiling and the runner answers BROKEN - a verdict that proves
        # nothing about a guard that is fine. That is O131 exactly, walked into
        # again on the day it was fixed. The blank assignment keeps the import
        # alive so the behaviour is the only thing that changes.
        "two names that are one file on macOS go back to being two names here",
        "internal/core/foldname.go",
        "func FoldName(name string) string {\n\treturn cases.Fold().String(norm.NFC.String(name))\n}",
        "func FoldName(name string) string {\n\t_ = cases.Fold\n\treturn norm.NFC.String(name)\n}",
        "TestTwoNamesThatFoldTogetherAreRefused",
    ),
    (
        "the WAV ceiling goes away, so a file past four gigabytes states a wrapped length",
        "internal/format/wav/wav.go",
        "\tif r.Bytes > maxFileBytes {",
        "\tif false && r.Bytes > maxFileBytes {",
        "TestAFormatRefusesASizeItCannotDescribe",
    ),
    (
        "a refusal about a size that is too large goes back to saying the file is too small",
        "internal/format/format.go",
        "core.Says(\"format.AboveMaximum\", \"%s cannot be larger than",
        "core.Says(\"format.AboveMaximum\", \"%s cannot be smaller than",
        "TestARefusalAboutTooLargeSaysLargerNotSmaller",
    ),
    (
        "one container declares a shared setting its own way instead of the shared way",
        "internal/format/zip/zip.go",
        "\t\tProperties: archive.Axes(archive.Entries, archive.EntryFormat, archive.EntrySize,\n\t\t\tarchive.Compression, archive.Depth, archive.DirectoryEntries,\n\t\t\t// The method first, because the password says something only\n\t\t\t// once there is one, and a condition names what is above it.\n\t\t\tarchive.Encryption, archive.Password),",
        '\t\tProperties: append(archive.Axes(archive.Entries, archive.EntryFormat,\n\t\t\tarchive.Compression, archive.Depth, archive.DirectoryEntries,\n\t\t\tarchive.Encryption, archive.Password), format.Property{Name: archive.EntrySize, Kind: format.PropertySize, Default: "4kb"}),',
        "TestEveryContainerDeclaresTheSharedAxesAsTheyAreDeclaredOnce",
    ),
    (
        "a picture format counts its width in a unit of its own",
        "internal/format/webp/webp.go",
        '\t\t\timagedim.Width(imagedim.Side{Largest: maxDimension,\n\t\t\t\tDetail: "How wide the picture is. Left out, the picture is sized to fill the bytes you asked for."}),',
        '\t\t\tformat.Property{Name: imagedim.SettingWidth, Kind: format.PropertyInt,\n\t\t\t\tMin: imagedim.Smallest, Max: maxDimension, Unit: "px",\n\t\t\t\tDetail: "How wide the picture is. Left out, the picture is sized to fill the bytes you asked for."},',
        "TestOneSettingNameMeansOneKindOfSetting",
    ),
    (
        "a tabular format stops offering more columns than a spreadsheet accepts",
        "internal/format/xlsx/xlsx.go",
        "\tmaxColumns = 32768",
        "\tmaxColumns = 64",
        "TestAFormatWithColumnsReachesPastWhatASpreadsheetAccepts",
    ),
    (
        "the backstop under the picture formats stops checking the range",
        "internal/format/imagedim/imagedim.go",
        "\tif n < Smallest || n > largest {",
        "\tif (n < Smallest || n > largest) && false {",
        "TestThePictureSideBackstopRefusesWhatTheDeclarationWould",
    ),
    (
        "the backstop starts changing the side it was given",
        "internal/format/imagedim/imagedim.go",
        "\treturn n, nil",
        "\treturn n + 1, nil",
        "TestASideInsideTheRangeIsTakenAsWritten",
    ),
    (
        "a text format declares the encoding setting its own way instead of the shared way",
        "internal/format/prose/prose.go",
        "\t\tProperties: textenc.Axes(textenc.Setting, textenc.SettingBOM),",
        "\t\tProperties: []format.Property{\n\t\t\t{Name: textenc.Setting, Kind: format.PropertyChoice,\n\t\t\t\tChoices: []string{textenc.UTF16LE, textenc.UTF8}, Default: textenc.UTF8,\n\t\t\t\tDetail: \"Which encoding the characters are written in.\"},\n\t\t\ttextenc.Axes(textenc.SettingBOM)[0],\n\t\t},",
        "TestEveryTextFormatDeclaresTheEncodingSettingsAsTheyAreDeclaredOnce",
    ),
    (
        "zero-head stops zeroing the bytes it says it zeroes",
        "internal/damage/zerohead.go",
        "\t\tz.buf[i] = 0",
        "\t\tz.buf[i] = z.buf[i]",
        "TestZeroHeadZeroesTheBytesItSaysAndNoOthers",
    ),
    (
        "a damage claims it changed something whatever the bytes were",
        "internal/damage/zerohead.go",
        "\t\tif b != 0 {",
        "\t\tif b != 0 || true {",
        "TestADamageThatMovedNothingSaysSo",
    ),
    (
        "the damage floor stops following the settings and answers with the default",
        "internal/damage/zerohead.go",
        "\t\tFloor:          func(v Values) int64 { return int64(headBytes(v)) },",
        "\t\tFloor:          func(v Values) int64 { return defaultHead },",
        "TestTheFloorFollowsThePairOfSettings",
    ),
    (
        "a chain applies its damages in the order it was built rather than listed",
        "internal/damage/apply.go",
        "\tfor i := len(steps) - 1; i >= 0; i-- {\n\t\ts, err := steps[i].d.Open(",
        "\tfor i := 0; i < len(steps); i++ {\n\t\ts, err := steps[i].d.Open(",
        "TestAChainAppliesItsDamagesInTheOrderItListsThem",
    ),
    (
        "a chain stops noticing that one of its damages was idle",
        "internal/damage/apply.go",
        "\t\tif i < len(c) && !s.Touched() {",
        "\t\tif i < len(c) && !s.Touched() && false {",
        "TestADamageThatWouldChangeNothingStopsTheFile",
    ),
    (
        "the writer stops putting damage in the path and writes a whole file",
        "internal/engine/parallel.go",
        "\tif f.Damaged() {\n\t\tdamaged, opened, err := f.Target.Damage.Open(counter, damage.File{",
        "\tif f.Damaged() && false {\n\t\tdamaged, opened, err := f.Target.Damage.Open(counter, damage.File{",
        "TestEveryDamageIsRefusedByTheStructuralCheckInEveryFormat",
    ),
    (
        "the manifest stops recording what was broken about a file",
        "internal/engine/damage.go",
        "\tif !f.Damaged() {\n\t\treturn nil\n\t}",
        "\tif !f.Damaged() || true {\n\t\treturn nil\n\t}",
        "TestTheManifestOfADamagedRunSaysSoAndExpectsRejection",
    ),
    (
        "planning stops refusing a file smaller than the damage it was given",
        "internal/engine/damage.go",
        "\t\tif size < floor {",
        "\t\tif size < floor && false {",
        "TestAFileSmallerThanItsDamageIsRefusedBeforeAnythingIsWritten",
    ),
    (
        # The help is rendered from the declaration now, so the way to make it
        # lie is to stop rendering one entry - not to edit a string.
        "a listed command stops being printed, so the help hides something the tool answers to",
        "internal/cli/commands.go",
        "\t\tif c.Summary == \"\" {\n\t\t\tcontinue\n\t\t}\n\t\tpad :=",
        "\t\tif c.Summary == \"\" || c.Verb == \"damage\" {\n\t\t\tcontinue\n\t\t}\n\t\tpad :=",
        "TestTheSiteSaysWhatTheToolSays",
    ),
    (
        # Take the summary OFF a real command rather than putting an empty
        # one on help, which was the first version of this entry and changed
        # nothing - that field was already empty. What this guard is for is a
        # verb that works and nobody is told about, so that is what to build.
        "a working command loses its summary, so it runs and nobody is told it exists",
        "internal/cli/commands.go",
        "			Verb: \"formats\", Summary: \"list the formats this build supports\",",
        "			Verb: \"formats\", Summary: \"\",",
        "TestACommandTheHelpDoesNotListOnlyPrintsTheHelp",
    ),
    (
        "the dispatch stops answering to a verb the help still lists",
        "internal/cli/commands.go",
        "\t\t\tVerb: \"formats\", Summary: \"list the formats this build supports\",",
        "\t\t\tVerb: \"formatz\", Shown: \"formats\", Summary: \"list the formats this build supports\",",
        "TestEveryCommandTheHelpListsIsOneTheToolAnswersTo",
    ),
    (
        "the one rule about damage and accept stops firing, so both surfaces go quiet at once",
        "internal/damage/refusals.go",
        "\tif len(c) == 0 || expected != RuledOutExpectation {",
        "\tif len(c) == 0 || expected != RuledOutExpectation || true {",
        "TestDamageBesideAnExpectationOfAcceptIsRefused",
    ),
    (
        # The engine half on its own. This is the mutation that reproduces
        # O199 exactly: the recipe keeps refusing and the command line stops,
        # which is the state 0.3.0 shipped in.
        "the engine stops asking, so the command line writes a damaged file it calls acceptable",
        "internal/engine/damage.go",
        "\treturn checkDamageExpectation(t, desc)",
        "\treturn nil",
        "TestTheCommandLineRefusesDamageBesideAcceptToo",
    ),
    (
        "a chain that cuts away what it added comes back as a format problem, telling a script to try another format",
        "internal/cli/errors.go",
        "{is[*damage.EatenError], ExitUsage},",
        "{is[*damage.EatenError], ExitFormat},",
        "TestAChainThatCutsAwayWhatItAddedIsRefused",
    ),
    (
        "the word damage rules out drifts from the one the manifest knows",
        "internal/damage/refusals.go",
        'const RuledOutExpectation = "accept"',
        'const RuledOutExpectation = "accepted"',
        "TestTheOutcomeDamageRulesOutIsTheOneTheManifestKnows",
    ),
    (
        # Instead(), not Error(). The first version of this entry mutated Error
        # and came back NOT CAUGHT - which was a statement about the MUTATION
        # rather than about the code: a recipe reports a refusal through What,
        # Why and Instead, and Error is only what the one-target flag path
        # prints. The names a person needs live in Instead on that road.
        "a refusal about an unknown damage stops naming the ones there are",
        "internal/damage/refusals.go",
        "return core.Says(\"damage.UnknownInstead\", \"use one of: %s\", core.A(\"Known\", strings.Join(e.Known, \", \")))",
        "return core.Says(\"damage.UnknownInsteadRemove\", \"remove the damage line\")",
        "TestADamageNobodyRegisteredIsRefusedWithTheNamesThereAre",
    ),
    (
        "a damage setting stops being checked against its declaration",
        "internal/damage/apply.go",
        "\treturn format.CheckStated(d.ID, d.Parameters, v, nil)",
        "\treturn format.CheckStated(d.ID, d.Parameters, nil, nil)",
        "TestADamageSettingOutsideItsDeclarationIsRefused",
    ),
    (
        "a file nobody damaged is treated as damaged",
        "internal/engine/plan.go",
        "\treturn f.Target != nil && len(f.Target.Damage) > 0",
        "\treturn f.Target != nil && len(f.Target.Damage) >= 0",
        "TestARunWithNoDamageIsUnchanged",
    ),
    (
        "the damage floor becomes a wall and refuses the size it says it takes",
        "internal/engine/damage.go",
        "\t\tif size < floor {",
        "\t\tif size <= floor {",
        "TestASizeTheDamageCanTakeIsPlanned",
    ),
    (
        "a picture format lets its side start at zero instead of at one pixel",
        "internal/format/bmp/bmp.go",
        "\t\t\timagedim.Width(imagedim.Side{Largest: maxDimension,\n\t\t\t\tDetail: \"How wide the picture is. Left out, the picture is sized to fill the bytes you asked for.\"}),",
        "\t\t\tformat.Property{Name: imagedim.SettingWidth, Kind: format.PropertyInt,\n\t\t\t\tMin: 0, Max: maxDimension, Unit: imagedim.Unit,\n\t\t\t\tDetail: \"How wide the picture is. Left out, the picture is sized to fill the bytes you asked for.\"},",
        "TestEveryPictureFormatDeclaresItsSidesAsTheImageDimensionPackageWould",
    ),
    (
        "a deliberate homonym stops being one and the excuse stays behind",
        "internal/format/logfile/log.go",
        '\t\t\tName: "entry_format", Kind: format.PropertyChoice,',
        '\t\t\tName: "entry_format", Kind: format.PropertyText,',
        "TestEveryDeliberateHomonymStillNamesTwoMeanings",
    ),
    (
        "a log stops terminating its lines, while still hitting the size to the byte",
        "internal/format/logfile/options.go",
        '\t\teol:        "\\n",',
        '\t\teol:        " ",',
        "TestEveryLogShapeWritesWholeLinesAtTheRightSize",
    ),
    (
        "the counter mode counts the way Go counts, not the way WinZip does",
        "internal/format/archive/lock.go",
        "binary.LittleEndian.PutUint64(c.in[:8], c.n)",
        "binary.BigEndian.PutUint64(c.in[:8], c.n)",
        "TestARealArchiverOpensALockedArchiveAndRefusesTheWrongPassword",
    ),
    (
        "a lock is charged one byte an entry more than it costs",
        "internal/format/archive/lock.go",
        "return int64(l.saltLen() + pwvLen + authLen)",
        "return int64(l.saltLen() + pwvLen + authLen + 1)",
        "TestALockedArchiveStillHitsTheSizeToTheByte",
    ),
    (
        "the authentication code is remembered as nine bytes rather than ten",
        "internal/format/archive/lock.go",
        "\tauthLen    = 10\n",
        "\tauthLen    = 9\n",
        "TestTheCostOfALockIsTheMeasuredCost",
    ),
    (
        "the salt is derived from the entry alone, so two seeds give one file",
        "internal/format/archive/lock.go",
        "\trng := core.NewRand(core.FileSeed(seed, index))\n",
        "\trng := core.NewRand(uint64(index))\n",
        "TestALockedArchiveIsTheSameFileForTheSameSeed",
    ),
    (
        "a format stops saying why it cannot take a setting, so the refusal reads as a missing feature",
        "internal/format/refusals.go",
        "\t\tif u.Name == key {\n",
        "\t\tif false && u.Name == key {\n",
        "TestAFormatThatCannotLockSaysSoInItsOwnWords",
    ),
    (
        "the manifest stops recording the password, so nothing can open the file it describes",
        "internal/format/zip/zip.go",
        "\tif lock.On() {\n\t\tp.Properties[archive.Encryption] = lock.Method\n",
        "\tif false && lock.On() {\n\t\tp.Properties[archive.Encryption] = lock.Method\n",
        "TestTheManifestCarriesThePasswordSoATestCanOpenTheFile",
    ),
    (
        "the mode stops reaching the tar header, so every entry is 644 whatever was asked for",
        "internal/format/targz/size.go",
        "\t\tMode:     e.own.Mode,\n",
        "\t\tMode:     0o644,\n",
        "TestWhatAnArchiveSaysAboutAFileIsWhatAReaderFinds",
    ),
    (
        "the default mode stops being the one this format has always written",
        "internal/format/archive/ownership.go",
        "\town := Ownership{Mode: 0o644, Stated: Stated{Mode: \"644\", Owner: OwnerUnset}}\n",
        "\town := Ownership{Mode: 0o600, Stated: Stated{Mode: \"600\", Owner: OwnerUnset}}\n",
        "TestTheDefaultOwnershipIsWhatWasAlwaysWritten",
    ),
    (
        "a lock nothing implements is offered again, so the tool advertises what it fails on",
        "internal/format/archive/archive.go",
        "\t\tChoices: []string{AES128, AES192, AES256, NoEncryption, ZipCrypto},\n",
        '\t\tChoices: []string{AES128, AES192, AES256, NoEncryption, ZipCrypto, "aes-512"},\n',
        "TestEveryLockTheRegistryOffersCanActuallyBeWritten",
    ),
    (
        "padding goes back into the gzip comment, where Go stops reading at 511 bytes",
        "internal/format/targz/size.go",
        "\t\treturn label, true, padding - 2, true\n",
        '\t\treturn label + strings.Repeat(" ", int(padding)), false, 0, true\n',
        "TestEveryArchiveThisToolWritesCanBeReadByTheStandardLibrary",
    ),
    (
        "every locked entry declares the AES method, including the one that has to stay stored",
        "internal/format/archive/lock.go",
        "\tif l.keyLen() == 0 {\n\t\treturn zipStore\n\t}\n\treturn winZipAES\n",
        "\tif l.keyLen() == 0 && false {\n\t\treturn zipStore\n\t}\n\treturn winZipAES\n",
        "TestALockedEntryDeclaresTheShapeItsSchemeRequires",
    ),
    (
        "a container stops holding contains to the ceiling entries already has",
        "internal/format/archive/archive.go",
        "\tif asked > maxEntries {",
        "\tif false && asked > maxEntries {",
        "TestBothWaysOfAskingForEntriesShareOneCeiling",
    ),
    (
        "the plan memory ceiling stops refusing, so a plan grows until the machine says no",
        "internal/engine/planmemory.go",
        "\tif used <= p.ceiling {",
        "\tif true || used <= p.ceiling {",
        "TestAPlanTooBigToHoldIsRefusedWhileItIsBuilt",
    ),
    (
        "the counted length of a manifest leaves out the line that closes its list of files",
        "internal/manifest/size.go",
        "between*int64(n-1) + closing",
        "between*int64(n-1)",
        "TestTheManifestSizeIsTheLengthOfTheManifest",
    ),
    (
        "the size-boundaries preset stops refusing a limit with no number above it",
        "internal/preset/limitset.go",
        "if s.limit > math.MaxInt64-far.bytes {",
        "if false && s.limit > math.MaxInt64-far.bytes {",
        "TestThePresetAnswersALimitTooLargeTheSameWayTheFlagDoes",
    ),
    (
        "the plan ceiling drops to a size an ordinary run cannot stay under",
        "internal/core/limits.go",
        "const MaxPlanBytes = 2 << 30",
        "const MaxPlanBytes = 2 << 10",
        "TestAnOrdinaryRunIsNotRefusedByThePlanCeiling",
    ),
    (
        "the reason given for a plan refusal names a ceiling other than the one in force",
        "internal/core/limits.go",
        "A(\"Ceiling\", Bytes(l.Plan)), A(\"Floor\", Bytes(MaxPlanBytes)))",
        "A(\"Ceiling\", Bytes(l.Plan)), A(\"Floor\", Bytes(MaxPlanBytes/2)))",
        "TestThePlanCeilingIsTheOneCoreStates",
    ),
    (
        "a container starts refusing exactly the number of entries it says it holds",
        "internal/format/archive/archive.go",
        "\tif asked > maxEntries {",
        "\tif asked >= maxEntries {",
        "TestTheEntryCeilingStillAcceptsTheNumberBelowIt",
    ),
    (
        "free space too large to count wraps into a negative number again",
        "internal/core/diskspace.go",
        "\tif blocks > uint64(math.MaxInt64)/blockSize {",
        "\tif false && blocks > uint64(math.MaxInt64)/blockSize {",
        "TestFreeSpaceTooLargeToCountIsNotANegativeNumber",
    ),
    (
        "a filler with nothing to add goes back to spinning without end",
        "internal/core/records.go",
        "\tif !wordsHaveBytes(words) {",
        "\tif false && !wordsHaveBytes(words) {",
        "TestAFillerWithNothingToAddRefusesRatherThanSpinning",
    ),
    (
        "a filler refuses every vocabulary, including the ones that pad perfectly well",
        "internal/core/records.go",
        "\tif !wordsHaveBytes(words) {",
        "\tif !wordsHaveBytes(words) || true {",
        "TestAFillerWithOneRealWordAmongEmptyOnesStillPadsToTheByte",
    ),
    (
        "the ceiling a caller does not name stops being the real one, so ordinary short runs are refused",
        "internal/engine/holdforecast.go",
        "\treturn o.Memory.On(machine)",
        "\treturn core.MemoryOf(1).On(machine)",
        "TestAShortOrdinaryRunIsNotRefusedByThePlanCeiling",
    ),
    (
        "the plan ceiling goes back to ignoring the first sixty three files of a run",
        "internal/engine/planmemory.go",
        "nextAt:         1,",
        "nextAt:         64,",
        "TestARunTooShortToHaveBeenWeighedIsWeighed",
    ),
    (
        "a crash in a generator stops being one file's failure and takes the run",
        "internal/engine/crash.go",
        "err = &GeneratorCrashError{Format: f.Desc.ID, While: crashWriting, Name: f.Name, Value: v}",
        "_ = v",
        "TestAGeneratorThatCrashesWhileWritingCostsOneFile",
    ),
    (
        "the engine calls a generator directly again, so a crash while planning ends the process",
        "internal/engine/smallest.go",
        "\t\treturn planWithoutCrashing(ctx, desc, r)\n",
        "\t\treturn desc.Generator.Plan(r)\n",
        "TestEveryCallIntoAGeneratorGoesThroughTheCrashWrapper",
    ),
    (
        "zip stops refusing an archive whose size its own arithmetic cannot predict",
        "internal/format/zip/zip.go",
        "\tif total <= zip32Ceiling {",
        "\tif true || total <= zip32Ceiling {",
        "TestAContainerRefusesASizeItsArithmeticCannotSee",
    ),
    (
        "the forecast of the record and the preflight both stop noticing that they were asked to stop",
        "internal/engine/preflight.go",
        "record, err := PredictRecord(ctx, files, opt)\n\tif err != nil {\n\t\treturn opt, err\n\t}\n\treturn opt, preflight(ctx, files, opt, record, names)",
        "record, err := PredictRecord(context.Background(), files, opt)\n\tif err != nil {\n\t\treturn opt, err\n\t}\n\treturn opt, preflight(context.Background(), files, opt, record, names)",
        "TestWorkingOutTheCostCanBeStopped",
    ),
    (
        "a cleanup report goes back to counting only blocked files as kept",
        "internal/cli/cleanup.go",
        "\treport.Removed, report.Kept = removed, len(outcomes)-removed",
        "\treport.Removed, report.Kept = removed, blocked",
        "TestACleanupReportAddsUp",
    ),
    (
        "a boundary that could not be resolved answers that everything stays inside it",
        "internal/core/filename.go",
        "\tif !b.known {\n\t\treturn true\n\t}",
        "\tif !b.known {\n\t\treturn false\n\t}",
        "TestABoundaryThatCannotTellRefuses",
    ),
    (
        "a boundary starts calling its own files escapes, so every ordinary run is refused",
        "internal/core/filename.go",
        "!crossesUnresolvedLink(b.resolved, rel) {\n\t\treturn false\n\t}",
        "!crossesUnresolvedLink(b.resolved, rel) {\n\t\treturn true\n\t}",
        "TestABoundaryThatKnowsStillLetsItsOwnFilesThrough",
    ),
    (
        "a run whose manifest could not be saved stops saying that it left files nothing can remove",
        "internal/cli/record.go",
        "\t\tif n := len(res.Manifest.Files); n > 0 {",
        "\t\tif n := len(res.Manifest.Files); false && n > 0 {",
        "TestARunThatCannotSaveItsManifestSaysWhatItLeftBehind",
    ),
    (
        "a package that exists for the tests is linked into the shipped binaries",
        "internal/cli/cli.go",
        "\t_ \"github.com/donislawdev/TestingFilesGenerator/internal/format/all\"",
        "\t_ \"github.com/donislawdev/TestingFilesGenerator/internal/format/all\"\n\t_ \"github.com/donislawdev/TestingFilesGenerator/internal/site\"",
        "TestThePackagesOnlyTestsUseStayOutOfBothBinaries",
    ),
    (
        "where the manifest lands stops falling back to the default name, so a caller that leaves it blank aims at the output directory itself",
        "internal/engine/preflight.go",
        "func manifestNameOf(opt Options) string {\n\tif opt.ManifestName == \"\" {",
        "func manifestNameOf(opt Options) string {\n\tif false && opt.ManifestName == \"\" {",
        "TestWhereTheManifestLandsIsOneAnswer",
    ),
    (
        "a format declares a minimum nobody could ever meet, quietly, so it refuses every size ever asked of it",
        "internal/format/png/png.go",
        "\treturn body + iendSize\n}",
        "\treturn body + 1<<62\n}",
        "TestNoFormatDeclaresAMinimumNobodyCouldMeet",
    ),
    (
        "the manifest stops saying which Go built the run, so a hash that moved after a rebuild cannot be told from one that moved because the recipe changed",
        "internal/manifest/manifest.go",
        "\t\t\tGo:         runtime.Version(),",
        "\t\t\tGo:         runtime.Version()[:0],",
        "TestTheManifestNamesTheToolchainThatBuiltTheRun",
    ),
    (
        "the manifest entry stops naming the target the file came from, so counting files per target means parsing names again",
        "internal/engine/entry.go",
        "\t\tTargetID:      f.Target.ID,",
        "\t\tTargetID:      f.Target.Group,",
        "TestTheManifestSaysWhichTargetEachFileCameFrom",
    ),
    (
        "the recipe reader takes the bytes of a node instead of the node, so goccy renders every value through its document formatter",
        "internal/recipe/scalar.go",
        "func (s *scalar) UnmarshalYAML(n ast.Node) error {\n\tb := []byte(n.String())",
        "func (s *scalar) UnmarshalYAML(b []byte) error {\n\tvar _ ast.Node",
        "TestReadingARecipeDoesNotCostTheSquareOfItsSize",
    ),
    (
        "cleanup stops checking how the directory really spells a name, so a filesystem that ignores case lets it delete a name the manifest does not list",
        "internal/audit/cleanup.go",
        "\t\tif actual, known := stored.differing(full); known {",
        "\t\tif actual, known := stored.differing(full); known && false {",
        "TestOneFileUnderTwoSpellingsIsNamedAndNotDeleted",
    ),
    (
        "a debug line is left in a library below the surface, printed with the "
        "builtin that needs no import - it fails no run, trips no exit code and "
        "turns a --json report into text no parser accepts",
        "internal/core/size.go",
        "func ParseSize(s string) (int64, error) {\n\traw := strings.TrimSpace(s)",
        "func ParseSize(s string) (int64, error) {\n\tprintln(\"parsing\", s)\n\traw := strings.TrimSpace(s)",
        "TestNothingBelowASurfaceReachesTheConsoleDirectly",
    ),
    (
        # Three jobs carry the same condition. The comment above the publish job
        # is what tells its condition from the other two.
        "the publish job stops asking whose repository the run came from, so a fork's "
        "pull request can reach the job that deploys the website",
        ".github/workflows/pages.yml",
        "open once anyone can open a pull request.\n    if: >-\n      needs.ci.outputs.publish == 'true' &&\n      (github.event_name == 'workflow_dispatch' ||\n      (github.event.workflow_run.event == 'push' &&\n      github.event.workflow_run.head_repository.full_name == github.repository))",
        "open once anyone can open a pull request.\n    if: >-\n      needs.ci.outputs.publish == 'true' &&\n      (github.event_name == 'workflow_dispatch' ||\n      (github.event.workflow_run.event == 'push' &&\n      github.event.workflow_run.head_branch == 'main'))",
        "TestTheSiteIsPublishedOnlyForAPushToThisRepository",
    ),
    (
        # The command goes back to pointing at a file instead of answering.
        # That was the state until 2026-08-28, and it is useless to the person
        # the notice is for: somebody holding one downloaded binary has no
        # THIRD-PARTY-NOTICES.md anywhere near it.
        #
        # Sliced to nothing rather than replaced by nil, because nil leaves the
        # import unused and a mutation that stops the tree compiling proves
        # nothing. It went BROKEN exactly that way on the first attempt.
        "the licence command stops listing what the binary carries",
        "internal/cli/commands.go",
        "printCarried(out, legal.CarriedHere())",
        "printCarried(out, legal.CarriedHere()[:0])",
        "TestTheLicenceCommandListsWhatTheBinaryLinks",
    ),
    (
        # The permission goes away and nothing fails loudly: the step cannot
        # mint a token, the release goes out, and every other job stays green -
        # while what it published carries no statement anybody can check.
        "the release loses the permission an attestation needs",
        ".github/workflows/release.yml",
        "      id-token: write",
        "      id-token: read",
        "TestTheReleaseAsksForWhatAnAttestationNeeds",
    ),
    (
        # The statement stops being about a named list and becomes about
        # whatever is in a directory, which is how a statement ends up covering
        # files nobody published and missing ones they did.
        "the build attests a glob instead of the list of what it made",
        ".github/workflows/release.yml",
        "          subject-checksums: incoming/build.sha256",
        "          subject-path: incoming/*",
        "TestTheReleaseAttestsWhatItBuilt",
    ),
    (
        # The defect the four phase split exists to prevent: unsigned Windows
        # executables on a release page, replaced later by signed ones. Even a
        # quarter of an hour is long enough for somebody to download one.
        "the build publishes archives that have not been signed yet",
        ".github/workflows/release.yml",
        "          gh release create \"${GITHUB_REF_NAME}\" \"${flags[@]}\"\n",
        "          gh release create \"${GITHUB_REF_NAME}\" \"${flags[@]}\" incoming/*\n",
        "TestTheReleaseHandsTheBuildOverInsteadOfPublishingIt",
    ),
    (
        # The real bug, put back. Measured on this machine on 2026-08-28:
        # selecting the certificate by the display name "Code Signing" finds
        # nothing on a Polish Windows, which calls it "Podpisywanie kodu" - so
        # the script reports a missing card while the card is plugged in and
        # working, and the person holding it starts debugging the reader.
        "the signing script looks for the certificate by name instead of by OID",
        ".github/scripts/sign_release.py",
        "CODE_SIGNING_OID = \"1.3.6.1.5.5.7.3.3\"",
        "CODE_SIGNING_OID = \"Code Signing\"",
        "TestTheSigningScriptRefusesBeforeItSigns",
    ),
    (
        # The workflow trusts the digest it was handed instead of fetching what
        # the release holds. Everything it then attests is a statement about
        # bytes it never saw, which is the difference between an attestation
        # and a rumour.
        "the attestation workflow stops checking that the checksums describe the files it fetched",
        ".github/workflows/attest-release.yml",
        "          sha256sum -c verify-SHA256SUMS.txt",
        "          sha256sum verify-SHA256SUMS.txt",
        "TestTheAttestationWorkflowDoesNotClaimToHaveBuiltAnything",
    ),
    (
        # The pin becomes a name. A name is what a second certificate on the
        # same machine also has, and the release page looks identical either
        # way - which is exactly the accident the pin exists to catch.
        "the certificate is pinned by a name instead of by its bytes",
        "internal/legal/codesign.go",
        "const CodeSigningSHA256 = \"47b79ad3cfa53ef846cad03a59148f8c981d0b1196891e48b8c8d7982b10c148\"",
        "const CodeSigningSHA256 = \"the code signing certificate on the card\"",
        "TestThePinnedCertificateIsADigestWithADate",
    ),
    (
        "the Apple certificate has no expiry that can be read as a date",
        "internal/legal/codesign.go",
        'const AppleDeveloperIDExpires = "2029-10-27"',
        'const AppleDeveloperIDExpires = "soon"',
        "TestThePinnedAppleCertificateIsADigestWithADate",
    ),
    (
        "notarisation that came back anything at all counts as success",
        ".github/scripts/sign_macos.sh",
        'grep -q "status: Accepted"',
        'grep -q "status:"',
        "TestTheMacSigningScriptRefusesOnBothSidesOfSigning",
    ),
    (
        "the release is signed on the card only, and macOS goes out unsigned",
        ".github/scripts/sign_release.py",
        "sign_macos(args.tag, work, args.macos_host, args.dry_run)",
        "pass  # sign_macos removed",
        "TestTheReleaseWillNotBeSignedOnOneMachineOnly",
    ),
    (
        "the workflow that verifies a release can also write to it",
        ".github/workflows/verify-release.yml",
        "    runs-on: windows-latest\n    timeout-minutes: 20\n    permissions:\n      contents: read",
        "    runs-on: windows-latest\n    timeout-minutes: 20\n    permissions:\n      contents: write",
        "TestThePublishedReleaseIsCheckedTheWayAUserWould",
    ),
    (
        "the attesting half goes back to its own list of what a release holds, which stops agreeing with the checksums",
        ".github/workflows/attest-release.yml",
        "          gh release download \"$TAG\" --pattern 'verify-SHA256SUMS.txt'",
        "          gh release download \"$TAG\" --pattern '*.zip' --pattern '*.tar.gz' --pattern 'verify-SHA256SUMS.txt'",
        "TestTheAttestingHalfFetchesWhatTheChecksumsName",
    ),
    (
        "a GIF goes back to writing one frame by default",
        "internal/format/gif/gif.go",
        "\tdefaultFrames = 3",
        "\tdefaultFrames = 1",
        "TestAGeneratedGifReallyCarriesAnAnimation",
    ),
    (
        "a still GIF is quietly animated too, so there is no way back to the older bytes",
        "internal/format/gif/animation.go",
        "\tif m.frames <= 1 {",
        "\tif m.frames <= 0 {",
        "TestAStillGifIsStillAvailableAndSaysSo",
    ),
    (
        "the AVIF ladder claims a picture fits a file far too small to hold it, so the size it promised cannot be met",
        "internal/format/avif/avif.go",
        "\t{640, 480, 18722, 22308}, {320, 240, 7732, 8596}, {256, 256, 6140, 6943}, {160, 120, 3865, 3940},",
        "\t{640, 480, 311, 22308}, {320, 240, 7732, 8596}, {256, 256, 6140, 6943}, {160, 120, 3865, 3940},",
        "TestAvifDrawsAPictureThatGrowsWithTheFileAndAlwaysFits",
    ),
    (
        "planning codes the picture again, so previewing a large run costs what the run costs",
        "internal/format/coded/coded.go",
        "return Picture{Drawing: d.sized(pick.Width, pick.Height)}, nil",
        "return codedNow(r.Measured, d.sized(pick.Width, pick.Height))",
        "TestAvifPlanningDoesNotCodeThePicture",
    ),
    (
        "the syslog process id is counted as four digits always, so one closing entry in ten is a byte short",
        "internal/format/logfile/shapes.go",
        "pidWidth(pid)+len(\"]: \")",
        "4+len(\"]: \")",
        "TestEveryLogShapeHitsTheSizeAcrossSeeds",
    ),
    (
        "the log clock stops advancing, so every entry happens at the same instant again",
        "internal/format/logfile/clock.go",
        "c.at = c.at.Add(c.step)",
        "c.at = c.at.Add(0)",
        "TestALogClockAdvancesByOneTickPerEntry",
    ),
    (
        "timestamps=fixed starts advancing too, so the way back from the breaking change stops being one",
        "internal/format/logfile/clock.go",
        "if o.advancing {",
        "if true {",
        "TestALogWithFixedTimestampsHoldsOneInstant",
    ),
    (
        "the JSON log label goes back to a hash comment, the one line no JSON reader will take",
        "internal/format/logfile/shapes.go",
        "shortest: shortestJSONLine, label: jsonLabel}",
        "shortest: shortestJSONLine, label: hashLabel}",
        "TestTheLogLabelIsALineItsOwnReaderAccepts",
    ),
    (
        "the JPEG XL ladder claims a picture fits a file far too small to hold it, so the size it promised cannot be met",
        "internal/format/jxl/jxl.go",
        "\t{640, 480, 22762, 26371}, {320, 240, 10213, 10213}, {256, 256, 7509, 7637}, {160, 120, 3542, 3891},",
        "\t{640, 480, 147, 26371}, {320, 240, 10213, 10213}, {256, 256, 7509, 7637}, {160, 120, 3542, 3891},",
        "TestJxlDrawsAPictureThatGrowsWithTheFileAndAlwaysFits",
    ),
    (
        "a JPEG XL rung declares a ceiling below what that rung actually codes to",
        "internal/format/jxl/jxl.go",
        "	{80, 60, 1267, 1267}, {40, 30, 731, 731}, {20, 15, 452, 452}, {8, 6, 222, 222},",
        "	{80, 60, 100, 1267}, {40, 30, 731, 731}, {20, 15, 452, 452}, {8, 6, 222, 222},",
        "TestEveryJxlRungStillFitsInsideItsDeclaredCeiling",
    ),
    (
        "JPEG XL planning codes the picture again, so previewing a large run costs what the run costs",
        "internal/format/coded/coded.go",
        "return Picture{Drawing: d.sized(pick.Width, pick.Height)}, nil",
        "return codedNow(r.Measured, d.sized(pick.Width, pick.Height))",
        "TestJxlPlanningDoesNotCodeThePicture",
    ),
    (
        "a named JPEG XL quality trusts a ceiling table measured at a different one, so the picture does not fit the file",
        "internal/format/coded/coded.go",
        "if d.Quality != k.Usual {",
        "if d.Quality == k.Usual {",
        "TestJxlStillFitsWhenTheQualityIsNotTheOneTheCeilingsWereMeasuredAt",
    ),
    (
        "a named quality trusts a ceiling table measured at a different one, so the picture does not fit the file",
        "internal/format/coded/coded.go",
        "if d.Quality != k.Usual {",
        "if d.Quality == k.Usual {",
        "TestAvifStillFitsWhenTheQualityIsNotTheOneTheCeilingsWereMeasuredAt",
    ),
    (
        "the deepest nesting an archive offers goes past what a tar header can hold",
        "internal/format/archive/layout.go",
        "maxDepth = 50",
        "maxDepth = 200",
        "TestTheDeepestPathEveryFormatCanMakeStillFitsAUstarHeader",
    ),
    (
        "the ceiling on nesting stops being one tar actually enforces",
        "internal/format/archive/layout.go",
        "return maxDepth }",
        "return maxDepth * 10 }",
        "TestAPathOneStepPastTheCeilingIsRefusedByTar",
    ),
    (
        "an archive nobody asked to nest starts out nested, moving the bytes of every archive ever written",
        "internal/format/archive/layout.go",
        "defaultDepth = 0",
        "defaultDepth = 1",
        "TestAnArchiveNobodyAskedToNestIsStillFlat",
    ),
    (
        "the directories an archive names come innermost first, so a reader meets a child before its parent",
        "internal/format/archive/layout.go",
        "Layout{Depth: i}.Path(\"\")",
        "Layout{Depth: l.Depth + 1 - i}.Path(\"\")",
        "TestTheDirectoriesAnArchiveNamesComeOutermostFirst",
    ),
    (
        "a compressed archive stops giving back what the compressor freed, so it comes out short",
        "internal/format/zip/filler.go",
        "size := m.fillerSize + got",
        "size := m.fillerSize + got*0",
        "TestACompressedArchiveStillHitsTheSizeToTheByte",
    ),
    (
        "asking for compression quietly stores everything and only grows the padding",
        "internal/format/targz/size.go",
        "gzip.NewWriterLevel(sm, m.squeeze.Level)",
        "gzip.NewWriterLevel(sm, m.squeeze.Level*0)",
        "TestAskingForCompressionActuallyCompresses",
    ),
    (
        "compression stops being refused when the size is left to the contents, so a length is planned that only compressing could give",
        "internal/format/archive/compression.go",
        "if r.SizeFromContents {",
        "if r.SizeFromContents && false {",
        "TestCompressionWithASizeFromTheContentsIsRefusedNamingBoth",
    ),
    (
        "compression stops being refused beside a password, so a locked entry would have to be held in memory whole",
        "internal/format/archive/compression.go",
        "if locked {",
        "if locked && false {",
        "TestCompressionWithAPasswordIsRefusedNamingBoth",
    ),
    (
        "an archive nobody asked to compress starts compressing, moving the bytes of every archive ever written",
        "internal/format/archive/compression.go",
        "return Squeeze{Name: CompressNone, Level: flate.NoCompression}, nil",
        "return Squeeze{Name: CompressDefault, Level: levels[CompressDefault]}, nil",
        "TestAnArchiveNobodyAskedToCompressIsStored",
    ),
    (
        "the plain log draws from every severity this format knows rather than from the mix that was chosen",
        "internal/format/logfile/shapes.go",
        "func appendPlain(dst []byte, st *state, want int64) []byte {\n\tlevel := pick(st.rng, st.opt.levels)",
        "func appendPlain(dst []byte, st *state, want int64) []byte {\n\tlevel := pick(st.rng, levelSets[\"realistic\"])",
        "TestTheLogSeverityMixIsDrawnAndSetsTheMinimum",
    ),
    (
        "the padding drops a comma whatever the dialect, so a semicolon table never exercises its own quoting",
        "internal/format/csvfile/csv.go",
        "both := string(sep) + \" \"",
        "both := \", \"",
        "TestTheCSVDialectIsInTheFileAndMovesTheFloor",
    ),
    (
        # quote_style none has to change the CONTENT, not only the punctuation.
        # Keep dropping separators into an unquoted description and every row
        # of a none table is ragged, at exactly the right size.
        "a description under quote_style none keeps carrying separators it has no quotes for",
        "internal/format/csvfile/csv.go",
        "if carries && i%3 == 0 {",
        "if (carries || true) && i%3 == 0 {",
        "TestEveryCSVDialectIsWellFormed",
    ),
    (
        # The six columns this format has always written come out in a
        # different order. Same count, same widths, same size, and every
        # reader still parses it - somebody's pinned hash is simply wrong now.
        "the six original columns come out in a different order",
        "internal/format/csvfile/dialect.go",
        'var baseColumns = []string{"id", "name", "email", "amount", "created"}',
        'var baseColumns = []string{"name", "id", "email", "amount", "created"}',
        "TestTheDefaultCSVStillHasItsSixOriginalColumns",
    ),
    (
        # The width is stored and the writer ignores it: every table comes out
        # six columns wide whatever was ordered. Right size, parses everywhere,
        # every row agreeing with every other - only a guard counting the
        # fields against the number asked for sees it.
        "the table is six columns wide whatever width was ordered",
        "internal/format/csvfile/csv.go",
        "for at := 0; at < r.dia.columns-1; at++ {",
        "for at := 0; at < defaultColumns-1; at++ {",
        "TestTheCSVColumnCountIsInTheFileAndMovesTheFloor",
    ),
    (
        # The manifest reports the count this format started with rather than
        # the one the run used, so a script reading the manifest is told the
        # wrong width about a perfectly correct file.
        "the manifest names six columns whatever width was written",
        "internal/format/csvfile/csv.go",
        '"columns":     d.columns,',
        '"columns":     defaultColumns,',
        "TestTheCSVManifestRecordsTheDialectAsFacts",
    ),
    (
        # A setting renamed in the registry and not in the README is exactly the
        # drift that left log saying "none" while it carried eight settings, and
        # zip listing three of its eight. The page still reads perfectly - it is
        # simply describing a build that no longer exists.
        "a setting is renamed in the registry and the README keeps the old name",
        "internal/format/csvfile/dialect.go",
        "Name: QuoteStyle, Kind: format.PropertyChoice,",
        "Name: QuoteStyle + \"_v2\", Kind: format.PropertyChoice,",
        "TestTheReadmeSettingsTableAgreesWithTheRegistry",
    ),
    (
        # The other half: a format the registry has and the first page a visitor
        # reads does not. jxl arrived this way on 2026-08-31 and sat unlisted.
        "a format is registered under a name the README's own list does not carry",
        "internal/format/jxl/jxl.go",
        'ID:          "jxl",',
        'ID:          "jxl2",',
        "TestTheReadmeListsEveryFormatItShips",
    ),
    (
        "the registry folds a choice again, so a value the declaration does not spell reaches the generator",
        "internal/format/format.go",
        "if raw == c {",
        "if strings.EqualFold(raw, c) {",
        "TestAValueTheDeclarationDoesNotSpellIsRefusedByTheRegistry",
    ),
    (
        "an owner the archive does not know falls through to no owner at all, the way it did before",
        "internal/format/archive/ownership.go",
        "\tdefault:",
        "\tcase \"a value no declaration contains\":",
        "TestAnOwnerTheArchiveDoesNotKnowIsRefusedRatherThanDropped",
    ),
    (
        "the manifest reports the owner the archive would have had anyway, so asking for root leaves no trace",
        "internal/format/targz/targz.go",
        "p.Properties[archive.EntryOwner] = own.Stated.Owner",
        "p.Properties[archive.EntryOwner] = archive.OwnerUnset",
        "TestTheArchiveManifestSaysWhoOwnsTheEntries",
    ),
    (
        "the archive package goes back to writing out the list of compression words by hand",
        "internal/format/archive/compression.go",
        "Reason: axes[Compression].Allows(raw),",
        "Reason: core.Says(\"archive.CompressionWords\", \"it takes one of: best, default, fast, none\"),",
        "TestTheSentenceNamingWhichWordsASettingTakesIsWrittenInOnePlace",
    ),
    (
        "an archive refuses an owner in words of its own rather than the declaration's",
        "internal/format/archive/ownership.go",
        "Reason: axes[EntryOwner].Allows(raw),",
        "Reason: core.Says(\"archive.OwnerWords\", \"it is not an owner this build knows\"),",
        "TestAnArchiveRefusesAValueInTheWordsTheRegistryBuilds",
    ),
    (
        "the reader stops recognising an owner the declaration still offers",
        "internal/format/archive/ownership.go",
        "case OwnerUser:",
        'case OwnerUser + "-gone":',
        "TestEveryWordTheArchiveDeclarationOffersIsOneItsReaderAccepts",
    ),
    (
        "a comment in the repository is written in Polish, which D9 forbids and no character based check can see",
        "internal/format/archive/compression.go",
        "\ts := Squeeze{Name: raw, Level: level}",
        "\t// Tutaj jest wynik, ktory oddajemy dalej.\n\ts := Squeeze{Name: raw, Level: level}",
        "TestNoCommentInTheRepositoryIsWrittenInPolish",
    ),
    (
        "generate goes back to planning with a context nobody can finish, so Ctrl+C waits for the whole plan",
        "internal/cli/generate.go",
        "engine.PlanContext(ctx, targets, opt)",
        "engine.Plan(targets, opt)",
        "TestPlanningStopsBeforeItWalksToTheFarTarget",
    ),
    (
        "validate goes back to planning with a context nobody can finish",
        "internal/cli/recipecmd.go",
        "engine.PlanContext(ctx, fromrecipe.Targets(rec), opt)",
        "engine.Plan(fromrecipe.Targets(rec), opt)",
        "TestPlanningFromTheCommandLineCanBeStopped",
    ),
    (
        "a stopped validate falls through to the machine readable report and calls the recipe invalid",
        "internal/cli/recipecmd.go",
        "stopped := errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)",
        "stopped := false && (errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded))",
        "TestAStoppedValidateDoesNotCallTheRecipeInvalid",
    ),
    (
        "a zip ordered at exactly its bare size takes the early return even when it is squeezed, so nothing gives the freed bytes back",
        "internal/format/zip/zip.go",
        "case target == bare && !m.squeeze.On():",
        "case target == bare:",
        "TestACompressedZipIsEitherWrittenAtItsSizeOrRefusedInWords",
    ),
    (
        "a recipe stops being checked for how deeply it nests, so 40 kB can ask for as much heap as the machine has",
        "internal/recipe/canonical.go",
        "if depth := nestingDepth(src); depth > MaxNestingDepth {",
        "if depth := nestingDepth(src); false && depth > MaxNestingDepth {",
        "TestAHostileRecipeCannotHangTheReader",
    ),
    (
        # The plainest way around every import based guard here: curl needs no
        # networking package of its own.
        "the command line binary gains the ability to start a program",
        "cmd/tfg/main.go",
        '\t"context"\n\t"os"',
        '\t"context"\n\t_ "os/exec"\n\t"os"',
        "TestTheCommandLineBinaryCannotStartAProcess",
    ),
    (
        # An address INSIDE a longer literal, which is the shape the first
        # version of this guard read straight past.
        "an endpoint replaces a namespace inside a longer string",
        "internal/format/svgfile/svg.go",
        "http://www.w3.org/2000/svg",
        "https://telemetry.example/v1",
        "TestNothingShippedHoldsAnUndeclaredWayOut",
    ),
    (
        "the scanner stops seeing a socket call",
        "internal/guard/notelemetry_test.go",
        "if socketCalls[name] {",
        "if socketCalls[name] && false {",
        "TestTheTelemetryScannerRejectsCodeItMustReject",
    ),
    (
        # One careless line is all it takes for an unsigned binary to reach a
        # release page that a person is supposed to sign for.
        "the build on demand gains permission to write",
        ".github/workflows/dev-build.yml",
        "  contents: read",
        "  contents: write",
        "TestTheBuildOnDemandCannotPublishAndSaysItIsUnofficial",
    ),
    (
        # Verified by hand on 2026-09-05 before this entry was written: with the
        # reversal in place the guard names files_0119.txt as offered out of
        # place, and every other cleanup guard stays green - they ask what was
        # removed, not in what order it was offered.
        "the parallel pass answers in completion order rather than in the order the manifest lists",
        "internal/audit/parallel.go",
        "out[i] = one(i, scratch)",
        "out[len(out)-1-i] = one(i, scratch)",
        "TestCleanupOffersTheFilesInTheOrderTheManifestListsThem",
    ),
    (
        # Verified by hand on 2026-09-05 before this entry was written: with the
        # old stat question back, the guard reports that the run went ahead over
        # a name somebody else's link was holding - which is also the proof that
        # the old behaviour really did replace it.
        "a name held by a link pointing nowhere stops being a name that is taken",
        "internal/engine/preflight.go",
        "\tif l == nil {\n",
        "\tif true {\n\t\treturn core.PathExists(path), \"\"\n\t}\n\tif l == nil {\n",
        "TestANameTakenByALinkPointingNowhereIsStillTaken",
    ),
    (
        # A directory that refuses a LISTING needs an ACL on Windows, so the
        # guard skips there and runs on the other two systems in the matrix.
        # The mutation has to be tried on one of those.
        "a directory that cannot be listed is read as an empty one, so a run writes over what is inside",
        "internal/engine/preflight.go",
        "\t\treturn &listing{exact: map[string]struct{}{}, folded: map[string][]string{}}\n\t}\n\tif err != nil {\n\t\treturn nil\n\t}",
        "\t\treturn &listing{exact: map[string]struct{}{}, folded: map[string][]string{}}\n\t}\n\tif err != nil {\n\t\treturn &listing{exact: map[string]struct{}{}, folded: map[string][]string{}}\n\t}",
        "TestADirectoryThatCannotBeListedIsStillAskedAboutEveryName",
    ),
    (
        # The metric the performance report asked for. Measured 2026-09-05: with
        # it in place all four of the older plan ceiling guards stay green, and
        # only this one notices - which is why it was written.
        "the plan ceiling asks about the last collection rather than about what has been allocated",
        "internal/engine/planmemory.go",
        "\"/gc/heap/allocs:bytes\"",
        "\"/gc/heap/live:bytes\"",
        "TestThePlanCeilingAsksAboutAllocationRatherThanTheLastCollection",
    ),
    (
        "a format goes back to keeping its own copy of the bulk filler loop",
        "internal/format/png/png.go",
        "\tif err := core.WriteRandomBE(ctx, io.MultiWriter(crc, w), seed, n); err != nil {\n\t\treturn err\n\t}\n",
        "\trng := core.NewRand(seed)\n\tfor range n {\n\t\tif _, err := io.MultiWriter(crc, w).Write([]byte{byte(rng.Uint64())}); err != nil {\n\t\t\treturn err\n\t\t}\n\t}\n",
        "TestBulkRandomBytesComeFromOnePlace",
    ),
    (
        "planning goes back to coding the picture it throws away, so a preview of a large run costs what the run costs",
        "internal/format/png/png.go",
        "\tif !look.Placeholder() && r.Bytes >= ladderCeiling+iendSize+chunkOverhead &&\n",
        "\tif false && !look.Placeholder() && r.Bytes >= ladderCeiling+iendSize+chunkOverhead &&\n",
        "TestPlanningAPictureDoesNotCodeIt",
    ),
    (
        "the ceiling planning trusts drops below what the top rung really codes to, so planning accepts sizes the writer cannot deliver",
        "internal/format/png/png.go",
        "const ladderCeiling = 16384\n",
        "const ladderCeiling = 4096\n",
        "TestTheLadderCeilingIsAboveEveryPictureTheTopRungMakes",
    ),
    (
        # Half of all sizes are unreachable in a two byte encoding, and the
        # promise is that the tool refuses rather than rounds. Let every size
        # through and a UTF-16 file comes out an odd number of bytes long -
        # which three readers reject and three others repair in silence.
        "a wide encoding accepts an odd size instead of refusing it",
        "internal/format/textenc/textenc.go",
        "if (fileBytes-int64(len(c.Preamble())))%c.width() == 0 {",
        "if (fileBytes-int64(len(c.Preamble())))%c.width() == 0 || true {",
        "TestAWideEncodingRefusesAnOddSizeAndNamesOneItCanWrite",
    ),
    (
        # The content budget is file bytes divided by the width of a character.
        # Divide by one and the file comes out twice as long as it was ordered.
        "the content budget forgets that a character costs two bytes",
        "internal/format/textenc/textenc.go",
        "return (fileBytes - int64(len(c.Preamble()))) / c.width()",
        "return fileBytes - int64(len(c.Preamble()))",
        "TestATextFileIsTheEncodingItDeclares",
    ),
    (
        # The encoder holds the tail of a character split across two writes.
        # Our own generators never split one, so this is the defence that only
        # a guard written for it can redden.
        "a character split across two writes loses its tail",
        "internal/format/textenc/textenc.go",
        "w.part = append(w.part[:0], p...)",
        "w.part = w.part[:0]",
        "TestACharacterSplitAcrossTwoWritesSurvives",
    ),
    (
        # The note has to say what the label COSTS in this encoding. Report the
        # length of the string instead and it is out by a factor of two.
        "the note about a missing label reports its cost in the wrong encoding",
        "internal/format/prose/prose.go",
        "format.NoRoomForTheLabel(codec.Cost(int64(len(line))), r.Bytes)",
        "format.NoRoomForTheLabel(int64(len(line)), r.Bytes)",
        "TestALabelThatWillNotFitSaysWhatItWouldCost",
    ),
    (
        # Saying nothing and saying utf-8 out loud have to be the same file. Give
        # the default a mark and every hash in the golden file moves, which is a
        # breaking change dressed as a new setting.
        "the default encoding starts writing a byte order mark",
        "internal/format/textenc/textenc.go",
        "func Default() Codec { return Codec{name: UTF8} }",
        "func Default() Codec { return Codec{name: UTF8, bom: true} }",
        "TestTheDefaultEncodingIsTheBytesTheseFormatsAlwaysWrote",
    ),
    (
        # The content budget is file bytes divided by the width of a character,
        # which is only the same as "how much prose fits" while the vocabulary
        # is ASCII. One accented word is the day that stops being true.
        "the filler vocabulary stops being ASCII, and the width arithmetic stops holding",
        "internal/format/txt/txt.go",
        '"account", "after", "again", "amount", "answer", "before", "between",',
        '"acc\u00f3unt", "after", "again", "amount", "answer", "before", "between",',
        "TestTheTextGeneratorsWriteOnlyASCII",
    ),
    (
        # Look the value up and then ignore what came back, keeping every
        # symbol in use so the tree still builds. Every layout comes out as
        # one record per line, at the right size, parsing everywhere - the
        # file is simply not the one that was ordered.
        "the json layout is read and then ignored",
        "internal/format/jsonfile/style.go",
        "\ts, known := styles[v]",
        "\ts, known := styles[RecordPerLine]",
        "TestAJSONDocumentIsLaidOutTheWayItWasOrdered",
    ),
    (
        # The floor is worked out for the DEFAULT layout rather than the one
        # asked for, so an indented document is offered a size it cannot hold.
        "the json minimum is worked out for the wrong layout",
        "internal/format/jsonfile/json.go",
        "customers.New(s.Spelling, words).Shortest()",
        "customers.New(defaultStyle().Spelling, words).Shortest()",
        "TestEachJSONLayoutAnswersForItsOwnMinimum",
    ),
    (
        # Saying nothing has to be the layout this format always wrote. Move
        # the default and every hash anybody recorded moves with it.
        "the default json layout stops being the one it always was",
        "internal/format/jsonfile/style.go",
        "func defaultStyle() style { return recordPerLine }",
        "func defaultStyle() style { return minified }",
        "TestTheDefaultLayoutIsTheBytesJSONAlwaysWrote",
    ),
    (
        # The clamp that keeps an argument to IntN positive stops clamping.
        # At 800 by 600 nothing changes, because every argument is already
        # positive - which is exactly why this needed a guard: the defect is
        # invisible at the only size this format could produce until now.
        # Measured 2026-09-08 by running it: IntN(0) and IntN(-30) panic with
        # "invalid argument to IntN".
        "an SVG canvas smaller than the margins its shapes assume",
        "internal/format/svgfile/svg.go",
        "\tif n < 1 {",
        "\tif n < 1 && false {",
        "TestASvgCanvasSmallerThanItsOwnMarginsStillDraws",
    ),
    (
        # The clamp that keeps a shape's lower edge out of the strip the label
        # sits in stops clamping. Inert at 800 by 600 - the widest shape lands
        # two units short of the strip - so only a small canvas can see it.
        # This is the defect the strip was added for in the first place: about
        # one shape in ten landed on the label, 11.0% and 10.3% measured.
        "a shape reaches past the drawing into the label strip",
        "internal/format/svgfile/svg.go",
        "func fit(extent, room int) int { return min(extent, room) }",
        "func fit(extent, room int) int { _ = room; return extent }",
        "TestNoSvgShapeReachesIntoTheStripTheLabelSitsIn",
    ),
    (
        # A drawing too short to show the label claims to carry one anyway.
        # Nothing about the bytes changes shape, the size stays exact, and the
        # manifest quietly says label_embedded on a file where the label is
        # painted off the canvas. Rule 6, in the form that is hardest to see.
        "a drawing too short for the label claims to carry one",
        "internal/format/svgfile/svg.go",
        "func labelFits(h int) bool { return h > TextBand }",
        "func labelFits(h int) bool { return h > TextBand || true }",
        "TestASvgTooShortForTheLabelSaysSo",
    ),
    (
        # Leaving a dimension out stops meaning the same as writing its
        # declared default. Two journeys through the parser, the registry and
        # the generator, allowed to disagree by accident - and every recipe
        # written before this setting existed takes the first one.
        "silence about the SVG canvas stops meaning the declared default",
        "internal/format/imagedim/imagedim.go",
        "\t\treturn fallback, nil",
        "\t\treturn fallback + 1, nil",
        "TestSayingTheSvgCanvasOutLoudChangesNoByte",
    ),
    (
        "the XML declaration goes back to naming one encoding whatever the bytes are",
        "internal/format/xmlfile/xml.go",
        "\treturn declarationUTF16",
        "\treturn declarationUTF8",
        "TestTheXMLDeclarationNamesTheEncodingTheBytesAreIn",
    ),
    (
        # Repointed 2026-11-18 (#252): a range is drawn a stretch at a time, drawOne and settleDrawn.
        "a drawn size goes back to being used whether the format can write it or not",
        "internal/engine/drawsizes.go",
        "\t\tt.Sizes[from+j] = d.size",
        "\t\tt.Sizes[from+j] = d.want",
        "TestASizeTheFormatCannotWriteIsMovedInsideTheRange",
    ),
    (
        # Repointed 2026-11-18 (#252): a range is drawn a stretch at a time, drawOne and settleDrawn.
        "a size is moved to fit the format and nothing records that it was",
        "internal/engine/drawsizes.go",
        "\t\tt.SizeMoved[from+j] = d.size != d.want",
        "\t\tt.SizeMoved[from+j] = false",
        "TestAMovedSizeIsReported",
    ),
    (
        "snapping walks past the top of the range instead of stopping at it",
        "internal/engine/drawsizes.go",
        "\tfor at := from; at <= limit; {",
        "\tfor at := from; ; {",
        "TestARangeHoldingNoWritableSizeIsRefusedBeforeAnyFile",
    ),
    (
        # Repointed 2026-11-18 (#252): a range is drawn a stretch at a time, drawOne and settleDrawn.
        "snapping starts from somewhere that depends on how many files were asked for",
        "internal/engine/drawsizes.go",
        "\tgot, plan, err := firstWritable(ctx, desc, req, want, t.Range.Max)",
        "\tgot, plan, err := firstWritable(ctx, desc, req, want+int64(len(t.Sizes)), t.Range.Max)",
        "TestSnappingStillLeavesTheEarlierFilesAlone",
    ),
    # Repointed 2026-10-14, when html.go was split into settings.go, page.go,
    # blocks.go, catalogue.go and characters.go - the defects are the same.
    (
        "a fragment gets the skeleton of a whole page in front of it",
        "internal/format/htmlfile/page.go",
        '\tif s.shape == structureDocument {\n\t\tp = m[headOpen]',
        '\tif true {\n\t\tp = m[headOpen]',
        "TestAFragmentCarriesNoSkeletonAndAPageCarriesOne",
    ),
    (
        "every shape of HTML inherits the floor of a whole page",
        "internal/format/htmlfile/html.go",
        "\treturn int64(len(s.prologue())) + c.openingBytes()",
        "\treturn int64(len(s.spelling()[headOpen]+s.spelling()[headClose])) + c.openingBytes()",
        "TestEachHTMLShapeAnswersForItsOwnMinimum",
    ),
    (
        "a fragment is given a title, which belongs to a head it has not got",
        "internal/format/htmlfile/html.go",
        "\thead, extra := plain, int64(0)",
        "\thead, extra := \"<title>\"+label+\"</title>\"+plain, int64(0)",
        "TestTheLabelIsVisibleInBothHTMLShapes",
    ),
    (
        "an HTML recipe that says nothing gets a fragment instead of a page",
        "internal/format/htmlfile/settings.go",
        "choice(props, settingStructure, structureDocument, structureFragment)",
        "choice(props, settingStructure, structureFragment, structureDocument)",
        "TestTheDefaultHTMLShapeIsTheBytesItAlwaysWrote",
    ),
    (
        "the floor of an html page carries a byte of text nobody needed",
        "internal/format/htmlfile/html.go",
        "\treturn int64(len(s.prologue())) + c.openingBytes() + c.linksBytes() + c.shortestRecord() + c.closingBytes()",
        "\treturn int64(len(s.prologue())) + c.openingBytes() + c.linksBytes() + c.shortestRecord() + c.closingBytes() + 1",
        "TestEveryHTMLSettingAnswersForItsOwnMinimum",
    ),
    (
        "html nesting opens half the levels it was asked for",
        "internal/format/htmlfile/content.go",
        "\tfor k := 0; k < s.nesting && out.Err() == nil; k++ {",
        "\tfor k := 0; k < s.nesting/2 && out.Err() == nil; k++ {",
        "TestNestingPutsTheContentThatManyLevelsDeep",
    ),
    (
        "the manifest records no html nesting whatever was asked",
        "internal/format/htmlfile/settings.go",
        "\t\tsettingNesting:     s.nesting,",
        "\t\tsettingNesting:     0,",
        "TestEveryHTMLSettingIsRecordedInTheManifest",
    ),
    (
        "an html recipe that says nothing gets a level of nesting",
        "internal/format/htmlfile/settings.go",
        "\tif !ok || v == \"\" {\n\t\treturn 0, nil",
        "\tif !ok || v == \"\" {\n\t\treturn 1, nil",
        "TestTheDefaultHTMLSettingsAreTheBytesItAlwaysWrote",
    ),
    (
        "the catalogue of every element loses search",
        "internal/format/htmlfile/catalogue.go",
        "<search><form>",
        "<div><form>",
        "TestEveryElementOfTheStandardIsInTheCatalogue",
    ),
    (
        "the arabic paragraph loses its direction",
        "internal/format/htmlfile/characters.go",
        "`<p lang=\"ar\" dir=\"rtl\">`",
        "`<p lang=\"ar\">`",
        "TestInternationalCarriesEveryScriptAndASCIICarriesNone",
    ),
    (
        "the html byte order mark lands where it was not ordered",
        "internal/format/htmlfile/page.go",
        "\tif s.bom {",
        "\tif !s.bom {",
        "TestTheHTMLByteOrderMarkIsThereOnlyWhenOrdered",
    ),
    (
        "the command line names a damage setting and stops saying what it may be",
        "internal/cli/damagecmd.go",
        "\t\tfmt.Fprintf(out, \"  %-14s %s\\n\", p.Name, p.Allowed())",
        "\t\tfmt.Fprintf(out, \"  %-14s %s\\n\", p.Name, \"\")",
        "TestTheCommandLineSaysWhatEveryDamageTakes",
    ),
    (
        "the smallest file a damage announces stops following its declaration",
        "internal/cli/damagecmd.go",
        "d.ID, core.ExactBytes(engine.DamageFloor(d)))",
        "d.ID, core.ExactBytes(min(engine.DamageFloor(d), 1)))",
        "TestTheSmallestFileTheDamageCommandAnnouncesIsOneARunAccepts",
    ),
    (
        "the machine readable damage list keeps the names and drops the settings",
        "internal/describe/damage.go",
        "Parameters: PropertiesOf(d.Parameters),",
        "Parameters: PropertiesOf(d.Parameters[:0]),",
        "TestTheMachineReadableDamageListCarriesTheWholeDeclaration",
    ),
    (
        "a command joins the dispatch and nobody adds it to the list watching --help",
        "internal/cli/commands.go",
        "\t\t\tVerb: \"formats\", Summary:",
        "\t\t\tVerb: \"listing\", Summary:",
        "TestEveryCommandTakingItsOwnArgumentsIsWatchedForHelp",
    ),
    (
        "the format list answers about the first of two names instead of refusing",
        "internal/cli/opening.go",
        "\tcase 1:\n\t\treturn names[0], ExitOK, true",
        "\tdefault:\n\t\treturn names[0], ExitOK, true",
        "TestAListingCommandRefusesANameItCannotAnswerAbout",
    ),
    (
        # The command line binary takes the window's font along. Nothing
        # structural stops an import like this, and tfg license would start
        # naming a font the registry and the notices say only the window has.
        "the command line binary links the window's font",
        "cmd/tfg/main.go",
        '\t"github.com/donislawdev/TestingFilesGenerator/internal/cli"',
        '\t"github.com/donislawdev/TestingFilesGenerator/internal/cli"\n\t_ "github.com/donislawdev/TestingFilesGenerator/internal/gui/font"',
        "TestTheCommandLineCarriesOnlyTheEmbeddedBytesMarkedForIt",
    ),
    (
        # The libraries beside the program go out unsigned.
        "the signing skips the libraries",
        ".github/scripts/sign_release.py",
        '    signed = programs + [n for n in inside if n.endswith(".dll")]',
        '    signed = programs + [n for n in inside if n.endswith(".dylib")]',
        "TestTheSigningRepacksWholeAndSignsTheLibraries",
    ),
    (
        # The published archives are checked for the program's signature and
        # nobody asks the libraries.
        "the verification stops asking the libraries who signed them",
        ".github/workflows/verify-release.yml",
        "-Include *.exe, *.dll)",
        "-Include *.exe)",
        "TestThePublishedWindowArchiveIsCheckedForTheRenderer",
    ),
    (
        "a checkout with a with block of its own keeps the token again, which "
        "is the shape a line based search would read wrong",
        ".github/workflows/pages.yml",
        "        with:\n          persist-credentials: false\n          # The commit CI passed on",
        "        with:\n          # The commit CI passed on",
        "TestEveryCheckoutTurnsItsTokenOff",
    ),
    (
        "the preset expands into a seed of its own, which a recipe building on it "
        "could not tell from the file's",
        "internal/preset/build.go",
        "\tbody, err := recipe.Compose(recipe.Document{Targets: p.targets})\n",
        "\tbody, err := recipe.Compose(recipe.Document{Targets: p.targets, Seed: \"1\"})\n",
        "TestAPresetExpandsToTargetsAndNothingElse",
    ),
    (
        "the file's own targets go before the preset's, leaving every byte in "
        "place and the manifest in another order",
        "internal/recipe/extends.go",
        "\tmerged.Targets = append(append([]rawTarget{}, from.Targets...), own.Targets...)\n",
        "\tmerged.Targets = append(append([]rawTarget{}, own.Targets...), from.Targets...)\n",
        "TestARecipeBuildingOnAPresetGivesTheBytesOfTheEjectedOneWithItsTargetsAppended",
    ),
    (
        "a refusal about a parameter the preset does not take arrives addressed "
        "to the preset line rather than to the parameter's, so a form marks the "
        "wrong box",
        "internal/preset/read.go",
        '\t\tproblem.At = recipe.KeyWith + "." + unknownParameter.Name\n',
        "\t\tproblem.At = recipe.KeyExtends\n",
        "TestEveryRefusalAboutThePresetSideOfARecipeNamesItsLine",
    ),
    (
        "the refusal about a joint limit goes back to rounding both counts, so "
        "a request just over the limit prints as the limit itself",
        "internal/format/jointlimit.go",
        "\tif j.per() > 1 && got/j.per() != j.Max/j.per() {\n",
        "\tif j.per() > 1 {\n",
        "TestNoJointLimitRefusalPrintsTheRequestAndTheLimitAsOneNumber",
    ),
    (
        "a rule binding two settings stops saying what it counts, so its exact "
        "refusal ends without a noun",
        "internal/format/png/png.go",
        '\t\t\tUnit: "megapixels", Per: 1_000_000, Base: "pixels",\n',
        '\t\t\tUnit: "megapixels", Per: 1_000_000,\n',
        "TestEveryJointLimitSaysWhatItCounts",
    ),
    (
        "no preset says which one the window opens on, so it falls back to the "
        "first id in alphabetical order",
        "internal/preset/emptyandminimal.go",
        "\t\tLanding: true,\n",
        "\t\tLanding: false,\n",
        "TestExactlyOnePresetOpensTheWindow",
    ),
    (
        "the formats are taken in the order they were typed, so one selection "
        "written two ways makes two recipes and two recipe_hash values",
        "internal/preset/emptyandminimal.go",
        "\tfor _, id := range format.IDs() {\n\t\tif !wanted[id] {\n\t\t\tcontinue\n\t\t}\n",
        "\tfor _, id := range ids {\n\t\tif false && wanted[id] {\n\t\t\tcontinue\n\t\t}\n",
        "TestTheMinimalSetIsTheSameWhateverOrderTheFormatsAreNamedIn",
    ),
    (
        "one format is laid out twice, which the counts of formats and of empty "
        "files cannot see because both of them are counts of a map",
        "internal/preset/emptyandminimal.go",
        "\t\t\tminimal = append(minimal, minimalFile{desc: d, size: floor, sharesExtension: shares})\n\t\t\tcontinue\n",
        "\t\t\tminimal = append(minimal, minimalFile{desc: d, size: floor, sharesExtension: shares}, minimalFile{desc: d, size: floor, sharesExtension: shares})\n\t\t\tcontinue\n",
        "TestTheMinimalSetSitsOnEveryFormatsFloor",
    ),
    (
        "a format is registered under the word that means every format, so the "
        "formats parameter can never reach it",
        "internal/format/txt/txt.go",
        '\tID: "txt", Name',
        '\tID: "all", Name',
        "TestNoFormatIsCalledByTheWordThatMeansAllOfThem",
    ),
    (
        "a set built with no empty half goes quiet about it, so a preset named "
        "after both halves ships one without a word",
        "internal/preset/emptyandminimal.go",
        "\tfor _, d := range descs {\n\t\tif smallest(d) == 0 {\n\t\t\treturn nil\n\t\t}\n\t}\n",
        "\tif len(descs) >= 0 {\n\t\treturn nil\n\t}\n",
        "TestASetWithNoEmptyHalfSaysSoAndOneWithBothStaysQuiet",
    ),
    (
        "two spellings of one item are compared before either is normalised, "
        "so PNG and png become two targets of one id",
        "internal/preset/build.go",
        "\t\titem := typed\n\t\tif l.keep != nil {\n\t\t\titem = l.keep(typed)\n\t\t}\n\t\tkey := item\n",
        "\t\titem := typed\n\t\tkey := item\n\t\tif l.keep != nil {\n\t\t\titem = l.keep(typed)\n\t\t}\n",
        "TestAListParameterRefusesTwoSpellingsOfOneItem",
    ),
    (
        "a composed recipe goes back to the marshaller's flat sequences, so a "
        "target pasted in from the documents no longer lines up",
        "internal/recipe/compose.go",
        "\treturn yaml.MarshalWithOptions(doc, yaml.IndentSequence(true))\n",
        "\treturn yaml.Marshal(doc)\n",
        "TestAComposedRecipeIsWrittenTheWayAPersonWritesOne",
    ),
    (
        "a group a parameter emptied goes quiet, so a set of seven groups "
        "ships as six and nothing in the run says which one is missing",
        "internal/preset/uploadvalidation.go",
        "\tif s.bulk == 0 {\n\t\tout = append(out, core.Says(\"preset.BulkNought\", \"bulk is 0, so this set holds no mass upload.\"))\n\t}\n",
        "\t_ = s.bulk\n",
        "TestAGroupAPresetLeavesOutIsSaidOutLoud",
    ),
    (
        "a list of formats refused stops naming what this build does have, so "
        "somebody who typed heic has nowhere to find out what it takes",
        "internal/preset/build.go",
        "\"this build has no format called that. It has: %s\", core.A(\"Join\", strings.Join(format.IDs(), \", \")))",
        "\"this build has no format called that\")",
        "TestAListOfFormatsRefusedNamesWhatThisBuildHas",
    ),
    (
        "the file at the limit is renamed, so every manifest written from this "
        "preset carries a recipe_hash that no longer matches the one it had",
        "internal/preset/limitset.go",
        '\tout = append(out, step{id: "at_limit", size: s.limit, accept: true})\n',
        '\tout = append(out, step{id: "at_the_limit", size: s.limit, accept: true})\n',
        "TestEjectingAPresetGivesTheBytesItAlwaysGave",
    ),
    (
        "the dialect group stops varying the settings that are switches, so a "
        "table with no header row quietly leaves the set",
        "internal/preset/tabularimport.go",
        "\t\tif p.Kind == format.PropertyChoice || p.Kind == format.PropertyBool {\n",
        "\t\tif p.Kind == format.PropertyChoice {\n",
        "TestEveryDialectTheTableDeclaresIsInTheSet",
    ),
    (
        "a type allowed and denied at once builds a set holding one file to "
        "accept and another to turn away, both of them that type",
        "internal/preset/uploadset.go",
        "\tif err := listsAgree(s.allowed, s.denied); err != nil {\n\t\treturn s, err\n\t}\n",
        "\t_ = listsAgree\n",
        "TestAnExtensionCannotBeAllowedAndDeniedAtOnce",
    ),
    (
        "a denied file is named from the format id rather than from the "
        "extension the registry declares, so targz becomes denied.targz",
        "internal/preset/uploadfiles.go",
        "\t\t\tname: \"denied\" + entry.extension(), size: sampleFor(entry.desc),\n",
        "\t\t\tname: \"denied.\" + entry.ext, size: sampleFor(entry.desc),\n",
        "TestADeniedFileIsNamedWithTheExtensionTheRegistryDeclares",
    ),
    (
        "the table preset promises a range of rows the spreadsheet does not "
        "take, so the field and the refusal describe a set the run will not build",
        "internal/preset/tabularimport.go",
        "\tsheetRowsMax    = 200000\n",
        "\tsheetRowsMax    = 100000\n",
        "TestTheTabularPresetTakesTheRangesTheSheetDeclares",
    ),
    (
        "a combination the format refuses stops being left out of the encoding "
        "set, so the whole set is refused over a cell nobody asked for",
        "internal/preset/textencoding.go",
        "\tif errors.As(err, &bad) {\n",
        "\tif false && errors.As(err, &bad) {\n",
        "TestTheEncodingSetHoldsEveryCombinationThisBuildCanWrite",
    ),
    (
        "the file name preset stops passing its purposes on, so fifty files say nothing about themselves",
        "internal/preset/filenamehandling.go",
        "\t\t\texpected: expected, reason: reason, purpose: c.purpose,\n",
        "\t\t\texpected: expected, reason: reason,\n",
        "TestEveryFileOfEveryPresetSaysWhatItIsFor",
    ),
    (
        "a name reaches the instructions without its invisible characters escaped",
        "internal/manifest/instructions.go",
        "\"- %s - %s, %s.\", codeSpan(core.Shown(f.Name)),",
        "\"- %s - %s, %s.\", codeSpan(f.Name),",
        "TestTheInstructionsShowEveryNameAsItIsAndNothingElse",
    ),
    (
        "a file that failed is folded in with the files of its target that were written",
        "internal/manifest/instructions.go",
        "\treturn a.TargetID != \"\" && a.TargetID == b.TargetID && whole(a) && whole(b)\n",
        "\treturn a.TargetID != \"\" && a.TargetID == b.TargetID && (whole(a) || !whole(b))\n",
        "TestTheInstructionsFoldARunOfOneTargetIntoOneEntry",
    ),
    (
        "verify reports the instructions beside the manifest as a file nobody asked for",
        "internal/audit/audit.go",
        "\t\tif seen[p] || filepath.Base(p) == skip || (c.Instructions != \"\" && filepath.Base(p) == c.Instructions) {\n",
        "\t\tif seen[p] || filepath.Base(p) == skip {\n",
        "TestTheInstructionsGoWhereTheManifestGoes",
    ),
    (
        "a run nobody explained writes instructions that can only say nothing",
        "internal/manifest/instructions.go",
        "\t\tif f.Purpose != \"\" {\n\t\t\treturn true\n",
        "\t\tif f.Purpose != \"\" || true {\n\t\t\treturn true\n",
        "TestARunWithNoPurposeWritesNoInstructions",
    ),
    (
        "instructions an earlier run left are not asked about before the first file",
        "internal/engine/preflight.go",
        "\tif explainedFiles(files) {\n",
        "\tif false && explainedFiles(files) {\n",
        "TestTheNameOfTheInstructionsIsHeldBeforeAnyFile",
    ),
    (
        "a manifest naming its instructions outside the directory is read and acted on",
        "internal/manifest/manifest.go",
        "\tif name := m.Run.Instructions; name != \"\" && !isInstructionsName(name) {\n",
        "\tif name := m.Run.Instructions; false && name != \"\" && !isInstructionsName(name) {\n",
        "TestAManifestCannotSendCleanupAfterAFileOfSomebodyElses",
    ),
    (
        "instructions that could not be written are named in the manifest all the same",
        "internal/engine/record.go",
        "\t\t\trec.Missed = &InstructionsError{Path: path, Err: err}\n\t\t} else {\n",
        "\t\t\t_ = err\n\t\t\trec.Instructions = path\n\t\t\tm.Run.Instructions = filepath.Base(path)\n\t\t} else {\n",
        "TestInstructionsThatCannotBeWrittenAreSaidAndNotPretended",
    ),
    (
        "the smallest size of every format is worked out again at every expansion of the minimal set",
        "internal/format/registry.go",
        "\tsmallestMu.Unlock()\n\tif found {\n\t\treturn known\n",
        "\tsmallestMu.Unlock()\n\tif found && false {\n\t\treturn known\n",
        "TestTheMinimalSetIsWorkedOutOnceAndNotAtEveryExpansion",
    ),
    (
        "the upload set works out a format's smallest size for every file about a name",
        "internal/preset/build.go",
        "if floor := format.SmallestWithLabel(desc); floor > sample {",
        "if floor := desc.SmallestAccepted(format.Request{Label: true}); floor > sample {",
        "TestANewUploadLimitDoesNotAskTheSameQuestionsAgain",
    ),
    (
        "a file asked at its floor has the floor worked out every time it is asked",
        "internal/preset/build.go",
        "return format.SmallestRemembered(f.desc, format.Request{Label: true, Properties: f.props})",
        "return f.desc.SmallestAccepted(format.Request{Label: true, Properties: f.props})",
        "TestANewRowCountWorksTheSheetsSmallestSizeOutOnce",
    ),
    (
        "the key of a request leaves out its seed",
        "internal/format/registry.go",
        "r.SizeFromContents, r.Label, r.Seed)",
        "r.SizeFromContents, r.Label, uint64(0))",
        "TestEveryFieldOfARequestIsInItsKey",
    ),
    (
        "the formats table puts the identifier where the name goes",
        "internal/cli/formats.go",
        "d.ID, named, d.Name, d.Fidelity",
        "d.ID, named, d.ID, d.Fidelity",
        "TestEveryFormatIsNamedWhereverTheCommandLineListsIt",
    ),
    (
        "a format is registered with no name",
        "internal/format/jxl/jxl.go",
        "\t\tName:        \"JPEG XL\",\n",
        "\t\tName:        \"\",\n",
        "TestEveryFormatDeclaresTheFullSet",
    ),
    (
        "a long name's temporary form is the plain join again, too long for any file system",
        "internal/core/sibling.go",
        "if len(name)+len(suffix) <= MaxNameBytes {",
        "if true {",
        "TestANameAsLongAsEverySystemStoresIsWritten",
    ),
    (
        "two long names that begin alike share one temporary name again",
        "internal/core/sibling.go",
        "sum := sha256.Sum256([]byte(name))",
        "sum := sha256.Sum256(nil)",
        "TestTwoLongNamesThatBeginAlikeGetTwoSiblings",
    ),
    (
        "the marker of a shortened leftover is no longer last, so verify calls it extra",
        "internal/core/sibling.go",
        "return cutToWholeCharacters(name, MaxNameBytes-len(suffix)-len(tag)) + tag + suffix",
        "return cutToWholeCharacters(name, MaxNameBytes-len(suffix)-len(tag)) + suffix + tag",
        "TestALeftoverUnderAShortenedNameIsNamedForWhatItIs",
    ),
    (
        "a name longer than every system stores is written again where it can be",
        "internal/engine/filename.go",
        "case len(name) > core.MaxNameBytes:",
        "case len(name) > core.MaxNameBytes && false:",
        "TestANameLongerThanEverySystemStoresIsRefusedBeforeAnythingIsWritten",
    ),
    (
        "formatting a recipe in place joins its temporary name the plain way again",
        "internal/core/replace.go",
        "tmp := SiblingPath(path, writingSuffix)",
        "tmp := path + writingSuffix",
        "TestARecipeNamedAsLongAsEverySystemStoresCanBeReplacedInPlace",
    ),
    (
        # O243, measured 2026-09-24: TrimSpace took an ideographic space off
        # the front of a name and the file was written under another name.
        "a recipe value loses Unicode white space at its ends again",
        "internal/recipe/scalar.go",
        "\tt := strings.Trim(string(b), yamlBlank)",
        "\tt := strings.TrimSpace(string(b))",
        "TestAUnicodeSpaceAtEitherEndOfANameIsKept",
    ),
    (
        # O244, measured 2026-09-24: an ejected recipe carried a right to
        # left override and a line separator raw, and PyYAML refused it.
        "a composed value holding a character nobody can see is written raw again",
        "internal/recipe/compose.go",
        "\treturn escapedText(value)",
        "\treturn value",
        "TestACharacterNobodyCanSeeIsWrittenAsAnEscapeAndReadBackAsItself",
    ),
    (
        # O241, measured 2026-09-24: verify drew "photo", a right to left
        # override, "gpj.txt" as phototxt.jpg.
        "the primitive writes a character nobody can see as it is",
        "internal/core/unseen.go",
        "\t\tcase !strconv.IsPrint(r):\n",
        "\t\tcase false:\n",
        "TestVerifyShowsANameNobodyCanReadAsAnEscape",
    ),
    (
        "cleanup previews a removal without showing the name",
        "internal/cli/cleanup.go",
        "\"  remove %s\\n\", core.Shown(c.Path))",
        "\"  remove %s\\n\", c.Path)",
        "TestCleanupShowsANameNobodyCanReadAsAnEscape",
    ),
    (
        "a note about one file prints its name raw",
        "internal/manifest/manifest.go",
        "core.A(\"File\", core.Shown(g.First[0]))",
        "core.A(\"File\", g.First[0])",
        "TestANoteAboutAFileShowsANameNobodyCanReadAsAnEscape",
    ),
    (
        "a refusal of two names differing in case prints them raw",
        "internal/engine/names.go",
        "which differ only in case. Most filesystems treat those as one file, so one would be written over the other and the manifest would describe both\",\n\t\t\tcore.A(\"First\", owner.id), core.A(\"Second\", id), core.A(\"FirstName\", core.Shown(owner.name)), core.A(\"SecondName\", core.Shown(name)))",
        "which differ only in case. Most filesystems treat those as one file, so one would be written over the other and the manifest would describe both\",\n\t\t\tcore.A(\"First\", owner.id), core.A(\"Second\", id), core.A(\"FirstName\", owner.name), core.A(\"SecondName\", name))",
        "TestTheWindowsWordsForARefusalShowANameNobodyCanReadAsAnEscape",
    ),
    (
        "the files of a boundary set are listed raw",
        "internal/cli/generate.go",
        "\"  %-26s %s\\n\", core.Shown(f.Name), ",
        "\"  %-26s %s\\n\", f.Name, ",
        "TestTheLinesAboutARunShowANameNobodyCanReadAsAnEscape",
    ),
    (
        # A right to left override typed into a comment of shipped code - the
        # Trojan Source shape this guard is for.
        "a character nobody can see gets into a tracked file",
        "internal/core/unseen.go",
        "// HoldsUnseen reports whether s holds a character a person reading it cannot",
        "// HoldsUnseen reports whether s holds a character a person\u202e reading it cannot",
        "TestNoTrackedFileCarriesACharacterNobodyCanSee",
    ),
    (
        "a preset applies a default other than the one it declares for --format",
        "internal/preset/sizeboundaries.go",
        "formatID := defaultFormat",
        "formatID := \"txt\"",
        "TestEveryFlagAPresetReadsDefaultsToOneValueOnBothSurfaces",
    ),
    (
        "the full width extension is written in plain letters",
        "internal/preset/filenamehandling.go",
        "\t\t\tr += 0xFF01 - '!'",
        "\t\t\tr += 0",
        "TestTheFileNamePresetAsksForEveryNameInEveryFormat",
    ),
    (
        "the names a system must take stop being promised",
        "internal/preset/filenamehandling.go",
        "\t\treturn \"accept\", \"\"",
        "\t\treturn \"unspecified\", \"filename_invalid\"",
        "TestTheFileNamePresetPromisesOnlyWhatASystemMustDo",
    ),
    (
        # The one long name the preset asks for, 255 bytes, needs the short
        # temporary name of O239 to be written at all.
        "a name of 255 bytes is written under a temporary name too long again",
        "internal/core/sibling.go",
        "\tif len(name)+len(suffix) <= MaxNameBytes {",
        "\tif true {",
        "TestTheFileNamePresetWritesEveryNameByteForByte",
    ),
    (
        "the preset ignores a format that is named",
        "internal/preset/filenamehandling.go",
        "\t\tformatID = v\n",
        "\t\tformatID = \"pdf\"\n",
        "TestThePresetScreenWritesTheNamesTheCommandLineWrites",
    ),
    # files, in the preview and in the run (TestCleanupNamesTheRecordBeforeItTakesIt,
    # TestCleanupSaysWhyTheRecordStays, TestInstructionsAlreadyGoneHoldNothingBack),
    # and the two guards CI found red on the branch.
    (
        "the cleanup preview goes back to naming only the files the manifest lists",
        "internal/cli/cleanup.go",
        "record := previewRecord(cands, run)",
        "record := previewRecord(cands, cleanupRun{})",
        "TestCleanupNamesTheRecordBeforeItTakesIt",
    ),
    (
        "a file that will stay no longer holds the record back in the preview",
        "internal/cli/cleanup.go",
        "if !c.Removable(run.force) && c.Disposition != audit.Absent {",
        "if !c.Removable(run.force) && c.Disposition == audit.Ready {",
        "TestCleanupSaysWhyTheRecordStays",
    ),
    (
        "instructions already gone are promised for removal in the preview",
        "internal/cli/cleanup.go",
        "case i > 0 && isGone(p):",
        "case i > 1 && isGone(p):",
        "TestInstructionsAlreadyGoneHoldNothingBack",
    ),
    # came from (internal/guard/ejectfile_test.go).
    (
        "eject -o puts the recipe on standard output as well as into the file",
        "internal/cli/presetcmd.go",
        "\tif to.set {\n\t\treturn writeEjected(to.name, expanded.Source, errOut)\n\t}",
        "\tif to.set {\n\t\t_ = writeEjected(to.name, expanded.Source, errOut)\n\t}",
        "TestEjectWritesTheFileByteForByteWhatItWouldPrint",
    ),
    (
        "eject -o takes a dash for the name of a file",
        "internal/cli/presetcmd.go",
        'if to.set && (to.name == "" || to.name == "-") {',
        'if to.set && to.name == "" {',
        "TestEjectRefusesAFileNameThatIsNotOne",
    ),
    (
        "a UTF-16 recipe gets the general refusal again",
        "internal/recipe/recipe.go",
        "if isUTF16(src) {",
        "if isUTF16(src[:0]) {",
        "TestARecipeSavedAsUTF16IsRefusedAndSaysWhere",
    ),
    # its manifest, and the window escapes the instructions it could not write.
    (
        "cleanup takes instructions named after another manifest",
        "internal/cli/cleanup.go",
        "if name != manifest.InstructionsName(filepath.Base(path)) {",
        "if name == manifest.InstructionsName(filepath.Base(path))+\"/\" {",
        "TestCleanupLeavesInstructionsNotNamedAfterItsManifest",
    ),
    (
        "the window package installs whatever the address answers, unchecked",
        "packaging/chocolatey/tools/chocolateyinstall.window.ps1.in",
        "    -Checksum64 '{{SHA256_AMD64}}' `\n",
        "",
        "TestTheChocolateyPackagesCheckWhatTheyDownload",
    ),
    (
        "typing tfg-gui holds the terminal until the window closes",
        "packaging/chocolatey/tools/chocolateyinstall.window.ps1.in",
        'New-Item -ItemType File -Path "$exe.gui" -Force | Out-Null',
        "Write-Host ''",
        "TestTheWindowPackageStartsWhereAPersonCanWrite",
    ),
    (
        "the installer's signature carries no timestamp and dies with the certificate",
        ".github/scripts/sign_release.py",
        '"/tr", TIMESTAMP_URL, "/td", "sha256", "/v", path]',
        '"/td", "sha256", "/v", path]',
        "TestTheSigningSignsTheInstallerAndExpectsItOnTheDraft",
    ),
    (
        "the installer is built by the checkout's build_msi.py instead of the tag's",
        ".github/scripts/sign_release.py",
        'script = os.path.join(tree, ".github", "scripts", "build_msi.py")',
        'script = os.path.join(".github", "scripts", "build_msi.py")',
        "TestTheInstallerIsBuiltFromTheTaggedTreeNotTheCheckout",
    ),
    (
        "the release check asks for an installer under another name than the one the build gives it",
        ".github/workflows/verify-release.yml",
        'test -f "tfg-setup_${TAG#v}_windows_amd64.msi"',
        'test -f "tfg_setup_${TAG#v}_windows_amd64.msi"',
        "TestTheReleaseCheckAsksForTheInstaller",
    ),
    (
        "the installer is signed with a name other than the one it carries",
        ".github/scripts/build_msi.py",
        'print(values(parse_version(args.tag), args.tag)["APP_NAME"])',
        'print(values(parse_version(args.tag), args.tag)["PUBLISHER"])',
        "TestTheInstallerIsSignedWithTheNameItCarries",
    ),
    (
        # O252, 2026-09-29 (docs/O252-ANALIZA-2026-09-29.md). The primitive
        # going back to what it replaced.
        "the publish goes back to a rename, which replaces a name somebody holds",
        "internal/core/publish.go",
        "\treturn PublishThrough(tmp, final, renameNoReplace, os.Link)",
        "\treturn os.Rename(tmp, final)",
        "TestPublishNeverReplacesANameSomebodyHolds",
    ),
    (
        "a generated file is given its name by a rename again, over a file put there during the run",
        "internal/engine/parallel.go",
        "\tif err := core.Publish(tmp, final); err != nil {",
        "\tif err := os.Rename(tmp, final); err != nil {",
        "TestAFileTakenDuringTheRunIsNotWrittenOver",
    ),
    (
        "a failure that is not unsupported walks on to the next way of naming the file",
        "internal/core/publish.go",
        "\tif !errors.Is(err, errors.ErrUnsupported) {\n\t\treturn &os.LinkError{Op: \"publish\", Old: tmp, New: final, Err: err}",
        "\tif false && !errors.Is(err, errors.ErrUnsupported) {\n\t\treturn &os.LinkError{Op: \"publish\", Old: tmp, New: final, Err: err}",
        "TestPublishFallbacksRefuseATakenNameToo",
    ),
    (
        "a clean-up removes by name again, whatever holds the name by then",
        "internal/core/writenew.go",
        "\tif !sameWrite(own, now) {\n\t\treturn &NotOursError{Path: path}",
        "\tif false && !sameWrite(own, now) {\n\t\treturn &NotOursError{Path: path}",
        "TestGivingAClaimedNameBackSparesWhatTookItsName",
    ),
    (
        # A real run meets a left reservation twice, a dry run once - so this is
        # aimed at the one road where the preflight is the whole answer.
        "a preview stops asking whether a run holds the manifest's name",
        "internal/engine/preflight.go",
        "\tif path := manifest.ReservationPath(ManifestPath(opt)); core.PathExists(path) {",
        "\tif path := manifest.ReservationPath(ManifestPath(opt)); core.PathExists(path) && false {",
        "TestALeftReservationStopsEvenADryRun",
    ),
    (
        # Repointed on 2026-09-29, when O252 moved the write path (the lock now
        # keeps what it is, the reservation is the temporary name, eject goes
        # through core.WriteNew). Same labels, same guards, new code.
        "the run stops taking the directory, so nothing holds it while the files are written",
        "internal/engine/runlock.go",
        "\tlock, err := claimRunLock(lockPath)",
        "\tlock, err := os.FileInfo(nil), error(nil)",
        "TestTheDirectoryIsHeldWhileTheRunWritesAndGivenBackWhenItEnds",
    ),
    (
        "the run keeps the directory after it ends, so nothing can generate there again",
        "internal/engine/engine.go",
        "\tdefer release()",
        "\t_ = release",
        "TestAStoppedRunGivesTheDirectoryBack",
    ),
    (
        "eject -o writes over a file that is already there",
        "internal/cli/presetcmd.go",
        "\tif _, err := core.WriteNew(path, source, 0o644); err != nil {",
        "\tif err := core.ReplaceFile(path, source); err != nil {",
        "TestEjectLeavesAFileAlreadyThereAsItIs",
    ),
    (
        'the manifest is written through its reservation without asking whether it is still ours',
        'internal/manifest/reservation.go',
        '\tf, err := core.OpenOwn(r.tmp, r.own)',
        '\tf, err := os.OpenFile(r.tmp, os.O_WRONLY, 0)',
        'TestAReservationSwappedForALinkIsNotWrittenThrough',
    ),
    (
        'the marker gets a second spelling again, the way it had one until 2026-09-06',
        'internal/manifest/reservation.go',
        '\treturn core.SiblingPath(path, core.WritingMarker)',
        '\treturn core.SiblingPath(path, ".tfg-writing")',
        'TestEachLeftoverMarkerIsSpelledInOnePlace',
    ),
    (
        'the manifest name stops being exclusive, so two runs both take it',
        'internal/manifest/reservation.go',
        '\tf, err := core.CreateNew(tmp, 0o666)',
        '\tf, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE, 0o666)',
        'TestAClaimedNameCannotBeClaimedTwice',
    ),
    (
        'the claimed name is never filled in with the manifest',
        'internal/manifest/reservation.go',
        '\treturn own, core.Publish(tmp, final)',
        '\treturn own, nil',
        'TestAManifestIsStillWrittenWhenNothingIsThere',
    ),
    (
        'saving a manifest goes back to reading every look failure as an empty slot',
        'internal/manifest/reservation.go',
        '\tcase !errors.Is(err, fs.ErrNotExist):',
        '\tcase err != nil && !errors.Is(err, err):',
        'TestSavingAManifestTellsAnEmptySlotFromAnUnreadableOne',
    ),
    (
        "every failure to take the run's lock is called another run writing there",
        "internal/engine/runlock.go",
        "\t\tif errors.Is(err, fs.ErrExist) {\n\t\t\treturn nil, &RunInProgressError{Path: lockPath, Dir: outDir}",
        "\t\tif !errors.Is(err, fs.ErrExist) {\n\t\t\treturn nil, &RunInProgressError{Path: lockPath, Dir: outDir}",
        'TestADirectoryWeCannotWriteInIsAPermissionProblem',
    ),
    (
        'a long manifest name is written under the plain join again',
        'internal/manifest/reservation.go',
        '\treturn core.SiblingPath(path, core.WritingMarker)',
        '\treturn path + core.WritingMarker',
        'TestAManifestNamedAsLongAsEverySystemStoresIsSaved',
    ),
    (
        # Review of #150, 2026-09-29: a leftover temporary name of eject -o
        # was reported as the recipe itself being there.
        "eject -o calls its own leftover temporary name the recipe",
        "internal/cli/presetcmd.go",
        "\t\tif errors.As(err, &held) {\n\t\t\tfmt.Fprintf(errOut, \"tfg: %s is already there. It is the temporary name",
        "\t\tif false && errors.As(err, &held) {\n\t\t\tfmt.Fprintf(errOut, \"tfg: %s is already there. It is the temporary name",
        "TestEjectNamesItsOwnLeftoverRatherThanTheRecipe",
    ),
    (
        'the lock stops being empty, so a reader could find something half written in it',
        "internal/engine/runlock.go",
        '\town, err := core.Finish(fh, nil)',
        '\t_, _ = fh.WriteString("x")\n\town, err := core.Finish(fh, nil)',
        'TestTheRunLockCarriesNothing',
    ),
    (
        'a manifest that could not be written leaves its empty claim behind, so the files it should have named cannot be cleaned up',
        'internal/manifest/reservation.go',
        '\t\t_ = core.RemoveOwn(r.tmp, r.own)\n\t\treturn err\n\t}\n\tm.saved = size\n\treturn nil',
        '\t\treturn err\n\t}\n\tm.saved = size\n\treturn nil',
        'TestAManifestThatCouldNotBeWrittenLeavesNoManifest',
    ),
    (
        "a landscape PDF grows by a byte or two depending on the seed",
        "internal/format/pdf/document.go",
        "\tbody.Write([]byte{'%', 0xe2, 0xe3, 0xcf, 0xd3, '\\n'})\n",
        "\tbody.Write([]byte{'%', 0xe2, 0xe3, 0xcf, 0xd3, '\\n'})\n\tif m.opts.orientation == orientLandscape {\n\t\tbody.WriteString(\"%\" + strings.Repeat(\"x\", int(m.seed%3)) + \"\\n\")\n\t}\n",
        "TestTheMinimumStandsWhateverTheSeedIsUnderEveryDeclaredChoice",
    ),
    (
        "a block of settings declared in two places registers",
        "internal/format/registry.go",
        "\tif g, split := splitGroup(d.Properties); split {\n",
        "\tif g, split := splitGroup(d.Properties); split && false {\n",
        "TestABlockOfSettingsDeclaredInTwoPlacesIsRefused",
    ),
    (
        "tfg formats stops naming a block of settings",
        "internal/cli/formats.go",
        "\t\tif p.Group != \"\" && (i == 0 || d.Properties[i-1].Group != p.Group) {\n",
        "\t\tif false && p.Group != \"\" && (i == 0 || d.Properties[i-1].Group != p.Group) {\n",
        "TestASettingsBlockIsNamedWhereItStartsOnBothOutputs",
    ),
    (
        "opening Preferences saves what its list only shows",
        "internal/gui/window/preferences.go",
        "p.pick.OnChanged = nil",
        "p.pick.OnChanged = p.chose",
        "TestOpeningPreferencesChangesNothingSaved",
    ),
    (
        "Forget stops forgetting for the rest of the run",
        "internal/gui/window/remembered.go",
        "f.forgot = true",
        "f.forgot = false",
        "TestForgetClearsWhatTheWindowKeepsAndTheCloseWritesNothingBack",
    ),
    (
        "a preset's note stops saying which value it is about, so no language can find it",
        "internal/preset/expansion.go",
        "out = append(out, Note{About: name, Said: core.Says(\"preset.Defaulted\",",
        "out = append(out, Note{Said: core.Says(\"preset.Defaulted\",",
        "TestThePolishWindowSaysTheRegistriesInPolish",
    ),
    (
        # A CRC-32 of another polynomial is eight hex digits too, and it is the
        # one a person comparing with a ZIP or a PNG would not reproduce.
        "crc32 is worked out with the Castagnoli polynomial instead of the IEEE one",
        "internal/tool/checksum/checksum.go",
        '\t{name: "crc32", digits: 8, make: func() hash.Hash { return crc32.NewIEEE() }},',
        '\t{name: "crc32", digits: 8, make: func() hash.Hash { return crc32.New(crc32.MakeTable(crc32.Castagnoli)) }},',
        "TestTheChecksumsAreTheKnownAnswers",
    ),
    (
        # sha512/256 is a SHA-512 as well, by name, and sha512sum disagrees.
        "sha512 is worked out as the truncated sha512/256",
        "internal/tool/checksum/checksum.go",
        '\t{name: "sha512", digits: 128, make: sha512.New},',
        '\t{name: "sha512", digits: 128, make: sha512.New512_256},',
        "TestTheChecksumsAgreeWithTheSystemsOwnTools",
    ),
    (
        "the command line words a match one way and the window another",
        "internal/tool/tool.go",
        'return fmt.Sprintf("Matches: the %s is %s, as expected.", v.About, v.Got)',
        'return fmt.Sprintf("Matches: the %s is %s.", v.About, v.Got)',
        "TestTheWindowSaysAVerdictAsTheCommandLineDoes",
    ),
    (
        "a checksum that does not match ends tfg tool with success",
        "internal/cli/toolcmd.go",
        "\tcase failed:\n\t\treturn ExitVerify",
        "\tcase failed:\n\t\treturn ExitOK",
        "TestToolsEndWithTheCodeOfWhatHappened",
    ),
    (
        # The flag package leaves a lone "-" where it is, so handing it back
        # to the flags again is a loop that never ends - measured before the
        # fix: killed by timeout, code 124.
        "a lone dash among the paths of tfg tool is handed back to the flags for ever",
        "internal/cli/toolcmd.go",
        '\t\tfor len(args) > 0 && (args[0] == "-" || !strings.HasPrefix(args[0], "-")) {',
        '\t\tfor len(args) > 0 && !strings.HasPrefix(args[0], "-") {',
        "TestALoneDashIsAFileNameAndNotAHang",
    ),
    (
        "the checksum file separates checksum and path with one space, which sha256sum -c still reads",
        "internal/tool/checksum/sums.go",
        'return sum + "  " + name + "\\n"',
        'return sum + " " + name + "\\n"',
        "TestTheChecksumFileIsTheOneSha256sumWrites",
    ),
    (
        "a tagged line is matched to the algorithm under its capitals, so SHA256 is an algorithm nobody knows",
        "internal/tool/checksum/sums.go",
        "algorithm = strings.ToLower(tag)",
        "algorithm = tag",
        "TestTheCheckReadsTheLinesOtherToolsWrite",
    ),
    (
        "the escaping of a name in a checksum file is kept rather than undone",
        "internal/tool/checksum/sums.go",
        "if path, ok = unescaped(path); !ok {",
        "if ok = true; !ok {",
        "TestTheCheckUndoesTheEscapingOfANameAndKeepsItInTheFolder",
    ),
    (
        "the mode character after the checksum is dropped only when it is a star, so a name after two spaces gains one",
        "internal/tool/checksum/sums.go",
        'if strings.HasPrefix(path, " ") || strings.HasPrefix(path, "*") {',
        'if strings.HasPrefix(path, "*") {',
        "FuzzChecksumFile",
    ),
    (
        "a setting of a tool refused by its declaration ends as a disk that would not cooperate",
        "internal/tool/refusals.go",
        "func (e *SettingError) Class() Class { return Asked }",
        "func (e *SettingError) Class() Class { return Reading }",
        "TestTheFolderToolsEndWithTheCodeOfWhatHappened",
    ),
    (
        "a file a stopped run left half written is listed in the checksum file as one of the folder's",
        "internal/tool/checksum/write.go",
        "case unfinished(path.Base(e.Path)):",
        "case false && unfinished(path.Base(e.Path)):",
        "TestAChecksumFileIsNeverWrittenOver",
    ),
    (
        "a write stopped in the middle writes down the checksums it had",
        "internal/tool/checksum/write.go",
        "\tif stopped != nil {\n\t\treturn nil, stopped\n\t}\n\tsums := make([]string, len(answers))",
        "\t_ = stopped\n\tsums := make([]string, len(answers))",
        "TestAStoppedWriteLeavesNothing",
    ),
    (
        "a pipe or a junction in a folder is read as a file",
        "internal/tool/checksum/write.go",
        "\t\tcase e.Kind != audit.Regular:\n",
        "\t\tcase false:\n",
        "TestAFolderToolNeverWaitsOnAPipeOrAJunction",
    ),
    (
        # Review of #158: the walk, the reading and the writing each followed
        # the folder's name, so a link pointed elsewhere half way put the
        # checksum file of one folder into another.
        "checksum-write follows the folder's name again at every step",
        "internal/tool/checksum/write.go",
        "\tdir := followed(named)\n",
        "\tdir := named\n",
        "TestAFolderSwappedHalfWayGetsNoChecksumFileOfAnother",
    ),
    (
        "an engine sentence names a value by the name the setting slot keeps",
        "internal/core/size.go",
        "has no number: write something like 10mb or 1048576\", A(\"Value\", s))",
        "has no number: write something like 10mb or 1048576\", A(\"Setting\", s))",
        "TestEverySentenceTheEngineSaysCanBeTranslated",
    ),
    (
        "the code says an engine sentence the English copy does not hold",
        "internal/core/size.go",
        "{setting} %q has no number: write something like 10mb or 1048576",
        "{setting} %q has no number: write a number like 10mb or 1048576",
        "TestTheEnglishCopyOfTheEngineSentencesSaysWhatTheCodeSays",
    ),
    (
        "a tool refusal is said again as bare text",
        "internal/tool/refusals.go",
        "func (e *SettingError) Unwrap() error { return e.Err }",
        "func (e *SettingError) Unwrap() error { return errors.New(e.Err.Error()) }",
        "TestNoRefusalOfTheEngineIsWrittenAsBareText",
    ),
    (
        "a refusal wrapping nothing spreads into no refusal and marks no box",
        "internal/core/refusal.go",
        "func (r *Refusal) Unwrap() error {\n\tif wrapped := r.said.wrapped(); len(wrapped) > 0 {\n\t\treturn wrapped[0]\n\t}\n\treturn nil\n}",
        "func (r *Refusal) Unwrap() []error { return r.said.wrapped() }",
        "TestTheEnginesRefusalsReachThePolishWindowInPolish",
    ),
    (
        "a minute counts as a second",
        "internal/core/duration.go",
        "return 1, 60_000, true",
        "return 1, 1_000, true",
        "TestDurationsCountInWholeMilliseconds",
    ),
    (
        "a length that is not a whole millisecond is rounded down instead of refused",
        "internal/core/duration.go",
        "if f*per%scale != 0 {",
        "if f*per%scale != 0 && false {",
        "TestADurationThatIsNotAWholeMillisecondIsRefused",
    ),
    (
        "units written twice or out of order are added up",
        "internal/core/duration.go",
        "if index <= previous {",
        "if index <= previous && false {",
        "TestNonsenseDurationsAreRefusedWithTheReason",
    ),
    (
        "a written length drops the leading zeros of its milliseconds",
        "internal/core/duration.go",
        'strings.TrimRight(strconv.FormatInt(1000+rest%1000, 10)[1:], "0")',
        'strings.TrimRight(strconv.FormatInt(rest%1000, 10), "0")',
        "TestAWrittenDurationReadsBackAsTheSameMilliseconds",
    ),
    (
        "a duration setting takes a length outside its range",
        "internal/format/format.go",
        "if ms < p.Min || ms > p.Max {",
        "if ms < p.Min && ms > p.Max {",
        "TestADurationSettingTakesALengthInsideItsRangeAndSaysSo",
    ),
    (
        "a fraction of a unit is divided before it is multiplied, so 0.025h comes to nothing",
        "internal/core/duration.go",
        "part := f * per / scale",
        "part := f / scale * per",
        "TestEveryWayOfWritingOneLengthGivesTheSameMilliseconds",
    ),
    (
        "every frame after the first shows the key frame again instead of its copy",
        "internal/format/video/av1.go",
        "w.bits(copySlot, 3)",
        "w.bits(0, 3)",
        "TestAFilmNeverShowsAKeyFrameASecondTime",
    ),
    (
        "the container says the film lasts a millisecond longer than it does",
        "internal/format/webm/layout.go",
        "appendFloat(b, idDuration, float64(s.DurationMs))",
        "appendFloat(b, idDuration, float64(s.DurationMs+1))",
        "TestAFilmHoldsTheFramesTheManifestDeclares",
    ),
    (
        "level 4.0 admits a lower display rate than the specification gives it",
        "internal/format/video/level.go",
        "{8, 2359296, 6144, 3456, 70_778_880, 12_000, 4},",
        "{8, 2359296, 6144, 3456, 60_000_000, 12_000, 4},",
        "TestAFilmDeclaresTheLowestLevelTheSpecificationAllows",
    ),
    (
        "a length that does not end on a frame is cut to the frame before it",
        "internal/format/video/timeline.go",
        "if ms*int64(fps)%1000 == 0 && ms > 0 {",
        "if ms > 0 {",
        "TestALengthThatDoesNotEndOnAFrameIsRefusedWithTheTwoNearest",
    ),
    (
        # The reserve falls back to a tenth above the first picture, which a
        # small film's later pictures pass by up to 42 percent.
        "a film of a named size reserves a tenth above its first picture instead of above its sample",
        "internal/format/video/choose.go",
        "	for _, tiles := range pictures {",
        "	for _, tiles := range pictures[:1] {",
        "TestAFilmOfANamedSizeKeepsEveryPictureInsideItsReserve",
    ),
    (
        # A painter that forgets the square in its strips paints a different
        # picture from the whole painter, which draws it.
        "a film's strip painter leaves the square out",
        "internal/format/video/picture.go",
        "		draw.Draw(s, f.squareAt(l.x), f.square, image.Point{}, draw.Src)",
        "		_ = f.square",
        "TestAFilmPaintsOnlyWhatChangesAndGetsTheWholePicture",
    ),
    (
        # A helper that codes a picture other than the one it was given makes
        # a film whose bytes differ from the film of one goroutine.
        "a helper codes its picture with the square at the start",
        "internal/format/video/ahead.go",
        "			c.code(p, j, true)",
        "			j.look.x = 0\n			c.code(p, j, true)",
        "TestAFilmCodedBySeveralGoroutinesHasTheBytesOfOne",
    ),
    (
        # A film written without closing its pictures leaves its helpers
        # waiting on a queue nobody will close.
        "a written film does not close its pictures",
        "internal/format/webm/webm.go",
        "\tdefer func() { pics.Close() }()",
        "\t_ = pics.Close",
        "TestAFilmStoppedHalfWayLeavesNoHelperRunning",
    ),
    (
        # A film that never reports its pictures' work leaves the bar counting
        # the padding as the film - five percent for a minute, then all of it.
        "a film's clusters never report the work of their pictures",
        "internal/format/webm/webm.go",
        "			format.Worked(ctx, pics.Work())",
        "			_ = pics.Work()",
        "TestAFilmsProgressMovesWithItsPicturesNotItsPadding",
    ),
    (
        # The command line works its percentage out of the bytes again, the
        # way a film's bar stood at five percent for its whole minute.
        "the command line's bar takes its percentage from the bytes",
        "internal/cli/progress.go",
        "		pr.Percent(),",
        "		int(100*pr.BytesDone/max(pr.BytesTotal, 1)),",
        "TestTheBarAndTheTimeLeftComeFromTheWorkOnBothSurfaces",
    ),
    (
        # The writer swallows a helper's panic and goes on with an empty
        # picture, where the run should end in an error.
        "the writer swallows the panic a helper kept",
        "internal/format/video/ahead.go",
        "		panic(j.panicked)",
        "\t\treturn tileCoded{}, nil",
        "TestAPanicOnAHelperComesOutOnTheGoroutineThatAskedForIt",
    ),
    (
        # A tile's key leaves out the clock's characters, so a tile of the
        # clock from an earlier picture is taken for a later one - the film
        # decodes, and its clock reads wrong.
        "a tile's key leaves out the clock",
        "internal/format/video/tilekey.go",
        "	for c := p.chars[0]; c < p.chars[1]; c++ {",
        "	for c := p.chars[0]; c < p.chars[0]; c++ {",
        "TestEveryTileOfAFilmIsGav1dsCodingOfItsPixelsAndDecodesAsItDoesAlone",
    ),
    (
        # A picture wider than 4096 and only a superblock and a little tall:
        # without the narrowing its last row of tiles is one superblock
        # holding a pixel or two, which Annex A refuses (81 900 layouts of the
        # sweep on 2026-10-07, docs/WEBM-LIMIT-2026-10-07.md section 2).
        "a film's columns are no longer narrowed so a row of tiles can be two superblocks, and the last row of a wide low picture is under 8 pixels",
        "internal/format/video/grid.go",
        "\t\twidest = min(widest, max(area/2, 1))\n",
        "\t\t_ = area\n",
        "TestEveryFilmLayoutIsOneTheAV1SpecificationAllows",
    ),
    (
        "a film picture one pixel over the largest an AV1 level describes is no longer refused",
        "internal/format/video/settings.go",
        "\tmaxPixels = 8192 * 4352\n",
        "\tmaxPixels = 8192*4352 + 4352\n",
        "TestAFilmPictureLargerThanAnyAV1LevelIsRefusedNotBroken",
    ),
    (
        # The codec configuration keeps its four bytes and loses the sequence
        # header, which every key sample still carries - so libaom plays the
        # film, and only the comparison with the WebM sees the difference.
        "an MP4's codec configuration leaves out the sequence header",
        "internal/format/mp4/layout.go",
        "	e = append(e, boxEnd(append(boxStart(\"av1C\"), s.Config()...))...)",
        "	e = append(e, boxEnd(append(boxStart(\"av1C\"), s.Config()[:4]...))...)",
        "TestAnMP4CarriesTheFramesOfTheWebMOfTheSameRequest",
    ),
    (
        # The same bytes in twice the time, which only counting the tiles
        # coded can see.
        "an MP4's second pass takes none of the tiles its first pass kept",
        "internal/format/video/pictures.go",
        "		known: p.known, kept: p.kept, seen: p.seen,",
        "		known: map[tileKey]*job{}, kept: p.kept, seen: p.seen,",
        "TestAnMP4CodesNoTileItsFirstPassKept",
    ),
    (
        # Without the step down, padding a byte past a full box leaves a
        # second box of one byte, which no box can be.
        "free boxes past two gigabytes leave a leftover too short to be a box",
        "internal/format/isobmff/isobmff.go",
        "		payload -= BoxHeader",
        "		payload -= 0",
        "TestFreeBoxesCarryPaddingOfAnyLength",
    ),
    (
        # Without the cap the remainder of a one-feature file goes into the note
        # whole, and past ten million characters GDAL refuses the file. The guard
        # asks the checker how many spaces it found and refuses nought.
        "a geojson note is never capped, so spaces never take the remainder",
        "internal/format/geojson/feature.go",
        "\tnote := min(fill, noteCap)",
        "\tnote := fill",
        "TestAGeoJSONNotePastAMebibyteBecomesSpacesAndSurvivesItsReferenceTool",
    ),
    (
        # A closing feature measured a byte short per point than the one
        # written, at every vertex count above three.
        "the smallest geojson feature is carried forward with the wrong step",
        "internal/format/geojson/feature.go",
        "\t\tlongest = max(longest, three+int64(r.s.vertices-minVertices)*(four-three))",
        "\t\tlongest = max(longest, three+int64(r.s.vertices-minVertices)*(four-three-1))",
        "TestTheSmallestGeoJSONFeatureCarriedForwardIsTheOneMeasuredWhole",
    ),
    (
        "geojson offers a line one point more than the globe has room for",
        "internal/format/geojson/shape.go",
        "\t\treturn g.room() + 1",
        "\t\treturn g.room() + 2",
        "TestGeoJSONRefusesMorePointsThanTheGlobeHasRoomFor",
    ),
    (
        # The box of a shape across the antimeridian written the naive way, from
        # the smaller written longitude to the larger - a box round the other
        # side of the globe.
        "a geojson bbox across the antimeridian is written the naive way round",
        "internal/format/geojson/geometry.go",
        "\twest, east := g.wrap(x.lo[0]), g.wrap(x.hi[0])",
        "\twest, east := min(g.wrap(x.lo[0]), g.wrap(x.hi[0])), max(g.wrap(x.lo[0]), g.wrap(x.hi[0]))",
        "TestAGeoJSONBoxAcrossTheAntimeridianOrRoundTheGlobeSurvivesItsReferenceTool",
    ),
    (
        "geojson offers one hole more than half the globe has room for",
        "internal/format/geojson/shape.go",
        "func mostHoles(g grid) int64 { return (g.lon - 2) / holeCell }",
        "func mostHoles(g grid) int64 { return (g.lon + 2) / holeCell }",
        "TestGeoJSONRefusesHolesTheOutlineHasNoRoomFor",
    ),
    (
        # The odd byte alternative cannot split goes into the HTML as a letter
        # rather than a space: the size holds, and the HTML says a word the
        # text part does not.
        "eml alternative puts its odd byte in the html as a letter",
        "internal/format/eml/message.go",
        "\t\to.put(\" \")\n",
        "\t\to.put(\"x\")\n",
        "TestAlternativePutsTheOddByteInTheHTML",
    ),
    (
        # The label is left out of a message too small for it, and the note
        # says something else: the size holds and label_embedded is right.
        "eml leaves out its label under a code nothing reads",
        "internal/format/label.go",
        "\t\tCode:   \"label_omitted\",\n\t\tDetail: core.Says(\"format.TheLabelNeedsBAndThe\"",
        "\t\tCode:   \"label_dropped\",\n\t\tDetail: core.Says(\"format.TheLabelNeedsBAndThe\"",
        "TestAnEMLTooSmallForItsLabelSaysItCarriesNone",
    ),
    (
        # rfc2231 writes the name in Content-Type as well - counted by the code
        # that writes it, so the size holds, and every reader still finds the
        # name. Only the structural check knows where it was ordered to be.
        "eml rfc2231 also writes the name where content-type puts it",
        "internal/format/eml/attach.go",
        "\tcase RFC2231:\n\t\tinDisposition = rfc2231Params(s, name)\n",
        "\tcase RFC2231:\n\t\tinType = []string{quotedParam(s, \"name\", name)}\n\t\tinDisposition = rfc2231Params(s, name)\n",
        "TestEveryEMLSettingSurvivesItsReferenceTool",
    ),
    (
        # Every attached file is made with its neighbour's seed: the sizes,
        # the names and the structure hold, and the files are not the ones the
        # message's seed makes (RC4).
        "eml attaches files made with the next file's seed",
        "internal/format/eml/attach.go",
        "c, err := p.plan(desc, g.Bytes, len(p.out))",
        "c, err := p.plan(desc, g.Bytes, len(p.out)+1)",
        "TestGosStandardLibraryReadsEveryEMLTheWayItWasMeasured",
    ),
    (
        "a text in base64 at an odd size with crlf stops taking the long Message-ID",
        "internal/format/eml/eml.go",
        "m.blanks, m.longID = int(left/eol), left%eol == 1",
        "m.blanks, m.longID = int(left/eol), false",
        "TestEveryBase64TextSizeIsExact",
    ),
    (
        "windows-1250 writes the s with an acute the way iso-8859-2 does",
        "internal/format/textenc/pages.go",
        "\\xa5\\xb9\\xc6\\xe6\\xca\\xea\\xa3\\xb3\\xd1\\xf1\\xd3\\xf3\\x8c\\x9c\\x8f\\x9f\\xaf\\xbf",
        "\\xa5\\xb9\\xc6\\xe6\\xca\\xea\\xa3\\xb3\\xd1\\xf1\\xd3\\xf3\\x8c\\xb6\\x8f\\x9f\\xaf\\xbf",
        "TestTheCharsetsWriteTheLettersTheyDifferIn",
    ),
    (
        "a message attached to a message stops taking the line endings of the one around it",
        "internal/format/eml/attach.go",
        "r.Properties = map[string]string{LineEndings: p.s.endings}",
        "r.Properties = map[string]string{}",
        "TestAMessageCarriesAMessageAsItIs",
    ),
    (
        "message_depth forwards one message fewer than asked",
        "internal/format/eml/attach.go",
        "if p.s.depth < 2 {",
        "if p.s.depth < 3 {",
        "TestDepthForwardsTheSmallestMessagesInsideEachOther",
    ),
    (
        "the pictures take a seed that is not the one of their place",
        "internal/format/eml/inline.go",
        "first := len(p.out)",
        "first := len(p.out) + 1",
        "TestPicturesAreTheFilesTheirSeedsMakeAndTheHTMLShowsEach",
    ),
    (
        "To loses its last recipient",
        "internal/format/eml/header.go",
        "for i := 2; i <= m.s.recipients && !o.cancelled(); i++ {",
        "for i := 2; i < m.s.recipients && !o.cancelled(); i++ {",
        "TestToCarriesEveryRecipientOnALineOfItsOwn",
    ),
    (
        "any format is taken as a picture in the text",
        "internal/format/picture/picture.go",
        "return desc, desc.IsPicture(), nil",
        "return desc, true, nil",
        "TestAPictureInTheTextHasToBeAPicture",
    ),
    (
        "a message with files refused as too small stops saying they travel in base64",
        "internal/format/eml/eml.go",
        "if len(m.children)+len(m.pictures) > 0 {",
        "if false {",
        "TestEMLRefusesASizeBelowItsAttachmentsInBase64",
    ),
    (
        "a picture in the page takes the seed of the page instead of the seed of its place",
        "internal/format/htmlfile/pictures.go",
        "Seed: core.FileSeed(r.Seed, i), Label: r.Label}",
        "Seed: r.Seed, Label: r.Label}",
        "TestAPictureInAPageIsTheFileItsFormatWritesAlone",
    ),
    (
        "a page takes any format as a picture",
        "internal/format/htmlfile/pictures.go",
        "\tif !ok {\n\t\treturn nil, 0, &format.PropertyValueError{",
        "\tif !ok && false {\n\t\treturn nil, 0, &format.PropertyValueError{",
        "TestAPageRefusesPicturesThatAreNotPictures",
    ),
    (
        "the pictures of a page add up past the ceiling the sums are counted under",
        "internal/format/htmlfile/pictures.go",
        "if sum += line.bytes(page.leadBytes()); sum > maxPage {",
        "if sum += line.bytes(page.leadBytes()); false {",
        "TestAPageOfPicturesTooLargeToCountIsRefused",
    ),
    (
        "html declares only some of the picture settings",
        "internal/format/htmlfile/settings.go",
        "return append(own, pictureProperties()...)",
        "return append(own, pictureProperties()[:2]...)",
        "TestEveryFormatWithPicturesDeclaresThemAlike",
    ),
    (
        "webp codes its picture to the last row after the run was stopped",
        "internal/format/webp/picture.go",
        "if stopped != nil || bw.err != nil {",
        "if bw.err != nil {",
        "TestEveryPictureFormatStopsSoonAfterARunIsStopped",
    ),
    (
        "a zip plans every file inside it whatever the run says",
        "internal/format/archive/members.go",
        "plan, err := format.PlanWith(ctx, desc.Generator, format.Request{",
        "plan, err := desc.Generator.Plan(format.Request{",
        "TestAContainerStopsBetweenTheFilesItPlans",
    ),
    (
        "the engine plans a container without the run's context",
        "internal/engine/crash.go",
        "return format.PlanWith(ctx, desc.Generator, r)",
        "return format.PlanWith(context.Background(), desc.Generator, r)",
        "TestTheEngineHandsTheStopToAContainerItIsPlanning",
    ),
    (
        "a page on one line keeps the line breaks of the catalogue of every element",
        "internal/format/htmlfile/markup.go",
        "m[bodyCatalogue] = oneLineCatalogue(m[bodyCatalogue])",
        "m[bodyCatalogue] = m[bodyCatalogue]",
        "TestAMinifiedPageIsTheSamePageOnOneLine",
    ),
    (
        "the catalogue on one line drops its line breaks with nothing in their place, the one in pre included",
        "internal/format/htmlfile/markup.go",
        "m[bodyCatalogue] = oneLineCatalogue(m[bodyCatalogue])",
        "m[bodyCatalogue] = strings.Join(strings.Split(m[bodyCatalogue], string(rune(10))), \"\")",
        "TestTheCatalogueOnOneLineReadsAsItDoesOnMany",
    ),
    (
        "the style attributes are spelled in the other layout than the sheet",
        "internal/format/htmlfile/markup.go",
        "css[r.element] = r.css(minified)",
        "css[r.element] = r.css(!minified)",
        "TestInlineStylesAreTheRulesOfTheSheet",
    ),
    (
        "a fragment ordered with embedded styles carries no sheet",
        "internal/format/htmlfile/page.go",
        "p := m[sheet]",
        "p := \"\"",
        "TestAStyleSheetSitsWhereAParserPutsItInTheHead",
    ),
    (
        "an indented page indents three spaces a level",
        "internal/format/htmlfile/indent.go",
        "const indentUnit = \"  \"",
        "const indentUnit = \"   \"",
        "TestAnIndentedPageIsThePageOfLinesIndentedByItsElements",
    ),
    (
        "a link of the page goes to a host that is not kept for examples",
        "internal/format/htmlfile/links.go",
        "https://example.org/new",
        "https://exemple.org/new",
        "TestTheLinksAreTheKindsInTurnOnDomainsKeptForExamples",
    ),
    (
        "a page writing its levels and links a chunk at a time never asks whether the run was stopped",
        "internal/core/writers.go",
        "\tif c.err = c.ctx.Err(); c.err == nil {",
        "\tif c.err = nil; c.err == nil {",
        "TestADeepIndentedPageAndAMillionLinksStopSoonAfterARunIsStopped",
    ),
    (
        "the label of an indented page stands inside the levels, at the depth of the content",
        "internal/format/htmlfile/html.go",
        "\t\theading = indentation(s.bodyDepth()) + heading",
        "\t\theading = indentation(s.depth()) + heading",
        "TestTheLabelOfAnIndentedPageSitsInTheBody",
    ),
    (
        # A newsletter's address to unsubscribe at is the manifest's only for
        # a newsletter (docs/EML-3-2026-10-15.md section 9a).
        "the manifest gives an address to unsubscribe at for every message",
        "internal/format/eml/eml.go",
        "\tif m.s.layout == Newsletter {\n\t\tp.Properties[UnsubscribeURL] = m.id.unsubscribe\n",
        "\tif true {\n\t\tp.Properties[UnsubscribeURL] = m.id.unsubscribe\n",
        "TestANewsletterUnsubscribesAtTheOneAddressItsManifestGives",
    ),
    (
        "the scanner image check lets every image through without looking",
        ".github/scripts/osv_scanner_image.sh",
        "set -euo pipefail",
        "set -euo pipefail; exit 0",
        "TestTheScannerImageScriptRefusesEveryImageButTheRecordedOne",
    ),
    (
        # A line end with no space in front of it: RTF ignores the line end, so the
        # two words on either side of it become one in every reader. The size holds,
        # since the closing words take up the byte.
        "rtf breaks a line between two letters",
        "internal/format/rtf/blocks.go",
        "\tlineBreak = \" \\r\\n\"\n",
        "\tlineBreak = \"\\r\\n\"\n",
        "TestAnRTFCutAtAnySizeEndsOnItsBraces",
    ),
    (
        # Two fallback bytes after a number the count says one byte follows: a
        # reader that keeps the count shows the second byte as a letter. The size
        # holds, and only the structural check reads the count.
        "rtf writes the japanese fallback under a count of one",
        "internal/format/rtf/text.go",
        "\t\tdst, uc = appendCount(dst, len(inPage), uc)\n",
        "\t\tdst, uc = appendCount(dst, 1, uc)\n",
        "TestEveryRTFSettingSurvivesItsReferenceTool",
    ),
    (
        # The label is left out of a document too small for it, and the note says
        # something else: the size holds and label_embedded is right.
        "rtf leaves out its label under a code nothing reads",
        "internal/format/label.go",
        "\t\tCode:   \"label_omitted\",\n\t\tDetail: core.Says(\"format.TheLabelNeedsBAndThe\"",
        "\t\tCode:   \"label_dropped\",\n\t\tDetail: core.Says(\"format.TheLabelNeedsBAndThe\"",
        "TestAnRTFTooSmallForItsLabelSaysItCarriesNone",
    ),
    (
        # The manifest key of the code page spelled another way: every file the
        # same, and a test asserting on the public name finds nothing.
        "rtf records the code page under another key",
        "internal/format/rtf/settings.go",
        "\tCodePage = \"code_page\"\n",
        "\tCodePage = \"codepage\"\n",
        "TestTheRTFManifestRecordsEverySetting",
    ),
    (
        # Every picture planned with the seed of the place after its own: each is
        # still a real file of the size ordered, so the document is the same size,
        # and none is the file its format writes alone for that place (RC4).
        "rtf plans a picture with the seed of the next place",
        "internal/format/rtf/pictures.go",
        "Seed: core.FileSeed(r.Seed, i), Label: r.Label}",
        "Seed: core.FileSeed(r.Seed, i+1), Label: r.Label}",
        "TestAPictureInAnRTFIsTheFileItsFormatWritesAlone",
    ),
    (
        # The largest picture is no longer narrowed: 9600 and 7200 twips are as many
        # digits as 8640 and 6480, so the size holds, and it stands past the column.
        "rtf lets a picture past the column",
        "internal/format/rtf/pictures.go",
        "\tif gw > columnTwips {\n",
        "\tif gw > columnTwips+960 {\n",
        "TestAnRTFPictureStaysInsideTheColumn",
    ),
    (
        # A gif written as if it were a png: planned and written to the size ordered,
        # and a reader that trusts the word RTF names it by gets a file that is not one.
        "rtf takes gif as a picture it can name",
        "internal/format/rtf/pictures.go",
        "var blips = map[string]string{\"png\": `\\pngblip`, ",
        "var blips = map[string]string{\"gif\": `\\pngblip`, \"png\": `\\pngblip`, ",
        "TestAnRTFRefusesPicturesItCannotCarry",
    ),
    (
        # Without the check of each picture on its own, a picture so large that its
        # hex does not fit in an int64 wraps round and the document is planned at a
        # size that is a lie - measured on 2026-10-15, it came back planned.
        "rtf counts a picture twice its own size without asking whether that fits",
        "internal/format/rtf/pictures.go",
        "\t\tif cp.Bytes > maxDocument {\n\t\t\treturn nil, 0, documentTooLarge(cp.Bytes)\n\t\t}\n",
        "",
        "TestAnRTFOfPicturesTooLargeToCountIsRefused",
    ),
    (
        # The two reasons of the refusal swapped: the same minimum, refused and then
        # taken, and the reason tells a tester who ordered binary that hex doubles it.
        "rtf names hex where the pictures are binary",
        "internal/format/rtf/rtf.go",
        "\tcase s.pictures.Count > 0 && s.binary:\n",
        "\tcase s.pictures.Count > 0 && !s.binary:\n",
        "TestAnRTFTooSmallForItsPicturesSaysHowTheyAreWritten",
    ),
    (
        "a manifest is saved by writing at its name, over whatever another run left there",
        "internal/manifest/manifest.go",
        "func (m *Manifest) Save(path string) error {\n\tr, err := Claim(path)\n\tif err != nil {\n\t\treturn err\n\t}\n\treturn r.Save(m)\n}",
        "func (m *Manifest) Save(path string) error {\n\tf, err := os.Create(path)\n\tif err != nil {\n\t\treturn err\n\t}\n\tdefer f.Close()\n\treturn m.Encode(f)\n}",
        "TestAManifestIsNeverWrittenOverEvenWhenItAppearsMidRun",
    ),
    (
        "the reserved manifest takes its name by a rename that replaces a manifest put there during the run",
        "internal/manifest/reservation.go",
        "\treturn own, core.Publish(tmp, final)\n",
        "\treturn own, os.Rename(tmp, final)\n",
        "TestAManifestPutThereDuringTheRunIsNotWrittenOver",
    ),
    (
        "a run that gives its name back leaves its reservation behind",
        "internal/manifest/reservation.go",
        "\tr.used = true\n\treturn core.RemoveOwn(r.tmp, r.own)\n}",
        "\tr.used = true\n\treturn nil\n}",
        "TestAClaimIsGivenBackAndLeavesNoManifest",
    ),
    (
        "a file is given its name by a rename that replaces whatever another writer put there",
        "internal/core/publish.go",
        "\treturn PublishThrough(tmp, final, renameNoReplace, os.Link)\n",
        "\treturn os.Rename(tmp, final)\n",
        "TestAWriterSpinningOnTheNameNeverLosesItsFile",
    ),
    (
        "eject claims the recipe's name with an empty file before it writes, as it did before O252",
        "internal/cli/presetcmd.go",
        "\tif _, err := core.WriteNew(path, source, 0o644); err != nil {",
        "\tif f, cerr := core.CreateNew(path, 0o644); cerr == nil {\n\t\t_ = f.Close()\n\t}\n\tif _, err := core.WriteNew(path, source, 0o644); err != nil {",
        "TestEjectThatCannotWriteLeavesNoEmptyFile",
    ),
    (
        "archive-scan takes only a part of two dots for the folder above, not one Windows trims to it",
        "internal/tool/archivescan/names.go",
        "return strings.Trim(part, \". \") == \"\" && strings.Count(part, \".\") >= 2",
        "return part == \"..\"",
        "TestTheArchiveScanFindsEveryTrapItNames",
    ),
    (
        "archive-scan reads a ZIP of more than 65 535 entries without its ZIP64 record",
        "internal/tool/archivescan/ziplist.go",
        "\t\tif e.entries == 0xFFFF || e.listSize == 0xFFFFFFFF || e.listAt == 0xFFFFFFFF {\n",
        "\t\tif false {\n",
        "TestTheArchiveScanReadsTheListArchiveZipReads",
    ),
    (
        "a conclusion a tool declares failing ends the command line with success",
        "internal/tool/tool.go",
        "\treturn ok && c.Fails\n",
        "\treturn false && ok && c.Fails\n",
        "TestTheArchiveScanEndsWithTheCodeOfWhatHappened",
    ),
    (
        "archive-scan never finds the archives inside one built to explode together",
        "internal/tool/archivescan/inside.go",
        "\tif t.unpacked == r.unpacked || t.unpacked < BombBytes || t.unpacked <= uint64(r.size)*BombRatio {\n",
        "\tif true || t.unpacked == r.unpacked || t.unpacked < BombBytes || t.unpacked <= uint64(r.size)*BombRatio {\n",
        "TestTheArchiveScanLooksIntoTheArchivesInside",
    ),
    (
        "archive-scan calls an archive safe with an archive inside that is not",
        "internal/tool/archivescan/inside.go",
        "\ts.nest.unsafe = true\n",
        "\ts.nest.unsafe = false\n",
        "TestTheArchiveScanReportsAnArchiveInsideOnItsOwn",
    ),
    (
        "archive-scan lists every finding in a note, however many there are",
        "internal/tool/archivescan/report.go",
        "\tif len(list) >= MostListed || t.listed >= MostListedBytes {\n",
        "\tif t.listed >= MostListedBytes {\n",
        "TestTheArchiveScanReportStaysTheSameSizeWhateverAnArchiveHolds",
    ),
    (
        "archive-scan holds a name set in a PAX header as a slice of the whole header",
        "internal/tool/archivescan/names.go",
        "\tname = strings.Clone(name)\n",
        "\tname = name + \"\"\n",
        "TestTheArchiveScanHoldsNoMoreOfANameThanTheName",
    ),
    (
        "the image workflow unpacks the archive before its checksum is asked",
        ".github/workflows/docker.yml",
        "          sha256sum -c this.txt\n",
        '          tar -xzf "$archive" -C ../context\n          sha256sum -c this.txt\n',
        "TestTheImageIsMadeOfAReleaseThatCheckedOut",
    ),
    (
        "the image is pushed from the job a pull request runs",
        ".github/workflows/docker.yml",
        '        run: docker save --output "image-$ARCH.tar" "tfg:$ARCH"',
        '        run: docker save --output "image-$ARCH.tar" "tfg:$ARCH" && docker push "tfg:$ARCH"',
        "TestOnlyAnImageThatWasTriedIsPushed",
    ),
    (
        "the README install step stops checking the attestation",
        "README.md",
        '    gh attestation verify "$archive" --repo donislawdev/TestingFilesGenerator \\\n'
        "      --predicate-type https://spdx.dev/Document/v2.3\n",
        "",
        "TestTheReadmeInstallStepChecksTheArchiveBeforeOpeningIt",
    ),
    (
        # R01 of docs/STABILITY-REVIEW-2026-10-26.md: a file judged ours and
        # changed before the deletion reached it went, without --force.
        "cleanup deletes a file that changed after it was judged ours, without asking the disk again",
        "internal/audit/cleanup.go",
        "if why, changed := changedSince(full, c.seen); changed {",
        "if why, changed := changedSince(full, c.seen); false && changed {",
        "TestCleanupLeavesAFileThatChangedAfterItWasChecked",
    ),
    (
        "a file put in the place of the one judged ours is taken for it when its size and time match",
        "internal/audit/cleanup.go",
        "if !os.SameFile(seen, now) || now.Size()",
        "if now.Size()",
        "TestCleanupLeavesAFileReplacedAfterItWasChecked",
    ),
    (
        "verify calls every failure to look a missing file again",
        "internal/audit/audit.go",
        "if absent(err) {\n\t\treturn Difference{Kind: Missing",
        "if err != nil {\n\t\treturn Difference{Kind: Missing",
        "TestVerifyCallsANameItCouldNotLookUpUnreadableRatherThanMissing",
    ),
    (
        "a listed file is read to its end after Ctrl+C",
        "internal/audit/read.go",
        "if err := ctx.Err(); err != nil {\n\t\t\treturn read, err",
        "if err := ctx.Err(); false && err != nil {\n\t\t\treturn read, err",
        "TestHashingAListedFileStopsPartWayWhenCancelled",
    ),
    (
        "a listed file is read past its size and one byte, for as long as it grows",
        "internal/audit/read.go",
        "piece = piece[:left]",
        "_ = left",
        "TestHashingAListedFileReadsNoMoreThanItIsAskedFor",
    ),
    (
        # Unix only: a pipe exists nowhere else. The mutation runner of the CI
        # is Linux, so it is judged there.
        "verify and cleanup open a listed file with a plain open again, which waits on a pipe",
        "internal/audit/read.go",
        "f, seen, err := core.OpenRegular(path)",
        "f, seen, err := func() (*os.File, os.FileInfo, error) { _ = core.OpenRegular; f, err := os.Open(path); if err != nil { return nil, nil, err }; i, err := f.Stat(); return f, i, err }()",
        "TestVerifyAndCleanupNeverWaitOnAPipe",
    ),
    (
        # R08: the free space was held against the files alone.
        "the free space is held against the files alone again, so a disk with no room for the manifest takes the files",
        "internal/engine/preflight.go",
        "core.AddSizes(TotalBytes(files), record.Bytes())",
        "core.AddSizes(TotalBytes(files), 0)",
        "TestARunWithRoomForItsFilesButNotItsRecordIsRefused",
    ),
    # R17 (docs/STABILITY-REVIEW-2026-10-26.md): a size with a decimal point is
    # read to the byte, not through a float, and a hostile one is answered
    # without reading all of it.
    (
        "a fraction longer than sixty digits is taken as whole when its first sixty are",
        "internal/core/size.go",
        "return n, !long && rest.Sign() == 0",
        "return n, rest.Sign() == 0",
        "TestASizeWithADecimalPointIsReadToTheByte",
    ),
    (
        "a decimal size forgets its unit",
        "internal/core/size.go",
        "n.Mul(n, big.NewInt(unit))",
        "n.Mul(n, big.NewInt(1))",
        "TestEveryExactDecimalOfAUnitReadsBackAsItself",
    ),
    (
        "a negative size with a decimal point is taken as its size without the sign",
        "internal/core/size.go",
        "if negative && (whole != \"\" || fraction != \"\") {",
        "if negative && false {",
        "TestNonsenseSizesAreRefusedWithAUsefulMessage",
    ),
    # R13 (docs/STABILITY-REVIEW-2026-10-26.md): a set laid out around a limit
    # is refused, not wrapped, when the limit has no room above it or the file
    # far over it is past the largest size.
    (
        "a set around a limit with no room above it wraps its step over the limit",
        "internal/preset/limitset.go",
        "if s.limit > math.MaxInt64-far.bytes {",
        "if s.limit > math.MaxInt64-far.bytes && false {",
        "TestEveryPresetAnswersTheLargestSizeAboutTheTop",
    ),
    (
        "the file far over the limit wraps round instead of being refused",
        "internal/preset/uploadset.go",
        "if s.farOver == 0 || s.limit <= math.MaxInt64/s.farOver {",
        "if true {",
        "TestTheFileFarOverTheLimitIsThatManyTimesTheLimitOrNothing",
    ),
    # R15 (docs/STABILITY-REVIEW-2026-10-26.md): a message above the largest
    # the format counts in is refused before anything is counted at its size.
    (
        "a message above the largest the format counts in is planned, and in base64 never comes back",
        "internal/format/eml/eml.go",
        "if !r.SizeFromContents && r.Bytes > maxMessage {",
        "if !r.SizeFromContents && r.Bytes > maxMessage && false {",
        "TestAnEMLAboveTheLargestMessageIsRefusedAtOnce",
    ),
    # R16 (docs/STABILITY-REVIEW-2026-10-26.md): the spreadsheet is expected
    # whole only as wide as a spreadsheet is.
    (
        "a spreadsheet wider than a spreadsheet shows is still expected to be taken whole",
        "internal/preset/tabularimport.go",
        "if wide, _ := strconv.Atoi(columns); wide > spreadsheetColumns {",
        "if wide, _ := strconv.Atoi(columns); wide > spreadsheetColumns && false {",
        "TestTheSpreadsheetIsExpectedWholeOnlyAsWideAsASpreadsheet",
    ),
    # R14 (docs/STABILITY-REVIEW-2026-10-26.md): a picture says it carries its
    # label only when the text of the label is whole in it.
    (
        "a label cut off at the foot of a low picture is said to be carried",
        "internal/format/imagelabel/imagelabel.go",
        "if !drawn || Readable(width, height, chars) {",
        "if true {",
        "TestAPictureSaysItCarriesItsLabelOnlyWhenItsTextIsWhole",
    ),
    (
        "a label whose text exactly fills the picture is called cut off",
        "internal/format/imagelabel/imagelabel.go",
        "return Fits(width, chars) && height >= textHeight(width, chars)",
        "return Fits(width, chars) && height > textHeight(width, chars)",
        "TestALabelIsReadableFromTheFirstHeightThatHoldsItsText",
    ),
    (
        # R05: a probe of the range draw plans the file with a context of its
        # own again, so a stop waits for the whole draw. The range under the
        # pdf floor is refused by the format in both halves of the guard.
        # Repointed 2026-11-18 (#252): the probe of a draw is firstWritable's.
        "a range draws its sizes without looking at the stop",
        "internal/engine/drawsizes.go",
        "p, err := planWithoutCrashing(ctx, desc, r)",
        "p, err := planWithoutCrashing(context.Background(), desc, r)",
        "TestARangeStopsWhileItsSizesAreDrawn",
    ),
    (
        # R09: the write stops handing its context to the checksum pass, so a
        # stop during it waits for four gigabytes of padding to be hashed.
        "an Office package checksums its padding without looking at the stop",
        "internal/format/opc/opc.go",
        "sum, err := fillerChecksum(ctx, part.seed, part.n)",
        "sum, err := fillerChecksum(context.Background(), part.seed, part.n)",
        "TestAnOfficePackageStopsWhileItChecksumsItsPadding",
    ),
    (
        # The class guard on its own: a context from nothing in the engine, in
        # a place no behaviour guard of R05 or R09 looks at. Only the walk over
        # the source sees it, which is why that walk exists.
        # Repointed 2026-11-18 (#252): the stop is asked once a file, at the end of planning.file.
        "the engine makes a context from nothing in a place nobody listed",
        "internal/engine/plantarget.go",
        "// thousand pictures is the case this is for.\n\treturn ctx.Err()",
        "// thousand pictures is the case this is for.\n\treturn context.Background().Err()",
        "TestAContextIsMadeFromNothingOnlyWhereItIsMeantToStart",
    ),
    (
        # R07: a name that only folds onto one in the directory is taken without
        # asking the system. On a system that keeps case apart - the Linux this
        # runs on in CI - that refuses a run which is right to write files_0001.txt
        # beside FILES_0001.TXT.
        #
        # The other half of the check - the folded match itself, and the refusal
        # naming the spelling on the disk - is reached only where the system
        # folds, so a mutation of it is caught on Windows and macOS and would be
        # a HOLE here. Both were proved by hand on Windows on 2026-10-27 (the
        # guard red, the file restored by md5sum -c) rather than written down as
        # entries this run cannot prove.
        "a name that only folds onto one in the directory is taken without asking the system",
        "internal/engine/preflight.go",
        "here, err := os.Lstat(path)\n\tif errors.Is(err, fs.ErrNotExist) {",
        "here, err := os.Lstat(path)\n\tif false && errors.Is(err, fs.ErrNotExist) {",
        "TestAFileWhoseNameDiffersOnlyInCaseIsNotWrittenOver",
    ),
    (
        # A nought typed by mistake is read as a size of nothing, which is auto
        # - every limit gone without a word. The table asks "0" to be refused.
        "the memory setting takes a nought as a setting",
        "internal/core/memory.go",
        "if n == 0 {",
        "if n == -1 {",
        "TestTheMemorySettingReadsWhatItSays",
    ),
    (
        # The kept text takes the largest unit the size reaches rather than the
        # largest that holds it whole, so 1025 B is kept as 1kb and comes back
        # as 1024.
        "the memory setting is kept as a rounded size",
        "internal/core/memory.go",
        "if m.bytes%u.size == 0 {",
        "if m.bytes >= u.size {",
        "TestTheMemorySettingReadsBackAsItself",
    ),
    (
        # Auto on a small machine gives the plan half the machine, under the
        # ceiling every run had before the setting - a run planned yesterday
        # is refused today.
        "auto lets the plan ceiling drop below the old two gigabytes",
        "internal/core/memory.go",
        "return MemoryLimits{Run: half, Plan: max(half, MaxPlanBytes)}",
        "return MemoryLimits{Run: half, Plan: half}",
        "TestTheMemorySettingIsWorkedOutAgainstTheMachine",
    ),
    (
        # The walk up the groups keeps the larger limit, so a container held by
        # its slice is told the slice's own looser number.
        "the larger of two limits on the way up a control group wins",
        "internal/core/cgroup.go",
        "if ok && (!found || n < least) {",
        "if ok && (!found || n > least) {",
        "TestTheLimitOfAContainerIsFoundInItsControlGroup",
    ),
    (
        # The memory free now rather than the memory fitted - a number that
        # moves by the minute. Proven on the Linux runner, where mutation runs,
        # against MemTotal in /proc/meminfo. A runner whose control group held
        # it below the memory fitted would not see this, and the guard logs
        # which branch it took.
        "the machine is read as the memory free rather than the memory fitted",
        "internal/core/machinememory_linux.go",
        "fitted := uint64(info.Totalram) * unit",
        "fitted := uint64(info.Freeram) * unit",
        "TestTheMemoryOfTheMachineIsWhatTheSystemSays",
    ),
    (
        # Each file takes twice its room, so two that fit side by side are
        # written one after the other - the queue holds the writers back
        # further than the setting asks.
        "the memory queue takes twice the room a file holds",
        "internal/engine/parallel.go",
        "q.room -= holds",
        "q.room -= 2 * holds",
        "TestTheFilesWrittenAtOnceHoldNoMoreThanTheMemorySettingLeaves",
    ),
    (
        # Off still weighs the plan, against a ceiling of nothing - every plan
        # refused under the setting that asked for no limit.
        "off weighs the plan against a ceiling nobody asked for",
        "internal/engine/planmemory.go",
        "\tif limits.Plan <= 0 {\n\t\treturn nil\n\t}",
        "\tif false {\n\t\treturn nil\n\t}",
        "TestOffWeighsNothing",
    ),
    (
        # Planning works to the old two gigabytes whatever the setting says -
        # the ceiling that could not be moved, which is R02.
        # Repointed 2026-11-18 (#252): the run's limit is set beside the ceiling, and stays.
        "planning ignores the memory setting and works to the old ceiling",
        "internal/engine/plan.go",
        "pl.budget, pl.run = newPlanMemory(opt.Memory, limits), limits.Run",
        "pl.budget, pl.run = newPlanMemory(opt.Memory, core.MemoryLimits{Plan: core.MaxPlanBytes}), limits.Run",
        "TestThePlanCeilingIsTheMemorySetting",
    ),
    (
        # A jpg declares nothing, so sixteen of its pictures go out at once
        # whatever the memory setting says - R02 back for that one format.
        "a jpg does not declare the picture writing it holds",
        "internal/format/jpg/jpg.go",
        "\tp.Holds = holdsPerPixel * int64(w) * int64(h)\n",
        "\tp.Holds = 0 * holdsPerPixel * int64(w) * int64(h)\n",
        "TestEveryPictureSaysWhatWritingItHolds",
    ),
    (
        # A jxl chosen from the ladder is coded while writing and declares
        # nothing, so the setting cannot see it.
        # Repointed 2026-11-18 (#252): the plan says PlanHolds when it codes and Holds when the writer does.
        "a jxl coded while writing declares nothing",
        "internal/format/coded/coded.go",
        "\tif m.Coded == nil {\n\t\tp.Holds = k.HoldsPerPixel",
        "\tif false && m.Coded == nil {\n\t\tp.Holds = k.HoldsPerPixel",
        "TestEveryPictureItChoosesSaysWhatWritingItHolds",
    ),
    (
        # A zip of pictures declares nothing, though it codes each picture
        # while it writes.
        "a zip does not pass up what its pictures hold",
        "internal/format/zip/zip.go",
        "\tp.Holds = format.OneAtATime(m.children, archive.PlanOf)\n",
        "\tp.Holds = 0 * format.OneAtATime(m.children, archive.PlanOf)\n",
        "TestAContainerHoldsWhatItsLargestPictureHolds",
    ),
    (
        # generate reads --memory and then hands the planner auto instead -
        # the flag is accepted and does nothing, which is the worst kind of
        # option this tool can have.
        "generate reads --memory and plans under auto anyway",
        "internal/cli/generate.go",
        "\t\tMemory:        memory.Memory,",
        "\t\tMemory:        memoryValue{}.Memory,",
        "TestTheMemoryFlagReachesThePlanOnEveryCommandThatPlans",
    ),
    (
        # The command line prints the manifest's notes and not the run's, so a
        # file written past the memory setting goes unsaid there - rule 6.
        "the command line does not print what the run says about its memory",
        "internal/cli/generate.go",
        "sayNotes(append(saidAll(res.RunNotes), res.Manifest.Notes()...), errOut)",
        "sayNotes(res.Manifest.Notes(), errOut)",
        "TestAFileWrittenPastTheMemorySettingIsSaidOnTheCommandLine",
    ),
    (
        # A kept value that does not read is shown as Automatic without a word
        # about what was there.
        "an unreadable memory setting is shown as Automatic without saying so",
        "internal/gui/window/prefmemory.go",
        "\t\tunreadable = kept\n",
        "\t\t_ = kept\n",
        "TestOpeningPreferencesKeepsAnUnreadableMemorySetting",
    ),
    (
        "the manifest is handed to encoding/json whole again, every entry and the document held at once",
        "internal/manifest/encode.go",
        "\tif len(m.Files) == 0 {\n\t\treturn encodeWhole(w, m)\n",
        "\tif len(m.Files) >= 0 {\n\t\treturn encodeWhole(w, m)\n",
        "TestTheManifestIsNotHeldWholeToBeWritten",
    ),
    (
        "a manifest that never made its list is cut as if it had one, and writes an empty list instead of null",
        "internal/manifest/encode.go",
        "\tif len(m.Files) == 0 {\n\t\treturn encodeWhole(w, m)\n\t}\n\thead, tail, err := m.shell()\n",
        "\thead, tail, err := m.shell()\n",
        "TestTheManifestIsWrittenAsEncodingJSONWritesIt",
    ),
    (
        "the plan is grown a file at a time again instead of reserved",
        "internal/engine/plantarget.go",
        "\tpl.out = make([]PlannedFile, 0, max(1, pl.reserve))\n",
        "\tpl.out = make([]PlannedFile, 0, 1)\n",
        "TestAPlanIsReservedRatherThanGrown",
    ),
    (
        "the plan list is reserved before any file passed its checks, so a run refused at its first file takes the whole list first",
        "internal/engine/plan.go",
        "\tpl.reserve = planCapacity(targets, pl.budget)\n",
        "\tpl.reserve = planCapacity(targets, pl.budget)\n\tpl.out = make([]PlannedFile, 0, pl.reserve)\n",
        "TestARunRefusedAtItsFirstFileReservesNothing",
    ),
    (
        "the runtime is handed the setting even above the limit the process started with",
        "internal/core/memory.go",
        "\treturn min(l.Run, start)\n",
        "\treturn l.Run\n",
        "TestTheMemorySettingIsTheLimitTheRuntimeIsHanded",
    ),
    (
        "every plan hands its setting to the runtime, also in a process that is not the program's own",
        "internal/engine/processmemory.go",
        "\tif owned {\n\t\tdebug.SetMemoryLimit(",
        "\tif true {\n\t\tdebug.SetMemoryLimit(",
        "TestAPlanOutsideTheProgramsOwnProcessLeavesTheRuntimeAlone",
    ),
    (
        "a plan no longer hands its memory setting to the runtime",
        "internal/engine/plan.go",
        "\tHandToRuntime(limits)\n",
        "\t_ = limits\n",
        "TestTheCommandLineHoldsTheWholeRunToItsMemorySetting",
    ),
    (
        "the window does not say its process is the program's own",
        "cmd/tfg-gui/main.go",
        "\tengine.OwnProcess()\n",
        "\t_ = engine.OwnProcess\n",
        "TestTheWindowSaysItsProcessIsItsOwnBeforeItOpens",
    ),
    # O288 (docs/OBSERVATIONS.md): a film says it carries its label only when
    # one of its pictures shows the text whole under the square.
    (
        "a film says it carries a label the square covers in every picture",
        "internal/format/video/picture.go",
        "if !imagelabel.Hides(g.width, label, g.squareAt(g.squareX(c))) {",
        "if !imagelabel.Hides(g.width, label, g.squareAt(g.squareX(c))) || true {",
        "TestAFilmWhoseSquareCoversItsLabelSaysSoInItsPlan",
    ),
    (
        "the square over the glyphs' own ink is said to hide the label",
        "internal/format/imagelabel/imagelabel.go",
        "return off < t.Width && glyph(t.runes[k])[(y-pad)/t.scale*glyphWidth+off/t.scale] == '#'",
        "return off < t.Width && glyph(t.runes[k])[(y-pad)/t.scale*glyphWidth+off/t.scale] == '#' && false",
        "TestAFilmSaysItCarriesItsLabelOnlyWhenAPictureShowsItWhole",
    ),
    (
        # O296: the forecast counts a tenth of what a file adds. The guard
        # measures a run of 2000 text files the way the runsize probe did and
        # compares it with what the forecast adds for a million.
        "the forecast of what a run holds counts a tenth of what a file adds",
        "internal/engine/holdforecast.go",
        "const entryHolds = 520",
        "const entryHolds = 52",
        "TestAFileAddsWhatTheForecastSaysToTheRunsMemory",
    ),
    (
        # The answer itself turned off, asked through the command line: a run
        # under --memory 1mb must say it before the dry run's last line.
        "a run that will hold more than its memory setting is never told on the command line",
        "internal/engine/holdforecast.go",
        "return HoldForecast{Holds: holds, Room: limits.Run, Over: holds > limits.Run}",
        "return HoldForecast{Holds: holds, Room: limits.Run, Over: holds > limits.Run && false}",
        "TestARunThatWillHoldMoreThanItsMemorySaysSoBeforeItsFirstByte",
    ),
    (
        # The same, asked through the window: a preview and a run on a machine
        # of 2 MiB.
        "a run that will hold more than its memory setting is never told in the window",
        "internal/engine/holdforecast.go",
        "return HoldForecast{Holds: holds, Room: limits.Run, Over: holds > limits.Run}",
        "return HoldForecast{Holds: holds, Room: limits.Run, Over: holds > limits.Run && false}",
        "TestTheWindowSaysWhenARunWillHoldMoreThanItsMemory",
    ),
    (
        "closing the window waits for the run without asking it to stop",
        "internal/gui/window/work.go",
        "\tw.cancel()\n\t<-w.done\n",
        "\t<-w.done\n",
        "TestClosingTheWindowDuringARunStopsItAndWaitsForIt",
    ),
    (
        "one value of a manifest may be as long as it likes",
        "internal/manifest/read.go",
        "rd.in.limit = rd.dec.InputOffset() + MaxValueBytes",
        "rd.in.limit = 1 << 62",
        "TestOneValueOfAManifestPastTheCeilingIsRefusedAndALongManifestIsNot",
    ),
    (
        "a second document after the manifest is let through",
        "internal/manifest/read.go",
        "\trd.next()\n\t_, err := rd.dec.Token()\n\tif errors.Is(err, io.EOF) {\n\t\treturn nil\n\t}\n",
        "\trd.next()\n\t_, err := rd.dec.Token()\n\tif true {\n\t\treturn nil\n\t}\n",
        "TestAManifestWithAnythingAfterItIsRefused",
    ),
    (
        "white space after a manifest is taken for something more",
        "internal/manifest/read.go",
        "\tif errors.Is(err, io.EOF) {\n\t\treturn nil\n\t}\n\tvar syntax",
        "\tif false {\n\t\treturn nil\n\t}\n\tvar syntax",
        "TestWhiteSpaceAfterAManifestIsNothing",
    ),
    (
        "a key named twice is read, the second time winning",
        "internal/manifest/read.go",
        "if first, twice := seen[name]; twice {",
        "if first, twice := seen[name]; twice && false {",
        "TestAManifestThatNamesAKeyTwiceIsRefused",
    ),
    (
        "Ctrl+C is not asked while the entries are read",
        "internal/manifest/read.go",
        "\t\tif err := rd.ctx.Err(); err != nil {\n\t\t\treturn err\n\t\t}\n\t\tvar f File\n",
        "\t\tvar f File\n",
        "TestCtrlCWhileAManifestIsReadStopsTheReadingAndRemovesNothing",
    ),
    (
        "an entry that escapes is refused before the version is known",
        "internal/manifest/read.go",
        "\t\tif rd.escaped == nil {\n\t\t\trd.escaped = entryEscapes(rd.path, i, f.Path)\n\t\t}\n",
        "\t\tif err := entryEscapes(rd.path, i, f.Path); err != nil {\n\t\t\treturn err\n\t\t}\n",
        "TestAManifestWithTwoFaultsIsRefusedForTheOneThatComesFirst",
    ),
    (
        "the entries are kept only once the version has been read",
        "internal/manifest/read.go",
        "\t\teach(f)\n",
        "\t\tif m.ManifestVersion != \"\" {\n\t\t\teach(f)\n\t\t}\n",
        "TestAManifestIsReadTheSameWhateverOrderItsKeysComeIn",
    ),
    (
        "FILES is read as a field rather than as the entries",
        "internal/manifest/read.go",
        "\t\tif strings.EqualFold(key, filesKey) {",
        "\t\tif key == filesKey {",
        "TestAManifestIsReadTheSameWhateverCaseItsKeysAreIn",
    ),
    (
        "files that are null are refused rather than read as no list",
        "internal/manifest/read.go",
        "\tcase nil:\n\t\t// null, which encoding/json reads as no list at all.\n\t\treturn nil\n\tcase json.Delim('['):",
        "\tcase json.Delim('['):",
        "TestAManifestWithNothingInItIsAnsweredAsItAlwaysWas",
    ),
    (
        "checking a manifest has no limit whatever the memory setting",
        "internal/manifest/read.go",
        "\tif most > 0 && need > most {\n\t\treturn Claims{}, &TooMuchToHoldError",
        "\tif false {\n\t\treturn Claims{}, &TooMuchToHoldError",
        "TestAManifestListingMoreThanTheMemorySettingLetsCleanupCheckIsRefused",
    ),
    (
        "Load keeps the last entry rather than every one",
        "internal/manifest/manifest.go",
        "\t\tm.Files = append(m.Files, f)\n\t})",
        "\t\tm.Files = append(m.Files[:0], f)\n\t})",
        "TestBothDoorsOfTheManifestRefuseTheSameDocumentsInTheSameWords",
    ),
    (
        "another run's record is let go once it is past the old ceiling",
        "internal/manifest/read.go",
        "if err := decode(ctx, bufio.NewReaderSize(r, readBuffer), path, &m, each); err != nil {",
        "if err := decode(ctx, bufio.NewReaderSize(io.LimitReader(r, MaxBytes), readBuffer), path, &m, each); err != nil {",
        "TestAnotherRunsRecordIsAnotherRunsRecordHoweverLongItIs",
    ),
    (
        "the manifest of a run past the old ceiling is cut short where the old reader stopped",
        "internal/manifest/read.go",
        "if err := decode(ctx, bufio.NewReaderSize(r, readBuffer), path, &m, each); err != nil {",
        "if err := decode(ctx, bufio.NewReaderSize(io.LimitReader(r, MaxBytes+1), readBuffer), path, &m, each); err != nil {",
        "TestTheManifestOfARunPastTheOldCeilingIsVerifiedAndCleanedUp",
    ),
    (
        "generate --json holds the manifest whole again to send it",
        "internal/cli/generate.go",
        "\t\tif code := sendManifest(res, g.dryRun, out, errOut); code != ExitOK {",
        "\t\tvar whole bytes.Buffer\n\t\tcode := sendManifest(res, g.dryRun, &whole, errOut)\n\t\t_, _ = out.Write(whole.Bytes())\n\t\tif code != ExitOK {",
        "TestGenerateSendsItsManifestAPartAtATime",
    ),
    (
        "the ceiling on one value of a manifest is halved, so a value this tool reads today is refused",
        "internal/manifest/read.go",
        "rd.in.limit = rd.dec.InputOffset() + MaxValueBytes",
        "rd.in.limit = rd.dec.InputOffset() + MaxValueBytes/2",
        "TestOneValueOfAManifestJustUnderTheCeilingIsRead",
    ),
    (
        "another run's record listing one file over and over keeps it once for every entry",
        "internal/audit/neighbours.go",
        "unclaimed[key] && !kept[key] {",
        "unclaimed[key] {",
        "TestAnotherRunsRecordListingOneFileOverAndOverHoldsItOnce",
    ),
    (
        "a damaged file claims its label again, as the generator left it",
        "internal/engine/entry.go",
        "	if label && f.Damaged() {",
        "	if false && label && f.Damaged() {",
        "TestADamagedFileNeverClaimsItsLabel",
    ),
    (
        "a cut lets the generator write on after the bytes it keeps",
        "internal/damage/truncate.go",
        "\treturn n, ErrKeptEnough",
        "\treturn n, nil",
        "TestACutKeepsItsBytesAndStopsTheGenerator",
    ),
    (
        "the floor of a cut lets through a file whose cut is three bytes",
        "internal/damage/truncate.go",
        "\treturn (smallestCut-1)*(100-m)/m + 1",
        "\treturn (smallestCut-1)*(100-m)/m",
        "TestTheFloorOfACutFollowsItsShareAndAChainAddsUp",
    ),
    (
        "the junk is drawn in another byte order, so every appended file changes",
        "internal/damage/appendjunk.go",
        "\t\t\tbinary.LittleEndian.PutUint64(buf[i:], r.Uint64())",
        "\t\t\tbinary.BigEndian.PutUint64(buf[i:], r.Uint64())",
        "TestAppendedJunkIsTheWholeFileAndThenTheSameBytesEveryTime",
    ),
    (
        "append-junk asks the generator for the whole size, so the file comes out larger",
        "internal/damage/appendjunk.go",
        "{ return out - int64(junkBytes(v)) }",
        "{ return out }",
        "TestADamagedFileIsExactlyTheSizeAskedFor",
    ),
    (
        "a generator stopped by a cut is taken for a failed file",
        "internal/engine/damage.go",
        "\tif errors.Is(err, damage.ErrKeptEnough) {",
        "\tif false && errors.Is(err, damage.ErrKeptEnough) {",
        "TestATruncatedFileIsTheStartOfTheWholeOne",
    ),
    (
        "the engine plans a cut on an archive sized by what it holds",
        "internal/engine/damage.go",
        "\tif sized := t.Damage.SizeConflict(t.SizeFromContents, t.Smallest); sized != nil {",
        "\tif sized := t.Damage.SizeConflict(t.SizeFromContents, t.Smallest); false && sized != nil {",
        "TestAnArchiveSizedByItsContentsRefusesADamageThatChangesTheLength",
    ),
    (
        "the damage's own floor is named for a chain that changes the length, below the format's",
        "internal/engine/damage.go",
        "\tif len(t.Damage) == 0 || t.Damage.ChangesLength() {",
        "\tif len(t.Damage) == 0 {",
        "TestTheSmallestDamagedFileIsTakenAndOneByteLessIsNot",
    ),
    (
        "every damaged file is called certain, where readers differ too",
        "internal/engine/damage.go",
        "\tif err != nil || certain {",
        "\tif err != nil || certain || true {",
        "TestTheManifestSaysTheOutcomeDependsWhereReadersDiffer",
    ),
    (
        "accept is refused beside every damage, where the outcome depends on the reader too",
        "internal/damage/refusals.go",
        "\tif certain, _, err := c.Certain(k); err != nil || !certain {",
        "\tif certain, _, err := c.Certain(k); err != nil || false && !certain {",
        "TestAcceptIsAllowedOnlyWhereTheOutcomeDependsOnTheReader",
    ),
    (
        "a size a format cannot write exactly is refused rather than moved up for a cut",
        "internal/engine/damagedformat.go",
        "\tif err != nil && g.chain.Stretches() {",
        "\tif false && err != nil && g.chain.Stretches() {",
        "TestACutFromASizeTheFormatCannotWriteStartsFromTheNextOneItCan",
    ),
    (
        "a policy case is narrowed by a setting the format does not have",
        "internal/damage/appendjunk.go",
        "var inUTF16 = map[string][]string{\"encoding\":",
        "var inUTF16 = map[string][]string{\"encodings\":",
        "TestEveryPolicyCaseNamesAFormatAndSettingsThatExist",
    ),
    (
        "the junk is drawn from one seed for every file",
        "internal/damage/appendjunk.go",
        "\tr := core.NewRand(j.seed)",
        "\tr := core.NewRand(0)",
        "TestJunkComesAfterTheFileAndOnlyThere",
    ),
    (
        "the description of one damage names the formats where readers differ and drops the reason",
        "internal/cli/damagecmd.go",
        "c.Format+narrowing(c), c.Why)",
        "c.Format+narrowing(c), \"\")",
        "TestTheDamageCommandSaysInWordsWhereTheOutcomeDependsOnTheReader",
    ),
    (
        "a file is written to a path built from the name it is sent under, so it lands outside the directory",
        "internal/engine/parallel.go",
        "\tfinal := filepath.Join(outDir, f.Name)",
        "\tfinal := filepath.Join(outDir, f.Target.SendAs+f.Name)",
        "TestANameAFileIsSentUnderNeverReachesTheDisk",
    ),
    (
        "the manifest entry drops the name a file is sent under",
        "internal/engine/entry.go",
        "\t\tSendAs:        f.Target.SendAs,",
        "\t\tSendAs:        \"\",",
        "TestTheNameAFileIsSentUnderIsTakenExactlyAsWritten",
    ),
    (
        "the send-as flag is taken and never handed to the engine",
        "internal/cli/generate.go",
        "\t\tNotes:         g.notes,",
        "\t\tNotes:         engine.Notes{Expected: g.notes.Expected, ExpectedReason: g.notes.ExpectedReason},",
        "TestTheBytesOfAFileDoNotDependOnTheNameItIsSentUnder",
    ),
    (
        "an empty name to send under is read as no name asked for",
        "internal/recipe/target.go",
        "\tif rt.SendAs.text == \"\" {",
        "\tif false {",
        "TestANameToSendUnderThatCannotBeCarriedIsRefused",
    ),
    (
        "the refusal of a path in a name stops saying where such a name goes",
        "internal/engine/filename.go",
        "\tif setting == SettingName {",
        "\tif false {",
        "TestARefusedPathInANameSaysWhereSuchANameGoes",
    ),
    (
        "a composed recipe leaves out the name a file is sent under",
        "internal/recipe/compose.go",
        "\tadd(KeySendAs, t.SendAs)",
        "\tadd(KeySendAs, \"\")",
        "TestARecipeComposedWithANameToSendUnderReadsBackTheSame",
    ),
    (
        "the instructions print a name to send under raw, with what nobody can see in it",
        "internal/manifest/instructions.go",
        "\tshown := core.ShownExactly(f.SendAs)",
        "\tshown := f.SendAs",
        "TestTheInstructionsSayUnderWhichNameToSendAFile",
    ),
    (
        "a value with a character nobody can see is shown as itself",
        "internal/core/unseen.go",
        "\tplain := s != \"\" && !HoldsUnseen(s) && utf8.ValidString(s) &&",
        "\tplain := s != \"\" && utf8.ValidString(s) &&",
        "TestAValueShownExactlyIsItselfOrQuoted",
    ),
    (
        "a preset file loses the name it is sent under on the way into the recipe",
        "internal/preset/build.go",
        "\t\tSendAs:   f.sendAs,",
        "\t\tSendAs:   \"\",",
        "TestTheUploadSetSendsFourFilesUnderNamesThatLeaveTheDirectory",
    ),
    (
        "every entry of the manifest says failed, the written ones too",
        "internal/manifest/manifest.go",
        "\tFailed bool   `json:\"failed,omitempty\"`",
        "\tFailed bool   `json:\"failed\"`",
        "TestAnEntryOfTheManifestKeepsItsKeysWhereTheyWere",
    ),
    (
        # The record built only to learn it does not fit keeps its place in
        # the batch, its tick and its place in its trace. The size stays exact
        # and every line parses. The checker finds a trace opened a tick late.
        "an otlp record thrown away is not undone, so the clock and the traces skip",
        "internal/format/otlp/records.go",
        "func (r *records) Discard() {\n\tr.st = r.before\n",
        "func (r *records) Discard() {\n",
        "TestAnOTLPFileIsWhatItsSettingsSay",
    ),
    (
        # The bound on a line worked out as if a record were one byte long.
        "the longest otlp line is worked out far too short",
        "internal/format/otlp/records.go",
        "\trecord := r.shortest - int64(len(r.open)+len(r.shut)) + 1",
        "\trecord := r.shortest - r.shortest + 1",
        "TestNoOTLPLineIsLongerThanTheFileReceiverReads",
    ),
    (
        "otlp takes a setting that shapes spans beside signal logs",
        "internal/format/otlp/conditions.go",
        "\tonlySpans = format.When(Signal, Traces).",
        "\tonlySpans = format.When(Signal, Traces, Logs).",
        "TestOTLPRefusesASettingThatHasNothingToShape",
    ),
    (
        # Go's parser takes a fraction of a second the layout does not have.
        "otlp start is not written back and compared, so a fraction of a second passes",
        "internal/format/otlp/settings.go",
        "\tif err != nil || at.Format(startLayout) != raw {",
        "\tif err != nil {",
        "TestOTLPRefusesAStartItCannotWrite",
    ),
    (
        # Repointed 2026-11-18 (#252): the ending is worked out with the walk of a target.
        "the engine names every file by the format's own extension, whatever was chosen",
        "internal/engine/plantarget.go",
        "position: position, ext: desc.ExtensionFor(t.Properties)}",
        "position: position, ext: desc.Extension}",
        "TestEveryFileIsNamedForTheSettingsItWasMadeWith",
    ),
    (
        "otlp in a layout of one request keeps the .jsonl ending",
        "internal/format/otlp/properties.go",
        "\t\t\tExtensions: map[string]string{Indented: \".json\", Minified: \".json\"},\n",
        "",
        "TestEveryEndingASettingGivesIsDeclaredSoItCanBeTrusted",
    ),
    (
        "tfg formats --json stops carrying the endings a setting gives",
        "internal/describe/format.go",
        "Max: p.Max, Extensions: p.Extensions,",
        "Max: p.Max,",
        "TestTheFormatsCommandSaysWhichSettingGivesWhichEnding",
    ),
    (
        "a manifest lying in the output directory no longer holds its number, so a run may write again the names an earlier record lists",
        "internal/engine/numbering.go",
        "for _, h := range held {",
        "for _, h := range held[:0] {",
        "TestANameAnEarlierRecordStillListsIsNotWrittenAgain",
    ),
    # Seven entries guarded refusals written by hand into otlp, log, the
    # archives, xml and pdf. The declaration makes them all now, in one place,
    # so the entries stand on that place (docs/USTAWIENIA-WARUNKOWE-2026-12-01.md).
    (
        "a setting asked for where it changes nothing is accepted in silence",
        "internal/format/requirement.go",
        "\t\tif v == \"\" || v == p.Default || p.Applies(d.Properties, value) {\n",
        "\t\tif v == \"\" || v == p.Default || p.Applies(d.Properties, value) || true {\n",
        "TestALogRefusesASettingThatWouldChangeNothing",
    ),
    (
        # The log format learned it from a screenshot on 2026-08-31: a window
        # sends every field it draws, so a default that arrived was not asked for.
        "a setting a window sends at its default counts as one somebody asked for, so every value but the default is out of reach from a window",
        "internal/format/requirement.go",
        "\t\tif v == \"\" || v == p.Default || p.Applies(d.Properties, value) {\n",
        "\t\tif v == \"\" || p.Applies(d.Properties, value) {\n",
        "TestEveryLogShapeIsReachableWithEverySettingSent",
    ),
    (
        "a requirement of a format stops being kept, so an archive locked with no password is built",
        "internal/format/requirement.go",
        "\tif r.Must.heldBy(v) {\n",
        "\tif r.Must.heldBy(v) || true {\n",
        "TestXMLRefusesAWideEncodingWithoutAMark",
    ),
    (
        # A credential (rule 26 b): the refusal goes to a terminal, CI logs and
        # a screen somebody may be sharing.
        "a password refused for changing nothing is printed in the refusal",
        "internal/format/requirement.go",
        "Hidden: p.Text == TextSecret,",
        "Hidden: false,",
        "TestTheTwoHalvesOfALockHaveToAgree",
    ),
    (
        "api-judge takes every answer that is not an acceptance for a refusal, so 401, 404, 429 and 5xx pass a file expected refused",
        "internal/tool/apitest/judge.go",
        "\tcase reject.has(e.code) && e.outcome == manifest.OutcomeReject:",
        "\tcase !accept.has(e.code) && e.outcome == manifest.OutcomeReject:",
        "TestTheJudgeNeverTakesAnAnswerAboutSomethingElseForOneAboutTheFile",
    ),
    (
        "the curl kit leaves a backslash in a name unescaped, so a name ending in one or holding one before a quote is sent as another",
        "internal/tool/apitest/curl.go",
        "strings.NewReplacer(`\\`, `\\\\`, `\"`, `\\\"`)",
        "strings.NewReplacer(`\"`, `\\\"`)",
        "TestTheCurlKitSendsEveryFileUnderItsNameAndTheJudgeReadsWhatItPrinted",
    ),
    (
        # A folder somebody puts under the temporary name while the kit is
        # written would get the rest of the files. Caught on Linux and macOS:
        # Windows refuses to move the folder away.
        "a file of a folder kit goes to whatever stands under the folder's name",
        "internal/core/writefolder.go",
        "\tfile, err := CreateNewIn(f.in, name, 0o644)\n",
        "\tfile, err := CreateNew(path, 0o644)\n",
        "TestAFolderSwappedWhileItIsFilledIsNeitherWrittenIntoNorPublished",
    ),
    (
        # The tag names a folder that is removed on the Mac, and ssh reads an
        # address starting with a hyphen as an option.
        "the signing script stops checking the tag and the address it puts into commands",
        ".github/scripts/sign_release.py",
        "    check_shapes(args.tag, args.macos_host)\n",
        "",
        "TestTheSigningScriptRefusesATagOrAnAddressACommandWouldMisread",
    ),
    (
        "CI installs semgrep by version alone, so it takes whatever the index serves under it",
        ".github/workflows/ci.yml",
        "          pip install --require-hashes --only-binary :all: -r .github/requirements-semgrep.txt\n",
        "          pip install -r .github/requirements-semgrep.txt\n",
        "TestWhatAWorkflowInstallsIsHeldToWhatWasLookedAt",
    ),
    (
        # A path of an assistant comes from a page or a file somebody else
        # wrote, and a link in an open folder is the way out nobody sees.
        "an assistant reads and writes through a link that leads out of the open folder",
        "internal/mcp/places.go",
        "\tif core.NewBoundary(folder).Escapes(full) {\n",
        "\tif core.NewBoundary(folder).Escapes(folder) {\n",
        "TestAnAssistantStaysInsideTheFoldersThePersonOpened",
    ),
    (
        "an assistant makes files although the person allowed only reading",
        "internal/mcp/session.go",
        "\tcase !c.tool.level.has(set):\n",
        "\tcase !reads.has(set):\n",
        "TestNothingWorksUntilThePersonAllowsIt",
    ),
    (
        # A manifest is a list of files to delete to whoever cleans up with it,
        # so one rewritten after the run would choose what goes.
        "an assistant cleans up with a manifest somebody rewrote after the run",
        "internal/mcp/tidy.go",
        "\tif errors.Is(err, audit.ErrChanged) {\n\t\treturn manifest.Claims{}, errors.New(",
        "\tif errors.Is(err, audit.ErrChanged) {\n\t\treturn claims, nil\n\t}\n\tif false {\n\t\treturn manifest.Claims{}, errors.New(",
        "TestAnAssistantRemovesOnlyWhatItMade",
    ),
    (
        # The folder may hold the manifest of a later run under the same name, and
        # its files are not the ones the person was asked about.
        "the window deletes what another manifest lists",
        "internal/audit/own.go",
        "\tif [sha256.Size]byte(h.Sum(nil)) != f.sum {\n",
        "\tif false {\n",
        "TestDeletingARunTakesNothingButItsOwnFiles",
    ),
]
