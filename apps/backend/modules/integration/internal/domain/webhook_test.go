package domain

import (
	"encoding/json"
	"errors"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// BR-003: what an address may look like.
func TestCheckAddress(t *testing.T) {
	t.Parallel()
	for _, good := range []string{"https://belajar.contoh.sch.id/hook", "https://contoh.id", "https://contoh.id:443/a?b=c", "https://Contoh.ID./x"} {
		if err := CheckAddress(good); err != nil {
			t.Errorf("%s: %v", good, err)
		}
	}
	for _, bad := range []string{
		"", "contoh.id", "http://contoh.id", "ftp://contoh.id", "https://contoh.id:8443/", "https://user:pass@contoh.id/", "https://contoh.id/#x", "https://",
		"https://localhost/", "https://127.0.0.1/", "https://[::1]/", "https://10.0.0.1/", "https://169.254.169.254/latest", "https://metadata.google.internal/",
		"https://printer.local/", "https://server.lan/", "https://api.localhost/", "https://1.0.0.127.in-addr.arpa/", "https://contoh.id/" + strings.Repeat("a", MaxAddress),
	} {
		if err := CheckAddress(bad); !errors.Is(err, ErrAddress) {
			t.Errorf("%s: %v", bad, err)
		}
	}
}

// AC-009: where a name may lead.
func TestPublicAddress(t *testing.T) {
	t.Parallel()
	for ip, public := range map[string]bool{
		"8.8.8.8": true, "2606:4700:4700::1111": true, "::ffff:8.8.8.8": true,
		"127.0.0.1": false, "::1": false, "::ffff:127.0.0.1": false, "10.1.2.3": false, "172.16.0.1": false, "192.168.1.1": false, "fd00::1": false,
		"169.254.169.254": false, "fe80::1": false, "fe80::1%eth0": false, "100.64.0.1": false, "0.0.0.0": false, "0.1.2.3": false, "::": false, "224.0.0.1": false,
		"ff02::1": false, "255.255.255.255": false, "240.0.0.1": false, "198.18.0.1": false, "192.0.2.1": false, "2001:db8::1": false,
		"64:ff9b::7f00:1": false, "2002:7f00:1::": false, "fec0::1": false,
	} {
		if got := PublicAddress(netip.MustParseAddr(ip)); got != public {
			t.Errorf("%s public = %v", ip, got)
		}
	}
}

func TestNewWebhookNeedsAnEvent(t *testing.T) {
	t.Parallel()
	w, secret, err := NewWebhook(Webhook{Address: "https://contoh.id", Events: []EventType{StudentStatusChanged, StudentCreated, StudentCreated}})
	if err != nil || !w.On || len(w.Events) != 2 || !strings.HasPrefix(secret, "whsec_") {
		t.Fatalf("%+v %q %v", w, secret, err)
	}
	_, _, err = NewWebhook(Webhook{Address: "https://contoh.id"})
	if _, ok := errors.AsType[*FieldError](err); !ok {
		t.Errorf("no events: %v", err)
	}
}

// AC-008 (FR-009): eight tries, then it is over.
func TestTriedFollowsTheSchedule(t *testing.T) {
	t.Parallel()
	now := time.Date(2027, 2, 12, 3, 0, 0, 0, time.UTC)
	x := AboutStudent(StudentCreated, now, value.NewID(), nil)
	for i, wait := range []time.Duration{time.Minute, 5 * time.Minute, 30 * time.Minute, 2 * time.Hour, 6 * time.Hour, 12 * time.Hour, 24 * time.Hour} {
		x = x.Tried(500, now)
		if x.Outcome != Pending || x.NextAt != now.Add(wait) || x.Attempts != int32(i+1) { //nolint:gosec // seven rows
			t.Fatalf("after try %d: %+v", i+1, x)
		}
	}
	if done := x.Tried(204, now); done.Outcome != Delivered || done.Status != 204 {
		t.Errorf("a late success: %+v", done)
	}
	if x = x.Tried(0, now); x.Outcome != Undone || x.Attempts != 8 {
		t.Errorf("the last failure: %+v", x)
	}
	for _, status := range []int32{0, 199, 301, 404} {
		if test := (Delivery{Type: WebhookTest, Outcome: Pending}).Tried(status, now); test.Outcome != Undone {
			t.Errorf("a test message with %d is tried again", status)
		}
	}
}

// FR-008: a message holds IDs and nothing else, and keeps its ID.
func TestBodyHoldsOnlyIDs(t *testing.T) {
	t.Parallel()
	student, class := value.NewID(), value.NewID()
	x := AboutStudent(StudentClassChanged, time.Date(2027, 2, 12, 3, 0, 0, 5, time.UTC), student, &class)
	x.ID = value.NewID()
	raw, err := x.Body()
	if err != nil {
		t.Fatal(err)
	}
	want := `{"id":"msg_` + strings.ReplaceAll(x.ID.String(), "-", "") + `","type":"student.class_changed","createdAt":"2027-02-12T03:00:00Z","data":{"studentId":"` + student.String() + `","classGroupId":"` + class.String() + `"}}`
	if string(raw) != want {
		t.Errorf("body = %s\nwant   %s", raw, want)
	}
	if left := AboutStudent(StudentClassChanged, x.CreatedAt, student, nil); json.Valid(left.Data) && strings.Contains(string(left.Data), "classGroupId") {
		t.Errorf("a student without a class: %s", left.Data)
	}
}

// The example of the Standard Webhooks libraries, so any of them can check our signature.
func TestSignFollowsStandardWebhooks(t *testing.T) {
	t.Parallel()
	got, err := Sign("whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw", "msg_p5jXN8AQM9LWM0D4loKWxJek", time.Unix(1614265330, 0), []byte(`{"test": 2432232314}`))
	if want := "v1,g0hM9SsE+OTPJTGt/tmIKtSyZlE3uFJELVlNIOLJ1OE="; err != nil || got != want {
		t.Errorf("signature = %s, %v, want %s", got, err, want)
	}
	if _, err := Sign("whsec_%%%", "msg", time.Unix(0, 0), nil); !errors.Is(err, ErrUnavailable) {
		t.Errorf("a broken secret: %v", err)
	}
}
