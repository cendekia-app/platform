package domain

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"strings"
)

// The code uses digits and capitals without I, L, O and U, so nobody mistakes one for another.
var codeText = base32.NewEncoding("0123456789ABCDEFGHJKMNPQRSTVWXYZ").WithPadding(base32.NoPadding)

const codeLength = 16

// Digest stands for a secret in the database. It cannot be read back.
type Digest = [sha256.Size]byte

// NewCode returns 80 random bits as a family can copy them: XXXX-XXXX-XXXX-XXXX.
func NewCode() (string, Digest) {
	var secret [codeLength * 5 / 8]byte
	_, _ = rand.Read(secret[:]) // never fails; the runtime stops the program instead
	plain := codeText.EncodeToString(secret[:])
	parts := []string{plain[:4], plain[4:8], plain[8:12], plain[12:]}
	return strings.Join(parts, "-"), sha256.Sum256([]byte(plain))
}

// CodeDigest reads a code as somebody typed it. It is false when no code looks like this.
func CodeDigest(typed string) (Digest, bool) {
	plain := strings.NewReplacer("-", "", " ", "", "O", "0", "I", "1", "L", "1").Replace(strings.ToUpper(typed))
	if _, err := codeText.DecodeString(plain); err != nil || len(plain) != codeLength {
		return Digest{}, false
	}
	return sha256.Sum256([]byte(plain)), true
}
