package domain

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// EventType is what a message is about.
type EventType string

const (
	StudentCreated       EventType = "student.created"
	StudentStatusChanged EventType = "student.status_changed"
	StudentClassChanged  EventType = "student.class_changed"
	WebhookTest          EventType = "webhook.test"
)

const (
	secretPrefix = "whsec_"
	secretBytes  = 32
	// MaxAddress is the longest address of a webhook.
	MaxAddress = 500
)

// Webhook is an address that gets a message for each chosen event.
type Webhook struct {
	ID        value.ID
	Address   string
	Events    []EventType
	On        bool
	Failed    bool // stopped by itself after the last try (FR-009)
	Retrying  bool // a message failed and waits for its next try
	CreatedAt time.Time
}

// NewWebhook checks the address and returns the webhook with its signing secret.
func NewWebhook(w Webhook) (Webhook, string, error) {
	if err := CheckAddress(w.Address); err != nil {
		return w, "", err
	}
	if len(w.Events) == 0 {
		return w, "", &FieldError{"body.events", "Pilih kejadian yang dikirim"}
	}
	w.Events = slices.Clone(w.Events)
	slices.Sort(w.Events)
	w.Events, w.On = slices.Compact(w.Events), true
	var random [secretBytes]byte
	_, _ = rand.Read(random[:]) // never fails
	return w, secretPrefix + base64.StdEncoding.EncodeToString(random[:]), nil
}

// CheckAddress accepts https with a public name on the standard port (BR-003). Where the name leads is checked when connecting.
func CheckAddress(address string) error {
	u, err := url.Parse(address)
	if err != nil || len(address) > MaxAddress || u.Scheme != "https" || u.User != nil || u.Fragment != "" || u.Port() != "" && u.Port() != "443" {
		return ErrAddress
	}
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if _, err := netip.ParseAddr(host); err == nil || !strings.Contains(host, ".") {
		return ErrAddress
	}
	for _, private := range []string{".local", ".internal", ".localhost", ".lan", ".home", ".arpa"} {
		if strings.HasSuffix(host, private) {
			return ErrAddress
		}
	}
	return nil
}

// closedNetworks are the special ranges that netip does not already call private, loopback, link-local or multicast.
var closedNetworks = func() []netip.Prefix {
	texts := []string{
		"0.0.0.0/8", "100.64.0.0/10", "192.0.0.0/24", "192.0.2.0/24", "192.88.99.0/24", "198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24", "240.0.0.0/4",
		"64:ff9b::/96", "64:ff9b:1::/48", "100::/64", "2001::/23", "2001:db8::/32", "2002::/16", "3fff::/20", "5f00::/16", "fec0::/10",
	}
	out := make([]netip.Prefix, len(texts))
	for i, p := range texts {
		out[i] = netip.MustParsePrefix(p)
	}
	return out
}()

// PublicAddress tells whether a message may go to ip. Our own network, other private ones and cloud metadata may not.
func PublicAddress(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.Zone() != "" {
		return false
	}
	return !slices.ContainsFunc(closedNetworks, func(p netip.Prefix) bool { return p.Contains(ip) })
}

// Outcome is how a delivery stands.
type Outcome string

const (
	Pending   Outcome = "pending"
	Delivered Outcome = "delivered"
	Undone    Outcome = "failed"
)

// Delivery is one message to one webhook.
type Delivery struct {
	ID, Webhook value.ID
	Type        EventType
	CreatedAt   time.Time
	Data        json.RawMessage // IDs only (FR-008)
	Attempts    int32
	Status      int32 // the last HTTP status, 0 without an answer
	Outcome     Outcome
	NextAt      time.Time // while pending
}

// AboutStudent is a message that names a student, and the class the student is in now if the message is about that (FR-008).
func AboutStudent(kind EventType, at time.Time, student value.ID, class *value.ID) Delivery {
	data, _ := json.Marshal(struct { //nolint:errchkjson // two IDs
		StudentID    value.ID  `json:"studentId"`
		ClassGroupID *value.ID `json:"classGroupId,omitempty"`
	}{student, class})
	return Delivery{Type: kind, CreatedAt: at, Data: data, Outcome: Pending, NextAt: at}
}

// waits are the pauses before each further try (FR-009).
var waits = [...]time.Duration{time.Minute, 5 * time.Minute, 30 * time.Minute, 2 * time.Hour, 6 * time.Hour, 12 * time.Hour, 24 * time.Hour}

// Tried records the answer to an attempt. A delivery without an attempt left has failed for good.
func (x Delivery) Tried(status int32, now time.Time) Delivery {
	x.Attempts++
	x.Status = status
	switch {
	case status >= 200 && status < 300:
		x.Outcome = Delivered
	case x.Type == WebhookTest || int(x.Attempts) > len(waits):
		x.Outcome = Undone
	default:
		x.NextAt = now.Add(waits[x.Attempts-1])
	}
	return x
}

// MessageID stays the same on every try, so a receiver recognises a repeat (NFR-005).
func (x Delivery) MessageID() string { return "msg_" + strings.ReplaceAll(x.ID.String(), "-", "") }

// Body is the message as it is signed and sent.
func (x Delivery) Body() ([]byte, error) {
	raw, err := json.Marshal(struct {
		ID        string          `json:"id"`
		Type      EventType       `json:"type"`
		CreatedAt time.Time       `json:"createdAt"`
		Data      json.RawMessage `json:"data"`
	}{x.MessageID(), x.Type, x.CreatedAt.UTC().Truncate(time.Second), x.Data})
	if err != nil {
		return nil, fmt.Errorf("write message: %w", err)
	}
	return raw, nil
}

// Sign returns the webhook-signature header of Standard Webhooks.
func Sign(secret, id string, at time.Time, body []byte) (string, error) {
	key, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(secret, secretPrefix))
	if err != nil {
		return "", ErrUnavailable
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(id + "." + strconv.FormatInt(at.Unix(), 10) + "."))
	mac.Write(body)
	return "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil)), nil
}
