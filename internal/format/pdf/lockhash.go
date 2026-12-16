package pdf

// The algorithms of the standard security handler that turn passwords into
// keys and into the values of the encryption dictionary: Algorithms 2 to 5 of
// ISO 32000-1 for RC4 and AES-128, and 2.A, 2.B, 8, 9 and 10 of ISO 32000-2
// for AES-256. All of them from the standard library.

import (
	"crypto/aes"
	"crypto/cipher"
	// MD5 and RC4 are not a choice here. The standard security handler of
	// ISO 32000-1 derives every key of its RC4 and AES-128 methods with MD5,
	// and the RC4 methods are RC4 - a document written with anything else is
	// one no reader opens. A locked document here is a fixture for a test,
	// never protection, and README.md says so. Every use goes through md5Of
	// and rc4Cipher, so each is excused once.
	//nolint:gosec // G501: ISO 32000-1 specifies MD5 for the keys of a locked PDF
	"crypto/md5"
	//nolint:gosec // G503: the rc4-40 and rc4-128 methods of ISO 32000-1 are RC4
	"crypto/rc4"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/binary"
	"fmt"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

const aesBlock = aes.BlockSize

// passwordPadding is the 32 bytes a password up to AES-128 is padded with,
// from Algorithm 2 step a.
var passwordPadding = []byte{
	0x28, 0xbf, 0x4e, 0x5e, 0x4e, 0x75, 0x8a, 0x41, 0x64, 0x00, 0x4e, 0x56, 0xff, 0xfa, 0x01, 0x08,
	0x2e, 0x2e, 0x00, 0xb6, 0xd0, 0x68, 0x3e, 0x80, 0x2f, 0x0c, 0xa9, 0xfe, 0x64, 0x53, 0x69, 0x7a,
}

// padded is password as the RC4 and AES-128 methods read it: 32 bytes, the
// padding after it. readLock refused a longer one.
func padded(password string) []byte {
	out := append(make([]byte, 0, len(passwordPadding)), password...)
	return append(out, passwordPadding[:len(passwordPadding)-len(out)]...)
}

// derive is 32 bytes for purpose worked out from the seed of a file and the
// numbers that tell one use from another - an object and a string in it.
func derive(seed uint64, purpose string, numbers ...int) [32]byte {
	h := sha256.New()
	var n [8]byte
	binary.BigEndian.PutUint64(n[:], seed)
	h.Write(n[:])
	h.Write([]byte(purpose))
	for _, k := range numbers {
		binary.BigEndian.PutUint64(n[:], uint64(k))
		h.Write(n[:])
	}
	var out [32]byte
	h.Sum(out[:0])
	return out
}

// rc4Cipher is RC4 under key, the one place RC4 is set up.
func rc4Cipher(key []byte) (*rc4.Cipher, error) {
	c, err := rc4.NewCipher(key) //nolint:gosec // G405: see the import - the format specifies it
	if err != nil {
		return nil, core.Defect(fmt.Errorf("pdf: an RC4 key of %d B is refused: %w", len(key), err))
	}
	return c, nil
}

// rc4Rounds is data encrypted with RC4 under key, then rounds times more
// under key with every byte XORed with the round, as Algorithms 3 and 5 do.
func rc4Rounds(key, data []byte, rounds int) ([]byte, error) {
	out := append([]byte(nil), data...)
	turned := make([]byte, len(key))
	for i := 0; i <= rounds; i++ {
		for j := range key {
			turned[j] = key[j] ^ byte(i)
		}
		c, err := rc4Cipher(turned)
		if err != nil {
			return nil, err
		}
		c.XORKeyStream(out, out)
	}
	return out, nil
}

// lockWithMD5 works out the RC4 and AES-128 lock: O from the passwords
// (Algorithm 3), the file key from the password, O, P and the identifier
// (Algorithm 2), and U from the key (Algorithms 4 and 5).
func (l *lock) lockWithMD5(password, owner string) error {
	// From revision 3 on, every hash is taken 50 times more and every RC4
	// pass 19 times more.
	strengthened, rounds := 0, 0
	if l.revision >= 3 {
		strengthened, rounds = 50, 19
	}
	ownerKey := md5Of(padded(owner))
	for range strengthened {
		ownerKey = md5Of(ownerKey)
	}
	var err error
	if l.o, err = rc4Rounds(ownerKey[:l.keyLength], padded(password), rounds); err != nil {
		return err
	}

	var p [4]byte
	binary.LittleEndian.PutUint32(p[:], uint32(l.p))
	key := md5Of(padded(password), l.o, p[:], l.id)
	for range strengthened {
		key = md5Of(key[:l.keyLength])
	}
	l.key = key[:l.keyLength]

	if l.revision == 2 {
		l.u, err = rc4Rounds(l.key, passwordPadding, 0)
		return err
	}
	u, err := rc4Rounds(l.key, md5Of(passwordPadding, l.id), rounds)
	// The last 16 bytes of U are arbitrary, and zero says so.
	l.u = append(u, make([]byte, 16)...)
	return err
}

// lockWithSHA2 works out the AES-256 lock: the file key from the seed, U and
// UE from the password (Algorithm 8), O and OE from the owner password and U
// (Algorithm 9), and Perms (Algorithm 10). Four hashes of Algorithm 2.B,
// about 3 ms a file (2026-12-16, docs/PDF-PR2-2026-12-15.md section 12.3).
func (l *lock) lockWithSHA2(password, owner string) error {
	key := derive(l.seed, "key")
	l.key = key[:]
	salts := derive(l.seed, "salts")
	userCheck, userKey, ownerCheck, ownerKey := salts[0:8], salts[8:16], salts[16:24], salts[24:32]

	var err error
	if l.u, l.ue, err = sealedBy([]byte(password), userCheck, userKey, nil, l.key); err != nil {
		return err
	}
	if l.o, l.oe, err = sealedBy([]byte(owner), ownerCheck, ownerKey, l.u, l.key); err != nil {
		return err
	}

	var perms [aesBlock]byte
	binary.LittleEndian.PutUint32(perms[:4], uint32(l.p))
	copy(perms[4:], []byte{0xff, 0xff, 0xff, 0xff, 'T', 'a', 'd', 'b'})
	tail := derive(l.seed, "perms")
	copy(perms[12:], tail[:4])
	block, err := aes.NewCipher(l.key)
	if err != nil {
		return core.Defect(fmt.Errorf("pdf: the file key of %d B is refused: %w", len(l.key), err))
	}
	block.Encrypt(perms[:], perms[:])
	l.perms = perms[:]
	return nil
}

// sealedBy is the pair one password puts in the dictionary of an AES-256
// lock: the hash it is checked against followed by both salts (U or O), and
// the file key encrypted under a hash of it (UE or OE). extra is U for the
// owner's pair and nothing for the user's.
func sealedBy(password, check, salt, extra, key []byte) (value, wrapped []byte, err error) {
	hash, err := hash2B(password, check, extra)
	if err != nil {
		return nil, nil, err
	}
	kek, err := hash2B(password, salt, extra)
	if err != nil {
		return nil, nil, err
	}
	wrapped, err = wrapKey(kek, key)
	return append(append(hash, check...), salt...), wrapped, err
}

// wrapKey is key encrypted under kek with AES-256 and no initialisation
// vector, which is how UE and OE carry the file key.
func wrapKey(kek, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(kek)
	if err != nil {
		return nil, core.Defect(fmt.Errorf("pdf: a key of %d B is refused: %w", len(kek), err))
	}
	out := make([]byte, len(key))
	// Algorithms 8 and 9 say no initialisation vector, which is one of zeros.
	//nolint:gosec // G407: ISO 32000-2 encrypts UE and OE with a vector of zeros
	cipher.NewCBCEncrypter(block, make([]byte, aesBlock)).CryptBlocks(out, key)
	return out, nil
}

// hash2B is Algorithm 2.B of ISO 32000-2: rounds of AES-128 and SHA-2 over
// the password, the key so far and extra, at least 64 of them and as many
// more as the last byte of the last round asks for.
func hash2B(password, salt, extra []byte) ([]byte, error) {
	first := sha256.Sum256(append(append(append([]byte(nil), password...), salt...), extra...))
	k := first[:]
	var e []byte
	for round := 0; round < 64 || int(e[len(e)-1]) > round-32; round++ {
		once := append(append(append([]byte(nil), password...), k...), extra...)
		k1 := make([]byte, 0, 64*len(once))
		for range 64 {
			k1 = append(k1, once...)
		}
		block, err := aes.NewCipher(k[:16])
		if err != nil {
			return nil, core.Defect(fmt.Errorf("pdf: an AES-128 key of 16 B is refused: %w", err))
		}
		e = make([]byte, len(k1))
		cipher.NewCBCEncrypter(block, k[16:32]).CryptBlocks(e, k1)
		k = sha2Of(e)
	}
	return k[:32], nil
}

// sha2Of is the SHA-2 of e that Algorithm 2.B picks by the first 16 bytes of
// e taken as a number modulo 3 - the sum of the bytes modulo 3, because 256
// is 1 modulo 3.
func sha2Of(e []byte) []byte {
	sum := 0
	for _, b := range e[:16] {
		sum += int(b)
	}
	switch sum % 3 {
	case 0:
		h := sha256.Sum256(e)
		return h[:]
	case 1:
		h := sha512.Sum384(e)
		return h[:]
	}
	h := sha512.Sum512(e)
	return h[:]
}

// md5Of is the MD5 of parts one after another, the one place MD5 is taken.
func md5Of(parts ...[]byte) []byte {
	h := md5.New() //nolint:gosec // G401: see the import - the format specifies it
	for _, p := range parts {
		h.Write(p)
	}
	return h.Sum(nil)
}
