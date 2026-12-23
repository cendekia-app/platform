package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"maps"
	"os"
	"strings"
	"time"

	"filippo.io/age"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
)

type drillResult struct {
	Month       string    `json:"month"`
	BackupKey   string    `json:"backupKey"`
	Started     time.Time `json:"startedAt"`
	Finished    time.Time `json:"finishedAt"`
	Outcome     string    `json:"outcome"`
	Step        string    `json:"failedStep,omitempty"`
	Duration    int64     `json:"durationSeconds"`
	Differences *int      `json:"reconcileDifferences,omitempty"`
}

func restoreDrill(ctx context.Context, cfg config.Config, log *slog.Logger) error {
	j, err := newArchive(cfg, log)
	if err != nil {
		return err
	}
	return j.drill(ctx, os.Getenv("BACKUP_PRIVATE_KEY"))
}

func (m manifest) valid(prefix string, now time.Time) bool {
	if m.prefix() != prefix || m.Started.After(now) || now.Sub(m.Started) > 48*time.Hour || m.Finished.Before(m.Started) || m.Finished.After(now) {
		return false
	}
	return digest.MatchString("sha256:"+m.SHA) && digest.MatchString(m.Image) && m.Size > 0 && len(m.Rows) > 0 && len(m.Schemas) > 0 && m.Version != ""
}

// A daily manifest is the commit marker. Only three Jakarta dates can
// intersect the last 48 hours. Never fall back past a broken manifest.
func (j archiveJob) latest(ctx context.Context, now time.Time) (manifest, error) {
	for days := 0; days <= 2; days++ {
		prefix := "daily/" + now.In(wib).AddDate(0, 0, -days).Format(time.DateOnly)
		body, err := j.store.Get(ctx, prefix+".json")
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return manifest{}, err
		}
		defer func() { _ = body.Close() }()
		data, err := io.ReadAll(io.LimitReader(body, 1<<20))
		var m manifest
		if err != nil || json.Unmarshal(data, &m) != nil || !m.valid(prefix, now) {
			return manifest{}, errors.New("invalid or stale backup manifest")
		}
		return m, nil
	}
	return manifest{}, errors.New("no recent backup")
}

func (j archiveJob) step(ctx context.Context, r *drillResult, step string) {
	r.Step = step
	j.log.InfoContext(ctx, "restore-drill-step", "step", step)
}

func (j archiveJob) record(ctx context.Context, r drillResult, err error) error {
	r.Finished = j.clock.Now()
	if err == nil {
		r.Outcome = "passed"
		r.Step = ""
	} else {
		j.log.ErrorContext(ctx, "restore-drill-failed", "failed_step", r.Step)
		err = fmt.Errorf("restore drill failed at %s", r.Step)
	}
	r.Duration = max(0, int64(r.Finished.Sub(r.Started)/time.Second))
	record, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if e := j.writeJSON(record, "drills/"+r.Month+".json", r); e != nil {
		j.log.ErrorContext(record, "restore-drill-failed", "failed_step", "record")
		err = errors.Join(err, errors.New("record drill result"))
	}

	return err
}

func (j archiveJob) drill(ctx context.Context, key string) (err error) {
	now := j.clock.Now()
	r := drillResult{Started: now, Month: now.In(wib).Format("2006-01"), Outcome: "failed"}
	defer func() {
		if recover() != nil {
			err = errors.New("drill interrupted")
		}
		err = j.record(ctx, r, err)
	}()
	j.step(ctx, &r, "download")
	m, err := j.latest(ctx, now)
	if err != nil {
		return err
	}
	r.BackupKey = m.object()
	f, err := os.CreateTemp("", "drill-*.age")
	if err != nil {
		return fmt.Errorf("create encrypted file: %w", err)
	}
	defer discard(f)
	body, err := j.store.Get(ctx, r.BackupKey)
	if err != nil {
		return err
	}
	defer func() { _ = body.Close() }()
	hash := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, hash), body)
	if err != nil {
		return fmt.Errorf("download: %w", err)
	}
	j.step(ctx, &r, "checksum")
	if n != m.Size || hex.EncodeToString(hash.Sum(nil)) != m.SHA {
		return errors.New("checksum mismatch")
	}
	j.step(ctx, &r, "decrypt")
	id, err := age.ParseHybridIdentity(strings.TrimSpace(key))
	if err != nil {
		return errors.New("invalid identity")
	}
	// Authenticate through EOF before allowing the archive to reach pg_restore.
	open := func() (io.Reader, error) {
		reader, e := age.Decrypt(io.NewSectionReader(f, 0, n), id)
		if e != nil {
			return nil, errors.New("decrypt archive")
		}
		return reader, nil
	}
	plain, err := open()
	if err != nil {
		return err
	}
	if _, err = io.Copy(io.Discard, plain); err != nil {
		return fmt.Errorf("decrypt: %w", err)
	}
	plain, err = open()
	if err != nil {
		return err
	}
	r.Step = "restore"
	return j.checkScratch(ctx, &r, m, plain)
}

func (j archiveJob) verify(ctx context.Context, r *drillResult, m manifest, raw string) error {
	j.step(ctx, r, "row_counts")
	pool, err := db.OpenPool(ctx, raw, finance.Name, 2)
	if err != nil {
		return err
	}
	defer pool.Close()
	counts, versions, err := inventory(ctx, pool)
	if err != nil || !maps.Equal(counts, m.Rows) || !maps.Equal(versions, m.Schemas) {
		return errors.New("inventory mismatch")
	}
	j.step(ctx, r, "reconcile")
	nightly := ledger.Nightly{Pool: pool, Clock: j.clock, Log: slog.New(slog.DiscardHandler), Schema: finance.Name}
	run, err := nightly.Run(ctx)
	r.Differences = &run.Difference
	if err != nil || run.Difference != 0 || run.Failed != 0 {
		return errors.New("reconcile failed")
	}
	j.step(ctx, r, "cleanup")
	return ctx.Err()
}
