package guard

// A locked PDF, read back by poppler: it refuses to open without its password,
// opens with it and with the owner password, says the method and the
// permissions it was asked for, and once open reads exactly as the same
// document without a lock - every string and stream decrypts to what it was.

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	_ "github.com/donislawdev/TestingFilesGenerator/internal/format/all"
)

// lockCase is a locked document and what poppler has to say of it.
type lockCase struct {
	name string
	set  map[string]string
	// password and owner are what opens the document, the owner password
	// being the password where none was given.
	password, owner string
	// encrypted is the Encrypted line of pdfinfo opened with the password.
	encrypted string
}

// Named for the reference tool so the CI job that installs poppler runs it.
func TestEveryLockedPdfSurvivesItsReferenceTool(t *testing.T) {
	for _, tool := range []string{"pdfinfo", "pdftotext"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s is not installed, so no locked document was read back - install poppler to run this", tool)
		}
	}
	d, err := format.Get("pdf")
	if err != nil {
		t.Fatalf("pdf is not registered: %v", err)
	}
	cases := pdfLockCases()
	read := 0
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			path := writePdf(t, d, c.set)
			open := map[string]string{}
			for k, v := range c.set {
				if k != "encryption" && k != "password" && k != "owner_password" && k != "permissions" {
					open[k] = v
				}
			}
			for _, p := range lockProblems(t, path, writePdf(t, d, open), c) {
				t.Error(p)
			}
			read++
		})
	}
	if read != len(cases) {
		t.Fatalf("%d of %d locked documents were read back", read, len(cases))
	}

	// The canaries: a document whose U has one byte changed does not open
	// with its password, and one without a lock is not locked. Each has to
	// be seen, or the checks above could pass on anything.
	c := cases[3]
	path := writePdf(t, d, c.set)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	at := bytes.Index(data, []byte("/U<"))
	if at < 0 {
		t.Fatalf("no /U in the encryption dictionary of %s", path)
	}
	// Another hex digit, so the string still reads and only the hash is wrong.
	if data[at+3] == '0' {
		data[at+3] = '1'
	} else {
		data[at+3] = '0'
	}
	broken := filepath.Join(t.TempDir(), "broken.pdf")
	if err := os.WriteFile(broken, data, 0o600); err != nil {
		t.Fatalf("writing %s: %v", broken, err)
	}
	if len(lockProblems(t, broken, writePdf(t, d, nil), c)) == 0 {
		t.Error("a locked document with a byte of its U changed opened with its password, so these checks see nothing")
	}
	if len(lockProblems(t, writePdf(t, d, nil), writePdf(t, d, nil), c)) == 0 {
		t.Error("a document without a lock passed as locked, so these checks see nothing")
	}
}

// pdfLockCases is every locked document this guard reads back: each method,
// a password and none, every part a page can carry, and a compressed scan
// whose picture is encrypted as it is written.
func pdfLockCases() []lockCase {
	noPrint := "yes (print:no copy:yes change:yes addNotes:yes algorithm:%s)"
	return []lockCase{
		{"rc4-40 with a password", locked("rc4-40", "secret", "boss", "no-print", nil), "secret", "boss", strings.Replace(noPrint, "%s", "RC4", 1)},
		{"rc4-128 with a password", locked("rc4-128", "secret", "boss", "no-print", nil), "secret", "boss", strings.Replace(noPrint, "%s", "RC4", 1)},
		{"aes-128 over everything a page can carry", locked("aes-128", `a b(c)\d`, "boss", "no-copy", map[string]string{
			"compression": "default", "pages": "2", "links": "both", "form_fields": "all", "bookmarks": "pages",
			"images": "png", "title": "Zażółć", "attachments": "1", "attachment_format": "txt", "attachment_size": "1KB",
		}), `a b(c)\d`, "boss", "yes (print:yes copy:no change:yes addNotes:yes algorithm:AES)"},
		{"aes-256 with a password", locked("aes-256", "secret", "boss", "no-print", nil), "secret", "boss", strings.Replace(noPrint, "%s", "AES-256", 1)},
		{"aes-256 opening without a password and allowing nothing", locked("aes-256", "", "boss", "none", nil), "", "boss",
			"yes (print:no copy:no change:no addNotes:no algorithm:AES-256)"},
		{"rc4-128 over a compressed scan", locked("rc4-128", "secret", "", "all", map[string]string{
			"content": "scan", "compression": "fast", "page_size": "a5", "pages": "2",
		}), "secret", "secret", strings.Replace("yes (print:yes copy:yes change:yes addNotes:yes algorithm:%s)", "%s", "RC4", 1)},
	}
}

// pdfLockWitnessCases are locked documents for the witness of every setting:
// with no password, so every tool it asks opens them as they are, and every
// part they carry is read through the lock. Compression stays off, because
// the witness reads compressed streams out of the file itself.
func pdfLockWitnessCases() []pdfWitnessCase {
	return []pdfWitnessCase{{
		name: "a document locked with no password under links, a form, a picture and an attached file",
		set: map[string]string{
			"encryption": "aes-128", "owner_password": "boss", "permissions": "no-print",
			"pages": "2", "links": "both", "form_fields": "all", "images": "png", "title": "Zażółć",
			"attachments": "1", "attachment_format": "txt", "attachment_size": "2kb",
		},
		want: map[string]string{"Encrypted": "yes (print:no", "Form": "AcroForm", "Pages": "2", "Title": "Zażółć"},
		structure: []string{
			"attachment txt_0001.txt",
			"link on 1 to 2 Next page", "link on 2 to 1 Next page",
			"link on 1 to https://example.com/ https://example.com/",
		},
		widgets: 6,
	}}
}

// locked is the settings of a document locked with method, password, owner
// and permissions, beside the other settings in more.
func locked(method, password, owner, permissions string, more map[string]string) map[string]string {
	set := map[string]string{"encryption": method, "permissions": permissions}
	if password != "" {
		set["password"] = password
	}
	if owner != "" {
		set["owner_password"] = owner
	}
	for k, v := range more {
		set[k] = v
	}
	return set
}

// lockProblems is what poppler finds wrong with the locked document at path,
// beside open, the same document without the lock.
func lockProblems(t *testing.T, path, open string, c lockCase) []string {
	t.Helper()
	var problems []string
	if out, err := exec.Command("pdfinfo", path).CombinedOutput(); c.password != "" && err == nil {
		problems = append(problems, "it opened without its password")
	} else if c.password == "" && err != nil {
		problems = append(problems, "it asked for a password it does not have: "+strings.TrimSpace(string(out)))
	}
	info, err := exec.Command("pdfinfo", "-upw", c.password, path).CombinedOutput()
	if err != nil {
		return append(problems, "it did not open with its password: "+strings.TrimSpace(string(info)))
	}
	if got := pdfinfoValue(string(info), "Encrypted"); got != c.encrypted {
		problems = append(problems, "pdfinfo says Encrypted: "+got+", want "+c.encrypted)
	}
	if out, err := exec.Command("pdfinfo", "-opw", c.owner, path).CombinedOutput(); err != nil {
		problems = append(problems, "it did not open with its owner password: "+strings.TrimSpace(string(out)))
	}
	plain, err := exec.Command("pdfinfo", open).CombinedOutput()
	if err != nil {
		return append(problems, "the document without the lock did not open: "+strings.TrimSpace(string(plain)))
	}
	if got, want := pdfinfoValue(string(info), "Title"), pdfinfoValue(string(plain), "Title"); got != want {
		problems = append(problems, "the title reads "+got+", and without the lock "+want)
	}
	text, err := exec.Command("pdftotext", "-upw", c.password, path, "-").CombinedOutput()
	if err != nil {
		return append(problems, "pdftotext did not read it: "+strings.TrimSpace(string(text)))
	}
	want, err := exec.Command("pdftotext", open, "-").CombinedOutput()
	if err != nil {
		return append(problems, "pdftotext did not read the document without the lock: "+strings.TrimSpace(string(want)))
	}
	if !bytes.Equal(text, want) {
		problems = append(problems, "its text is not the text of the same document without the lock")
	}
	return problems
}

// pdfinfoValue is the value of key in the output of pdfinfo, empty when it
// says nothing of it.
func pdfinfoValue(out, key string) string {
	for _, line := range strings.Split(out, "\n") {
		if m := pdfinfoLine.FindStringSubmatch(strings.TrimRight(line, "\r")); m != nil && m[1] == key {
			return m[2]
		}
	}
	return ""
}
