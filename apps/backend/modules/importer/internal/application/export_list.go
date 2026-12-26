package application

import (
	"context"
	"regexp"
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/export"
)

var notPlain = regexp.MustCompile(`[^a-z0-9]+`)

// listProduct offers one module's list as a download.
type listProduct struct{ export.Source }

func (listProduct) Guarded() bool { return false }

func (l listProduct) FileStem() string {
	return strings.Trim(notPlain.ReplaceAllString(strings.ToLower(l.Title()), "-"), "-")
}

func (l listProduct) Ready(_ context.Context, req ExportRequest) error {
	if req.Format != "csv" && req.Format != "xlsx" {
		return ErrFilter
	}
	for k := range req.Filters {
		if !slices.Contains(l.Filters(), k) {
			return ErrFilter
		}
	}
	if v, ok := l.Source.(interface{ Validate(map[string]string) error }); ok && v.Validate(req.Filters) != nil {
		return ErrFilter
	}
	return nil
}

func (l listProduct) Write(ctx context.Context, req ExportRequest) (File, error) {
	data, count, err := WriteExport(ctx, l.Source, req)
	if err != nil {
		return File{}, err
	}
	file := File{Data: data, Count: count}
	for _, col := range l.Columns() {
		file.Parts = append(file.Parts, col.Key)
	}
	return file, nil
}
