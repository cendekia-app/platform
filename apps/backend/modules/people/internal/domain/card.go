package domain

import (
	"crypto/rand"
	"encoding/base32"
	"errors"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Who a card belongs to.
const (
	CardStudent = "student"
	CardStaff   = "staff"
)

// HolderLeft is why the card of somebody who left no longer works. It is read from the holder and never stored.
const HolderLeft = "holder_left"

var (
	ErrCardsOff    = errors.New("people: cards are not switched on for this unit")
	ErrCardBlocked = errors.New("people: the card is already blocked")
	ErrHolderLeft  = errors.New("people: the card holder has left the unit")
)

// Card identifies one student or staff member by a random code. Scanning it moves no money and opens nothing.
type Card struct {
	ID, Holder      value.ID
	Kind, Code      string
	Blocked         string // why it no longer works; empty while it does
	Replaces        *value.ID
	IssuedAt        time.Time
	Version         int32
	Issued, HasLeft bool // Issued: created by this call
}

// Reason tells why the card does not work, or "" while it does.
func (c Card) Reason() string {
	if c.Blocked == "" && c.HasLeft {
		return HolderLeft
	}
	return c.Blocked
}

// CanBlock refuses an old version and a card that is blocked already.
func (c Card) CanBlock(version int32) error {
	switch {
	case c.Version != version:
		return ErrVersionMismatch
	case c.Blocked != "":
		return ErrCardBlocked
	}
	return nil
}

// NewCardCode is 130 random bits in 26 characters, without the padding of the last byte.
func NewCardCode() string {
	var raw [17]byte
	_, _ = rand.Read(raw[:]) // never fails: crypto/rand aborts the program instead
	return base32.StdEncoding.EncodeToString(raw[:])[:26]
}

var (
	ErrChipTaken  = errors.New("people: duplicate chip binding")
	ErrChipReused = errors.New("people: reused chip key")
)
