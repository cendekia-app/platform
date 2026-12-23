package application

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/authz"
	"github.com/cendekia-app/platform/apps/backend/kernel/export"
	"github.com/cendekia-app/platform/apps/backend/kernel/job"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrSource    = errors.New("export-source-unknown")
	ErrFilter    = errors.New("export-filter-invalid")
	ErrRunning   = errors.New("export-limit-reached")
	ErrForbidden = errors.New("forbidden")
)

type Export struct {
	ExportRequest
	ID, JobID              value.ID
	Status, Code, URL, Key string
	Created                time.Time
	Expires                *time.Time
	Count                  *int32
	Replay                 bool
}

type ExportStore interface {
	ActiveAccount(context.Context) bool
	Reserve(context.Context, string, ExportRequest) (Export, error)
	Claim(context.Context, value.ID) (Export, error)
	Reject(context.Context, value.ID, string) error
	Deliver(context.Context, Export, []export.Column, []byte, int32) error
	History(context.Context, string, int32, int32) ([]Export, error)
	Lookup(context.Context, value.ID) (Export, error)
	Link(context.Context, Export) (string, error)
}

type Exports struct {
	Rollout Rollout
	ExportStore
	Sources []export.Source
	Queue   job.Queue
	Auth    authz.Authorizer
}

const exportJob = "importer.export"

func (s *Exports) source(ctx context.Context, name string) (export.Source, error) {
	if !s.Rollout.Enabled(ctx) {
		return nil, ErrForbidden
	}
	for _, src := range s.Sources {
		if src.Name() == name {
			if !s.ActiveAccount(ctx) || s.Auth.Authorize(ctx, src.Permission()) != nil {
				return nil, ErrForbidden
			}
			return src, nil
		}
	}
	return nil, ErrSource
}

func (s *Exports) Start(ctx context.Context, key string, req ExportRequest) (Export, error) {
	src, err := s.source(ctx, req.Source)
	if err != nil {
		return Export{}, err
	}
	for k := range req.Filters {
		if !slices.Contains(src.Filters(), k) {
			return Export{}, ErrFilter
		}
	}
	if validator, ok := src.(interface{ Validate(map[string]string) error }); ok && validator.Validate(req.Filters) != nil {
		return Export{}, ErrFilter
	}
	x, err := s.Reserve(ctx, key, req)
	if err != nil || x.Replay {
		return x, err
	}
	if err = s.Queue.Enqueue(ctx, exportJob, x.ID); err != nil {
		if e := s.Reject(ctx, x.ID, "export-failed"); e != nil {
			return Export{}, e
		}
		return Export{}, err
	}
	return x, nil
}

func (s *Exports) Register() {
	s.Queue.Handle(exportJob, func(ctx context.Context, payload json.RawMessage) error {
		var id value.ID
		if json.Unmarshal(payload, &id) != nil {
			return ErrMissing
		}
		return s.Run(ctx, id)
	})
}

func (s *Exports) Run(ctx context.Context, id value.ID) error {
	ctx = authz.FreshReads(ctx)
	x, err := s.Claim(ctx, id)
	if errors.Is(err, ErrMissing) {
		return nil
	}
	if err != nil {
		return err
	}
	src, err := s.source(ctx, x.Source)
	if err != nil || s.Auth.Authorize(ctx, "importer.export.create") != nil {
		return s.Reject(ctx, id, "forbidden")
	}
	data, count, err := WriteExport(ctx, src, x.ExportRequest)
	if err == nil {
		err = s.Deliver(ctx, x, src.Columns(), data, count)
	}
	if err == nil {
		return nil
	}
	code := "export-failed"
	switch {
	case errors.Is(err, ErrExportLarge):
		code = ErrExportLarge.Error()
	case errors.Is(err, ErrAudit):
		code = ErrAudit.Error()
	case errors.Is(err, authz.ErrForbidden), errors.Is(err, ErrForbidden):
		code = "forbidden"
	}
	return s.Reject(ctx, id, code)
}

func (s *Exports) GetExport(ctx context.Context, id value.ID) (Export, error) {
	x, err := s.Lookup(ctx, id)
	if err != nil || x.Status != "succeeded" {
		return x, err
	}
	if _, err = s.source(authz.FreshReads(ctx), x.Source); err != nil {
		return Export{}, err
	}
	x.URL, err = s.Link(ctx, x)
	return x, err
}
