package http

import (
	"context"
	"strconv"

	a "github.com/cendekia-app/platform/apps/backend/modules/importer/internal/application"
)

func (h Handler) sources(ctx context.Context, in *PageParams) (*result[ExportSourcePage], error) {
	if h.Exports == nil || !h.Exports.Rollout.Enabled(ctx) {
		return nil, unavailable
	}
	start, e := offset(in.Cursor)
	if e != nil {
		return nil, e
	}
	page := ExportSourcePage{Items: []ExportSource{}}
	var n int32
	for _, src := range h.Exports.Sources {
		if h.Exports.Auth.Authorize(ctx, src.Permission()) != nil {
			continue
		}
		if n == start+in.Limit {
			page.NextCursor = new(strconv.Itoa(int(n)))
			break
		}
		if n >= start {
			page.Items = append(page.Items, ExportSource{Name: src.Name(), Title: src.Title(), Filters: append([]string{}, src.Filters()...), Formats: []string{"xlsx", "csv"}})
		}
		n++
	}
	return &result[ExportSourcePage]{page}, nil
}

func exportView(x a.Export) Export {
	return Export{ID: x.ID, Source: x.Source, Status: x.Status, Format: x.Format, JobID: &x.JobID, RowCount: x.Count, ErrorCode: x.Code, ResultURL: x.URL, CreatedAt: x.Created, ExpiresAt: x.Expires}
}

func (h Handler) createExport(ctx context.Context, in *createExportInput) (*accepted[Export], error) {
	if h.Exports == nil || !h.Exports.Rollout.Enabled(ctx) {
		return nil, unavailable
	}
	b := in.Body
	req := a.ExportRequest{Source: b.Source, Format: b.Format, Filters: b.Filters}
	if b.CSVDelimiter.Value != nil {
		req.Delimiter = *b.CSVDelimiter.Value
	}
	x, e := h.Exports.Start(ctx, in.Key, req)
	if e != nil {
		return nil, problem(e)
	}
	out := &accepted[Export]{Body: exportView(x), Location: "/api/v1/importer/jobs/" + x.JobID.String()}
	if x.Replay {
		out.Replayed = "true"
	}
	return out, nil
}

func (h Handler) exports(ctx context.Context, in *listExportsInput) (*result[ExportPage], error) {
	if h.Exports == nil || !h.Exports.Rollout.Enabled(ctx) {
		return nil, unavailable
	}
	start, e := offset(in.Cursor)
	if e != nil {
		return nil, e
	}
	list, e := h.Exports.History(ctx, in.Status, in.Limit+1, start)
	if e != nil {
		return nil, problem(e)
	}
	page := ExportPage{Items: []Export{}}
	for i, x := range list {
		if i == int(in.Limit) {
			page.NextCursor = new(strconv.Itoa(int(start) + i))
			break
		}
		page.Items = append(page.Items, exportView(x))
	}
	return &result[ExportPage]{page}, nil
}

func (h Handler) getExport(ctx context.Context, in *ExportPath) (*result[Export], error) {
	if h.Exports == nil || !h.Exports.Rollout.Enabled(ctx) {
		return nil, unavailable
	}
	x, e := h.Exports.GetExport(ctx, in.ExportID)
	if e != nil {
		return nil, problem(e)
	}
	return &result[Export]{exportView(x)}, nil
}
