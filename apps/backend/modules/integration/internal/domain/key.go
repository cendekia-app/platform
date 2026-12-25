package domain

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"slices"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Data is a part of a school's records that a key opens.
type Data string

const (
	Classes    Data = "classes"
	Students   Data = "students"
	Attendance Data = "attendance"
)

const (
	livePrefix = "cdk_live_"
	testPrefix = "cdk_test_"
	// maxDays is how long a key lasts at most (FR-001).
	maxDays = 366
	// MaxKeys and MaxWebhooks keep a school's list readable.
	MaxKeys     = 20
	MaxWebhooks = 5
	shownTail   = 4
)

// Digest is what is stored of a key. A key has 256 random bits, so a plain hash cannot be turned back.
type Digest [sha256.Size]byte

// DigestOf returns false for a text that cannot be a key, so it costs no lookup.
func DigestOf(token string) (Digest, bool) {
	size := len(livePrefix) + base64.RawURLEncoding.EncodedLen(sha256.Size)
	if len(token) != size || !strings.HasPrefix(token, livePrefix) && !strings.HasPrefix(token, testPrefix) {
		return Digest{}, false
	}
	return sha256.Sum256([]byte(token)), true
}

// KeyState is where a key stands today.
type KeyState string

const (
	Waiting KeyState = "waiting"
	Active  KeyState = "active"
	Expired KeyState = "expired"
	Ended   KeyState = "ended"
)

// Step is something a person did to a key.
type Step struct {
	Account value.ID
	Staff   *value.ID // absent for somebody without a staff record
	At      time.Time
}

// Key lets one receiver read some data of one school.
type Key struct {
	ID, Unit          value.ID
	Receiver, Purpose string
	Data              []Data
	Test              bool
	Digest            Digest
	Tail              string // the last characters, to recognise a key by
	ExpiresOn         value.Date
	Asked             Step
	Approved, Ended   *Step
	LastUsedOn        *value.Date
}

// NewKey makes the key a person asks for, and its secret, which exists only in the answer.
func NewKey(k Key, today value.Date) (Key, string, error) {
	k.Receiver, k.Purpose = strings.TrimSpace(k.Receiver), strings.TrimSpace(k.Purpose)
	switch {
	case k.Receiver == "":
		return k, "", &FieldError{"body.receiver", "Tulis siapa yang menerima data"}
	case k.Purpose == "":
		return k, "", &FieldError{"body.purpose", "Tulis untuk apa datanya dipakai"}
	case len(k.Data) == 0:
		return k, "", &FieldError{"body.data", "Pilih data yang boleh dibaca"}
	case !k.ExpiresOn.After(today):
		return k, "", &FieldError{"body.expiresOn", "Pilih tanggal setelah hari ini"}
	case k.ExpiresOn.After(today.AddDays(maxDays)):
		return k, "", &FieldError{"body.expiresOn", "Kunci berlaku paling lama satu tahun"}
	}
	k.Data = slices.Clone(k.Data)
	slices.Sort(k.Data)
	k.Data = slices.Compact(k.Data)
	secret := secretOf(k.Test)
	k.Digest, _ = DigestOf(secret)
	k.Tail = secret[len(secret)-shownTail:]
	return k, secret, nil
}

func secretOf(test bool) string {
	var random [sha256.Size]byte
	_, _ = rand.Read(random[:]) // never fails
	prefix := livePrefix
	if test {
		prefix = testPrefix
	}
	return prefix + base64.RawURLEncoding.EncodeToString(random[:])
}

// StateOn tells whether the key works. A test key reads no school, so nobody has to approve it (FR-005).
func (k Key) StateOn(today value.Date) KeyState {
	switch {
	case k.Ended != nil:
		return Ended
	case today.After(k.ExpiresOn):
		return Expired
	case k.Approved == nil && !k.Test:
		return Waiting
	default:
		return Active
	}
}

// Opens returns ErrLacksData unless the key was given for data.
func (k Key) Opens(data Data) error {
	if !slices.Contains(k.Data, data) {
		return ErrLacksData
	}
	return nil
}

// Approve lets the key work. Whoever asked for it cannot approve it (FR-002).
func (k Key) Approve(by Step, today value.Date) (Key, error) {
	if k.StateOn(today) != Waiting {
		return k, ErrDecided
	}
	if by.Account == k.Asked.Account {
		return k, ErrSamePerson
	}
	k.Approved = &by
	return k, nil
}

// End stops the key for good. It also refuses a request that waits.
func (k Key) End(by Step) (Key, error) {
	if k.Ended != nil {
		return k, ErrDecided
	}
	k.Ended = &by
	return k, nil
}

// SameRequest tells whether two requests ask for the same key.
func (k Key) SameRequest(o Key) bool {
	return k.Receiver == o.Receiver && k.Purpose == o.Purpose && k.Test == o.Test && k.ExpiresOn == o.ExpiresOn &&
		k.Asked.Account == o.Asked.Account && slices.Equal(k.Data, o.Data)
}

// Unused tells whether the answer with the secret may still have been lost on its way.
func (k Key) Unused() bool { return k.LastUsedOn == nil && k.Approved == nil && k.Ended == nil }

// Call is one answered request with a live key.
type Call struct {
	At           time.Time
	Operation    string
	Status       int32
	Milliseconds int32
}
