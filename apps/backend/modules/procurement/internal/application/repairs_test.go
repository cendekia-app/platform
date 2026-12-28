package application

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/procurement/internal/domain"
)

func TestRepairReport(t *testing.T) {
	r := &register{}
	s := Service{School: testSchool{by: Caller{Actor: d.Actor{Staff: value.NewID(), Account: value.NewID()}}}, Store: r}
	for _, tc := range []struct {
		issue        string
		fail, replay bool
		want         error
	}{
		{"  ", false, false, d.ErrInvalid},
		{"Pintu rusak", true, false, d.ErrUnavailable},
		{"Pintu rusak", false, false, nil},
		{"Pintu rusak", false, true, nil},
		{"Kipas rusak", false, false, d.ErrKey},
	} {
		r.failAudit = tc.fail
		_, replay, err := s.Write(t.Context(), Command{Action: ReportRepair, Key: "same", Body: d.RepairReport{Place: "Aula", Issue: tc.issue}})
		if !errors.Is(err, tc.want) || replay != tc.replay {
			t.Fatalf("report: %v replay %v", err, replay)
		}
	}
}

func TestRepairJPEG(t *testing.T) {
	for _, width := range []int{16, 1601} {
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, image.NewGray(image.Rect(0, 0, width, 10)), nil); err != nil {
			t.Fatal(err)
		}
		input := append(buf.Bytes(), []byte("private metadata")...)
		out, err := sanitizePhoto(input)
		if width > 1600 {
			if !errors.Is(err, d.ErrPhoto) {
				t.Fatal("accepted oversized dimensions")
			}
		} else if err != nil || bytes.Contains(out, []byte("metadata")) {
			t.Fatal("failed to sanitize image")
		}
	}
}
