package application

import (
	"context"
	"encoding/json"
	"errors"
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
	// ErrStepUp asks the caller to prove who they are again before the file is made or handed over.
	ErrStepUp = errors.New("step-up-required")
)

type Export struct {
	ExportRequest
	ID, JobID              value.ID
	Status, Code, URL, Key string
	Created                time.Time
	Expires                *time.Time
	Count                  *int32
	Parts                  []string
	Replay                 bool
}

type ExportStore interface {
	ActiveAccount(context.Context) bool
	Reserve(context.Context, string, ExportRequest) (Export, error)
	Claim(context.Context, value.ID) (Export, error)
	Reject(context.Context, value.ID, string) error
	Deliver(context.Context, Export, File) error
	History(context.Context, string, int32, int32) ([]Export, error)
	Lookup(context.Context, value.ID) (Export, error)
	Link(ctx context.Context, x Export, fileName string) (string, error)
}

// File is a finished download. Parts name what it holds, for the audit trail.
type File struct {
	Data  []byte
	Parts []string
	Count int32
}

// Product is something the export queue can make: one list, or the school's copy.
type Product interface {
	Name() string
	Permission() string
	FileStem() string // the downloaded file's name, without date or extension
	// Ready refuses a request this product cannot serve, before it is queued.
	Ready(context.Context, ExportRequest) error
	// Guarded products need a fresh proof of identity to ask for and to download.
	Guarded() bool
	Write(context.Context, ExportRequest) (File, error)
}

type Exports struct {
	Rollout Rollout
	ExportStore
	Sources []export.Source
	Copy    *SchoolCopy
	Queue   job.Queue
	Auth    authz.Authorizer
	// JustVerified reports whether the caller proved who they are in the last few minutes.
	JustVerified func(context.Context) bool
}

const exportJob = "importer.export"

func (s *Exports) product(ctx context.Context, name string) (Product, error) {
	p := s.find(name)
	// The school's copy has a flag of its own. Without the flag of the lists, nobody learns which lists exist.
	if _, isCopy := p.(*SchoolCopy); !isCopy && !s.Rollout.Enabled(ctx) {
		return nil, ErrForbidden
	}
	if p == nil {
		return nil, ErrSource
	}
	if !s.ActiveAccount(ctx) || s.Auth.Authorize(ctx, p.Permission()) != nil {
		return nil, ErrForbidden
	}
	return p, nil
}

func (s *Exports) find(name string) Product {
	if s.Copy != nil && name == s.Copy.Name() {
		return s.Copy
	}
	for _, src := range s.Sources {
		if src.Name() == name {
			return listProduct{src}
		}
	}
	return nil
}

func (s *Exports) verified(ctx context.Context, p Product) error {
	if p.Guarded() && (s.JustVerified == nil || !s.JustVerified(ctx)) {
		return ErrStepUp
	}
	return nil
}

func (s *Exports) Start(ctx context.Context, key string, req ExportRequest) (Export, error) {
	p, err := s.product(ctx, req.Source)
	if err != nil {
		return Export{}, err
	}
	if err = p.Ready(ctx, req); err != nil {
		return Export{}, err
	}
	if err = s.verified(ctx, p); err != nil {
		return Export{}, err
	}
	x, err := s.Reserve(ctx, key, req)
	if err != nil || x.Replay {
		return x, err
	}
	if err = s.Queue.Enqueue(ctx, exportJob, x.ID); err != nil {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		return Export{}, errors.Join(err, s.Reject(cleanup, x.ID, "export-failed"))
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
	p, err := s.product(ctx, x.Source)
	if err != nil || s.Auth.Authorize(ctx, "importer.export.create") != nil {
		return s.Reject(ctx, id, "forbidden")
	}
	file, err := p.Write(ctx, x.ExportRequest)
	if err == nil {
		err = s.Deliver(ctx, x, file)
	}
	if err == nil {
		return nil
	}
	code := "export-failed"
	switch {
	case errors.Is(err, ErrExportLarge):
		code = ErrExportLarge.Error()
	case errors.Is(err, export.ErrMismatch):
		code = "books-mismatch"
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
	p, err := s.product(authz.FreshReads(ctx), x.Source)
	if err != nil {
		return Export{}, err
	}
	if err = s.verified(ctx, p); err != nil {
		return Export{}, err
	}
	x.URL, err = s.Link(ctx, x, p.FileStem()+"-"+value.DayOf(x.Created).String()+"."+x.Format)
	return x, err
}
