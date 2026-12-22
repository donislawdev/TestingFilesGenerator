package guard

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// A guard nobody ever broke on purpose is a guess about what it catches.
//
// Mutation is what turns "this test would be red if I broke that" from a
// sentence into a fact, and the list of mutations is kept by hand in
// internal/guard/mutation/entries.py. Kept by hand means somebody eventually does not add
// one - and this is not hypothetical. Two rows of the regression surface said a
// locality guard was proven by mutation and no entry named one. Found by this
// test on 2026-08-01, not by reading.
//
// So the rule is: every guard here is named by a mutation, proven by a probe
// (provenbyprobe_test.go), proven by a mutation that has been retired since
// (retired.txt), or written down below as not proven. All are fine. What is not
// fine is not knowing which, because a guard assumed proven gets trusted like
// one.
//
// The list is a statement of fact and carries no per test excuses. Inventing a
// reason for each would be prose nothing checks, and it would read as
// justification for a state that is meant to shrink.

// notProvenByMutation are the guards no mutation names today.
//
// Taking one off this list means writing a mutation that reddens it. Adding one
// means saying out loud that a guard is unproven. The list should only ever get
// shorter.
var notProvenByMutation = map[string]bool{
	// A pipe exists only off Windows, so this guard compiles only there, and
	// the mutation runner runs on the Windows machine the project is built on
	// - the substitution would be applied and the test would not exist to
	// catch it. It runs on every Linux and macOS runner of the CI. The two
	// breaks it is for - asking IsDir where IsRegular stands in
	// core.OpenRegular, and an open without O_NONBLOCK in core/openregular_unix.go.
	// The first was read, not run (2026-09-29). The second was run by hand in
	// a Linux container on 2026-09-30, through the tool rather than through
	// this test: without the flag a pipe was still waited on after five
	// seconds, and with it refused at once.
	"TestAToolNeverWaitsOnAPipe": true,
	// The same for Open recipe, from the review of #280 on 2026-12-08: off
	// Windows only, so no mutation run here can reach it. The break it is for
	// is the window reading the file with recipe.ReadFile, which waits on a
	// pipe, where recipe.ReadRegularFile turns one away.
	"TestOpenRecipeNeverWaitsOnAPipe": true,
	// A directory entry costs one tar block and nothing more.
	//
	// There is no line of ours under this one to break. It asserts what
	// archive/tar does with a directory header, and that number is what the
	// tar size arithmetic is built on - so the guard is here to catch the
	// standard library moving, which is the one thing a substitution in this
	// repository cannot simulate. The five guards that came with it on
	// 2026-09-01 are proven by mutation instead.
	"TestADirectoryEntryCostsExactlyOneTarBlock": true,
	// The property belongs to the USTAR header rather than to anything here:
	// every field of it is fixed width, so the mode and the owner are written
	// into space already paid for whatever they say. There is no line of ours
	// to break that would make recording an owner cost bytes - a wrong mode
	// still costs nothing, and the guard beside it catches that. What this one
	// would catch is a FUTURE change: somebody swapping the declared tar format
	// for one that writes extended header blocks, which is exactly the kind of
	// change that looks harmless and moves every archive's size.
	"TestRecordingAnOwnerCostsNoBytes": true,
	// The property is the ABSENCE of an override, and no substitution can
	// remove code nobody wrote. It is on this list rather than the one below
	// because it is genuinely unproven: it drives the box directly, so it would
	// catch that box being replaced by something that is not a text box, and it
	// would NOT catch a wrapper put in front of one and stealing the presses.
	"TestThreeClicksInABoxSelectWhatIsInIt":       true,
	"TestAFreshRunIntoAnEmptyDirectoryStillWorks": true,
	// One menu, two widths, measured at two moments: the cause they were
	// written for was the toolkit putting its placeholder into a menu at its
	// first draw, and that is closed at the source since 2026-10-06 -
	// parts.NewChooser gives every menu the window's placeholder, held by
	// TestAMenuIsOneWidthBeforeAndAfterItIsDrawn. Their mutation, measuring the
	// placeholder in parts.menuWidth, scored HOLE on every Sunday run, and
	// rightly: measured on 2026-10-19 it widens every format menu from 154.73
	// to 180.23 px on every screen and in every row at once. With the
	// placeholder taken out of NewChooser as well, both stayed green that day,
	// so no pair of breaks here reaches them either.
	"TestOneSettingIsOneMenuWidthOnEveryScreen":   true,
	"TestEveryRowOfATableStandsUnderTheSameNames": true,
	// Two more about the width of a menu. Their mutations scored HOLE on the
	// weekly run of 2026-12-20 and went with the entries of the window two days
	// later, with nothing else ever seen to redden either.
	"TestAMenuIsWideEnoughForTheWordsTheToolkitPutsInIt": true,
	"TestNoMenuIsNarrowerThanTheBoxesItStandsBeside":     true,
	// The property is a package NAME, and no substitution in the tree can
	// move a package without breaking the build. Every mutation that reaches
	// the constant it reads also reddens the size guards, which the runner
	// says out loud - so naming one here would be a proof of nothing.
	"TestTheArchiveEntryFormatSortsBeforeTheArchive":                  true,
	"TestCleanupNeverReachesOutsideTheDirectory":                      true,
	"TestVerifyNeverReachesOutsideTheDirectory":                       true,
	"TestAKeyThisBuildCannotHonourSaysSoRatherThanBeingIgnored":       true,
	"TestARunTooBigForTheDiskIsRefusedBeforeTheFirstByte":             true,
	"TestASizeThatIsNotAWholeByteIsRefused":                           true,
	"TestASkippedLabelIsVisibleInTheManifest":                         true,
	"TestATypoInAPropertyReachesTheUser":                              true,
	"TestAnArchiveDeclaringItsContentsNeedsNoSizeAndTheDryRunIsExact": true,
	"TestAnImageTooLargeToHoldIsRefused":                              true,
	"TestAnInterruptedRunLeavesNoPartialFileAndStillWritesAManifest":  true,
	"TestAnUnknownPropertyIsRefused":                                  true,
	"TestCommandLineIsAsciiOnly":                                      true,
	"TestDryRunWritesNothingAtAll":                                    true,
	"TestEveryEndingUsesACodeFromTheTable":                            true,
	"TestGeneratingTwiceGivesTheSameBytes":                            true,
	"TestLayeringHoldsForEveryPackage":                                true,
	"TestNoNetworkImports":                                            true,
	"TestNoProcessExecutionInLowerLayers":                             true,
	"TestNothingIsEverWrittenOverInSilence":                           true,
	"TestOracleStaysOutOfProductionCode":                              true,
	"TestPlanningTenThousandFilesStaysCheap":                          true,
	"TestSizesCountIn1024s":                                           true,
	"TestStandardLibraryOutputHasNotDrifted":                          true,
	"TestTextInTheRepositoryIsAsciiOnly":                              true,
	"TestTheFormatDocumentAgreesWithTheRegistry":                      true,
	"TestTheFreeSpaceGuardEndsWithItsOwnCode":                         true,
	"TestTheSameRecipeTwiceGivesTheSameFiles":                         true,
	"TestTheSameSeedGivesTheSameBytes":                                true,
	"TestTheTwoSpellingsAgree":                                        true,
	"TestTwoFilesCannotHeadForOneName":                                true,
	"TestVerifyAgainstAMissingDirectoryIsAReadFailureNotAMismatch":    true,
	"TestVerifyJSONCarriesTheDifferencesAndKeepsStdoutClean":          true,
	"TestVerifyMatchesADirectoryItJustGenerated":                      true,
	"TestVerifyOnAManifestClaimingNoFilesSaysThereWasNothingToCheck":  true,
}

var (
	// A guard takes *testing.T. TestMain takes *testing.M and is how go test
	// starts the package (guardpart_test.go), not a guard of anything.
	testDeclaration = regexp.MustCompile(`(?m)^func (Test\w+)\(\w+ \*testing\.T\)`)
	// Either quote: Python writes a string in single quotes as readily as in
	// double ones, and an entry written by repr() comes out in single. With
	// only the double quote read, nine of the guards this reported as unproven
	// on 2026-10-14 had entries it could not see (O280). A pair of the same
	// quote, each in its own alternative: two classes side by side also read
	// 'TestFoo" out of the middle of a longer string (review of #185).
	mutationTarget = regexp.MustCompile(`"(Test\w+)"|'(Test\w+)'`)
)

// mutationTargets is every guard name the mutation list holds as a whole
// string, in either quote, and how many times.
func mutationTargets(body string) map[string]int {
	named := map[string]int{}
	for _, m := range mutationTarget.FindAllStringSubmatch(body, -1) {
		named[m[1]+m[2]]++
	}
	return named
}

// The list of mutations, and the guards whose mutation has been retired,
// relative to the root.
const (
	mutationEntries  = "internal/guard/mutation/entries.py"
	retiredMutations = "internal/guard/mutation/retired.txt"
)

// retiredOnTheDay is the SHA-256 of the names the retired list was made with,
// the ones that have left it since included. A name added would say a guard was
// proven that nobody ever broke, and a count would not notice one name put in
// the place of another. So this value never changes.
const retiredOnTheDay = "652dc5e9656d0d51589f89569afd2e880194fc1dc97a3acfbfe796ec11b69b36"

// readRetired reads the retired list, one name to a line, with # opening a
// comment: the names still on it, and the digest of all of them together with
// the ones that left it, which stay in the file behind a "- ".
func readRetired(body string) (on map[string]bool, digest string) {
	on = map[string]bool{}
	var all []string
	for line := range strings.Lines(body) {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name, left := strings.CutPrefix(line, "- ")
		all = append(all, name)
		if !left {
			on[name] = true
		}
	}
	sort.Strings(all)
	sum := sha256.Sum256([]byte(strings.Join(all, "\n")))
	return on, hex.EncodeToString(sum[:])
}

// readRegister reads one of the two lists. Both are tracked, the first since
// 2026-10-15: before that it lived in a directory outside the repository, the
// guard below returned early on every CI run, and eight guards gathered there
// with nothing breaking them. A list that is missing now is a fault, not a
// reason to look away.
func readRegister(t *testing.T, name string) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(repoRoot(t), filepath.FromSlash(name)))
	if err != nil {
		t.Fatalf("%s could not be read, so no guard was compared with it: %v", name, err)
	}
	return string(body)
}

func TestEveryGuardIsEitherProvenByMutationOrListedAsNotProven(t *testing.T) {
	// The canary, before the list is looked for, so a fresh checkout runs it
	// too: both quotes read, a quote of one kind closed by the other not, and
	// a guard named twice counted twice.
	sample := `("a", "f.go", "x", "y", "TestDouble"), ('b', 'f.go', 'x', 'y', 'TestSingle'), "'TestMixed", 'TestDouble'`
	if got := mutationTargets(sample); len(got) != 2 || got["TestDouble"] != 2 || got["TestSingle"] != 1 {
		t.Fatalf("the mutation list is read wrongly: %v from %s, and TestDouble twice and TestSingle once were in it", got, sample)
	}
	got, before := readRetired("# TestSaid\nTestKept\nTestGone\n\n")
	if len(got) != 2 || !got["TestKept"] {
		t.Fatalf("the list of retired mutations is read wrongly: %v, and TestKept and TestGone were in it", got)
	}
	if got, after := readRetired("TestKept\n- TestGone\n"); len(got) != 1 || !got["TestKept"] || after != before {
		t.Fatalf("a guard that left the retired list is read wrongly: %v is on it, and TestKept alone should be, with the digest unmoved", got)
	}
	if _, swapped := readRetired("TestKept\nTestPutInItsPlace\n"); swapped == before {
		t.Fatal("one name put in the place of another on the retired list was not noticed")
	}

	named := mutationTargets(readRegister(t, mutationEntries))
	if len(named) == 0 {
		t.Fatal("the mutation list names no test at all - this guard would pass without checking anything")
	}
	retired, digest := readRetired(readRegister(t, retiredMutations))
	if digest != retiredOnTheDay {
		t.Errorf("%s does not hold the names it was made with. Nothing is added to it - a new guard is proven by a canary and a "+
			"line on provenByProbe. A guard rewritten, renamed or removed leaves it by a \"- \" in front of its name, and the line stays", retiredMutations)
	}

	guards := guardTests(t)
	if len(guards) == 0 {
		t.Fatal("no guard was found - this guard would pass without checking anything")
	}

	var proven, probed, once, unproven int
	for _, name := range guards {
		_, byProbe := provenByProbe[name]
		switch on := []bool{named[name] > 0, byProbe, retired[name], notProvenByMutation[name]}; {
		case countTrue(on) > 1:
			t.Errorf("%s is on more than one list at once - a mutation names it, a probe proved it, its mutation is in "+retiredMutations+
				", or it is written down as not proven. Keep the one that is true today", name)
		case named[name] > 0:
			proven++
		case byProbe:
			probed++
		case retired[name]:
			once++
		case notProvenByMutation[name]:
			unproven++
		default:
			t.Errorf("%s is a guard nothing breaks on purpose.\n"+
				"  Put a canary in it - a planted fault it has to see - and a line on provenByProbe saying which.\n"+
				"  A guard of a promise to the user - the files and data written, the network, secrets, signing - gets a mutation in "+mutationEntries+" instead, one and no more.\n"+
				"  Or put it on notProvenByMutation, to say out loud that it is unproven.", name)
		}
	}

	// A name on either list that no longer exists points at a test somebody
	// renamed. Left alone the mutation runner reports it as uncaught, which
	// reads as a hole in the product rather than as a stale string.
	exists := map[string]bool{}
	for _, name := range guards {
		exists[name] = true
	}
	for name := range notProvenByMutation {
		if !exists[name] {
			t.Errorf("notProvenByMutation names %s and no such guard exists - it was renamed or removed", name)
		}
	}
	// The canary of the join: a name in two parts must come back as twice.
	if _, twice := joinProbeLists(map[string]string{"TestA": "x"}, map[string]string{"TestA": "y"}); len(twice) != 1 {
		t.Fatal("joinProbeLists let a name in two parts through, so a second entry would win over the first unseen")
	}
	for _, name := range probedTwice {
		t.Errorf("%s is in two parts of provenByProbe - keep the entry that says what was broken and remove the other", name)
	}
	for name, how := range provenByProbe {
		if !exists[name] {
			t.Errorf("provenByProbe names %s and no such guard exists - it was renamed or removed", name)
		}
		if strings.TrimSpace(how) == "" {
			t.Errorf("%s is on provenByProbe with no word about what was broken, which is the same as not being proven", name)
		}
	}
	for name, times := range named {
		if !exists[name] {
			t.Errorf("%s aims at %s and no such guard exists - that mutation proves nothing", mutationEntries, name)
		}
		if times > 1 {
			t.Errorf("%s holds %d mutations for %s, and one guard has one: each is an anchor in the code to move at "+
				"every refactor and a build on every run. Keep the break that matters most to a user", mutationEntries, times, name)
		}
	}
	for name := range retired {
		if !exists[name] {
			t.Errorf("%s names %s and no such guard exists - it was renamed or removed, so put a \"- \" in front of it", retiredMutations, name)
		}
	}

	t.Logf("guards: %d proven by mutation, %d proven by probe, %d by a mutation since retired, %d written down as not proven, %d in total",
		proven, probed, once, unproven, len(guards))
}

// countTrue is how many of these hold.
func countTrue(all []bool) (n int) {
	for _, one := range all {
		if one {
			n++
		}
	}
	return n
}

// guardTests lists every test declared in this package, sorted so a failure
// always reports the same one first.
func guardTests(t *testing.T) []string {
	t.Helper()

	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("reading this package: %v", err)
	}

	var names []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		body, err := os.ReadFile(e.Name())
		if err != nil {
			t.Fatalf("reading %s: %v", e.Name(), err)
		}
		for _, m := range testDeclaration.FindAllStringSubmatch(string(body), -1) {
			names = append(names, m[1])
		}
	}
	sort.Strings(names)
	return names
}
