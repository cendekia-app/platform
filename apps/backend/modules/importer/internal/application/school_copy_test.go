package application

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/export"
	"github.com/cendekia-app/platform/apps/backend/kernel/job"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type fakeRecords struct {
	rows  map[string][][]any
	books error
	reads []string
}

func (f *fakeRecords) Snapshot(_ context.Context, read func(Reader) error) error { return read(f) }
func (f *fakeRecords) Check(context.Context, export.Check) error {
	f.reads = append(f.reads, "check")
	return f.books
}

func (f *fakeRecords) Read(_ context.Context, d export.Dataset, head func([]string) error, yield func([]any) error) error {
	f.reads = append(f.reads, d.Name)
	if err := head([]string{"ID", "Nama", "Nominal (Rp)"}); err != nil {
		return err
	}
	for _, row := range f.rows[d.Name] {
		if err := yield(row); err != nil {
			return err
		}
	}
	return nil
}

func copyOf(records *fakeRecords) *SchoolCopy {
	return &SchoolCopy{
		Records: records, Clock: value.FixedClock{T: time.Date(2026, 12, 24, 3, 0, 0, 0, time.UTC)},
		Datasets: []export.Dataset{{Name: "tabungan", Title: "Tabungan"}, {Name: "siswa", Title: "Siswa"}},
		Checks:   []export.Check{{Name: "books"}},
		On:       func(context.Context) (bool, error) { return true, nil },
	}
}

// TestSchoolCopyArchive covers 0050 AC-001: readable files, their counts and sums, and no formulas.
func TestSchoolCopyArchive(t *testing.T) {
	unit := value.NewID()
	records := &fakeRecords{rows: map[string][][]any{"siswa": {{"a", `=HYPERLINK("x")`, nil}}, "tabungan": {{"b", "Budi", int64(-5000)}, {"c", nil, int64(0)}}}}
	file, err := copyOf(records).Write(tenancy.With(t.Context(), tenancy.Scope{Unit: unit}), ExportRequest{Format: "zip", Delimiter: "semicolon"})
	if err != nil {
		t.Fatal(err)
	}
	if file.Count != 3 || !slices.Equal(file.Parts, []string{"data/siswa.csv", "data/tabungan.csv"}) || !slices.Equal(records.reads, []string{"check", "siswa", "tabungan"}) {
		t.Fatalf("%d rows in %v after %v", file.Count, file.Parts, records.reads)
	}
	z, err := zip.NewReader(bytes.NewReader(file.Data), int64(len(file.Data)))
	if err != nil {
		t.Fatal(err)
	}
	contents := map[string]string{}
	for _, f := range z.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		raw, err := io.ReadAll(r)
		if err != nil {
			t.Fatal(err)
		}
		contents[f.Name] = string(raw)
	}
	if want := "\ufeff\"ID\";\"Nama\";\"Nominal (Rp)\"\r\n\"a\";\"'=HYPERLINK(\"\"x\"\")\";\"\"\r\n"; contents["data/siswa.csv"] != want {
		t.Errorf("siswa: %q", contents["data/siswa.csv"])
	}
	if !strings.HasSuffix(contents["data/tabungan.csv"], "\"b\";\"Budi\";-5000\r\n\"c\";\"\";0\r\n") {
		t.Errorf("tabungan: %q", contents["data/tabungan.csv"])
	}
	var about manifest
	if err := json.Unmarshal([]byte(contents["manifest.json"]), &about); err != nil {
		t.Fatal(err)
	}
	if about.SchoolID != unit || about.TakenAt != "2026-12-24T03:00:00Z" || len(about.Files) != 2 {
		t.Fatalf("manifest %+v", about)
	}
	for _, f := range about.Files {
		if sum := sha256.Sum256([]byte(contents[f.File])); hex.EncodeToString(sum[:]) != f.SHA256 {
			t.Errorf("%s does not match its sum", f.File)
		}
	}
	if !strings.Contains(contents["BACA-DULU.txt"], "4 angka terakhir") || !strings.Contains(contents["daftar-isi.csv"], `"data/siswa.csv";"Siswa";1;"ID"`) {
		t.Error("the archive does not explain itself")
	}
}

func TestSchoolCopyRefusals(t *testing.T) {
	c := copyOf(&fakeRecords{books: export.ErrMismatch})
	if _, err := c.Write(t.Context(), ExportRequest{Format: "zip"}); !errors.Is(err, export.ErrMismatch) {
		t.Errorf("books that disagree: %v", err)
	}
	if records := c.Records.(*fakeRecords); len(records.reads) != 1 { //nolint:forcetypeassert // set above
		t.Errorf("read %v before the books agreed", records.reads)
	}
	if err := c.Ready(t.Context(), ExportRequest{Format: "csv"}); !errors.Is(err, ErrFilter) {
		t.Errorf("csv: %v", err)
	}
	c.On = func(context.Context) (bool, error) { return false, nil }
	if err := c.Ready(t.Context(), ExportRequest{Format: "zip"}); !errors.Is(err, ErrCopyOff) {
		t.Errorf("switched off: %v", err)
	}
	c = copyOf(&fakeRecords{rows: map[string][][]any{"siswa": {{[]byte("sealed"), nil, nil}}}})
	if _, err := c.Write(t.Context(), ExportRequest{Format: "zip"}); !errors.Is(err, ErrType) {
		t.Errorf("sealed bytes: %v", err)
	}
}

type fakeExports struct {
	ExportStore
	saved    Export
	rejected string
}

func (*fakeExports) ActiveAccount(context.Context) bool { return true }
func (f *fakeExports) Reserve(_ context.Context, _ string, req ExportRequest) (Export, error) {
	f.saved = Export{ExportRequest: req, ID: value.NewID(), Status: "queued"}
	return f.saved, nil
}
func (f *fakeExports) Claim(context.Context, value.ID) (Export, error)  { return f.saved, nil }
func (f *fakeExports) Lookup(context.Context, value.ID) (Export, error) { return f.saved, nil }
func (f *fakeExports) Deliver(_ context.Context, _ Export, _ File) error {
	f.saved.Status, f.saved.Created = "succeeded", time.Date(2026, 12, 24, 3, 0, 0, 0, time.UTC)
	return nil
}
func (f *fakeExports) Reject(_ context.Context, _ value.ID, code string) error {
	f.rejected = code
	return nil
}
func (*fakeExports) Link(_ context.Context, _ Export, name string) (string, error) {
	return "https://files.invalid/" + name, nil
}

type fakeQueue struct{ job.Queue }

func (fakeQueue) Enqueue(context.Context, string, any) error { return nil }

type allows map[string]bool

func (a allows) Authorize(_ context.Context, permission string) error {
	if a[permission] {
		return nil
	}
	return errors.New("no")
}

// TestSchoolCopyNeedsProof covers 0050 AC-004: asking and downloading each need a fresh proof, and the job does not.
func TestSchoolCopyNeedsProof(t *testing.T) {
	recent := false
	store := &fakeExports{}
	s := &Exports{
		ExportStore: store, Queue: fakeQueue{}, Copy: copyOf(&fakeRecords{}),
		Auth:         allows{"importer.school_copy.create": true, "importer.export.create": true},
		JustVerified: func(context.Context) bool { return recent },
	}
	req := ExportRequest{Source: "importer.school_copy", Format: "zip"}
	if _, err := s.Start(t.Context(), "key", req); !errors.Is(err, ErrStepUp) || store.saved.Status != "" {
		t.Fatalf("queued without a proof: %v", err)
	}
	recent = true
	x, err := s.Start(t.Context(), "key", req)
	if err != nil {
		t.Fatal(err)
	}
	recent = false
	if err = s.Run(t.Context(), x.ID); err != nil || store.saved.Status != "succeeded" {
		t.Fatalf("job: %v, rejected %q", err, store.rejected)
	}
	if x, err = s.GetExport(t.Context(), x.ID); !errors.Is(err, ErrStepUp) || x.URL != "" {
		t.Fatalf("handed over without a proof: %v", err)
	}
	recent = true
	if x, err = s.GetExport(t.Context(), x.ID); err != nil || x.URL != "https://files.invalid/salinan-data-sekolah-2026-12-24.zip" {
		t.Fatalf("link %q: %v", x.URL, err)
	}
	s.Copy = copyOf(&fakeRecords{books: export.ErrMismatch})
	if err = s.Run(t.Context(), x.ID); err != nil || store.rejected != "books-mismatch" {
		t.Fatalf("rejected as %q: %v", store.rejected, err)
	}
	s.Auth = allows{"importer.export.create": true}
	if _, err = s.Start(t.Context(), "key", req); !errors.Is(err, ErrForbidden) {
		t.Fatalf("a caller without the permission: %v", err)
	}
}
