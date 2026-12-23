package guard

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/legal"
)

// Signing splits a release in two, and the split is the point.
//
// The key is on a card in a USB reader and cannot be exported. No GitHub hosted
// runner can reach it, and a self hosted runner in a public repository is a
// machine strangers can aim a pull request at. So the build happens where
// builds belong, the signature happens where the card is, and what travels
// between them is an artefact plus a statement about it.
//
// These guards are over the seam. Every one of them is about a failure that is
// quiet: an unsigned file published for a quarter of an hour, a build signed
// without being checked, a second certificate signing just as willingly, a
// release page that looks finished and is missing a file.

func workflowText(t *testing.T, name string) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", name))
	if err != nil {
		// Fatal, not a skip: the workflow is tracked, so its absence is a
		// deletion and not a fresh clone without docs/. A guard that skipped
		// here would pass the package with the release machinery gone - an
		// outside review of #109 named it.
		t.Fatalf("required workflow %s is missing: %v", name, err)
	}
	return string(body)
}

func signingScript(t *testing.T) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "scripts", "sign_release.py"))
	if err != nil {
		t.Fatalf("required signing script is missing: %v", err)
	}
	return string(body)
}

// The build workflow hands the build over. It does not publish it.
func TestTheReleaseHandsTheBuildOverInsteadOfPublishingIt(t *testing.T) {
	release := workflowText(t, "release.yml")

	// An unsigned executable on a release page - even for a quarter of an hour,
	// even on a draft whose asset URLs exist - is an executable somebody
	// downloads. Three of these archives are signed afterwards, so none of them
	// goes up here.
	if regexp.MustCompile(`gh release create[^\n]*incoming`).MatchString(release) {
		t.Error("the release workflow uploads archives when it opens the draft, " +
			"and three of them have not been signed yet")
	}
	for _, want := range []string{
		"name: unsigned-build-${{ github.ref_name }}",
		"sign_release.py",
	} {
		if !strings.Contains(release, want) {
			t.Errorf("the release workflow never mentions %q, so the build reaches nobody", want)
		}
	}
	// The checksums a person reads are written where the final bytes are made.
	// This phase writes its own list, for its own statement, under its own name.
	if !strings.Contains(release, "sha256sum -- * > build.sha256") {
		t.Error("the build no longer lists what it produced, so the statement below it names nothing")
	}
	// The exact command, not the two halves separately. An earlier version of
	// this asked whether the file appears anywhere AND whether that command
	// appears anywhere, and went red on a release note that merely NAMES the
	// checksums file - a sentence, not a build step.
	if strings.Contains(release, "sha256sum -- * > verify-SHA256SUMS.txt") {
		t.Error("the build writes the checksums a user reads, and five of the files still change afterwards")
	}
}

// Two questions asked before anything is built, both of which used to be
// answered by somebody remembering.
func TestTheReleaseChecksTheTreeAndTheChangelogFirst(t *testing.T) {
	release := workflowText(t, "release.yml")

	// By name. A query for every check answers about whatever happened to
	// report, so a workflow that never ran reads exactly like one that passed.
	if !strings.Contains(release, "gh run list --workflow=CI --commit=") {
		t.Error("nothing asks whether CI passed on the commit being released.\n" +
			"This workflow builds and publishes and runs none of the linters, scanners or gates.")
	}
	// The whole of it. A push runs the jobs its change needs, so its success
	// says nothing about macOS or most of the race detector.
	if !strings.Contains(release, `[.[] | select(.event == "workflow_dispatch" or .event == "schedule")][0].conclusion`) {
		t.Error("the release takes any run of CI on the commit for all of it, and a push runs only what its change needs")
	}
	if !strings.Contains(release, "grep -q \"^## \\[${version}\\]\" CHANGELOG.md") {
		t.Error("nothing checks that the changelog has a section for the version being released")
	}
	if !strings.Contains(release, "[Unreleased]") {
		t.Error("nothing checks that entries were moved out of Unreleased, so changes could ship undescribed")
	}
}

// What the script refuses is worth more than what it does.
//
// Read as code: comments and docstrings gone (activePython), and what is a
// statement asked for at the start of a line. The first version searched
// the raw text, so a required line commented out satisfied it - an outside
// review of #109 named it - and one of its texts, codesign.go, stood in the
// file four times, once as the constant and three times in error messages,
// so the constant could have gone and the messages would have answered.
func TestTheSigningScriptRefusesBeforeItSigns(t *testing.T) {
	script := activePython(signingScript(t))

	for what, want := range map[string]string{
		"it verifies the build before touching it":                `run\(\["gh", "attestation", "verify",`,
		"it reads the certificate back out of the signed file":    `actual = certificate_of\(target\)`,
		"it selects the certificate by OID rather than by a name": `CODE_SIGNING_OID = "1\.3\.6\.1\.5\.5\.7\.3\.3"`,
		"it reads the pin from one place":                         `PIN_FILE = os\.path\.join\("internal", "legal", "codesign\.go"\)`,
	} {
		if !statementIn(script, want) {
			t.Errorf("%s: no line of the script begins with %s", what, want)
		}
	}
	// String contents by nature - an argument to signtool inside a list
	// that spans lines, and the PowerShell text the script runs - so asked
	// for as text, in the code that is left.
	for what, want := range map[string]string{
		"it timestamps, or the signature dies with the certificate":                                     `"/tr", TIMESTAMP_URL`,
		"it hands a file's path to PowerShell through the environment, never through the script's text": "-LiteralPath $env:TFG_SIGNED_FILE",
	} {
		if !strings.Contains(script, want) {
			t.Errorf("%s: the script's code does not contain %q", what, want)
		}
	}

	// A path in the script's text is a path PowerShell parses: a file name
	// with a quote in it would end the string and run the rest. The archive
	// holds files named by somebody else since 2026-09-17.
	if strings.Contains(script, "-LiteralPath '%s'") {
		t.Error("the signing script interpolates a file's path into PowerShell text, and a name with a quote in it would run as PowerShell")
	}

	// Nothing here publishes. The release stays a draft until a person reads it.
	for _, forbidden := range []string{"--draft=false", "release edit", "gh release publish"} {
		if strings.Contains(script, forbidden) {
			t.Errorf("the signing script contains %q, and nothing in this ritual may publish", forbidden)
		}
	}
}

// The signing script asks the certificate store in a way that does not depend
// on which shell started it, and never hides what PowerShell said.
//
// Both halves are one measurement from 2026-09-09, signing v0.3.0. Windows
// PowerShell 5.1 launched from inside pwsh 7 is handed pwsh's PSModulePath, so
// Microsoft.PowerShell.Security is not loaded and the Cert: drive it provides
// does not exist. Measured from a python started under pwsh:
//
//	Get-ChildItem Cert:\CurrentUser\My  ->  0 and "Cannot find drive"
//	X509Store('My','CurrentUser')       ->  11
//
// The error is NON TERMINATING, so the exit code was zero and the script -
// which read stderr only on a non-zero code - saw empty output and announced a
// missing card while the card was in the reader. The release went out through
// Git Bash as a workaround and the hour spent on it is O200.
//
// Neither half is enough alone. Reading stderr without changing the lookup
// leaves a script that explains its own failure every time, and changing the
// lookup without reading stderr leaves the next non terminating error just as
// invisible - the message a person needs would still be thrown away.
func TestTheSigningScriptDoesNotDependOnWhichShellStartedIt(t *testing.T) {
	// Code, not text: the sibling above reads the script the same way, for
	// the same reason.
	script := activePython(signingScript(t))

	// The .NET store is in the runtime rather than in a module, so it answers
	// whatever PSModulePath says. Inside the PowerShell text, so a text.
	if !strings.Contains(script, "X509Store") {
		t.Error("the script does not open the certificate store through .NET, so it answers differently depending on the shell that launched it")
	}
	// The drive is the half that goes missing. Named as a Windows path here so
	// this cannot match the .NET call above.
	for _, drive := range []string{`Cert:\CurrentUser`, `Cert:\LocalMachine`} {
		if strings.Contains(script, drive) {
			t.Errorf("the script reads %s, a drive that does not exist when Windows PowerShell is launched from pwsh - and its absence is reported with exit code zero", drive)
		}
	}
	// A non-zero code is not the only way PowerShell says something is wrong,
	// so the check that reads stderr must not be reached only through one.
	if !statementIn(script, `if out\.stderr\.strip\(\):`) {
		t.Error("nothing prints what PowerShell said unless the exit code is non-zero, and a non terminating error leaves that code at zero")
	}
}

// The workflow that speaks about signed bytes must not claim to have built them.
func TestTheAttestationWorkflowDoesNotClaimToHaveBuiltAnything(t *testing.T) {
	attest := workflowText(t, "attest-release.yml")

	if strings.Contains(attest, "attest-build-provenance") {
		t.Error("the attestation workflow claims build provenance for files a person signed " +
			"on their own machine, which is false in the one document nobody should have to doubt")
	}
	for what, want := range map[string]string{
		"it downloads what the release holds":                       "gh release download",
		"it cross-checks the digest it was given":                   "CLAIMED",
		"it checks the checksums describe the files they came with": "sha256sum -c verify-SHA256SUMS.txt",
		"it attests the document against those bytes":               "sbom-path",
		"it publishes the statement as an asset":                    "gh release upload",
	} {
		if !strings.Contains(attest, want) {
			t.Errorf("%s: the workflow does not contain %q", what, want)
		}
	}

	// The notes tell people to pass a predicate type, because gh asks for build
	// provenance unless told otherwise. The URI is written by hand in one place
	// and checked against a real statement in the other, at the only moment the
	// real value exists.
	release := workflowText(t, "release.yml")
	promised := regexp.MustCompile(`--predicate-type (\S+)`).FindStringSubmatch(release)
	if promised == nil {
		t.Fatal("the release notes no longer tell anybody which predicate type to ask for")
	}
	if !strings.Contains(attest, promised[1]) {
		t.Errorf("the notes promise --predicate-type %s and the attestation workflow never checks it.\n"+
			"A wrong URI answers \"no attestation found\", which reads like a broken release.",
			promised[1])
	}
}

// And after all of it, somebody has to look at the page.
//
// Three phases come before: the build checks the tree, the signing script
// checks the build, the attestation workflow checks the digest it was handed.
// None of them looks at the published release - the one thing a user sees.
// In the project this ritual came from, that gap let a wrong verification
// command sit in the release notes through two releases.
func TestThePublishedReleaseIsCheckedTheWayAUserWould(t *testing.T) {
	verify := workflowText(t, "verify-release.yml")

	for what, want := range map[string]string{
		"it runs when a release is published":                         "types: [published]",
		"it can be asked about an old tag":                            "workflow_dispatch",
		"it downloads what a user downloads":                          "gh release download",
		"it compares the checksums a user is told to compare":         "sha256sum -c verify-SHA256SUMS.txt",
		"it runs the command the notes give":                          "gh attestation verify",
		"it runs it the offline way too":                              "--bundle",
		"it reads the certificate pin from the source":                "CodeSigningSHA256",
		"it checks the timestamp, without which a signature dies":     "TimeStamperCertificate",
		"it checks that a full release is the one people are offered": "releases/latest",
	} {
		if !strings.Contains(verify, want) {
			t.Errorf("%s: verify-release.yml does not contain %q", what, want)
		}
	}

	// A verifier that can publish is not a verifier any more.
	if strings.Contains(verify, "contents: write") {
		t.Error("the verification workflow asks for write access, and it verifies rather than publishes")
	}

	// The signature question is the reason this job cannot run anywhere else: a
	// checksum says the bytes did not change and says nothing about who signed
	// them.
	if !strings.Contains(verify, "runs-on: windows-latest") {
		t.Error("the verification job does not run on Windows, so it cannot ask who signed the programs")
	}

	// Both halves of what the notes promise are checked, not one of them. The
	// notes tell a Linux user to ask where a file came from and everybody to
	// ask what is inside it.
	if !strings.Contains(verify, "--predicate-type https://spdx.dev/Document") {
		t.Error("the verification never asks for the statement about what is inside a signed file")
	}
}

// The pin is a digest of bytes, not a name somebody can rename.
func TestThePinnedCertificateIsADigestWithADate(t *testing.T) {
	if !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(legal.CodeSigningSHA256) {
		t.Errorf("the pinned certificate is %q, which is not a sha256", legal.CodeSigningSHA256)
	}
	expires, err := time.Parse("2006-01-02", legal.CodeSigningExpires)
	if err != nil {
		t.Fatalf("the certificate expiry %q is not a date: %v", legal.CodeSigningExpires, err)
	}
	// Not an assertion about today - a certificate expiring is a fact of life
	// and a red suite on the day it happens helps nobody. The script refuses to
	// sign with an expired certificate, which is where the refusal belongs.
	t.Logf("the pinned certificate expires %s", expires.Format("2006-01-02"))

	// And the script has to read this file rather than carry its own copy.
	if !strings.Contains(signingScript(t), "CodeSigningSHA256") {
		t.Error("the signing script does not read the pin from internal/legal, " +
			"so there are two written copies of one digest")
	}
}

// The tag and the address of the Mac go into commands, one of which removes a
// folder named after the tag, here and on the Mac, and ssh reads an address
// that starts with a hyphen as an option. So neither gets past main unless it
// looks like what it is.
//
// Asked of main itself, with the step after the check replaced, so nothing is
// fetched or signed and a check that main stopped making is red.
func TestTheSigningScriptRefusesATagOrAnAddressACommandWouldMisread(t *testing.T) {
	python := pythonForGate(t)
	const reached = "past the check"
	cases := []struct {
		tag, host, want string
	}{
		{"v0.7.0", "user@mac", reached},
		{"v0.7.0", "user@192.0.2.10", reached},
		{"v0.2.0-rc1", "signing.example.com", reached},
		{"v0.7.0", "-oProxyCommand=true", "is not an address"},
		{"v0.7.0", "user@-oProxyCommand=true", "is not an address"},
		{"v0.7.0", "user@mac true", "is not an address"},
		{"v0.7.0", "user@mac\n", "is not an address"},
		{"v0.7.0/../..", "user@mac", "is not a release tag"},
		{"v0.7.0-../..", "user@mac", "is not a release tag"},
		{"v0.7.0 x", "user@mac", "is not a release tag"},
		{"v0.7.0\n", "user@mac", "is not a release tag"},
		{"", "user@mac", "is not a release tag"},
	}
	var asked [][]string
	for _, c := range cases {
		asked = append(asked, []string{c.tag, "--macos-host=" + c.host, "--dry-run"})
	}
	given, err := json.Marshal(asked)
	if err != nil {
		t.Fatal(err)
	}
	const script = `import json, sys
sys.path.insert(0, sys.argv[1])
import sign_release
def after(*_):
    raise SystemExit(sys.argv[3])
sign_release.pinned_digest = after
said = []
for argv in json.loads(sys.argv[2]):
    try:
        sign_release.main(argv)
        said.append("main returned")
    except SystemExit as e:
        said.append(str(e))
print(json.dumps(said))`
	cmd := exec.Command(python, "-B", "-c", script, filepath.Join(repoRoot(t), ".github", "scripts"), string(given), reached)
	cmd.Dir = repoRoot(t)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("asking the signing script: %v\n%s", err, out)
	}
	var said []string
	if err := json.Unmarshal(out, &said); err != nil || len(said) != len(cases) {
		t.Fatalf("the signing script answered %d of %d: %v\n%s", len(said), len(cases), err, out)
	}
	for i, c := range cases {
		if !strings.Contains(said[i], c.want) {
			t.Errorf("tag %q and address %q: %q, and it should say %q", c.tag, c.host, said[i], c.want)
		}
	}
}
