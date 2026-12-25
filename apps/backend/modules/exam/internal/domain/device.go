package domain

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/big"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// The words both sides mix in, so a signature or key made for something else never fits here.
const (
	signedFor = "cendekia-exam-1"
	sealedFor = "cendekia-exam-seal-1"
)

// Device is what a browser tab shows with every request: its public key and a signature only that tab can make, because
// the browser never gives the private key away. A copied session is therefore worth nothing on another computer.
type Device struct{ Key, Signature []byte }

// Prove checks that the device signed exactly these words, and returns its ID: a digest of its key.
func (x Device) Prove(words ...string) (value.ID, error) {
	key, err := ecdsa.ParseUncompressedPublicKey(elliptic.P256(), x.Key)
	if err != nil || len(x.Signature) != 64 {
		return value.ID{}, ErrDevice
	}
	sum := sha256.Sum256([]byte(signedFor + "\n" + strings.Join(words, "\n")))
	if !ecdsa.Verify(key, sum[:], new(big.Int).SetBytes(x.Signature[:32]), new(big.Int).SetBytes(x.Signature[32:])) {
		return value.ID{}, ErrDevice
	}
	digest := sha256.Sum256(x.Key)
	id := value.ID(digest[:16])
	id[6], id[8] = id[6]&0x0f|0x80, id[8]&0x3f|0x80 // UUIDv8
	return id, nil
}

// Sealed is something only one browser tab can read. Data starts with its nonce.
type Sealed struct{ Key, Data []byte }

// Seal encrypts for the holder of a P-256 key that lives as long as the page. About names the exam, so what was sealed
// for one never opens as another.
func Seal(plain, to []byte, about string) (Sealed, error) {
	theirs, err := ecdh.P256().NewPublicKey(to)
	if err != nil {
		return Sealed{}, ErrDevice
	}
	mine, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return Sealed{}, fmt.Errorf("make sealing key: %w", err)
	}
	shared, err := mine.ECDH(theirs)
	if err != nil {
		return Sealed{}, ErrDevice
	}
	key, err := hkdf.Key(sha256.New, shared, nil, sealedFor, 32)
	if err != nil {
		return Sealed{}, fmt.Errorf("derive sealing key: %w", err)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return Sealed{}, fmt.Errorf("make cipher: %w", err)
	}
	box, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return Sealed{}, fmt.Errorf("make cipher: %w", err)
	}
	return Sealed{Key: mine.PublicKey().Bytes(), Data: box.Seal(nil, nil, plain, []byte(about))}, nil //nolint:gosec // This cipher makes its own random nonce and wants none.
}

// Trace is the number behind the hidden mark on the screen of one pupil. Without the seed nobody can tell it, not even
// for a classmate.
func Trace(sitting value.ID, seed int32) int32 {
	sum := sha256.Sum256(fmt.Appendf(nil, "trace %s %d", sitting, seed))
	return int32(binary.BigEndian.Uint32(sum[:4]) >> 1) //nolint:gosec // 31 bits.
}
