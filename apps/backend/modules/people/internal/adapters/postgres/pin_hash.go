package postgres

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"strings"

	"golang.org/x/crypto/argon2"
)

const pinPrefix = "$argon2id$v=19$m=65536,t=3,p=4$"

func pinKey(pin string, pepper [32]byte, salt []byte) []byte {
	mac := hmac.New(sha256.New, pepper[:])
	mac.Write([]byte(pin))
	return argon2.IDKey(mac.Sum(nil), salt, 3, 65536, 4, 32)
}

func HashPIN(pin string, pepper [32]byte) string {
	salt := make([]byte, 16)
	rand.Read(salt)
	enc := base64.RawStdEncoding.EncodeToString
	return pinPrefix + enc(salt) + "$" + enc(pinKey(pin, pepper, salt))
}

func CheckPIN(hash, pin string, pepper [32]byte) bool {
	rest, ok := strings.CutPrefix(hash, pinPrefix)
	if !ok {
		return false
	}
	salt, key, ok := strings.Cut(rest, "$")
	if !ok {
		return false
	}
	raw, err := base64.RawStdEncoding.DecodeString(salt)
	if err != nil || len(raw) != 16 {
		return false
	}
	want, err := base64.RawStdEncoding.DecodeString(key)
	return err == nil && len(want) == 32 && hmac.Equal(want, pinKey(pin, pepper, raw))
}
