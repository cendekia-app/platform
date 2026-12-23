//go:build integration

package postgres_test

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/job"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/document"
	"github.com/cendekia-app/platform/apps/backend/modules/importer/internal/adapters/postgres"
	a "github.com/cendekia-app/platform/apps/backend/modules/importer/internal/application"
)

type workbookUpload struct {
	document.UploadClaimer
	postgres.Objects
	data []byte
}

func (w workbookUpload) ClaimUpload(ctx context.Context, tx pgx.Tx, target *value.ID, id value.ID, purpose string) (document.StoredFile, error) {
	f, err := w.UploadClaimer.ClaimUpload(ctx, tx, target, id, purpose)
	f.ContentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	return f, err
}

func (w workbookUpload) OpenImport(context.Context, string) (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader(w.data)), nil
}

// Fill the actual template with synthetic inline text cells.
func schoolWorkbook(t *testing.T) []byte {
	t.Helper()
	template, err := a.Template("workbook", false, []string{"7"})
	if err != nil {
		t.Fatal(err)
	}
	in, err := zip.NewReader(bytes.NewReader(template), int64(len(template)))
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	z := zip.NewWriter(&out)
	for _, file := range in.File {
		src, e := file.Open()
		if e != nil {
			t.Fatal(e)
		}
		raw, e := io.ReadAll(src)
		_ = src.Close()
		if e != nil {
			t.Fatal(e)
		}
		dst, e := z.Create(file.Name)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = io.WriteString(dst, strings.Replace(string(raw), "</sheetData>", schoolRows(file.Name)+"</sheetData>", 1)); e != nil {
			t.Fatal(e)
		}
	}
	if err = z.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func schoolRows(sheet string) string {
	var rows strings.Builder
	add := func(i int, values ...string) {
		fmt.Fprintf(&rows, `<row r="%d">`, i+2)
		for col, v := range values {
			if v != "" {
				fmt.Fprintf(&rows, `<c r="%c%d" t="inlineStr"><is><t>%s</t></is></c>`, 'A'+col, i+2, v)
			}
		}
		rows.WriteString("</row>")
	}
	switch sheet {
	case "xl/worksheets/sheet2.xml":
		for i := range 10 {
			add(i, fmt.Sprintf("Guru %d", i), "P", "", "", "", fmt.Sprintf("guru%d@example.invalid", i), "", "Guru")
		}
	case "xl/worksheets/sheet3.xml":
		for i := range 4 {
			add(i, "2026/2027", "7", fmt.Sprintf("7%c", 'A'+i), fmt.Sprintf("guru%d@example.invalid", i))
		}
	case "xl/worksheets/sheet4.xml":
		for i := range 120 {
			add(i, fmt.Sprintf("Siswa %d", i), "L", "12 Januari 2014", "", fmt.Sprint(i+1000), "", "", "", fmt.Sprintf("7%c", 'A'+i%4))
		}
	case "xl/worksheets/sheet5.xml":
		for i := range 180 {
			add(i, fmt.Sprint(1000+i%120), "", fmt.Sprintf("Wali %d", i), "Ibu", []string{"Ya", "Tidak"}[i/120], "", fmt.Sprintf("+62812345%04d", i))
		}
	}
	return rows.String()
}

func checkWorkbook(t *testing.T, ctx context.Context, store postgres.Store, clock value.Clock, req a.Submission) a.Import {
	t.Helper()
	upload := workbookUpload{store.Claims, store.Objects, schoolWorkbook(t)}
	store.Claims = upload
	store.Objects = upload
	queue := job.NewLocalQueue(slog.New(slog.DiscardHandler))
	validation := a.Validation{Repository: store, Queue: queue, Clock: clock}
	validation.Register()
	req.LabelSupplied = true
	req.Key, req.Kind, req.Name = "school", "workbook", "Data Sekolah"
	i, err := validation.Start(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	queue.Wait()
	got, err := store.Get(ctx, i.ID)
	if err != nil || got.Status != "ready" || got.Name != req.Name {
		t.Fatalf("workbook %v %s %v", err, got.Status, got.Counts)
	}
	for sheet, n := range map[string]int32{"staff": 10, "class_groups": 4, "students": 120, "guardians": 180} {
		if got.Counts[sheet]["create"] != n {
			t.Fatalf("unexpected preview counts %v", got.Counts)
		}
	}
	return got
}
