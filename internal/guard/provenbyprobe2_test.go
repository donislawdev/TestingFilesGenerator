package guard

// probedPart2 is the second part of provenByProbe, whose header and join are in
// provenbyprobe_test.go. A new entry goes here, at the end, and when this file
// reaches the crowding band of testshape_test.go a third part starts.
var probedPart2 = map[string]string{
	"TestEveryValueReachesTheProgramAsItWasWritten": "its own canary - a line written badly on purpose, a bare -foo.txt in " +
		"PowerShell and a bare $HOME in sh, must not arrive whole, and a line with an extra '' must arrive with the empty " +
		"argument - and broken by hand on 2026-11-25 by no longer doubling the typographic quote U+2019: red in PowerShell 7, " +
		"the quote closed the value and split the line. The empty argument canary was red with a reader that skipped empty lines.",
	"TestTheLineStartsTfgTheWayThisComputerFindsIt": "its own canary in every case that finds tfg - the same machine without " +
		"the file must find nothing.",
	"TestAValueNoLineCanCarryIsRefusedUnderItsSetting": "every row requires a refusal of one kind under one setting, so a " +
		"writer that refused nothing, or refused under another name, fails every row. The rows of a saved text were red on " +
		"2026-11-25 with the check of the line that ends it switched off.",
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
		"where poppler drew the pages as before. Broken again on 2026-12-21 by drawing the print of a blank scan " +
		"page as a page with content: red.",
	"TestEveryLockedPdfSurvivesItsReferenceTool": "its own canaries - a locked document with one hex digit of its U " +
		"changed, and a document with no lock, must both be seen - and broken on 2026-12-16 by leaving the strings " +
		"of every object unencrypted: red in all six cases, the title read back as noise.",
	"TestEveryPlaceAFormatDeclaresIsMarkedOnceWhereItsBytesAre": "its own canary - every mark of the first file moved one byte on must be refused by its reader.",
	"TestEveryPlaceADamageAimsAtIsMarkedByAFormat":              "it compares two lists the registries hold, red the day one names a place the other does not.",
	"TestADamageAimedAtAPlaceTrustsOnlyAMarkMadeInTime":         "broken on 2026-12-16 by trusting a place marked after its first byte had gone out: red.",
	"TestADamageAimedAtAPlaceIsRefusedForAFormatWithoutIt":      "its controls, the same damages on a PDF, must all be planned, so refusing every one is red.",
	"TestThePdfPresetTakesThePagesThePdfDeclares":               "its own canary - a preset taking a page more than the PDF must be reported.",
	"TestARefusedRecipeKeepsItsPasswordsOutOfTheRefusal":        "its own canaries - a refusal quoting a password, and one with a lone full stop, must be seen.",
	// The request kits of api-requests, 2026-12-16.
	"TestEveryKitHoldsEveryNameAsDataAndNoToken": "its own canaries - a kit holding the token, a k6 case with a line break " +
		"in a string, a JMeter path with an unquoted tab and a collection that is not JSON must each be refused.",
	"TestTheJudgeReadsResultsAsWindowsPowerShellWritesThem":   "its own canary - the same UTF-16 without its mark must hold no line the judge reads.",
	"TestAKitIsWrittenWholeOrNotAtAll":                        "its own canary - a file left behind in the folder must be seen.",
	"TestEveryToolThatReadsAnotherIsListedAfterIt":            "its own canaries - a follower listed before its tool, and one following no tool, must each be reported.",
	"TestTheCurlKitSaysWhereToRunItWhenAPathIsPastASCII":      "its own canaries - the count must be read from a line holding it, and none from a line without it.",
	"TestTheJudgeRefusesAManifestWithTwoFilesUnderOneID":      "its own canary - the same two files under ids of their own must be judged.",
	"TestAFileNamedTwiceInTheResultsIsAFailureAndNotJudged":   "its own canary - without the second line the file must fail on its own answer.",
	"TestTheJudgeRefusesResultsWithMoreStrayLinesThanItKeeps": "its own canary - as many stray lines as the ceiling must be judged.",
	"TestAKitWithStatusesOfItsOwnSaysThemForTheJudge":         "its own canary - the note of the judge's line must be there.",
	"TestEveryKitTakesARedirectAsTheAnswer":                   "its own canaries - a collection without the setting, and a Bruno request without settings, must not read as following none.",
	"TestAKitLooksAtThePathItHoldsAndARefusalNamesWhy":        "its own canary - curl, which holds any path, must take the same file.",
	"TestARunLineQuotesWhatAShellWouldRead":                   "its own canary - a plain name must stay as it is.",
	"TestAKitWrittenThroughALinkedFolderFindsItsFiles":        "its own canary - the way between the names must lead nowhere from the folder the link points at.",
	"TestARequestBodyGoesAsItIsUnderItsOwnHeader":             "its own canary - a file sent inside a form must not read as one sent as the body.",
	"TestAJSONBodyRefusesKeysItCannotKeepApart":               "its own controls - three distinct keys, two keys left out, a key of 256 bytes and send-as with a key for it must be taken, beside each refusal.",
	"TestAFormBodyRefusesASendAsItCannotWrite":                "its own canary - advice of a size or more must read as misleading - and its controls, send-as with a file to carry it and filename_style none without send-as.",
	"TestTheBodyChecksRefuseWhatTheSettingsForbid":            "its own controls - the generated body with no file in three styles and one byte in three encodings must pass, so no refusal is the check refusing everything.",
	// The server set, 2026-12-16. Each was broken once through go test
	// -overlay, the tree untouched.
	"TestAFormOfManyFilesIsTheSizeTheServerSetWorksOut": "both directions asserted, the body-limit of the form planned whole builds and a byte under is " +
		"refused - and broken on 2026-12-16 by counting a byte more for each file of a form: red, the set refused the body-limit of the form it holds.",
	"TestEveryFileOfAServerBodyStaysBelowTheFileLimit": "its own canary - a body of four files at the file limit must be found - and broken on 2026-12-16 " +
		"by sharing a body evenly without holding the last file below the file limit: red, a file of 9035 B under a file-limit of 8192 B - " +
		"and by trying no fewer files than the first count, and by letting a negative budget round towards nought: red, each on its own row.",
	"TestEveryFileLimitTheServerSetOffersWorks": "its own canary - the file limit a byte under the range must be refused - and broken on 2026-12-16 " +
		"by dropping the margin above the floor that keeps every larger file limit workable: red, 1025 B built the set under a range offered from 1026 B.",
	"TestTheServerSetNamesEachFileAfterTheLimitItIsBuiltAround": "its own canary - a file named 1mb built around a byte more must be found.",
	"TestAServerSetOfManyFilesIsWorkedOutRatherThanPlanned": "it asserts first that the set holds a form of thousands of pictures - " +
		"and broken on 2026-12-16 by planning both count forms whole after working them out: red, 33 837 416 040 bytes over five " +
		"expansions against a ceiling of 64 MiB, in 881 s.",
	// The server set after the review of #291, 2026-12-16, broken the same way.
	"TestEveryFormatMakesEverySizeAboveItsGap": "it asserts first that formats refuse the size a byte above their floor - " +
		"four did on 2026-12-16 - so the walk past the end of each gap is about a gap.",
	"TestAServerBodyNearAGapInItsFormatBuildsOrIsRefused": "it asserts that each sweep both builds and is refused, so the gap was reached - " +
		"and broken on 2026-12-16 by sharing a body from the floor rather than the end of the gap: red, a GIF body of 801 B did not plan.",
	"TestTheCountRefusalOffersOnlyWhatBuilds": "its own canary - fewer files under the file-limit as it was must be refused - " +
		"and broken on 2026-12-16 by offering fewer files without asking the share: red, max-files 2 was offered and refused.",
	"TestADefaultByAChoiceIsRefusedWhereNothingCouldKeepIt": "its own canary - a declaration that keeps every rule must be taken - " +
		"and eight broken declarations, each of which has to be refused, so a check that refused everything or nothing is red.",
	// The Bruno kit, 2026-12-21, each broken once through go test.
	"TestABrunoKitHoldsEveryTextAsItWasGiven": "its own canaries - an unescaped quote, U+0085 as it is and an escape written twice must each be refused or read as other text - " +
		"and broken on 2026-12-21 by dropping the escape of C1 and of the quote: red both times.",
	"TestNoInstallInstructionNamesAnAddressGoRefuses": "its own canary - the command README gave until 2026-12-21, " +
		"which go refused that day because go.mod holds a replace directive.",
	"TestAPdfSaysWhichOfItsPagesAreBlank": "its own canary - the rule written in the test tells all, even and last apart - " +
		"and broken on 2026-12-21 by taking the odd pages for even, by leaving blank_page_numbers out, by claiming the " +
		"label of a document with every page blank and by drawing the picture on a blank page: red four times.",
	// The review of #300 and the findings of SonarQube Cloud, 2026-12-21.
	"TestEveryRegistryRefusesADefaultByItCannotKeep": "each registry is asked for its own words, so a refusal for something else is red - " +
		"and broken on 2026-12-21 by switching the check off in all four registries: red four times.",
	"TestTheListingsOfPresetsNameADefaultByAChoice": "it asserts that it read settings of both kinds and a value with no limit - " +
		"and broken on 2026-12-21 by leaving default_by out: red for both listings.",
	"TestEveryWholeTreeTestRunStatesItsOwnTimeout": "it asserts that it found the runs it judges - " +
		"and broken on 2026-12-21 by taking -timeout off the guards of a part in ci.yml: red with the name of that step.",
	"TestEveryFieldOfARecipeTargetReachesTheEngine": "its own canary - a converter that drops the damage, as the one of 0.7.0 did, is caught - " +
		"and it asserts that the walk reached a field inside a damage, a group of contents, the notes and a range.",
	"TestARunKeepsItsOwnCopyOfThePresetRecord": "it asserts that the record holds a value given and a value defaulted - " +
		"and broken on 2026-12-22 by handing over the maps of the expansion themselves: red, writing to the record changed the preset.",
	// Copies of functions, 2026-12-22.
	"TestNoFunctionIsWrittenTwice": "it asserts that it read over a thousand functions - " +
		"and red on the tree of 2026-12-21: 72 functions written in 31 groups, the registries of damages and tools among them.",
	"TestACopyIsSeenUnderOtherNamesAndAnotherFunctionIsNot": "it is the canary of the guard above: " +
		"a copy under other names has to be found, and three functions that are not copies have to be left alone.",
	// The server for AI assistants, 2026-12-22.
	"TestEveryPathAnAssistantCanGiveIsTriedAtTheBoundary": "red on 2026-12-22 for six text settings of tools nobody had judged - " +
		"a path field that no attack goes through, or a text setting that may hold a path, fails by its name.",
	"TestAnAssistantIsToldOfEverythingThisBuildCanDo": "its own canary - a format and a key no build has are missing from the same answers - " +
		"and it asserts that it asked about over 300 capabilities.",
	"TestEveryRecipeKeyOfATargetIsAFieldAnAssistantCanFill": "red on 2026-12-22 for targets.fill, which no tool took and nobody had written down.",
	"TestEveryCommandHasItsPlaceOnTheSideOfAnAssistant":     "it reads the commands both ways: one with no tool and no reason fails, and so does a reason for a command that is gone.",
	"TestTheWordsAModelReadsChangeOnlyOnPurpose": "red on 2026-12-22 for three fields that sent a model to a command and to a page, " +
		"and the digest was red again after they were reworded.",
	"TestTheServerSpeaksBothErasOfTheProtocol": "it asserts that a request before the handshake, and one naming a version nobody knows, are refused.",
	"TestABrokenMessageIsAnsweredAndTheServerGoesOn": "it is a table of planted faults: each has to be answered with what is wrong, " +
		"and an ordinary request after each has to be served.",
	"TestACallThatDoesNotFitItsToolSaysWhatFits": "red on 2026-12-22 for two sentences it expected in other words, so it reads what the refusal says.",
	"TestWhatIsHiddenInANameReachesAModelInTheOpen": "it asserts that the hidden characters were planted in the manifest, " +
		"and that they come back as escapes rather than not at all.",
	"TestALongManifestIsReadAPageAtATime": "it asserts that the run does not fit one answer, and counts every file of it across the pages.",
	"TestTheServerGivesBackWhatItTook":    "its own canary - one goroutine left behind for each server is seen.",
	"TestEveryDoubtAboutThePermissionMeansNo": "its own canary - the same file without the fault turns everything on - " +
		"and each fault has to leave a reason behind.",
	"TestTheWallIsNeverAroundEverything":                     "its own canary: an ordinary folder beside the refused ones is taken.",
	"TestThePermissionIsGivenAndTakenBackFromTheCommandLine": "it reads the settings after every command, the refused ones included, so a command that does nothing fails too.",
	"TestTheTextForEveryAssistantAppStartsThisProgram":       "it parses the text the way the app does and compares the program with the one asked for, from a path holding quotes and a control character.",
	"TestTheServerCommandSaysWhatItIsToAPersonWhoTypesIt":    "red without the check of who is on the other end: the server starts and says nothing.",
	// The recipe an assistant hands over, and the AI assistants section of the
	// window, 2026-12-22. Broken with tools/break-once.py, the tree untouched.
	"TestTheRecipeAnAssistantHandsOverMakesTheSameFiles": "broken on 2026-12-22 by leaving a recipe put together from fields " +
		"out of the answer, and by answering it two bytes short: red both times.",
	"TestARecipeIsHandedOverWhileNothingMayBeWritten": "broken on 2026-12-22 by sending a recipe back to the assistant that " +
		"wrote it, and by leaving a long one out without a word: red both times.",
	"TestAFlagThatCannotBeReadIsRefusedInPlainWords":  "its own canary, the flag package asked about the same number has to use the words the test looks for.",
	"TestAFileThatIsNoManifestIsRefusedInPlainWords":  "its own canary, encoding/json asked about the same bytes has to use the words the test looks for.",
	"TestAFlagTypedWithAHiddenCharacterIsShownWithIt": "its own canary, the flag package alone repeats such a flag as it was typed.",
	"TestAnAssistantIsNotKeptWaitingByAPipe": "red on macOS on 2026-12-22 while a pipe given as the folder to compare was " +
		"answered as one that differs. The wait itself was seen in the program before the fix: no answer within 40 s.",
	// What the review of the server found, 2026-12-22. Each broken with tools/break-once.py, the tree untouched.
	"TestALongValueInAPromptIsRefusedAndNeverCut":           "both sides of the limit are asked, and it was red on 2026-12-22 with the limit twice as far.",
	"TestAnAppThatStopsReadingDoesNotHoldTheServer":         "broken on 2026-12-22 by letting an answer wait for room: red, the server never ended.",
	"TestTheRecordOfARunGoesLastAndOnlyAsTheRunWroteIt":     "broken on 2026-12-22 in the three places it is about - changed instructions, instructions in the way, a longer list than agreed: red each time.",
	"TestAFolderClosedIsClosedForWorkInHandAsWell":          "its own canary for what a job came to, and broken on 2026-12-22 by not asking again after the wait: red.",
	"TestARunWhoseRecordFailsSaysWhatIsLeft":                "broken on 2026-12-22 by leaving out the names of the files and the note about the instructions: red both times.",
	"TestAKitDoesNotFollowALinkOutOfTheFolderOfItsManifest": "a link inside the folder is taken beside the one that leads out, and it was red on 2026-12-22 without the question.",
	"TestTwoProgramsChangingThePermissionLoseNothing":       "its own canary - two programs that do not take turns lose a folder.",
	"TestAPermissionLeftHalfChangedCanStillBeChanged":       "broken on 2026-12-22 by never taking over a lock left behind, and by writing a file too long to read: red both times.",
	"TestATagWhereAListStandsNeverReachesTheDecoder": "broken on 2026-12-23 by asking nothing before the decoder, by not looking under an " +
		"anchor and by leaving the aliases out: red each time. A tag in front of a real list is asked beside them and is accepted.",
	"TestTurningTheLabelOffNeverNeedsABiggerFile": "its own canary, a planted format that grows without its label - and red on " +
		"2026-12-22 before the fix, for pptx and xlsx and for nothing else.",
	"TestEveryPresetCanBeMadeWithoutLabels": "red on 2026-12-22 before the fix, for empty-and-minimal and tabular-import.",
	"TestEveryTextFileOfWholeEntriesIsMadeTheWayItWasOrdered": "its own canaries in every format - a file with its last byte " +
		"gone, and a whole file the checker is told was ordered with other line endings.",
	"TestEveryTextFileOfWholeEntriesSurvivesItsReferenceTool": "its own canaries - an .env file with one host changed by " +
		"hand, and the pitfalls each of the other readers has to refuse.",
	"TestTheCodePagesWriteWhatTheirTablesSay": "its own canary, two character sets that differ in six letters and have to be told apart.",
	"TestAFileOfLimitedEntriesIsMadeAtEverySize": "its own canary, a file with its last byte gone. Broken on 2026-12-23 by letting the rest of a file be shorter than an entry, and by " +
		"never giving the identifier the bytes no text can take: red both times.",
	"TestANACHAFileIsMadeAtEverySizeAndNamesTheWholeOnes": "its own canary, a file said to end with one byte more of empty lines than it does. Red on 2026-12-23 " +
		"before the largest file was counted from its payments.",
	"TestAnEncodingSampleTooLargeForAFormatNamesTheMostItTakes": "red on 2026-12-23 before the fix, when the refusal asked for a larger sample.",
	"TestTheBankCheckersAnswerForABrokenFile":                   "its own canary, a setting no checker knows. Red on 2026-12-23 before the checkers were fixed.",
	"TestEveryParquetTableIsMadeTheWayItWasOrdered": "its own canaries - a table with its last byte gone, and a whole one the checker " +
		"is told was ordered with other compression.",
	"TestAParquetTableIsMadeAtEverySize": "its own canary, a table with its last byte gone. Broken on 2026-12-23 by leaving out the bytes no " +
		"text reaches: red.",
	"TestTheParquetCheckerRefusesWhatALooseOneTakes": "its own canaries - the same files as they were made, which the checker takes. " +
		"On 2026-12-24 the first of them passed and the second never ended.",
	"TestReadersTakeAnEntryFileLaidOutForACut": "its own canary, a table with the padding in front taken out.",
	"TestAnEntryFileLaidOutForACutIsWhole": "its own canaries - a file with its last byte gone, and a whole one the checker " +
		"is told was ordered otherwise.",
	"TestTheVulnerabilityScanLeavesOutTheListOfSemgrepAndNothingElse": "its own canary, a workflow whose second scan lost the step and one that " +
		"takes out a second file.",
	"TestAScriptHoldsNoCommandThatIsNotOnTheList": "its own canaries - nineteen scripts with a line that deletes a file, reaches the network, " +
		"starts a program or hides one of these, each refused.",
	"TestEveryDicomFileIsMadeTheWayItWasOrdered": "its own canaries - a file with its last byte gone, and a whole one the checker " +
		"is told was ordered of another modality, both refused.",
	"TestADicomFileIsMadeAtEverySize": "its own canary, a file with its last byte gone. Broken on 2026-12-23 by an attribute two bytes longer for a wide picture: " +
		"204802 B written where 204800 were planned.",
	"TestADicomPictureIsTheSameHoweverItIsWritten": "its own canary - a picture of another seed has to have another digest.",
	"TestEveryDicomFileSurvivesItsReferenceTool": "its own canaries - three pitfalls pydicom or GDCM refuses, by name, " +
		"and one that stops being refused is red.",
	"TestDicomFilesOfOneStudyBelongTogether": "its own canaries - another modality, another study and no study, each of which " +
		"has to have identifiers of its own.",
	"TestAZeroedHeadIsCountedAfterABlankStart": "its own canary - the same damage told of no blank bytes, which changes nothing.",
	"TestAZeroedHeadOfAnyDamagedFileStandsWhereItsReadersLook": "its own canaries - a whole file of every format asked about, whose bytes " +
		"there must not be zeros, and a png and a dicom without its opening, which start with nothing blank.",
	"TestATableOfTooManyRowGroupsNamesTheLargestOne": "its own canaries, the sizes one byte below and above. Broken on 2026-12-23 by one group more than its number can say, and by naming " +
		"one byte too many: red both times.",
	"TestTheAssistantPagesShowWhatTheServerOffers": "broken on 2026-12-22 by renaming a tool in the server and not on the " +
		"page, by a recipe with a key it does not have, and by a row left out of one tool while another has the same: red each time.",
	"TestAPathListComesBackAsItWasWritten":                   "its own canary - paths joined with line breaks alone, which have to come back otherwise.",
	"TestDuplicatesFindsWhatReadingEveryFileFinds":           "its own canaries - the right answer with a group taken out and with one that is not there, both of which have to differ. Red on 2026-12-24 over empty files in a folder there twice, where the search it is held to was wrong.",
	"TestDuplicatesSaysWhatItLeftOut":                        "red on 2026-12-24 when the copies under the size asked for were counted one short of the table.",
	"TestAFileNobodyCouldReadIsNotCalledDifferent":           "red on 2026-12-24 on Linux and macOS, when such a run ended with 0 and said no two files are the same.",
	"TestAPhotoIsReadByTheWordThatCounts":                    "its own canary - the same files with one note, and without any.",
	"TestDuplicatesConcludesOnlyWhatItLookedAt":              "its own canary - three folders whose sentences have to differ.",
	"TestAFileOnlyInTheCloudIsNotRead":                       "its own canary - the same file without the mark, which is a copy.",
	"TestAJPGThisProgramWritesOpensElsewhereAsThePhotoItWas": "its own canary - another scene, which has to be further away than any copy may be.",
	"TestAPhotoIsTurnedTheWayItWasTaken":                     "its own canary - the photo as it lies, which only one of the eight ways may look like.",
	"TestAPhotoCutShortIsNeverTakenForAWhole":                "its own canary - the same files whole, each of which has to be read.",
	"TestPhotosComeOutUnderTheLimitAndTheirOriginalsStay":    "its own canary - a new file said to be a byte larger than it is, over a limit of a byte.",
	"TestAPhotoSomebodyHoldsIsNotCalledDamaged":              "its own canary - the same photos once nobody holds them, all of which are read",
	"TestPhotosAreNeverWrittenOverAndABadOneStopsNobody":     "its own canary - four bad photos among good ones, all of which have to be named and none made.",
	"TestTheSizeARefusalOffersIsOneThePhotoFits":             "red on 2026-12-24, when 343 B were offered for an AVIF that came out as 351. Broken by hand that day by keeping a file whatever its size: red.",
	"TestAStoppedPhotoRunLeavesWholeFilesOnly":               "its own canary - the run stopped before it began, which may make nothing.",
	"TestAPhotoComesOutInTheColoursAScreenShows":             "its own canaries - the notes that change nothing, one of them over a note that would.",
	"TestAProfileKeptBesideAPhotoNamesNobody":                "its own canary - the photo itself, which holds every word its copy may not.",
	"TestAPhotoLargerThanItSaysIsRefused":                    "its own canary - the file as it was, which is read.",
	"TestAnAVIFWithAFilmIsKnownByItsWholeList":               "its own canary - the same list without the word for a film.",
	"TestADamagedPhotoIsNotReadWholeToLearnItsSize":          "its own canary - a megabyte has to be read first, or the file was refused at its first bytes.",
	"TestEveryPixelOfAPictureCountsInItsPalette":             "its own canary - each picture beside itself, which is no way apart.",
	"TestNoTwoPhotosGetOneNewName":                           "its own canary - names that meet nothing, which have to stay as they were.",
	"TestAPhotoWhoseCopyCannotBeWrittenStopsNoOtherPlace":    "its own canary - the closed folder on its own, which has to end as a refusal.",
	"TestAFolderGivenTwiceIsWorkedOnOnce":                    "its own canary - two folders beside each other, which stay two.",
	"TestACopyWithAnotherNameElsewhereFreesNothing":          "its own canary - the same two files before the second name, which free the size of one.",
	"TestASizeUnderTheLeastASettingTakesIsRefused":           "its own canary - a setting that takes any size, asked for the same one.",
	"TestAMarkedValueOfAListIsInAList":                       "its own canary - a description marking mixde beside a list of mixed, which has to be named.",
	"TestTheReadmeNamesEveryLanguageOfTheWindow":             "its own canaries - a language more in the build and a language fewer, both of which have to be found.",

	"TestEveryPictureFormatStopsSoonAfterItsFileCannotBeWritten": "its own canary - each format asked over a whole file - " +
		"and red on 2026-12-25 with webp as it was: 73 more questions after the failure.",

	"TestThePackageTextsAreTrueAndFitTheFeeds": "its own canary - a package with an old count, a text over every limit and tags the feeds refuse, each of which has to be named.",

	"TestTheGuardsAreBuiltWithACoverageGoTakes": "red on 2026-12-25 with the script as it was: -race beside -covermode=set, which Go refuses to build.",

	"TestEveryProgramWePublishIsBuiltWithTheSameArithmetic": "its own canary - a build line without the flags and one with them typed by hand, each of which has to be named.",

	"TestTheCompilerFlagsStopFusedArithmetic": "its own canary - the same function built for arm64 without the flags has to hold a fused instruction.",

	"TestTheReadmeAndTheHomePageListTheSameFeatures": "its own canaries - the published list with one feature gone, one moved and one reworded, each of which has to be called different.",

	"TestLoadingTheProgramBuildsNoFiles": "its own canary - a package that allocates 2.2 MB before main has to break both ceilings.",

	"TestTheTranslatedReadmesSayWhatTheEnglishOneSays": "its own canaries - the Spanish README with an old example, a flag, a number, a link, a heading or a part put wrong, each of which has to be named.",

	"TestEveryFormatIsMadeFromWhatTheScreenStartsWith": "its own canary - a PDF of 1 B, which has to be refused at its box with a press that puts it right.",

	"TestARefusedSettingIsShownAtItsOwnBox": "its own canary - at least a hundred boxes asked, each with words where a number goes, or the forms were not read.",

	"TestTheListBesideTheFormIsTheListThatIsMade": "its own canary - the same list with one size changed - and red on 2026-12-28 with every file counted to the first format.",

	"TestEveryDamageHasANameOnTheScreen": "its own canary - a damage nobody named, which has to come back as its id.",

	"TestJobsRunOneAtATimeAndInOrder": "its own canary - two at once, which the count of what runs together has to see.",

	"TestOnlyTheNewestQuestionIsAnswered": "its own canary - an answer to a question that was dropped, which has to be named.",

	"TestARunLeavesWhatItsListSays": "its own canaries - a file taken off the disk, which has to be missed, and the manifest of another run, which has to be refused.",

	"TestAStoppedRunLeavesWholeFilesAndSaysWhich": "its own canary - more than none and fewer than all of 400 files, or the run was not stopped on its way. The run is stopped from inside, by the first file it speaks of.",

	"TestARefusedRunMakesNothingAndSaysWhy": "its own canary - the run has to end as refused with a reason, which a run that made files does not.",

	"TestTheRuleOfTheWindowsThreadSeesWhatItForbids": "is a canary itself - a planted touch from beside the thread for each way there is, which has to be found.",

	"TestEveryLicenceInsideALinkedModuleIsNamed": "its own canary - each part taken off the registry in turn, which has to be missed.",

	"TestEveryCopiedPartIsInTheNoticesWithItsLicence": "its own canary - a part that does not exist, which must not be found in the notices.",

	"TestTheBuildTagsFileNamesTheTagsOfTheWindow": "its own canaries - a line without each of the tags, and one where a tag is only a part of another word.",

	"TestNothingLoadsALibraryBeforeTheRuleAboutThemIsSet": "its own canary - a rule that starts after everything else, which has to be objected to.",

	"TestWindowsAcceptsTheRuleAboutItsLibraries": "with a flag Windows does not know in the call, it refused the rule and the guard was red (2026-12-29).",

	"TestTheListBeforeARunNamesTheFilesItWrites": "its own canary - the names of the run before, which must not pass for the names of this one.",

	"TestPlanningSaysHowFarItIs": "its own canaries - a plan that says nothing, one that goes back and one that stops short of the end.",

	"TestTheRunSomebodyLooksAtKeepsItsFiles": "four real runs, of which the one that is looked at has to keep its files and every other has to lose them, so a history that keeps or drops all of them fails.",

	"TestARunStoppedInsideItsFirstFileLeavesNothing": "its own canary - a run that made its files, after which the next one has to take a number. Red on 2026-12-29 with a list of no files saved.",

	"TestAQueueLetsGoOfWhatHasEnded": "its own canary - something still held, which the collector must not take. Red on 2026-12-29 with the ended job left in the array of the queue.",

	"TestAPartPutBackIsStillMade": "asks first that the two parts would share an id. Red on 2026-12-29 with the part put back under the id it had.",

	"TestAnEmptyNumberOfFilesIsOneAndSaysSo": "asks first that ten files are called ten, or an empty box would change nothing.",

	"TestAWholeFileHoldsWhatItsNameSays": "its own canaries - a PDF called .png and a TAR.GZ called .tar, which must not pass for files that hold what their name says.",

	"TestAFirstLetterCanBeAnyLetter": "its own canary - the first byte made large instead of the first letter, which has to fail the table.",

	"TestAFormatIsKnownByEveryEndingItCanHave": "its own canaries - an ending nobody has, which must not pass for a text and must not be found.",

	"TestAnotherFormatLeavesNoEndingBehind": "its own canaries - a name that did not end like the format, which has to stay, and a count that needs a format with a second ending.",

	"TestTypingInOneBoxForgivesOnlyThatBox": "its own canary - the same box with nothing else wrong, after which nothing may be left. Red on 2026-12-29 with the refusal that has no box dropped.",

	"TestTheCopiedCommandSaysTheWholeSet": "its own canary - a set with no folder, which has to be refused. The recipe and the line are read back from the text.",

	"TestACommandThatCannotBeWrittenSaysWhichBox": "its own canary - another error, which has to come out as it is, after every reason had words of its own.",

	"TestTheListBeforeARunSeesEveryNameOfTheRun": "its own canary - the same folder without the file, where the list has no number and ends before that name. Red on 2026-12-29 with the names of the list alone.",

	"TestTheListBeforeARunTakesALinkForAFile": "asks first that the link leads nowhere. Red on 2026-12-29 on Linux, in a folder that cannot be listed, with a question that follows links.",

	"TestInstructionsSomebodyWroteIntoStay": "its own canary - the instructions of another run, which nobody touched and which have to go.",

	"TestOnlyPlainFilesAreSaidToBeAccepted": "its own rows - the same format with and without what makes it doubtful, which have to come out differently.",

	"TestEverySettingThatIsOffIsJudged": "its own canary - a setting nobody judged, which has to be reported.",

	"TestANumberInANameIsNoEnding": "its own rows - names with an ending of their own beside names with a number after a dot, and only the first are left alone.",

	"TestTheFirstWrongBoxIsTheFirstOnTheScreen": "asks first that the alphabet puts its boxes in another order, which is what this was once ordered by.",

	"TestTheSmallestSizeIsOneOfTheWays": "its own canary - the same word where a format has no smallest size, which has to be refused.",

	"TestDeletingSaysHowFarItIs": "its own canaries - silence, and a bar that goes back.",

	"TestEveryThemeCanBeRead": "its own canary - grey on a little darker grey, which has to be refused.",

	"TestEveryKindOfFieldHasAControl": "its own canary - a kind that does not exist, which has no control.",

	"TestTheCatalogueShowsEveryPart": "its own canary - a part that does not exist, which is not shown, and at least 25 parts have to be found.",

	"TestTheCatalogueOpensInEveryTheme": "its own canary - a tree with one part in it twice, which the library refuses.",

	"TestOnlyThePackagesThatDrawKnowTheDrawingLibrary": "its own canaries - a screen that draws by itself, and a map, a page and a picture by address in the kit.",

	"TestEverySettingFitsTheWindow": "its own canary - a row of twelve buttons in a window of 400, beside a row of two that fits.",

	"TestTheKeyboardAloneMakesFiles": "red on 2026-12-29 with a search box that had no name, and asks for at least twelve stops.",

	"TestFilesAreMadeSeenAndDeleted": "red on 2026-12-29 with boxes that lost their names, so that no wrong one was marked and the button to it led nowhere.",

	"TestClosingWhileFilesAreMadeAsksFirst": "both answers are given one after the other, and only the second one closes. The run has to be stopped in the middle.",

	"TestARunThatIsRefusedLeadsToWhy": "asks first that the same set is right on the screen before the folder is taken away.",

	"TestAHeldKeyMakesOneRun": "its own canary - another press after the key was let go of, which has to make the files again.",

	"TestDeletingIsNotCalledCreating": "both questions before closing are looked for, and only the one about deleting may be there.",

	"TestTheToolVersionCheckAsksAboutOurCopies": "its own canary - a release compared with itself, which is not newer.",

	"TestTheOldestMacOSIsTheSameEverywhere": "its own canary - a workflow that names no version, which has to be refused.",

	"TestAWindowWithNoDesktopSaysWhatItNeeds": "its own canary - the command line refusing a command, which says something else.",

	"TestAnyUseOfTheWindowKeepsItWorking": "its own canary - a window with one button that falls over, and what the ways have to have seen between them.",

	"TestTheListOfFilesOutlivesItsSet": "with the list read together with the next set, as it was, the program falls over in it (2026-12-29).",

	"TestTheDetailsOfAFileCanBeReadToTheirEnd": "asks first that the last button is out of sight. Before the details could be rolled there was nothing to roll them by (2026-12-29).",

	"TestADamagedPartIsToldFromAWholeOne": "with the damage left out of the note, both parts read the same after one was damaged (2026-12-29).",

	"TestEveryFileOfASetIsCountedByItsAnswer": "with only the rows of the look counted, 12 files of 500 were to be accepted (2026-12-29).",

	"TestTheNextFilesAreNotTakenForTheOnesThatAreMade": "the same screen is asked for both headings, before and after the files are made, and the names it gives are looked for on the disk.",

	"TestAButtonHeldWhileFilesAreMadeStillWorks": "the bar was made to build its buttons again at every progress, and all 20 000 files were made after Stop",

	"TestDeletingOneRunLeavesTheOtherOnTheScreen": "the screen was made to go back to its first run after every deletion, and nobody was told how it ended",

	"TestTheListIsOfTheFilesThatStayed": "the files were listed as the manifest has them, and the button went on offering to delete one that was gone",

	"TestWorkThatFallsOverIsToldToThePerson": "plants three pieces of work that fall over, and with the net taken away the test run itself ends there",

	"TestWhatIsSaidBeforeThereIsAWindowIsKept": "an early post was dropped as before, and the window heard only the last one",

	"TestTheSBOMNamesTheCopyAModuleWasBuiltFrom": "asks for the same document without the copy and wants its name gone",

	"TestAQuickHandChangesOnePart": "with the buttons bound to a place and not to the part they were drawn for, two quick presses changed two parts (2026-12-29).",

	"TestAFilterStaysOnWhenItIsPressedAgain": "with the mark left to the library, a second press took it off and no filter was on (2026-12-29).",

	"TestAQuestionGivesTheKeyboardBack": "with the question born open, as it was, the keyboard stayed at the button under it (2026-12-29).",

	"TestARunThatEndsUnseenIsTold": "its own canary - a run that is watched, which has to come without a message - and red with every end only read out (2026-12-29).",

	"TestClosingIsAskedAboutOnce": "with the answer forgotten the question came again over a window that was closing (2026-12-29).",

	"TestAFileThatCameBackIsAFileAgain": "with a file marked as gone for good, one was listed where two are on the disk (2026-12-29).",

	"TestAFilterCountsTheRowsItShows": "with the files that could not be made left out of the numbers, a filter said one fewer than it showed (2026-12-29).",

	"TestAManifestThatStayedCanBeDeletedLater": "without the button under the empty list there was nothing left to press (2026-12-29).",

	"TestWhatStayedIsNamedAfterTheLastRunIsGone": "with the sentence of an empty list in its place, nothing said where the page is (2026-12-29).",

	"TestAProgramOfAMacIsShownAndNotStarted": "with every folder opened by its own path the programs among them were red (2026-12-29).",

	"TestANameOfAPartIsNoWordOnAButton": "is a canary itself - short words planted where a name goes and where a person reads them.",

	"TestAHeldButtonStaysUntilItIsLetGo": "with a part built again under a held button it was red (2026-12-29)",

	"TestAPartDoesNotWaitForAFingerForever": "with a part that waits for ten hours in place of ten seconds it was red (2026-12-29)",

	"TestARefusalIsShownInThePartThatCausedIt": "its own canary - the set before anything is spoiled, in which nothing is wrong, and a part before the spoiled one with the same boxes.",

	"TestAFlagAPresetReadsStandsInWithTheValueItDeclares": "its own canary - another value of the flag, which has to make another set.",

	"TestThePagesOfPresetsShowAValueToTypeAsAValue": "its own canary - a value shown as plain words and a backtick left on the page.",

	"TestEveryBoxChangesWhatIsMade": "its own canary - a value put at an address no box has must be seen as lost, and the same set made twice must come out the same.",

	"TestTheFolderOfferedAtStartIsAskedOfThisSystem": "its own canary - the third start, from a folder of nobody's, must offer another folder than the first two.",

	"TestNoVersionIsReleasedWithoutAScreen": "its own canary - a tag with one thing waiting is held back, a branch with the same and a tag with nothing are not - and run on 2026-12-29 with GITHUB_REF_TYPE=tag: red, with the list.",

	"TestAStarMakesAFavoriteAndMovesNothing": "a press beside the star opens the format, so the presses that did not were on the star",

	"TestFavoritesAreThereAfterTheWindowIsClosed": "a window with a file of its own begins with the usual formats",

	"TestAMessageLeavesTheMainButtonFree": "the place where the message stood before covers the button, by the same measure",

	"TestAWindowSaysThatItsFileCannotBeRead": "an account with nothing to read yet hears nothing until its first star",

	"TestAFileThatCannotBeReadIsNeverWrittenOver": "the same presses change a file that is ours",

	"TestTwoWindowsKeepEachOthersFavorites": "the second window is shown not to know what the first one wrote",

	"TestAFavoriteTheDiskRefusedIsSavedLater": "the refusal of the disk is waited for before the file is asked about",

	"TestARunTakesThePlaceOfTheLastOne": "a file of somebody's own in the same folder is shown to stay what it was",

	"TestAFileOpenElsewhereKeepsTheWholeLastRun": "the same run goes through once the file is let go of",

	"TestAReplacementThatWasStoppedCanBeFinished": "the run after it, which nobody stops, leaves nothing of the old files",

	"TestTheRunSavedLastIsTheOneReplaced": "the times are moved so that each of the three runs is the last in turn",

	"TestTheCommandLineReplacesOnlyWhenTold": "the same command with the flag changes every file it leaves alone without it",

	"TestTheSpaceOfTheLastRunCounts": "a run twice as large on the same disk is refused",

	"TestTheLastRunIsReplacedOnlyWhenChosen": "the button says it creates files before the choice and after a change of folder",

	"TestAChangedFileKeepsTheLastRunInTheWindow": "the same steps with no file changed are the test before it, and there the files go",

	"TestTheListKnowsWhatAStoppedReplacementDeleted": "a run that replaced none is asked the same question and answers nothing",

	"TestTheChoiceToReplaceStaysWithItsFolder": "the table holds a choice that stays as well as one that goes",

	"TestAMomentIsOneAPersonCanPlace": "the table holds today and the minute before it, which are said differently",

	"TestTheWindowFitsTheMonitorItIsOn": "a rule that never looks at the monitor is planted in the test and has to be found",

	"TestEveryFormatHasADrawing": "a format with a mistyped symbol and one without any are planted in the test and have to be found",

	"TestHelpIsAboutTheScreenSomebodyIsOn": "each press of F1 has to show one of three topics and none of the other two, so a help that always opens on one topic is caught",

	"TestTheHelpSaysWhatItPromises": "every key of the window is looked for on the screen by its own name and sentence, and a list of nothing stops the test",

	"TestEveryPageTheHelpOpensExists": "a page the site does not have, a file the project does not have and an empty address are planted",

	"TestEveryTopicFitsTheWindow": "the look itself is shown a row that is too wide and two controls in one place",

	"TestSupportIsAskedForOnce": "the same window with one day less is not asked, and the first one has to be",

	"TestSupportIsAskedForAfterATool": "the same window asks once a tool has found all in order",

	"TestNobodyIsAskedWhenTheFileCannotSaySo": "the same window asks once the file is there again",

	"TestSupportWaitsForAnotherQuestion": "the question has to come after the next run that made every file",

	"TestAStoppedRunIsNotCounted": "the run after it has to be counted, and is the only one",

	"TestTwoWindowsAskForSupportOnce": "one of the two windows has to ask",

	"TestSupportIsNotAskedForDuringWork": "the question has to come after the next run that made every file",

	"TestAFileChangedWhileOthersGoKeepsTheRest": "a file is changed in the middle of the deleting, and the ones after it have to be there still",

	"TestAFileUnderATwinNameHoldsNothingBack": "was red on 2026-12-29 with one spelling remembered for each folded name, the last one listed",

	"TestAFolderIsReadAgainOnlyWhenItChanged": "a number no run has is planted in the answer remembered, and has to come back once and be gone three times",

	"TestTheButtonSaysReplaceBeforeTheFolderIsLookedAt": "the same button has to say that it creates files while the folder is empty",

	"TestWhatIsWrittenWhileARunStartsKeepsTheLastRun": "seen red with the last look at the manifest and the instructions left out: the files went first",

	"TestTheWindowSpeaksOfTheRunsItLookedFor": "seen red with a look counted as one of this folder unless both the folder and the manifest name differ",

	"TestSupportIsNotAskedForAfterARefusedRun": "seen red with the question asked whatever the last run came to",

	"TestAFavoriteRefusedWhileTheWindowClosesIsSaved": "seen red with the refused write forgotten when the window closes",

	"TestAChangeWhoseTurnWasTakenIsMadeOnTopOfTheOther": "seen red with the file written although the turn was gone",

	"TestOneBadValueLosesNothingElse": "the sound file has to be read whole first, and each bad value has to be named by itself",

	"TestACountThatCannotBeReadIsNotBegunAnew": "the same file with the count in order has to go on counting",

	"TestForgettingKeepsOnlyTheAnswer": "the file holds everything before, and only the counts after",

	"TestAWindowIsRememberedOnlyWhenAPersonChangedIt": "the answer is worked out a second way from the same sizes, and the ones by hand have both answers",

	"TestTheSettingsFitTheWindow": "the canary of the look: a row too wide for its window and two controls in one place",

	"TestOpeningTheSettingsWritesNothing": "one press of a theme has to write the file",

	"TestWhatIsChosenIsThereNextTime": "red when a look is worn and not kept",

	"TestForgettingClearsWhatTheWindowRemembers": "the file has all of it before, and still after the answer that keeps it",

	"TestAnUnreadableSettingIsNamedAndStays": "red when the card that names it is not drawn again after the choice",

	"TestTheMemoryLimitWorksFromTheNextRun": "the same run is refused with the limit and begins without it",

	"TestPermissionsAreWhatTheFileSays": "every press has to change the file, and a refused folder must not",

	"TestTheSetupOfAnAssistantCanBeCopied": "red when nothing is copied. A tfg of its own stands on PATH, so the copy is always reached",

	"TestClosingWaitsForAPermission": "the window has to close once the file is let go of",

	"TestTheSidebarCollapses": "red when the choice is not kept: the mark stays as wide as it was",

	"TestEveryPresetIsOnTheShelfWithAllItsSettings": "a planted shelf with one preset missing, one that is gone and one without a mark has to be refused three times",

	"TestAPresetOfTheWindowIsTheOneOfTheCommandLine": "red when the run does not carry the preset, and a changed value has to change the files",

	"TestAPresetMakesTheSameFilesOnBothSurfaces": "red when the command leaves the seed out: as many files, and other ones",

	"TestATotalIsExactOnceEveryFileIsPlanned": "red when the total stays the one of the form",

	"TestAPresetIsMadeInTheWindow": "the limit has to be marked before it is right, and to be empty in another preset",

	"TestARefusedPresetLeadsBackToPresets": "the question of the preset has to be gone while the results are shown",

	"TestEveryPresetFitsTheWindow": "the canary of the look: a row too wide for its window and two controls in one place",

	"TestTheFilesOpenAsATable": "red when the key does not open the table",

	"TestARefusedFolderKeepsNoPermissionAlive": "the file still allows reading while it is held, and the refused folder has to be named",

	"TestALostPermissionIsToldAnywhere": "the same press on a sound file has to say nothing and to close the folder",

	"TestADamagedPermissionIsNotCalledUnsaved": "the notice has to be there first, and to go once the permission is given again",

	"TestOneChoiceLeavesTheRestOfTheLook": "the size of the newer program has to go once a size is chosen",

	"TestForgottenIsSaidOnceItIsSo": "a sound file has to be said to be forgotten, and a damaged one never",

	"TestForgettingTakesTheMemoryLimitOff": "the limit has to be in the command before it is forgotten",

	"TestFilesAskedForAreMadeWhateverScreenIsOpen": "a change of the preset has to end the wait, so nothing is made",

	"TestAnExampleIsConfirmedByPressingIt": "the note about examples has to stand there before the press",

	"TestStoppingARunIsNoAnswerAboutAPermission": "red when a yes to stopping the run closes the window over a permission that was not saved",

	"TestAManifestNamesTheRecipeOfItsCommand": "red when the recipe of the preset is named in both cases, and the usual name of the manifest has to save no file",

	"TestASizeIsWrittenInTheUnitItReaches": "red when a size goes to the next unit at 1024 only: 1048525 bytes are 1024.0 KB",

	"TestEveryToolIsOnTheShelfWithAllItsFields": "a setting no form has is asked for as well and has to be missed",

	"TestAToolOfTheWindowAnswersAsTheCommandLineDoes": "two words that are left out of a text have to be named",

	"TestTheTableOfAnAnswerLosesNothing": "the rows are looked for on the disk, and their number is the one of the files that were made",

	"TestARefusalOfAToolStandsAtItsBox": "a refusal about another file may not stand at a box",

	"TestAStoppedToolSaysSo": "the sentence of a finished tool is refused",

	"TestAListOfPathsGrows": "the same path twice has to stay one, and a box for one file has to hold the last",

	"TestAToolIsUsedInTheWindow": "the end of the list may not be on the screen before it is looked for on the clipboard",

	"TestARowOfAnAnswerOpens": "the column beside the table has to be gone once it is closed",

	"TestARefusedToolLeadsToTheBox": "the same box is right after another path",

	"TestAToolWorksBesideTheRest": "a stopped tool may have no answer, and the same one that ends has to have one",

	"TestEveryToolFitsTheWindow": "the canary of the look: a row too wide for its window and two controls in one place",

	"TestTheUsualJobsTakeFewPresses": "a job with one press more has to be counted with it",

	"TestAToolSaysWhereItsNewFilesAre": "a new file in another folder has to be noticed",

	"TestAStoppedToolSaysWhereItsFilesAre": "the folder that is named has to hold a new file",

	"TestACopiedPathLeadsThere": "the screen has to spell the space out that the clipboard keeps",

	"TestAGroupOfRowsHasAnEdge": "a table without groups may not have one",

	"TestARefusalTakesThePlaceOfAnAnswer": "the answer has to be on the screen before the refusal",

	"TestAnAnswerWritesNothingTwice": "the button has to write what the key does not",

	"TestARefusalGoesWithItsCause": "the refusal has to be there before another file is chosen",

	"TestAToolKeepsToTheMemoryOfTheSettings": "the same photo is done with the memory it needs, and beside a run of files that is too little",

	"TestAnAnswerGivenTwiceIsWhyTheCheckFails": "the same answers given once must not fail the check, and with the note about them no reason it is red",

	"TestACopiedPathLeadsToTheSameFile": "the paths have to lead to three different files, and on Linux the one above a link is red when the two dots are taken out",

	"TestWhatAFormatIsCalledFindsItFirst": "the names that several formats hold are counted and there have to be some, and with the favorites put before the closest one it is red",

	"TestTheWordsPeopleUseFindTheRightFormat": "a word that means nothing has to find nothing, and with the closest one no longer first it is red",

	"TestFilesAreMadeWithoutAMouse": "the files are read from the disk with their sizes, and without the way to the box of the size it is red",

	"TestTypingGoesToTheSearch": "it stops when the keyboard is in the search before the first letter, and with the letters left to the tiles it is red",

	"TestEnterPicksTheTileThatSaysSo": "the format that is a favorite here is not the one that is picked, and with Enter working on an empty search it is red",

	"TestABoxThatIsBuiltAgainKeepsWhatIsTyped": "the same box is gone into with the keyboard and has to start anew then",

	"TestAnotherFormatStartsAtItsSize": "without the way to the box all four ways of giving a size are red",

	"TestEscapeClosesTheGalleryBeforeTheRun": "the run has to be going still before the last press, and with the gallery left out it is red",

	"TestABoxOfAllFormatsSaysWhereTheyDiffer": "equal and different values stand in one table, and with the differences left out it is red",

	"TestOneSmallestSizeIsRightForAllFormats": "at least two of the formats have to need another size, and with the smaller one offered it is red",

	"TestEveryRefusedPartIsToldOfAtOnce": "the engine itself has to tell of one part alone, and with its answer taken as it is the guard is red",

	"TestNoSwitchStandsForManyFormats": "a planted switch has to be found, and a thousand boxes looked at",

	"TestAllFormatsChangeAtOnce": "with the last format turned off, or with an Undo that gives nothing back, it is red",

	"TestARefusalLeadsToTheBoxOfAllFormats": "with the way leading to the part it is red",

	"TestTheFormOfAllFormatsFitsTheWindow": "it presses the row that a longer list of parts would push out of the window, and what is out of place is planted and found",

	"TestASavedSetMakesTheSameFiles": "a set with another number of files has to read as another one",

	"TestASavedPresetStaysAPreset": "with what was set in the preset left out of the file it is red",

	"TestASetWithAMistakeIsNotSaved": "with the question about mistakes left out somebody is asked for a file, and it is red",

	"TestASetThatIsNotSavedLeavesTheOldFile": "a set that can be saved has to take the place of the old file",

	"TestClosingWaitsForASet": "with a set on its way to the disk not counted as work the window closes too early, and it is red",

	"TestEveryReadyRecipeOpensInTheWindow": "each recipe loses its damage on purpose, and has to read as another one",

	"TestWhatNoBoxHoldsIsNamed": "a recipe with as many parts as the window takes has to open",

	"TestANameFromARecipeIsKept": "with no note that a name stays as it was written the names cannot be opened, and it is red",

	"TestAPresetCanBeChangedFileByFile": "another purpose of one file has to make another run",

	"TestARefusalBesideAPresetComesToItsBox": "with the files of the preset not taken off the address the refusal stands at no box, and it is red",

	"TestASavedSetIsOpenedAndTakenBack": "with a way back that goes with the next letter typed it is red",

	"TestASetIsOpenedFromTheFirstScreen": "with a folder that is not taken from where the file is the files are made elsewhere, and it is red",

	"TestASavedPresetOpensAmongPresets": "with what was set in other presets forgotten it is red",

	"TestAFileThatIsNoSetChangesNothing": "a sound file has to open after all the others, and with every mistake told at once it is red",

	"TestTheFileChosenLastIsShown": "with both files let in the one read last is shown, and it is red",

	"TestEveryReadyRecipeStaysAsItIsOnTheScreen": "what is out of place is planted and found, and with a reason beside accept dropped it is red",

	"TestTheWayBackFromARemovalGoesWithTheNextChange": "with a way back that stays after a letter is typed it is red",

	"TestASetIsBuiltOnAPreset": "with what was set in the preset left out of the set it is red",

	"TestAPresetGoesOutOfASet": "with a button that takes out the parts and leaves the preset it is red",

	"TestTheWindowStartsWithTheLastSet": "with a preset somebody only looked at kept in place of their set it is red",

	"TestASetIsKeptWhenItsFilesAreMade": "with the set written only when the window closes it is red",

	"TestALastSetThatEndedTheProgramIsAskedAbout": "with a window that never says that it stands with the set it is red",

	"TestALastSetNobodyCanOpenIsTold": "with a set that cannot be opened let go of without a word it is red",

	"TestALongSetLeavesRoomForTheRest": "with room for a set as long as the whole file it is red",

	"TestTurningItOffDeletesTheSet": "with a window that puts its set back without asking the file it is red",

	"TestANewSetPutsTheOldOneAway": "with the way back taken away when the last format goes it is red",

	"TestAPipeIsNoSet": "with a pipe read like a file it never ends, and beside it a file is opened",

	"TestAnotherFolderLosesNoLastSet": "with the folder counted as work on every screen the set is gone, and after a look at a preset the preset comes back in place of it: red both ways",

	"TestTheLastSetWaitsForItsMark": "with the set read before the file says so it is on the screen while the file is held: red",

	"TestASaveBelongsToTheSetThatWasSaved": "with the file given to whatever set is there by then the new set is offered old.yaml: red",

	"TestASavedSetHasAnEnding": "with no ending added a set called my set is saved under a name no chooser of sets shows: red",

	"TestAFileCallsNoOtherComputer": "with a folder on another computer taken like any other the set holds it: red on Windows",

	"TestTheIdOfAPartMayBeAnything": "with the stand-ins named after the parts the first part is said to be wrong, and with ids for places my invoices is two parts: red both ways",

	"TestAPartIsCalledByTheNameItWasGiven": "with any number after the format taken for one of ours pdf-007 is called 1 x PDF: red",

	"TestAWaitForTheFileEndsWhenTheDiskRefuses": "without another try for what came meanwhile nobody ends the wait: red after 30 seconds",

	"TestADiskThatRefusesKeepsOneSet": "a canary of its own - changes that are not about the same thing all wait, and it counts them",

	"TestASetThatIsNotWantedStaysAway": "with the mark taken away before the answer the next window opens the set by itself: red",

	"TestTurningItOffStopsTheOpening": "a canary of its own - with the switch left on the set comes, and with the check for the switch gone it comes both times: red",

	"TestTheFileEndsWithTheSetSavedLast": "with nobody waiting for the save before, the second one is refused because the file is being written: red",

	"TestASetOnAPresetKeepsWhatToReplace": "with the choice left behind the button creates files beside the last run: red on both steps",

	"TestTheFilesOfAPresetComeToTheirOwnSet": "a canary of its own - Undo shows that the first set was still waiting for its files, and with the other set not told apart its preset is taken apart: red",
}
