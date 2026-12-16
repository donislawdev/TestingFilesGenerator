package pdf

// The lock of a document: the standard security handler of ISO 32000-1
// section 7.6.3 and of ISO 32000-2 section 7.6.4 for AES-256 - what a recipe
// asks for, and what the encryption dictionary and the trailer say.
//
// Everything a lock is made of comes from the seed of the file: its
// identifier, the AES-256 file key, the salts and every initialisation
// vector. So the same recipe gives the same locked document on any machine,
// which a fixture needs and protection must not have (D11, RC4 in RECIPE.md).

import (
	"fmt"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/archive"
)

// The encryption methods only a document offers. The AES ones are the words
// the archives use for theirs, archive.AES128 and archive.AES256.
const (
	rc4Bits40  = "rc4-40"
	rc4Bits128 = "rc4-128"
)

// The settings of the lock besides the two the archives share the names of,
// archive.Encryption and archive.Password.
const (
	ownerPasswordKey = "owner_password"
	permissionsKey   = "permissions"
)

// The permissions, from everything to nothing but reading. none is the word
// every other setting of this format uses for nothing.
const (
	permitAll = "all"
	noCopy    = "no-copy"
	noEdit    = "no-edit"
	noPrint   = "no-print"
)

// The most characters of a password a reader reads: 32 up to AES-128, where
// the standard cuts a longer one short, and 127 for AES-256.
const (
	passwordMost       = 32
	passwordMostAES256 = 127
)

// lockSettings is how a document is asked to be locked.
type lockSettings struct {
	method, password, owner, permissions string
}

// locked is whether the document is locked at all.
func (s lockSettings) locked() bool { return s.method != archive.NoEncryption }

// ownerOrPassword is the owner password a document is locked with: the one
// asked for, or the password when none was, which is what the standard does
// for the RC4 and AES-128 methods (Algorithm 3) and this format does for all.
func (s lockSettings) ownerOrPassword() string {
	if s.owner == "" {
		return s.password
	}
	return s.owner
}

// readLock is the lock props ask for, refused when a password is one a
// reader of the method chosen would not read whole.
func readLock(props map[string]string) (lockSettings, error) {
	s := lockSettings{
		method: props[archive.Encryption], password: props[archive.Password],
		owner: props[ownerPasswordKey], permissions: props[permissionsKey],
	}
	if s.method == "" {
		s.method = archive.NoEncryption
	}
	if s.permissions == "" {
		s.permissions = permitAll
	}
	most := passwordMost
	if s.method == archive.AES256 {
		most = passwordMostAES256
	}
	for _, key := range []string{archive.Password, ownerPasswordKey} {
		if err := passwordRefusal(key, props[key], most); err != nil {
			return lockSettings{}, err
		}
	}
	return s, nil
}

// passwordRefusal is the refusal of value as the password key, or nil. A
// password is printable ASCII, the characters every method reads the same
// way, and no longer than the method reads.
func passwordRefusal(key, value string, most int) error {
	refusal := &format.PropertyValueError{Format: "pdf", Key: key, Value: value, Hidden: true, OfTheValue: true}
	switch {
	case !printableASCII(value):
		refusal.Reason = core.Says("pdf.APasswordIsAscii", "a password is printable ASCII, and this one has another character")
		refusal.Remedy = core.Says("pdf.UseAsciiInAPassword", "Use letters, digits, spaces and punctuation from ASCII only.")
	case len(value) > most && most == passwordMost:
		refusal.Reason = core.Says("pdf.APasswordIsRead", "a reader reads %d characters of a password with this encryption, and this one has %d", core.A("Most", most), core.A("Length", len(value)))
		refusal.Remedy = core.Says("pdf.ShortenOrAes256", "Shorten it to %d characters or choose aes-256, which reads %d.", core.A("Most", most), core.A("Longest", passwordMostAES256))
	case len(value) > most:
		refusal.Reason = core.Says("pdf.APasswordIsRead", "a reader reads %d characters of a password with this encryption, and this one has %d", core.A("Most", most), core.A("Length", len(value)))
		refusal.Remedy = core.Says("pdf.ShortenThePassword", "Shorten it to %d characters.", core.A("Most", most))
	default:
		return nil
	}
	return refusal
}

// lock is a document's lock worked out once a file: the keys, the values of
// its encryption dictionary and the identifier the trailer carries.
type lock struct {
	seed     uint64
	revision int
	// key is the file key, keyLength bytes: 5, 16 or 32.
	key       []byte
	keyLength int
	id        []byte
	o, u      []byte
	oe, ue    []byte
	perms     []byte
	p         int32
}

// lockOf is the lock s asks for, nil for a document that is not locked.
func lockOf(s lockSettings, seed uint64) (*lock, error) {
	if !s.locked() {
		return nil, nil
	}
	id := derive(seed, "id")
	l := &lock{seed: seed, id: id[:16], p: permissionBits(s.permissions)}
	switch s.method {
	case rc4Bits40:
		l.revision, l.keyLength = 2, 5
	case rc4Bits128:
		l.revision, l.keyLength = 3, 16
	case archive.AES128:
		l.revision, l.keyLength = 4, 16
	case archive.AES256:
		l.revision, l.keyLength = 6, 32
		return l, l.lockWithSHA2(s.password, s.ownerOrPassword())
	default:
		return nil, core.Defect(fmt.Errorf("pdf: encryption %q is not one of the methods", s.method))
	}
	return l, l.lockWithMD5(s.password, s.ownerOrPassword())
}

// aes is whether strings and streams are encrypted with AES rather than RC4.
func (l *lock) aes() bool { return l.revision >= 4 }

// sealedLength is how long n bytes come to encrypted: as long with RC4, and
// with AES the initialisation vector and the bytes padded to a whole block,
// always at least one byte of padding. A document without a lock leaves
// them as they are.
func (l *lock) sealedLength(n int64) int64 {
	if l == nil || !l.aes() {
		return n
	}
	return 2*aesBlock + n/aesBlock*aesBlock
}

// The permission bits of ISO 32000-1 table 22.
const (
	mayPrint     = 1 << 2
	mayModify    = 1 << 3
	mayCopy      = 1 << 4
	mayAnnotate  = 1 << 5
	mayFillIn    = 1 << 8
	mayAssemble  = 1 << 10
	mayPrintWell = 1 << 11
)

// permissionBits is the P value of the permissions word: every bit set but the
// two the standard keeps clear, less what the word forbids. Extracting text
// for accessibility stays allowed even with none, as ISO 32000-2 asks of a
// writer.
func permissionBits(word string) int32 {
	forbids := map[string]uint32{
		permitAll: 0,
		noPrint:   mayPrint | mayPrintWell,
		noCopy:    mayCopy,
		noEdit:    mayModify | mayAnnotate | mayFillIn | mayAssemble,
		none:      mayPrint | mayPrintWell | mayCopy | mayModify | mayAnnotate | mayFillIn | mayAssemble,
	}[word]
	return int32(uint32(0xfffffffc) &^ forbids)
}

// dictionary is the encryption dictionary, which is never encrypted itself.
func (l *lock) dictionary() string {
	switch l.revision {
	case 2:
		return fmt.Sprintf("<</Filter/Standard/V 1/R 2/O<%X>/U<%X>/P %d>>", l.o, l.u, l.p)
	case 3:
		return fmt.Sprintf("<</Filter/Standard/V 2/R 3/Length 128/O<%X>/U<%X>/P %d>>", l.o, l.u, l.p)
	case 4:
		return fmt.Sprintf("<</Filter/Standard/V 4/R 4/Length 128/CF<</StdCF<</AuthEvent/DocOpen/CFM/AESV2/Length 16>>>>"+
			"/StmF/StdCF/StrF/StdCF/O<%X>/U<%X>/P %d>>", l.o, l.u, l.p)
	}
	return fmt.Sprintf("<</Filter/Standard/V 5/R 6/Length 256/CF<</StdCF<</AuthEvent/DocOpen/CFM/AESV3/Length 32>>>>"+
		"/StmF/StdCF/StrF/StdCF/O<%X>/U<%X>/OE<%X>/UE<%X>/P %d/Perms<%X>>>", l.o, l.u, l.oe, l.ue, l.p, l.perms)
}

// trailer is what the trailer of a locked document adds: where its encryption
// dictionary is, object number, and the identifier the keys are worked out
// from. Nothing for a document without a lock, whose trailer stays as it was.
func (l *lock) trailer(number int) string {
	if l == nil {
		return ""
	}
	return fmt.Sprintf("/Encrypt %s/ID[<%X><%X>]", ref(number), l.id, l.id)
}

// extensions is what the catalog of a document locked with AES-256 declares:
// the Adobe extension to PDF 1.7 the method came from, which a reader of 1.7
// looks for before it tries it.
func (l *lock) extensions() string {
	if l == nil || l.revision != 6 {
		return ""
	}
	return "/Extensions<</ADBE<</BaseVersion/1.7/ExtensionLevel 8>>>>"
}

// lockNotes is what the manifest says about a lock that does less than it
// looks like it does: permissions nobody is held to, because the owner
// password is the password and every reader who opens the document opens it
// as its owner.
func lockNotes(s lockSettings) []format.Note {
	if !s.locked() || s.permissions == permitAll || s.ownerOrPassword() != s.password {
		return nil
	}
	return []format.Note{{
		Code: "permissions_not_enforced",
		Detail: core.Says("pdf.PermissionsNotEnforced",
			"The owner password is the same as the password, so whoever opens the document may do everything the permissions forbid."),
	}}
}
