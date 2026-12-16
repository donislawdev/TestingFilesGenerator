package guard

// The list of guards proven by a canary or by a break made by hand, apart from
// the guard that reads it (mutationcoverage_test.go), because the list grows
// with every guard and the code that reads it does not - in one file it would
// outgrow the cap on the length of a test file (testshape_test.go).

// provenByProbe are the guards the mutation runner cannot express, broken on
// purpose by hand instead. Each entry says what was broken and what happened.
//
// Three reasons a guard lands here, and they are different:
//
//   - there is no product code underneath it. It reads documents and compares
//     lists, so a substitution in a .go file never reaches it.
//   - the substitution that would break it is not a literal. Entries in
//     entries.py are read with ast.literal_eval, so a break that needs ninety
//     generated lines cannot be written as one.
//   - untouchable rule 26, mutation sparingly, the owner's: a guard's
//     proof by default is a canary inside it, or a break made by hand once
//     while it was written, and a lasting entry is kept for a guard reading
//     the project's own files or guarding a user's data, network, secrets or
//     permissions - at most three to a piece of work. Every entry in that
//     state names its canary or its break, so the proof can be made again.
//
// A separate list rather than a note in the one above, because "unproven" and
// "proven another way" are different states and lumping them together would
// send a later session to re-prove what is already proven.
var provenByProbe = map[string]string{
	// Written on 2026-11-14 with the placeholder typeface and rasteriser
	// (docs/PLACEHOLDER-2026-11-14.md section 13).
	"TestThePlaceholderTypefaceIsInter": "its own canary - a Chinese letter must be reported missing - and red on 2026-11-14 the first " +
		"time it ran, when it asked for kerning the font library never read (the pairs were taken out, not the check loosened).",
	"TestARasterCoversWhatItsOutlineEncloses": "its own canary - the same square a pixel to the right must fail the comparison.",
	"TestAPlaceholderIsTheSamePixelsOnEverySystem": "its own canary - a picture with one digit changed must hash differently - and " +
		"the CI matrix draws it on three systems against one pinned hash.",
	// The settings and smallest, the same day. Each carries its canary, and
	// two were also broken once by hand and restored: an empty colour taken as
	// left out turned the recipe guard red, and the walk to the smallest size
	// stepping two bytes at a time turned the smallest guard red.
	"TestAPlaceholderSettingRefusesWhatItCannotDraw": "its own canary - the accepted half of the table, which a Read refusing every value fails.",
	"TestEachPlaceholderSaysItsOwnNumber": "it reads three different numbers off three planned files and the colour as the manifest spells it, " +
		"so a text that skipped its tokens or a file that took another's number reads wrong.",
	"TestSmallestIsTheSmallestFile": "two canaries of its own - a size a hundred bytes over the smallest, and the far side of the PNG " +
		"band above it, must not pass as the smallest - red on 2026-11-14 when the walk was broken by hand to step two bytes at a " +
		"time, and on 2026-11-16 when the check was cut back to the one byte below.",
	"TestAFlattenedCurveStaysWithinASixteenthOfAPixel": "its own canary - the review's curve with one line fewer than the count " +
		"must stray past a sixteenth of a pixel - and red on 2026-11-16 against a count taken from the larger coordinate, on a curve " +
		"bent along a diagonal.",
	"TestTheLineSaysASmallestPictureIsKnownAfterPreview": "its own canary - the same form at a stated size must say its total, so the " +
		"line is this form's - and red on 2026-11-16 when the summary's smallest branch was switched off by hand: the line said 0 B.",
	"TestSmallestSaysWhyItCannotBeAnswered": "its own canaries - the same picture with a width and height must be planned, and so must " +
		"a damage the smallest file can hold, so each refusal is about smallest rather than about the picture or the damage.",
	"TestAColourAfterAHashInARecipeIsNotLostInSilence": "its own canary - the same colour without the hash must run - and red on " +
		"2026-11-14 when an empty colour was taken as left out by hand.",
	"TestTheSeedSweepMovesEveryNumeralOfTheLabel": "it is the canary of the seed sweep beside it, and that sweep went red on " +
		"2026-11-14 when the label of a placeholder drawing was put back as outlines by hand.",
	// Broken once each on 2026-11-14 while they were written, one change at a
	// time and restored (docs/RUN-FOLDERS-2026-11-14.md section 12). The sixth
	// guard of the piece, TestANameAnEarlierRecordStillListsIsNotWrittenAgain,
	// has an entry of its own: it holds the user's files (rule 26 b).
	"TestARunThatTakesANumberLeavesTheEarlierRunAsItWas": "its own canary - a changed file and a missing one must both be named - " +
		"and broken on 2026-11-14 by saving the record under the plain name: red.",
	"TestTheNumberGoesWhereTheOwnerChose":                            "broken on 2026-11-14 by putting the number before the ending in every name: red, other_0001-2.txt.",
	"TestARunIntoAFreeDirectoryKeepsItsNames":                        "broken on 2026-11-14 by giving an empty directory number 2: red.",
	"TestANumberAnythingHoldsIsPassedOver":                           "broken on 2026-11-14 by no longer asking about the files of the plan: red, the run was refused on the held name.",
	"TestTheInstructionsFollowTheNumberedManifest":                   "broken on 2026-11-14 by numbering the manifest alone when the record is saved: red, the instructions kept the plain name.",
	"TestANameTheNumberMakesTooLongIsRefusedBeforeAnythingIsWritten": "broken on 2026-11-14 by dropping the refusal of the numbered name: red, the run went ahead.",
	"TestTheCommandLineNumbersOnlyWhenTold": "its own control - the same second run without the flag must be refused - and broken on 2026-11-14 " +
		"by leaving --number-if-taken unwired: red, the run with it ended 5.",
	"TestTheSwitchBesideTheFolderDecidesWhatASecondRunDoesOnEveryScreen": "its own control - the same run with the switch off must be refused - " +
		"and broken on 2026-11-14 by the batch screen not passing the switch to the run: red, no manifest-2.json.",
	"TestTheSwitchTravelsAndIsRememberedWithTheFolder": "broken on 2026-11-14 three times: not carried to the next screen, not written down " +
		"at the close, not given back at the start. Red each time.",
	"TestARunNoteOpensWithACapitalUnlessItOpensWithAName": "broken on 2026-11-14 both ways: text.Line never giving a capital, and always " +
		"giving one - red, files_0001.txt became Files_0001.txt (docs/REVIEW-246-2026-11-14.md).",
	// Broken once each on 2026-11-14 while they were written, one change at a
	// time and restored (docs/DRAG-DROP-2026-11-14.md section 13).
	"TestEveryControlOfAFieldIsOffWhileARunOwnsTheScreen": "its own canary - a live button must be reported live - and red on 2026-11-14 " +
		"before Fields.Freeze walked every control of a field: Choose... stood live beside the frozen output directory.",
	"TestADropGoesWhereItsRulesSay": "its own canaries - three planted decisions (always the first box, busy ignored, the position " +
		"asked when one box takes the kind) must each fail a row.",
	"TestAFolderDroppedOnAWorkScreenBecomesItsOutputDirectory": "broken on 2026-11-14 three times: the drop sent to the first screen " +
		"whatever was on show, the path kept with the toolkit's forward slashes, and SetText left out. Red each time.",
	"TestADroppedPathComesBackOutOfTheToolkitAsItWent": "its own canary - the escaped address must not come back as the path.",
	"TestADropOnTheToolsTabFollowsWhatTheChosenToolTakes": "broken on 2026-11-14 five times: the first screen whatever was on show, " +
		"forward slashes kept, SetText left out, a file put into a folder box, and a refusal with no sentence. Red each time.",
	"TestADropTheBoxCannotTakeSaysWhyAndChangesNothing": "broken on 2026-11-14 twice: a file put into a folder box, and a refusal " +
		"with no sentence. Red both times.",
	"TestADropWhileWorkOwnsTheScreenChangesNothing": "its own positive control - the same drop on an idle screen must say something - " +
		"and broken on 2026-11-14 by handing the decision false for busy: red.",
	"TestADropMadeDuringWorkStaysOutWhenTheDiskAnswersAfterIt": "its own positive control - the same drop on an idle screen must land - " +
		"and broken on 2026-11-14 by taking out the busy check before the disk is asked: red (docs/REVIEW-245-2026-11-14.md).",
	"TestAPathTypedWhileTheDiskIsAskedIsNotWrittenOver": "its own positive control - with nothing typed the drop must land - " +
		"and broken on 2026-11-14 by no longer asking whether a path box was typed into: red (docs/REVIEW-245-2026-11-14.md).",
	// Broken once each on 2026-11-12 while they were written, one change at a
	// time and restored (docs/DAMAGE-SETTINGS-LABEL-2026-11-12.md). The first
	// also carries a canary of its own check.
	"TestEveryDamageSettingItsDeclarationForbidsIsRefusedWithoutARecipe": "its own canary - a plan that went through and a refusal about the first entry of the chain, both rejected by its check - and broken on 2026-11-12 " +
		"by taking damage.Chain.Check out of engine.prepareDamage: red, every value went through.",
	"TestADamageSettingOutsideItsRangeIsRefusedUnderItsBox": "broken on 2026-11-12 by taking damage.Chain.Check out of engine.prepareDamage: red, the window wrote the file and the box said nothing.",
	"TestADamagedFileStatesItsSizeOnDiskAndItsDamage": "its own canary - the label it was written against, naming the size before the damage and no damage, rejected by its check - and broken on 2026-11-12 " +
		"twice: Request.LabelSized ignoring OnDisk, and leaving the damage out. Red both times. A second canary for the label of a drawing, " +
		"and broken on 2026-11-16 by leaving the damage out of Request.PictureLabel: red, the SVG did not carry it.",
	// The label of a picture without its size (docs/SIZE-FIXES-2026-11-16.md section 3.1).
	"TestAPictureIsTheSameWhateverSizeItIsAskedFor": "three canaries of its own - the same picture behind different padding, two pictures a byte apart, " +
		"and two drawings whose labels differ - and red on 2026-11-16 in all fifteen of its cases on the code before the change, " +
		"where the label drawn into a picture stated the size.",
	"TestEveryFixUnderASizeRefusalLeadsToARunThatIsAccepted": "a canary of its own - the button as it was, the first file's minimum, " +
		"has to be refused for a batch of three pictures - a reach check that some case is refused and some offers smallest, and " +
		"broken by hand on 2026-11-16 three times: the batch walk off (every picture with its size set, pdf and a film red), only " +
		"the number left at the first file's (batches of gif, jpg, png and mp4, and pdf, targz and wav red), and smallest never " +
		"offered (every picture with its width and height set red).",
	"TestSmallestWithTheLabelIsThePictureAlone": "a canary of its own - a hundred bytes over the smallest png has to fail - a " +
		"reach check that some format drew its label, and broken by hand on 2026-11-16 by giving the picture label its size " +
		"again: red, avif, gif, jpg and jxl among the first lines (O350).",
	"TestBothButtonsUnderABatchOfSmallPicturesAreAcceptedInTheWindow": "broken by hand on 2026-11-16 by leaving the number at the " +
		"first file's minimum: red, the preview refused 1573 B for three PNGs needing 1574 B. Broken again on 2026-11-17 by " +
		"leaving the switch where it was when smallest is typed into the box: red, the switch read One size.",
	"TestSmallestIsOfferedForExactlyTheFormatsTheEngineTakesItFor": "a canary of its own - a window offering smallest for every " +
		"format has to disagree with the engine - a reach check that the engine both took and refused smallest, and broken by " +
		"hand on 2026-11-17 by offering smallest for every format: red on both screens.",
	"TestAPlanIsTheSameHoweverManyFilesArePlannedAtOnce": "a canary of its own - two plans of different seeds have to be " +
		"told apart - a reach check that the pictures were planned beside each other and that each refusal case is refused, " +
		"and broken by hand on 2026-11-18 three ways: answers put in the wrong place, the walk reading past a refusal and " +
		"nothing ever planned beside anything: red each time.",
	"TestThePicturesPlannedAtOnceHoldNoMoreThanTheMemorySettingLeaves": "a reach check of its own - with room to spare the " +
		"pictures have to be seen planned beside each other - and broken by hand on 2026-11-18 by dropping the memory bound " +
		"and by not planning the first file of a target alone: red both times.",
	"TestANewBatchIsTheOneOpen": "a reach check of its own - the screen has to open with one open batch and the " +
		"first batch has to be shut before it is opened again - and broken by hand on 2026-11-18 by taking out what " +
		"foldAbove sets: red, every batch left open.",
	"TestAPartRunsTheTestsItIsHandedAndNoOther": "three children of its own, one of them a refusal, each with a deadline - " +
		"and broken by hand on 2026-11-18 by a TestMain that ignores the file: red after 90 s, the child ran the whole package " +
		"from its first test. Broken by hand again that day by a TestMain that reads a relative path from the package's " +
		"directory, as every part of the first run of the parts did: red, mine.txt cannot be read.",
	"TestAVerdictPassesOnlyWhenEveryPartRanAndPassed": "a table of runs, the first of which has to pass, so the refusals " +
		"are not the script refusing everything.",
	"TestTheSiteWaitsForEveryJobOfCIButTheOnesOnMacOS": "a table of runs, the first two of which have to pass. Broken " +
		"by hand on 2026-11-24 by reading every job as one on macOS: red on both.",
	"TestTheLogOfAPartIsAFileGitIgnores": "a canary of its own - a name no rule ignores has to be found not ignored - " +
		"and it asks that it reached the log of the test, race and coverage jobs. Broken by hand on 2026-11-18 by taking " +
		"/part.log out of .gitignore: red in all three jobs.",
	"TestAJobOnMacOSUsesOnlyWhatItsBashHas": "a table of canaries of its own - each construct in a job on macOS, in a " +
		"script it names and in a local action it uses has to be found, the same on Linux and a comment have not to be - " +
		"and it asks that it reached the test job of ci.yml and the script that job hands its part to.",
	"TestAVerdictOfPartsRunsWhateverThePartsDid": "a canary of its own - the test job's verdict read with if: success() " +
		"has to be found wrong.",
	"TestEveryValueASettingTakesIsMarked": "a canary of its own - a choice with a default, none of them marked, has " +
		"to give three faults - and it asks that it read 150 settings or more. Broken by hand on 2026-11-18 by a default " +
		"left bare in Allowed: red.",
	"TestTheHelpOfAFlagKeepsTheMarksOfItsValues": "a canary of its own - a usage printed by flag.PrintDefaults has to " +
		"be found to lose its marks. Broken by hand on 2026-11-18 by generate printing its flags with PrintDefaults: red.",
	"TestTheSmallestPictureIsEncodedOnceWhileItIsPlanned": "a canary of its own - a walk whose generator drops what the " +
		"walk kept has to be caught in jpg and png. Broken by hand on 2026-11-18 by a walk that makes no Measured: red in " +
		"all six formats that encode while planning.",
	"TestAWalkThatRemembersWritesTheBytesOfOneThatMeasuresAgain": "it asks that it reached ten picture formats and three " +
		"placeholders. Broken by hand on 2026-11-18 by a Measure that hands back what it kept for another key: red in the " +
		"walk without a size of jpg, png, gif and ico.",
	"TestWindowsHoldsTheTitleBarDarkOnceAsked": "a canary of its own - a window nobody asked about has to read as " +
		"not dark before the asked one may read as dark - and a window of none has to be refused. What it cannot see, the " +
		"look of the bar, was measured on Windows Server 2025 on 2026-11-18: 243 before, 32 after.",
	"TestTheSampleFilesPageOffersAFileOfEveryFormat": "a canary of its own - a planted set missing a format and two " +
		"sections, with an undamaged corrupt file, has to give every gap. Broken by hand on 2026-11-23 by taking the webp " +
		"target out of web/samples/samples.yaml, and by taking the checksum-check line out of pages.yml: red both times.",
	"TestTheToolVersionCheckReadsNpmInstallAsACommand": "a canary of its own - an npm install that names no version " +
		"has to fail the check. Broken by hand on 2026-11-24 by reading npm install as any text holding the words again: " +
		"red on the message in npm.yml that stopped the weekly runs of 2026-11-16 and 2026-11-23.",
	"TestOneFailingToolVersionCheckLeavesTheOthersRunning": "its canary is the planted failure of the first check. " +
		"Broken by hand on 2026-11-24 by ending the run at the first failure again: red, the pins after it unprinted.",
	"TestTheSiteIsDeployedInAJobAfterTheUploadWithMoreThanOneTry": "two canaries of its own, the old layout and a retry " +
		"reading the conclusion. Broken by hand on 2026-11-24 by main's pages.yml and by that retry: red both times.",
	"TestTheCommandReferenceIsReadFromTheHelp": "a canary help of every shape it reads, and one it cannot. Broken by hand " +
		"on 2026-11-24 by reading flags only after three spaces: red.",
	"TestTheReferenceDescribesEveryKeyFieldAndRecipe": "a canary of an item without a sentence and a sentence without an " +
		"item. Broken by hand on 2026-11-24 by taking files[].send_as out of the English reference: red.",
	"TestEveryRecipeOfTheGalleryIsValidAndWritesToItsOwnFolder": "a canary recipe writing into another folder. Broken " +
		"by hand on 2026-11-24 by pointing ci-smoke.yaml at ./out: red.",
	"TestEveryLanguageLeadsToTheEnglishDocumentation": "the canary of the comparison it shares, and English pages must " +
		"exist. Broken by hand on 2026-11-24 by taking one guide out of the Polish language file: red.",
	"TestEveryHeldBackAdvisoryHasAnEndDateAndAReason": "a canary of its own - an entry without a date and one without " +
		"a reason have to give two problems. Broken by hand on 2026-11-24 by taking one ignoreUntil out of the real file: red.",
	"TestAReleaseCandidateIsSentNowhereButGitHub": "a canary of its own - a which step that sends whatever it is " +
		"given has to fail the same cases. Broken by hand on 2026-11-23 by the npm.yml, pypi.yml and docker.yml of " +
		"main before the change: red six times, each of the three sending a published release candidate and taking " +
		"one by hand.",
	"TestTheTitleBarIsAskedForAgainAfterEveryChangeOfSettings": "a canary of its own - an ask made straight from the " +
		"listener, before the toolkit's answer, has to leave the bar light. Broken by hand on 2026-11-18 by " +
		"KeepTitleBarDark without fyne.Do: red. On a real window that day a build without KeepTitleBarDark left the bar " +
		"light after the desktop went to dark apps and back, attribute 0 and caption 243, where the build with it kept 1 and 32.",
	"TestACaseWritingThroughALinkSkipsOnlyWhereTheHostRefusesAFreeName": "a table of its own, asked of " +
		"requireNewNamesThroughLinkWith rather than of the predicate, as TestACaseBuiltOnALinkSkipsOnlyOffCI is. Broken by " +
		"hand on 2026-11-18 by every refusal counted as the host's and by the host's refusal skipped on CI: red both times. " +
		"A probe that left its name behind turned TestADirectoryReachedThroughALinkStillWorks red.",
	"TestAMeasurementIsKeptForAnEqualKeyOnly": "a table whose first row has to be measured, so the rows after it are not " +
		"a Measure that never measures. Broken by hand on 2026-11-18 with the key comparison taken out: red.",
	"TestEveryMeasurementIsAFunctionOfItsKeyAlone": "a table of canaries of its own - a closure, a variable and a method " +
		"value have to be found, a function of the package not - and it asks that it reached jpg and avif. Broken by hand " +
		"on 2026-11-18 by a closure in jpg's chooseSize: red.",
	"TestAGridAsksEveryPartOfAFieldForItsSizeOnce": "a canary of its own - a sentence behind a layout that asks it twice " +
		"has to be found - every counted thing asked exactly once, so a field the grid never reached is red too, and run on " +
		"2026-11-18 against the grid before the change: red, a field asked 5 times and a field in a group 15.",
	"TestAValueToTypeIsTheSameInEveryLanguage": "a canary of its own - a translation that changed `all` into `wszystko` " +
		"has to disagree - a reach check of how many marked texts the catalogues and the site carry, and broken by hand on " +
		"2026-11-18 by changing one value in the Polish registry and by making no value ever a value: red both times.",
	"TestEveryValueToTypeIsShownAsAValue": "a canary of its own - Prose of a marked text, drawing the backticks, has to be " +
		"told apart - a reach check of the declared descriptions that name a value, and broken by hand on 2026-11-18 three " +
		"ways: the explanation box drawing Prose, a value without the type of code, the published preset page without " +
		"<code>: red each time.",
	"TestSmallestCannotBeChosenUntilTheWidthAndHeightAreSet": "a canary of its own - a switch holding Smallest for every picture " +
		"has to disagree with the engine, which takes it for svg at its defaults - a reach check that the engine both took and " +
		"refused it, and broken by hand on 2026-11-18 six ways: never held, a press choosing a held option, the keys stepping " +
		"onto it, no reason under the pointer, the batch screen not following what is typed, the declared sides ignored - red " +
		"each time (the press only after each way of reaching it was asked on its own: End stepped back off it).",
	"TestAPlaceholderSettingIsOnTheScreenExactlyWhileItApplies": "the bad background is refused while it is shown, so the " +
		"preview is known to reach the box, and broken by hand on 2026-11-17 four ways - every row always shown, a hidden value " +
		"sent, the menu not wired to show the rows again, the heading never hidden: red each time.",
	"TestASettingThatChangesNothingIsRefusedRatherThanIgnored": "a canary of its own - the same question asked of the " +
		"generator alone, which leaves the refusal to the declaration since 2026-12-01, has to be found silent - the same request " +
		"without the setting taken first, and broken by hand on 2026-11-17 by letting text through on the test pattern: red, " +
		"png, jpg and svg.",
	"TestEveryRuleBetweenSettingsIsDeclared": "a canary of its own - an xml whose generator refuses a byte order mark " +
		"beside utf-8, which nothing declares, has to be found - and a floor of 5000 requests asked.",
	// Written on 2026-12-02 for a review of #275, each run once on the code
	// before its fix.
	"TestARequirementStaysUnderItsBoxWhileAnyRuleAsksIt": "red on 2026-12-02 before the fix, on its first step: " +
		"mixed page sizes on one page left the box of pages quiet, the rule on orientation taking back what the one " +
		"on page_size had said.",
	"TestAFoldedBlockSaysOnlyWhatStillApplies": "red on 2026-12-02 before the fix: with the signal turned to metrics " +
		"the folded pitfalls still said \"ID encoding base64\".",
	"TestJoiningTheConditionThatAlwaysHoldsKeepsWhatItMeans": "red on 2026-12-02 before the fix in all four joins: " +
		"And with the empty condition on either side applied beside the test pattern, and Or did not.",
	// Written on 2026-12-02 with the line naming hidden settings
	// (docs/USTAWIENIA-WARUNKOWE-2026-12-01.md section 10).
	"TestTheChangeALineNamesBringsTheSettingBack": "a canary of its own - a line saying the depth of otlp appears " +
		"when the signal is logs has to be caught - and a floor of 500 hidden settings asked about.",
	"TestEveryHiddenSettingIsNamedOnTheScreen": "broken by hand on 2026-12-02 by leaving every line empty: red in 202 " +
		"places, each a hidden setting no line named.",
	"TestAFileTooSmallForItsPicturesIsRefusedBeforeAnyIsMade": "broken by hand on 2026-12-02 three times: without the " +
		"check in rtf the plan ran into the deadline, a floor twice too high was accepted at the floor in all three " +
		"formats, and the floor applied to every count lost the exact refusal at 16 pictures.",
	"TestASecondRunIntoOneFolderIsSaidWholeUnderTheButtons": "broken by hand on 2026-12-02 with two lines kept " +
		"instead of three: red, 51 px of words in 34 px of room.",
	"TestADamagedFileTooSmallForItsPicturesIsRefusedAtTheirFloor": "broken by hand on 2026-12-02 by walking from " +
		"the floor again: red in rtf, eml and html, each with the exact refusal after 3.5 s of pictures.",
	"TestChooseIsOffUntilThePickerAnswers": "broken by hand on 2026-12-02 by leaving the button on: red, two " +
		"pickers asked for and the button live.",
	"TestAPickerDoesNotOpenInAFolderTooLargeToListAtOnce": "broken by hand on 2026-12-02 by opening in the " +
		"nearest folder whatever it holds: red on the crowded folder and on the path under it.",
	"TestNothingChangesTheListOfBatchesWhileARunOwnsTheScreen": "a canary of its own for the check of live " +
		"controls, and broken by hand on 2026-12-02 by leaving Undo out of the freeze: red on Undo. And on " +
		"2026-12-07 by leaving Open recipe out of it: red on Open recipe.",
	"TestARemovedBatchComesBackWithUndo": "broken by hand on 2026-12-02 twice: Undo putting the batch back at the " +
		"end went red on the order, and the line left out of the screen went red on the missing sentence.",
	// Open recipe, 2026-12-07 (docs/OPEN-RECIPE-2026-12-07.md). Each broken
	// once by a script that changed one line, ran the guard and put it back.
	"TestARecipeTakenApartComposesTheSameRun": "its own canary - every recipe that breaks its files, composed " +
		"without the damage, must read as another run - and red on 2026-12-07 on the five gallery recipes with " +
		"damage before Decompose read it.",
	"TestEveryReadyMadeRecipeOpensOnTheScreenAsTheRecipeItIs": "its own canary - a count changed on the screen " +
		"must compare as another recipe - and broken on 2026-12-07 seven ways: the folder not taken from the " +
		"recipe's, the group, the send-as name, the damage settings or the files inside not put in, the label " +
		"switch left on and the size way not chosen. Red on each.",
	"TestARecipeThatIsNotOpenedLeavesTheScreenAsItWas": "broken on 2026-12-07 by swapping the form in whatever " +
		"could not be shown, red on two damages, and by a ceiling a hundred times higher, red on too many batches.",
	"TestUndoAfterOpeningARecipePutsBackTheFormThatWasThere": "broken on 2026-12-07 by Undo leaving the seed " +
		"as opened, and by an Undo that puts nothing back: red on the copied recipe both times.",
	"TestACopiedBatchIsTheBatchItWasCopiedFrom": "red on 2026-12-07 on the Duplicate it was written against, " +
		"which lost a format setting, the files inside an archive and the damage of a batch.",
	"TestARefusalAboutADamageSettingMarksTheBoxOfThatBatch": "broken on 2026-12-07 by registering the damage " +
		"settings under the address of a batch's own settings: red, nothing marked at the damage setting.",
	"TestOpenRecipeBesideTheTitleMovesNothingAndCoversNothing": "its own canary - two planted bands that overlap " +
		"must meet and two that touch must not - and broken on 2026-12-07 three ways in parts.titleLine: the line " +
		"grown to the button's height, the button at the top of the line, the title given the whole line. Red on each.",
	// From the review of #280, 2026-12-08 (docs/REVIEW-280-2026-12-08.md).
	"TestAFileReadWhileARunWentChangesNothing": "asserts the state it stands in - Open recipe off while the file is held, " +
		"on again once Preview ended, and the same file opened afterwards with nothing in between - and broken once by hand on " +
		"2026-12-08 by dropping the comparison of the runs seen since the file was chosen: red.",
	"TestAnArchiveHoldingNothingStaysAnArchiveHoldingNothing": "its own canary - the recipe with no contains has to come back " +
		"with none - and broken once by hand on 2026-12-08 two ways, Compose writing only a list with entries and Decompose " +
		"dropping an empty one: red on each.",
	"TestThePickerStartsInTheFolderNearestToTheBox": "a canary of its own - the box handed on as it is, without " +
		"the walk up, has to miss. The button handing the box over was broken by hand on 2026-12-02: the two " +
		"window guards that press Choose went red on all three screens.",
	"TestAskingForDirectoryEntriesInAFlatArchiveNamesBothSettings": "broken by hand on 2026-12-01 by taking the condition " +
		"off directory_entries (format.AtLeast on depth) in the archive declaration: red, the pair was accepted.",
	"TestARegistryRefusesAConditionItCannotKeep": "a canary of its own - a condition on a choice declared before it has to be " +
		"taken - beside one declaration for each way a condition cannot be kept.",
	"TestEveryNameWrittenByHandBelongsToADeclaredValue": "a canary of its own - a name for a value nothing declares has to be " +
		"found - and a floor on how many names there are.",
	"TestNoListShowsAValueSpelledAsARecipeKey": "a canary of its own - a list showing record-per-line as it is has to be found " +
		"- and each standard token let through has to still be a declared value.",
	"TestTheEnglishWindowShowsAListValueByItsName": "broken by hand on 2026-11-17 twice, ChoiceName saying the value and the " +
		"folded summary saying the value: red both times. It reads the window, so a stale registry/en.json cannot hide either.",
	"TestTheEnglishWindowRewordsOnlyNamesAndLabels": "a canary of its own - a planted sentence has to come out reworded, " +
		"names and labels in and no quotes - a floor on the refusals and the names they carry, and broken by hand on " +
		"2026-11-17 six ways (names, labels, a sentence inside, quotes, a wrapper at the foot, a join): red every time.",
	"TestTheWindowSaysNoWordOfTheRecipe": "a canary of its own - a sentence made of the recipe's words has to be found " +
		"to carry each kind, and a layout that dropped a value has to be told from one that keeps them - floors on the " +
		"keys, the values and the refusals a window was asked about, and broken by hand on 2026-11-17 seven ways (no " +
		"phrases, a sentence inside not laid out, a place of the recipe not reworded, the sentence itself not laid out, " +
		"a phrase dropping a value, Polish saying a key, a listed sentence shown): red every time.",
	"TestEveryScrollingAreaMovesAsFarAsTheSystemSays": "a canary of its own - the toolkit's bare scroll turned " +
		"one notch has to be told apart from the system's distance - every screen asserted to have something below " +
		"its fold, and broken by hand on 2026-11-17 three ways (the wheel left at the toolkit's step, a screen on " +
		"the toolkit's own area, a whole view at a time ignored): red every time.",
	"TestTheWheelStepIsTheToolkitsStep": "a canary of its own - a declared step of 31 has to be read as 31 - and " +
		"broken by hand on 2026-11-17 by taking the toolkit's step for 20: red.",
	"TestTheWheelLinesAreWhatWindowsIsSetTo": "a canary of its own - reg.exe's line for a setting of 7 has to read " +
		"as 7 - and broken by hand on 2026-11-17 by reading the system's answer one too high: red.",
	"TestEveryPictureOfTheSizesSetIsTheSizeItIsNamed": "a canary of its own - a picture named for another size has " +
		"to be caught and one named for its own size let through - a floor on the pictures read back, and broken by " +
		"hand on 2026-11-17 two ways (width and height swapped, a size with two uses made two files): red both times.",
	"TestThePictureSizesSetSaysWhatTheFormatCannotDraw": "broken by hand on 2026-11-17 two ways (the placeholder let " +
		"through for a format without one, the sizes left out not said): red both times, the first by naming the " +
		"wrong setting to change.",
	"TestThePresetScreenBuildsThePictureSizesTheCommandLineBuilds": "asserts the count of pictures it compared, and " +
		"broken by hand on 2026-11-17 by the preset screen not sending its menu: red, the pictures differ.",
	"TestARefusalWithNoBoxNamesItsSettingsByTheirLabels": "broken by hand on 2026-11-17 by giving the foot of the form " +
		"no name to put in: red in English (the two keys) and in Polish (the empty place) alike.",
	"TestTheWindowSaysASwitchAsOnOrOff": "a canary of its own - the line it was written against, Guides true, has to be " +
		"found - a floor on how many switches are asked, and broken by hand on 2026-11-17 three ways (the folded line, " +
		"the explanation saying true or false, the explanation naming the wrong start): red every time.",
	"TestTheSizeSwitchAndTheSizeBoxNeverSayDifferentThings": "a refusal at the size box asked before the acceptance, so the " +
		"preview is known to be able to refuse, and broken by hand on 2026-11-17 four ways - typing smallest leaving the switch, " +
		"choosing Smallest writing nothing, leaving Smallest putting nothing back, a switch losing its choice saying nothing: red " +
		"each time.",
	"TestATruncatedTextSaysHowMuchWasCut": "broken on 2026-11-12 twice: Request.LabelSized ignoring OnDisk, and leaving the damage out. Red both times.",
	"TestALongDamageLabelLeavesEveryFormatWhole": "broken on 2026-11-12 by letting damage.Chain.Label return the whole chain past LabelLimit: red, " +
		"its own reach check says forty damages no longer fit the limit (docs/REVIEW-234-2026-11-12.md).",
	"TestEveryAvifRungStillFitsInsideItsDeclaredCeilings": "its own reach check - no damaged label drawn is a failure - and broken on 2026-11-12 twice, with " +
		"the heaviest seeds: the first ceiling of 640x480 set back to 16389 (red, 17314 B) and the second to 18722 (red, 20024 B). " +
		"Without those seeds both stayed green (docs/REVIEW-234-2026-11-12.md).",
	"TestEveryFormatsMapIsTheOneItsStructureReadsBack": "its own canaries - the first boundary moved by a byte must not pass, a mark for bytes already written must be " +
		"reported, a sweep with no padding or with no padding on both sides of a content is a failure - and broken on 2026-11-12 by marking the png " +
		"padding a byte late: red, and by marking the picture of a png laid out for a cut a byte late: red at 8 KiB and at 64 KiB.",
	"TestACutFileSaysWhereTheCutFellAndWhatIsLeft": "its own canary - a cut named in the wrong role, and content claimed gone that is there, must not pass - " +
		"and broken on 2026-11-12 by reporting every cut in the content: red for the picture and the icon.",
	"TestATarGzLaidOutForACutComesToEverySizeAndReads": "its own canary - a stream built by hand, one and then two empty blocks of " +
		"fixed codes, must inflate to its bytes and read as those runs - its reach check, every frame of the marker met - and red on " +
		"2026-11-13 for a frame a byte short (the plan refuses at 65541 B) and for an empty block's BTYPE bit one place off " +
		"(compress/flate refuses at 65537 B), where the first passed the share and the map guards.",
	"TestAJPEGXLKeepsNothingBehindItsCodestream": "its own canary - the same file with an empty box behind its " +
		"codestream must be refused - and red on 2026-11-13 with the padding of a file nothing cuts put back behind the " +
		"codestream (all 8 sizes).",
	"TestAnAVIFOrAJPEGXLLaidOutForACutComesToEverySizeAndReads": "its own canary - an item location a byte off must be " +
		"refused - its reach check, every layout of the split met, and red on 2026-11-13 with the item locations not moved " +
		"(50 cuts), with the widening's four bytes left out of the move (5 GiB: 4831825054 where the media data starts at " +
		"4831825058), with a side of padding allowed below a box (4000 B came to 4007 B) and with a free box rather than a " +
		"skip box in front of a JPEG XL's codestream (81 cuts).",
	"TestAnMP4OrAWebMLaidOutForACutComesToEverySizeAndPlays": "its own canary - a chunk place a byte off must be refused " +
		"- its reach check, every layout of the split met, and red on 2026-11-13 with stco not counting the free boxes in " +
		"front of the media data (sample 1 not the bytes of the film nothing cuts), with the Cues not moved by the Void in " +
		"front of the clusters (a cue giving 226 where no cluster starts), with a side of a WebM's padding allowed below a " +
		"Void (16000 B came to 16008 B), with an MP4 that never widens to co64 (5 GiB: no co64 in the head) and with the " +
		"widening's growth left out of the head the share is counted from (40 B more in front than the share).",
	"TestABMPATIFFOrAWebPLaidOutForACutComesToEverySizeAndKeepsItsPixels": "its own canaries - a TIFF's StripOffsets and " +
		"a BMP's bfOffBits a byte off must be refused - its reach check, every layout of the split met, and red on " +
		"2026-11-14 with a WebP that never splits (nothing in front where the share wants 1 B), a TIFF that never splits " +
		"(the directory at 12, not behind the header), a WebP front not rounded to an even chunk (16000 B came to 16001 B), " +
		"a TIFF StripOffsets that leaves out the directory's values (the pixels given at 158, written at 180) and a BMP " +
		"whose padding behind the pixels is not written (59 B came to 58 B).",
	"TestAPDFLaidOutForACutComesToEverySizeAndItsOffsetsLand": "its own canaries - a table that sends one object a byte off " +
		"must be refused, and the layout of a document nothing cuts must fail a cut at its half - its reach check, every " +
		"layout of the split met, red on 2026-11-13 with nothing in front of a document under 400 B of padding (398 sizes, " +
		"where the guard before the review passed), and red without the candidate of a " +
		"byte more in front (that layout never met), with the length of startxref taken before the padding moved it (10212 B " +
		"came to 10213 B) and without the stop at ten digits (20 GiB, objects ending at 19327353153).",
	"TestATarGzCutNearItsSmallestComesToEverySize": "its reach check - the frame met, and without a label the size after its floor " +
		"that keeps the layout of an archive nothing cuts, which with a label is due never - and red on 2026-11-13 without the " +
		"case of one byte over the floor (an internal defect at 9757 B) and with that case taken for a label too (label true).",
	"TestACutAtTheSmallestSizeSaysHowLongTheContentWas": "its own canaries - a cut that does not state the content's length, and one stating a " +
		"byte less than the map runs, must not pass - its reach check - the ZIP packages at their smallest have no padding in front and are cut " +
		"in the content - and red on 2026-11-13 before the Office packages marked their parts with a length without a padding part in front: " +
		"docx at 610 B, xlsx at 863 B, pptx at 2405 B.",
	"TestACutTakesTheShareOfTheContentItIsAskedFor": "its own canaries - a cut that kept all its content must not pass for one that took half, and txt listed as " +
		"not cutting at the share must be reported - and broken on 2026-11-12 by never telling png where its cut falls: red in all six of its files.",
	"TestAGuardThatDrawsAfterALongPauseStillDraws": "its own canary - the box drawn after test.NewApp alone has to come out blank, or the pause " +
		"does not reach the state - and broken on 2026-11-12 by making readFyneClock do nothing: red, the box drawn after newTestApp was blank too.",
	"TestEveryGuardTakesItsApplicationWithTheClockRead": "its own canary - a source with test.NewApp and test.NewTempApp has to give both calls - and " +
		"a reach check on the number of guard files it read.",
	"TestTheRecordOfACutRunIsNeverLongerThanItsForecast": "its own reach check - a run with no cut in the padding is a failure - and broken on 2026-11-12 " +
		"by leaving the cut out of the forecast: red, a record of 9638 B told 8130 B.",
	"TestADamageLabelIsBoundedAndSaysHowManyItLeftOut": "its own canary - no chain up to 200 damages shortened is a failure - and broken on 2026-11-12 by letting damage.Chain.Label return the whole chain: red.",
	"TestADamagedMailCarriesItsLabelWholeInEveryTextEncoding": "broken on 2026-11-12 twice: eml writing the label raw in quoted-printable (red, the one damage label read back as bytesd), " +
		"and eml leaving a long label on one line (red, a line of 92 characters).",
	"TestEveryCharacterOfADamagedLabelCanBeDrawn": "its own canary - a character the font never had must not count as drawn - and broken on 2026-11-12 by taking = out of the picture font: red.",
	// What breaks it lives in a module, not in a file of this repository, so
	// no mutation of this tree reaches it - the dependency it was written
	// against is the break.
	"TestAnAVIFLargerThanOneAV1TileSurvivesItsReferenceTool": "broken on 2026-11-11 by gav1d v0.2.5, go.mod as it stood before v0.2.6: both pictures went red saying tile_start_and_end_present_flag is set in an OBU_FRAME, " +
		"the tile_info of several tiles read over the data of one. With v0.2.6 both read back as 2 tiles, gav1d's decoder read them whole and Pillow accepted them (docs/GAV1D-026-2026-11-11.md).",
	// Their canaries run inside them on every machine with python, which is
	// the proof the owner asked for first on 2026-11-11: a check that cannot
	// fail turns them red where they stand, with no entry to rewrite when the
	// code moves.
	"TestTheOTLPCheckRefusesMetricsThatDoNotAddUp": "its own canaries: six files of metrics broken one way each - a temporality, the empty negative buckets, a bucket, a date, a counter that falls, exemplars nobody asked for - " +
		"each refused with the reason that names it, beside two healthy files that pass. On 2026-11-11 one canary was refused for another reason and the guard went red, which is how it found that a count one more never reaches the check of the buckets.",
	"TestTheExponentialBucketsEndWhereTheirBoundsSay": "its own canary: the table with one entry a microsecond high and then a microsecond low, each refused at that entry alone, before the table itself is asked.",
	"TestEveryOTLPPitfallMeetsItsReferenceTool": "its own canary: a file of ids in capitals handed to the oracle as ids in base64, which the Collector reads whole where it was told to expect nothing back, and the oracle has to refuse it. " +
		"On 2026-11-11 the guard passed with the Collector 0.165.0 on Windows over 34 files, every pitfall in every kind of telemetry, in 124 s.",
	// Runs only in the CI job that has the Collector, so a mutation job without
	// one would meet a skip. What the guard adds to the structural check is the
	// oracle itself, and the oracle was handed three files it has to refuse.
	"TestEveryOTLPSettingSurvivesItsReferenceTool": "broken on 2026-11-11 by its input, through the same script in Docker with the Collector 0.165.0 (tools/probes/otlp/oracle-in-docker.py): a span with no status member, an enum written as its name and a line of 2 MiB. " +
		"The oracle said the first two came back different at the byte where the Collector writes its own spelling, and that 0 of 1 batches came back for the third. Three healthy files passed beside them.",
	// Reached only where the filesystem folds case and still keeps STRASSE.txt
	// apart from a sharp s spelling - NTFS does, the Linux the mutation job runs
	// on keeps every case apart and APFS joins the pair, so no CI mutation of
	// the branch can redden it.
	"TestARefusalNamesTheFileThatIsReallyInTheWay": "broken by hand on Windows on 2026-10-27: os.SameFile(here, there) in listing.holds (preflight.go) turned into os.SameFile(there, there), so the first spelling of a fold is named. " +
		"The guard went red saying the refusal named STRASSE.txt, and the file was put back and checked with md5sum -c.",
	// Three guards each held by two layers, so no single substitution can redden
	// them and each mutation of one layer scored a HOLE in the CI run of
	// 2026-10-15. Broken that day in a worker tree, one layer at a time and then
	// both: green, green, red, for all three.
	"TestAShortcutCannotStartASecondRunDuringTheFirst": "broken on 2026-10-15 in two places at once: the check on the button in pressIfLive (runactions.go) and the refusal of onGenerate while the state is occupied (run.go, since 2026-09-21). " +
		"With either one taken away alone the guard stayed green, because the other refused the second run. With both gone it went red saying the screen reports a run that wrote nothing, which is the second one.",
	"TestAFieldWiredBeforeTheScreenListensReportsOnce": "broken on 2026-10-15 in two places at once: WhenTypedIn walking the fields it already has, and chainOnce chaining again rather than pointing the one handler it put in (both in parts/fields.go). " +
		"With either alone the guard stayed green - a second wiring is pointed rather than chained, and without the walk nothing wires twice. With both it went red: typing into one box told the screen 2 times.",
	"TestEveryPresetRendersARecipeThatParsesBack": "broken on 2026-10-15 in two places at once: the whitelist in checkDistance (preset/sizeboundaries.go) and the refusal in recipe.Compose of a character a recipe cannot hold (refuseUnwritable). " +
		"With either alone the guard stayed green, 154 values tried. With both it went red: size-boundaries accepted spread=\"1\\rB\" and produced source the parser refuses. " +
		"The whitelist's other job, a space reaching a file name, is the mutation on TestEveryPresetEndingHasTheCodeItShould.",
	"TestARefusalShowsANameNobodyCanReadAsAnEscape": "broken on 2026-10-15 in three places at once: the escape of the two names in the refusal of a case collision (engine/names.go), the escape of the path in the refusal of a taken name (engine/errors.go), and the escape of the whole message on its way out of the command line (describeError in cli/errors.go). " +
		"With any one of them gone the guard stayed green, because the line is escaped either way. With all three it went red: the refusal of two names that collide printed U+200B raw. " +
		"The two escapes in the sentences are the mutations on TestTheWindowsWordsForARefusalShowANameNobodyCanReadAsAnEscape, where the window has no funnel to cover them.",
	"TestAFolderThatCannotBeListedIsRefusedWholeAndVerifyStillStopsAtIt": "broken on 2026-09-30 in a Linux container (golang:1.27-alpine, the repository read only, an ordinary user), through the command line rather than through this test, which cannot build there without the window's libraries. " +
		"With internal/audit/walk.go as it is, verify of a run with a folder nobody may list ended with 5 naming it. With the three lines that hand verify the first unreadable folder removed - the overlay put the mutated file in place - the same verify ended with 0 and said the directory matches. " +
		"A probe rather than a mutation entry because this guard skips on Windows, where the runner runs, and would score NOT CAUGHT about a healthy guard.",
	"TestAWalkStoppedHalfWayHandsBackNothingItFound": "broken on 2026-10-05 in the same kind of container (golang:1.27-alpine, the repository read only, user 1000), through a program that does what this guard does - the folder a locked, b/y after it, a whole walk to count its looks, then a walk cancelled at the last look. " +
		"With internal/audit/walk.go as it is, the cancelled walk handed back nothing it had found. With the three lines that turn a stopped walk into an empty Found replaced by \"return found, err\" - the overlay put the mutated file in place - it handed back the folder it could not list, which is what this guard reads as red. " +
		"A probe rather than a mutation entry for the reason the guard above is one.",
	"TestThePackageSourcesAreTrackedByGit": "broken by hand on 2026-09-25 and put back: git rm --cached on packaging/chocolatey/tools/chocolateyuninstall.window.ps1.in made it red, naming that file, and git add made it green again. " +
		"A probe rather than a mutation entry because what it reads is git's index, not the text of a file - no substitution in any file untracks one.",
	"TestAManifestCarryingACredentialIsWrittenForItsOwner": "broken by hand on 2026-09-06 and put back, because the mutation is expressible and the OBSERVATION is not - Windows has no permission bits, Go maps only the owner write bit onto its read only attribute, and this machine is the one the mutation runner runs on. Changed internal/manifest mode() from 0o600 to 0o666, cross compiled the guard binary for linux/amd64 and ran it in a debian container against the real repository: red, naming the case - \"a manifest with a password came out 0644 and should be 0600\" - while the two cases that must stay 0644 stayed green. A probe rather than a mutation entry because a runner on Windows would score this NOT CAUGHT about a healthy guard, which is the worst answer of the three. The half of this pair that runs everywhere is TestTheRecordAndTheRegistryAgreeOnWhatIsACredential, and that one has a mutation.",
	"TestTheEncoderSurvivesTheSizeThatCrashedItsAssembly":  "proved by tools/probes/avifasm on 2026-08-29, which is the sweep that found the fault in the first place. Run with the assembly, a 640x256 picture killed the process inside cflAcMain8AVX2 at av1/cfl_amd64.s:281 with an access violation - in two runs out of three, so it turns on what the heap looks like rather than on the input alone. One size out of 240 crashed. Run with the tag this project ships, 240 out of 240 encoded and the bytes were identical either way. A probe rather than a mutation entry because what would have to be broken is a BUILD FLAG, not a line of code: the substitution that removes the tag lives in .github/build-tags, and a run without it does not fail this guard, it takes the whole test binary down with it. That is loud, and it is the honest shape for a guard against memory read outside its buffer, but it is not something the runner can score.",
	"TestTheIconMacOSReadsCarriesEverySizeItIsAskedFor": "broken by hand on 2026-08-28, three ways, and put back byte for byte - the file is untracked in git, so the restore was checked by hash rather than by a clean diff. " +
		"Cutting the icp4 chunk out made it red naming that entry and the 16 px it holds, which is the failure that matters most: the file still opens, still shows an icon, and is missing the size a screen without Retina asks for. " +
		"Resizing the 1024 px picture to 900 made it red as well, which is what an upscale from the wrong master would look like. " +
		"Lying in the length field of the header made it red a third time, and that is the one a viewer would forgive and a reader that trusts the header would not. " +
		"A probe rather than a mutation entry because what it reads is a committed BINARY asset, not code: no substitution in a .go or .py file changes those bytes, " +
		"and the script that writes them - tools/appicon.py - is not run in CI at all, so mutating it would leave this guard green while proving nothing. " +
		"Apple's own iconutil was asked the same question on a real Mac on the day this went in and handed back all ten entries at these pixel sizes, " +
		"which is the half of the answer that cannot be asked again on a machine without macOS.",

	"TestEveryScriptAWorkflowRunsDirectlyIsExecutable": "broken by hand on 2026-08-28, in both directions, and put back byte for byte. " +
		"git update-index --chmod=-x on .github/scripts/make_app_bundle.sh made it red, naming the file, the mode it found and the command that fixes it. " +
		"Putting the bit back made it green again. " +
		"A probe rather than a mutation entry because what it reads is not text: the thing that can be wrong is a FILE MODE recorded in the git index, " +
		"and entries in entries.py substitute one string for another inside a file, which never touches a mode. " +
		"Worth having at all because this failure is invisible on the machine it is written on - Windows has no such bit and git bash ignores it, " +
		"so the script looks fine, passes every guard that reads it as text, and the FIRST release build stops on it with exit 126. " +
		"That is not hypothetical: make_app_bundle.sh went in as 100644 and this guard is what found it.",

	"TestEveryFakeHostComesFromTheConstructorThatJoinsIt": "broken by hand on 2026-08-27, in both directions it can fail, and put back byte for byte. " +
		"Turning one newFakeHost(t) in tabstrip_test.go back into the literal made it red, naming the file and the line. " +
		"The other direction matters more and was checked first: written as a plain constant, the search string in this guard is itself a hand built host, " +
		"and the guard reported ITSELF on its first run - so it is assembled from two pieces, which keeps its own file under the same rule as the rest. " +
		"It also refuses to pass when the literal appears nowhere at all, because a search that finds nothing reads exactly like a search that finds nothing wrong. " +
		"A probe rather than a mutation entry because there is no product code underneath: it reads the test files of this package, " +
		"so a substitution in a shipped .go file never reaches it.",

	"TestTheSummaryFitsItsCeilingAndHoldsNoState": "broken by hand on 2026-09-21 in all five directions it can fail - a dated STAN NA block in CLAUDE.md, a promised heading gone, " +
		"2 KB past the ceiling, STATE.md with a second \"Gdzie jestesmy\", STATE.md past its ceiling - red each time, green with the files put back byte for byte (cmp). " +
		"A probe rather than a mutation entry because there is no product code underneath: it reads CLAUDE.md and docs/STATE.md, neither of which is in the repository.",

	"TestEveryGuardCitedInTheSummaryIsJustifiedInRegression": "broken by hand on 2026-08-26, in all three directions it can fail, and put back byte for byte through the checked restore in tools/mutate/runner.py. " +
		"Taking keyboard_test.go off notYetJustified made it red, because CLAUDE.md cites that guard and REGRESSION.md still says nothing about it. " +
		"Adding verify_test.go to the list made it red the other way, which is the direction that matters most: a list nobody prunes is where this drift would hide next. " +
		"Naming a guard that does not exist made it red as well. Green again after each, and the run before them all was green, so none of the three was red for a reason that was already there. " +
		"A probe rather than a mutation entry because there is no product code underneath: it reads docs/REGRESSION.md (both halves of it since 2026-09-21), which is not in the repository, " +
		"so a substitution in a .go file never reaches it.",

	"TestARunIsStoppableFromTheMomentItStarts": "checked 2026-08-23 and again 2026-11-04 with tools/probes/run-stop-order.py, which reproduces the original defect faithfully: it moves the assignment of the handle " +
		"(r.stop then, r.work since the work got a type of its own) to after the goroutine that writes the files, builds, and runs the guard. Reported CAUGHT both times, and the file was restored. " +
		"A probe rather than a mutation entry because the defect is a MOVE of a statement past the goroutine, not a substitution of one piece of text for another, " +
		"and the entries in entries.py have to be literals. Deleting the handle would compile since 2026-11-04 and would only prove that it is assigned, not where.",

	"TestTheTaskbarIconIsTheSameDrawingAsTheWindowIcon": "checked 2026-08-13 with tools/probes/exe-icon.ps1, run on both binaries. " +
		"It reported 7 of 7 icon images inside tfg-gui.exe and 0 of 7 inside tfg.exe, which is the right answer for a command line with no window. " +
		"The defect it was written for was reported from a real taskbar the same day: app.SetIcon was in place and working, the window wore our chickpea, " +
		"and the taskbar wore the placeholder Windows draws for a binary with no icon resource - because that one is compiled into the exe and had never been. " +
		"Every guard was green because every guard was asking the toolkit. " +
		"A probe rather than a mutation because what this guard reads is three committed binary artefacts, and there is no product code beneath it " +
		"for a substitution in a .go file to break. The staleness it really watches for - a redraw that regenerates the PNG and forgets the ICO - " +
		"was confirmed by hand: emptying the ICO makes it red, and so does leaving an older .syso in place.",

	"TestReplacingAFileKeepsTheModeItHad": "checked 2026-08-12 with tools/probes/atomic-replace, run on Windows and on Linux through WSL2. " +
		"The version this replaced wrote the temporary copy with 0644 and renamed it over the original, and a rename moves the file it renames - " +
		"so a recipe somebody had made private at 0600 came back at 0644, readable by everyone on the machine. Measured on Linux, on the code that was shipping. " +
		"It cannot be a mutation entry because the guard SKIPS on Windows, which is where the mutation runner lives: Windows has no permission bits, " +
		"so the question cannot be put there at all and a substitution would be reported NOT CAUGHT for a guard that is working. " +
		"The probe is the honest instrument here, because it is the one that can be run where the answer exists.",

	"TestNoNumberATestPrintsIsCopiedIntoTheProse": "checked 2026-08-05 by planting a document in docs/ carrying one bad number per rule - " +
		"a D1 parity pair, an identifier count, a link count, a mutation breakdown in three spellings, a guard count and a coverage figure. " +
		"All eight were named, and deleting the file put the run back to green. " +
		"A probe rather than a mutation because what this guard reads is prose, not product code, so there is nothing beneath it for a substitution to break - " +
		"and breaking the guard itself would be mutating the judge. " +
		"The first probe also earned its keep: six planted numbers, only three caught, because the patterns wanted Polish diacritics " +
		"and these documents carry passages typed without them. The patterns now accept both.",

	"TestNothingIsQuietlyCreepingTowardsTheCeiling": "checked 2026-08-05 by hand. A function of seventy lines of code was dropped into internal/core, the count went from eleven to twelve against a cap of eleven, and the guard went red naming it. Removing the file put it back to green. It cannot be a mutation entry because the break is sixty extra lines rather than one substitution, and a mutation aimed at a function that happens to sit just under the threshold today would go stale at the first refactor that moves it.",

	"TestEveryTextFormatIsValidUTF8": "checked 2026-08-02 with tools/probes/probe-utf8-filler.py, which swaps in a vocabulary of Polish words and sweeps 304 sizes. " +
		"Before core.AppendFiller cut on a character boundary: 304 files, every one the right size, 86 of them carrying invalid UTF-8. After: 0. " +
		"It was a mutation until the fix landed, and the runner then reported it NOT CAUGHT - which is the fix being proven rather than a hole. " +
		"Breaking this guard now needs two changes at once, a non ASCII vocabulary and a byte cut, and that is not one substitution.",

	"TestNoFunctionOrFileHasGrownPastWhatAPersonCanFollow": "checked 2026-08-02 three ways, with tools/probes/probe-shape.py: a function grown past 80 lines of code went red, " +
		"a file grown past 550 went red, and the same function padded with 90 lines of COMMENT stayed green - so the ceiling is on code and not on explaining. " +
		"A probe rather than a mutation because the substitution is ninety lines long and the entries in entries.py have to be literals.",

	"TestEveryIdentifierAReferencePointsAtExists": "checked 2026-08-01 three ways: a reference to a decision that does not exist, " +
		"a number removed from the middle of a range, and the summary table in CLAUDE.md announcing a range the document no longer defines. All three went red.",

	"TestEveryGuardIsEitherProvenByMutationOrListedAsNotProven": "checked 2026-08-01 three ways: a guard added with neither a mutation nor an entry, " +
		"an entry naming a guard that was renamed away, and a guard left on the list after it gained a mutation. All three went red. " +
		"And 2026-10-14 (review of #185): the name read between two quote classes again, with an empty group kept for the second " +
		"capture. Red with the canary's own message. Not a mutation entry, because on the machine with tools/ this guard was " +
		"red that day before anything was broken, ten old findings, so a runner would have called any entry caught.",

	"TestEveryLinkBetweenDocumentsLeadsSomewhere": "checked 2026-08-01 by adding a link to a document that does not exist. It went red.",

	"TestTheObservationsAreNumberedOnceEach": "checked 2026-08-02 two ways: one number used twice, and a number cut out of the middle leaving a hole. " +
		"Both went red. Written the same day the rule it guards was broken - two rows were appended reusing 25 and 26, and nothing noticed.",

	"TestTheWindowBinaryDoesNotImportOpenGLAtLoadTime": "broken by hand on 2026-09-17 and put back byte for byte: the one line of the patched " +
		"Windows lookup in third_party/go-gl-gl/v2.1/gl/procaddr.go turned back into a direct call of wglGetProcAddress. " +
		"Red, naming opengl32.dll among the fifteen libraries the binary imported - resolved through the -lopengl32 the windowing " +
		"library links on the same line, which is the exact way the import would come back in practice. " +
		"A probe rather than a mutation entry because of what the runner would score, not because the substitution cannot be written: " +
		"the guard itself took 3.1 s, and the run took 3 min 56 s, because a change to the binding recompiles the binding, " +
		"the toolkit above it and the guard binary above that. The runner's ceiling is 120 s at one worker and 240 s at six, so every " +
		"entry touching that package would be CAPPED, which is neither caught nor a failure. The companion guard that CAN be scored, " +
		"TestTheOpenGLBindingIsThePinnedModulePlusExactlyThePatch, holds the copy to the published module plus the patch and has entries " +
		"that touch nothing the compiler reads.",
	// The Copy command button, 2026-11-25 (docs, the analysis of that day).
	// Each was broken by hand once and restored, and the ones on real shells
	// carry a canary of their own.
	"TestACommandCopiedFromSingleBatchMakesTheFilesTheWindowMakes": "broken by hand on 2026-11-25 by taking the seed the form " +
		"states as the command line's default, so the line left out --seed 42: red, the files differed.",
	"TestACommandCopiedFromPresetsMakesTheFilesTheWindowMakes": "broken by hand on 2026-11-25 the same way on the Presets " +
		"screen, the line leaving out --seed 7: red.",
	"TestACommandCopiedFromToolsReadsTheFileTheBoxNames": "broken by hand on 2026-11-25 by leaving the file out of the line: " +
		"red, the command refused. The checksum it asks for is worked out in the guard, not by the tool.",
	"TestCopyCommandRefusesWhatGenerateRefusesAndCopiesNothing": "its own canary - the same form with the box put right must " +
		"copy a line, so an empty clipboard is a refusal and not a press that reached nothing.",
	"TestEveryValueReachesTheProgramAsItWasWritten": "its own canary - a line written badly on purpose, a bare -foo.txt in " +
		"PowerShell and a bare $HOME in sh, must not arrive whole, and a line with an extra '' must arrive with the empty " +
		"argument - and broken by hand on 2026-11-25 by no longer doubling the typographic quote U+2019: red in PowerShell 7, " +
		"the quote closed the value and split the line. The empty argument canary was red with a reader that skipped empty lines.",
	"TestACommandCopiedFromSeveralBatchesMakesTheFilesTheWindowMakes": "its own canary - the same script with quoting that " +
		"expands must save something other than the recipe - and broken by hand on 2026-11-25 by leaving the seed out of the " +
		"saved recipe: red in pwsh and powershell, the files differed. Also red with an emptied output folder no longer refused. " +
		"Leaving -Encoding utf8 out stayed GREEN on this machine, whose code page is UTF-8 (65001), so 5.1 writes UTF-8 anyway.",
	"TestTheLineStartsTfgTheWayThisComputerFindsIt": "its own canary in every case that finds tfg - the same machine without " +
		"the file must find nothing.",
	"TestAValueNoLineCanCarryIsRefusedUnderItsSetting": "every row requires a refusal of one kind under one setting, so a " +
		"writer that refused nothing, or refused under another name, fails every row. The rows of a saved text were red on " +
		"2026-11-25 with the check of the line that ends it switched off.",
	// The review of #264, 2026-11-26 (docs/REVIEW-264-2026-11-25.md). Each was
	// broken once through go test -overlay, the tree untouched, and the row
	// for an emptied batch name of the guard above was red the same way with
	// the window no longer asking engine.MissingID.
	"TestTheBarsButtonsNeverStandOverOneAnother": "its own canary - a bar whose offers stand in a row that cannot wrap, in " +
		"a column as wide as the window allows, must be found with buttons over one another - and broken on 2026-11-26 by " +
		"building the work screens' row with ButtonRow again: red.",
	"TestTheFormDoesNotMoveWhenARunStartsAfterOneThatOfferedSomething": "broken on 2026-11-26 by no longer holding the row " +
		"before the offers are taken away: red, the form grew 41 px at the press of Generate. It asserts that the offers " +
		"stood on a line of their own first, or it asks nothing.",
	"TestCopyCommandLeavesTheWindowFreeWhileItLooksForTfg": "broken on 2026-11-26, after the review of #266 moved the " +
		"hold inside the search, by searching on the thread of the press: red, the press had not returned. And by " +
		"starting a search per press: red, three searches for three presses. It asks that the line of the last press " +
		"reaches the clipboard once the search is let go, so a press that copied nothing does not pass.",
	"TestARefusedPressCopiesNothingWhileAnEarlierSearchAnswers": "broken on 2026-11-26 by forgetting the earlier " +
		"press only after the form was taken: red, the earlier search copied its line over the refusal. It asserts " +
		"the refusal first.",
	"TestAnOfferWiderThanTheRunButtonsStaysInsideTheBar": "broken on 2026-11-26 by leaving the widest offer out of " +
		"the row's minimum: red, the offer ended at 423 px in a window 107 px wide.",
	// O375, 2026-12-01. Each broken once through go test -overlay, the tree
	// untouched.
	"TestAPatternNoShellTurnedIntoNamesIsRefusedWithAdvice": "its own canary - the answer PowerShell got before the " +
		"fix, code 5 and the system's error 123, must fail the check - and broken on 2026-12-01 by no longer asking " +
		"the tools: red for all four, code 5. And by no longer asking generate: red, code 5.",
	"TestAPathThatOnlyLooksLikeAPatternIsRead": "broken on 2026-12-01 by looking for the * or ? in the whole path, " +
		"volume included: red on Windows, a long path to nothing was called a pattern. The row with a file that is " +
		"there stayed green under that break, which is why the row to nothing is there.",
	"TestAFolderThatCannotBeSearchedIsSaidAndNotCalledAPattern": "broken on 2026-12-01 by counting any refused " +
		"lookup as nothing there, the first version of #274: a probe calling cli.Run the way this guard does got " +
		"code 2 and the sentence about a pattern on Linux (WSL, uid 1000) and macOS (uid 501), and code 5 with " +
		"permission refused once fixed. It skips on Windows, and loudly when the system lets this user in anyway.",
	// O76, the system's file chooser, 2026-12-14
	// (docs/SYSTEM-CHOOSER-2026-12-14.md section 7). Each break made once by
	// hand and the file restored.
	"TestTheDialogOfWindowsHoldsWhatItWasAskedFor": "its own canary - each row is a pair of questions differing in " +
		"one thing, and a dialog that kept nothing reads the same for both - and broken on 2026-12-14 by setting " +
		"the options through method 11, the folder through 11 (the default folder), the kinds through 5 and reading " +
		"the folder through 14: red each time.",
	"TestAQuestionToThePortalOfTheDesktop": "broken on 2026-12-14 by taking the answer of any request on the bus: " +
		"red in a second. And by leaving out the upper case rule of a kind: red.",
	"TestThePortalIsAskedOnlyOverASocketOfThisComputer": "broken on 2026-12-14 in WSL by keeping every entry of " +
		"the bus address instead of the unix ones alone: red, the client went to the TCP listener first and the " +
		"portal heard no question.",
	"TestCIsWrittenOnlyWhereItWasPutOnPurpose": "its own canary - a planted tree with a file writing C off the list, " +
		"one on it and one under a folder that is not ours, must give exactly the first.",
	"TestThePanelOfMacOSIsNotShownOffTheMainThread": "broken on 2026-12-14 on the Mac by asking without looking " +
		"at the thread: red, the test process ended on a fault inside AppKit within a second.",
	"TestTheMinimumOfAPdfStandsWhateverTheSeedIsWithEveryPartAtOnce": "its own canary - the same plan asked one byte " +
		"less for every odd seed must be seen - and broken on 2026-12-15 by leaving the rows of the table unpadded: " +
		"red from seed 9 on every paper with a table.",
	// Written on 2026-12-15 from the review of the first PDF pull request,
	// each broken once by hand and restored.
	"TestAPdfWhoseAttachedFilesAreTooLargeToCountIsRefused": "broken on 2026-12-15 by counting no attached file " +
		"against the most a document may carry: red, three files of 2^62 B were planned.",
	"TestAPdfSizedFromWhatItCarriesStatesThatSizeInItsLabel": "broken on 2026-12-15 by never laying the document out " +
		"again for its label: red, a document of 9909 B was titled 0 B.",
	"TestTheFewestPagesAPdfRefusalSuggestsAreAccepted": "broken on 2026-12-15 by reading no rule about pages: red, " +
		"a document linking to its next page was told to set pages to 1.",
	"TestAFileInsideThatItsFormatRefusesIsRefusedAsThatFile": "broken on 2026-12-15 by wrapping the refusal of a file " +
		"inside a zip with %w again: red, the run ended with RUNTIME after 64 raises. Its canaries are the engine's fault " +
		"of before and the wrapped refusal of before.",
	"TestTheNotesOfTheFilesInsideAContainerReachItsEntry": "broken on 2026-12-15 by dropping the notes of the " +
		"pictures inside an RTF: red, 0 inside_label_omitted notes. Its canaries are no notes and the file's own code.",
	"TestTheNotesOfTheFilesInsideStayOneACodeAtAnyDepth": "broken on 2026-12-15 by prefixing a note passed up " +
		"from a container inside a container again: red, inside_inside_label_omitted.",
	"TestEveryScannedPdfPageSurvivesItsReferenceTool": "its own canaries - a line of print more than the manifest " +
		"gives, a line one character longer than its print, a stream that is not deflate - and broken on 2026-12-16 " +
		"by flipping a bit of the Adler-32 of every compressed scan: red, zlib: invalid checksum on three pages, " +
		"where poppler drew the pages as before.",
	"TestEveryLockedPdfSurvivesItsReferenceTool": "its own canaries - a locked document with one hex digit of its U " +
		"changed, and a document with no lock, must both be seen - and broken on 2026-12-16 by leaving the strings " +
		"of every object unencrypted: red in all six cases, the title read back as noise.",
	"TestEveryPlaceAFormatDeclaresIsMarkedOnceWhereItsBytesAre": "its own canary - every mark of the first file moved one byte on must be refused by its reader.",
	"TestEveryPlaceADamageAimsAtIsMarkedByAFormat":              "it compares two lists the registries hold, red the day one names a place the other does not.",
	"TestADamageAimedAtAPlaceTrustsOnlyAMarkMadeInTime":         "broken on 2026-12-16 by trusting a place marked after its first byte had gone out: red.",
	"TestADamageAimedAtAPlaceIsRefusedForAFormatWithoutIt":      "its controls, the same damages on a PDF, must all be planned, so refusing every one is red.",
	"TestADamageTheNewFormatCannotTakeStaysChosenAndIsRefused":  "it asserts the damage was chosen on a PDF first, so a screen that never offered it is red.",
	"TestThePdfPresetTakesThePagesThePdfDeclares":               "its own canary - a preset taking a page more than the PDF must be reported.",
	"TestARefusedRecipeKeepsItsPasswordsOutOfTheRefusal":        "its own canaries - a refusal quoting a password, and one with a lone full stop, must be seen.",
}
