package application

import (
	"archive/zip"
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"slices"
	"strconv"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/export"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

const (
	schoolCopy       = "importer.school_copy"
	schoolCopyFormat = "zip"
	// maxCopyRows keeps one copy inside the memory of the instance that writes it.
	maxCopyRows = 2_000_000
)

// ErrCopyOff means the school does not have the copy switched on yet.
var ErrCopyOff = errors.New("school-copy-off")

//go:embed school_copy_readme.txt
var copyReadme string

// Records reads the school's data at one moment, so no file in a copy is newer than another.
type Records interface {
	Snapshot(context.Context, func(Reader) error) error
}

// Reader reads inside one snapshot.
type Reader interface {
	Check(context.Context, export.Check) error
	Read(ctx context.Context, d export.Dataset, head func([]string) error, yield func([]any) error) error
}

// SchoolCopy writes everything a school keeps in Cendekia into one archive of open files (spec 0050).
type SchoolCopy struct {
	Records  Records
	Datasets []export.Dataset
	Checks   []export.Check
	Clock    value.Clock
	On       func(context.Context) (bool, error)
}

func (*SchoolCopy) Name() string       { return schoolCopy }
func (*SchoolCopy) Permission() string { return "importer.school_copy.create" }
func (*SchoolCopy) FileStem() string   { return "salinan-data-sekolah" }
func (*SchoolCopy) Guarded() bool      { return true }

func (c *SchoolCopy) Ready(ctx context.Context, req ExportRequest) error {
	if req.Format != schoolCopyFormat || len(req.Filters) > 0 {
		return ErrFilter
	}
	on, err := c.On(ctx)
	if err != nil {
		return err
	}
	if !on {
		return ErrCopyOff
	}
	return nil
}

type copiedFile struct {
	File    string   `json:"file"`
	Title   string   `json:"title"`
	Rows    int32    `json:"rows"`
	Columns []string `json:"columns"`
	SHA256  string   `json:"sha256"`
}

type manifest struct {
	Version   int          `json:"version"`
	SchoolID  value.ID     `json:"schoolId"`
	TakenAt   string       `json:"takenAt"`
	Separator string       `json:"separator"`
	Files     []copiedFile `json:"files"`
}

// Write checks the books first: a copy of totals that do not agree is refused, never handed over.
func (c *SchoolCopy) Write(ctx context.Context, req ExportRequest) (File, error) {
	scope, _ := tenancy.From(ctx)
	about := manifest{Version: 1, SchoolID: scope.Unit, TakenAt: c.Clock.Now().UTC().Format(time.RFC3339), Separator: req.Delimiter}
	var out bytes.Buffer
	z := zip.NewWriter(&out)
	var count int32
	err := c.Records.Snapshot(ctx, func(r Reader) error {
		for _, check := range c.Checks {
			if err := r.Check(ctx, check); err != nil {
				return fmt.Errorf("check %s: %w", check.Name, err)
			}
		}
		sets := slices.SortedFunc(slices.Values(c.Datasets), func(a, b export.Dataset) int { return cmp.Compare(a.Name, b.Name) })
		for _, d := range sets {
			f, err := copyDataset(ctx, z, r, d, req.Delimiter, maxCopyRows-count)
			if err != nil {
				return err
			}
			count += f.Rows
			about.Files = append(about.Files, f)
		}
		return nil
	})
	if err != nil {
		return File{}, err
	}
	if err := c.describe(z, about, req.Delimiter); err != nil {
		return File{}, err
	}
	if err := z.Close(); err != nil {
		return File{}, fmt.Errorf("close school copy: %w", err)
	}
	file := File{Data: out.Bytes(), Count: count}
	for _, f := range about.Files {
		file.Parts = append(file.Parts, f.File)
	}
	return file, nil
}

func copyDataset(ctx context.Context, z *zip.Writer, r Reader, d export.Dataset, delimiter string, room int32) (copiedFile, error) {
	f := copiedFile{File: "data/" + d.Name + ".csv", Title: d.Title}
	w, sum, err := csvPart(z, f.File)
	if err != nil {
		return f, err
	}
	err = r.Read(ctx, d, func(names []string) error {
		f.Columns = names
		cells := make([]outputCell, len(names))
		for i, name := range names {
			cells[i].text = name
		}
		return writeCSV(w, cells, delimiter)
	}, func(row []any) error {
		if f.Rows >= room {
			return ErrExportLarge
		}
		f.Rows++
		cells := make([]outputCell, len(row))
		for i, v := range row {
			switch x := v.(type) {
			case nil:
			case int64:
				cells[i] = outputCell{text: strconv.FormatInt(x, 10), numeric: true}
			case string:
				cells[i].text = safeText(x)
			default:
				return ErrType
			}
		}
		return writeCSV(w, cells, delimiter)
	})
	f.SHA256 = hex.EncodeToString(sum.Sum(nil))
	return f, err
}

// csvPart opens a CSV file in the archive and sums what is written. The mark at the start tells Excel it is UTF-8.
func csvPart(z *zip.Writer, name string) (io.Writer, hash.Hash, error) {
	part, err := z.Create(name)
	if err != nil {
		return nil, nil, fmt.Errorf("add %s: %w", name, err)
	}
	sum := sha256.New()
	w := io.MultiWriter(part, sum)
	if _, err = io.WriteString(w, "\ufeff"); err != nil {
		return nil, nil, fmt.Errorf("add %s: %w", name, err)
	}
	return w, sum, nil
}

// describe adds what a reader needs without Cendekia: instructions, a list of columns, and the sums to check.
func (c *SchoolCopy) describe(z *zip.Writer, about manifest, delimiter string) error {
	if err := part(z, "BACA-DULU.txt", copyReadme); err != nil {
		return err
	}
	w, _, err := csvPart(z, "daftar-isi.csv")
	if err != nil {
		return err
	}
	if err = writeCSV(w, []outputCell{{text: "File"}, {text: "Isi"}, {text: "Jumlah baris"}, {text: "Kolom"}}, delimiter); err != nil {
		return err
	}
	for _, f := range about.Files {
		for i, column := range f.Columns {
			line := []outputCell{{}, {}, {}, {text: column}}
			if i == 0 {
				line = []outputCell{{text: f.File}, {text: f.Title}, {text: strconv.Itoa(int(f.Rows)), numeric: true}, {text: column}}
			}
			if err = writeCSV(w, line, delimiter); err != nil {
				return err
			}
		}
	}
	raw, err := json.MarshalIndent(about, "", "  ")
	if err != nil {
		return fmt.Errorf("encode manifest: %w", err)
	}
	return part(z, "manifest.json", string(raw)+"\n")
}
