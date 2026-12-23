package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"filippo.io/age"
	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/adapters/r2"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type bucket interface {
	Get(context.Context, string) (io.ReadCloser, error)
	Put(context.Context, string, io.Reader, int64) error
}

type archiveJob struct {
	store    bucket
	clock    value.Clock
	log      *slog.Logger
	database string
}

type manifest struct {
	Kind     string           `json:"kind"`
	Started  time.Time        `json:"startedAt"`
	Finished time.Time        `json:"finishedAt"`
	Size     int64            `json:"sizeBytes"`
	SHA      string           `json:"sha256"`
	Version  string           `json:"postgresVersion"`
	Schemas  map[string]int64 `json:"schemaVersions"`
	Rows     map[string]int64 `json:"rowCounts"`
	Image    string           `json:"imageDigest"`
}

var (
	wib    = time.FixedZone("WIB", 7*3600)
	digest = regexp.MustCompile("^sha256:[a-f0-9]{64}$")
)

func newArchive(cfg config.Config, log *slog.Logger) (archiveJob, error) {
	clock := value.SystemClock{}
	if cfg.Env != config.Production {
		return archiveJob{}, errors.New("archive jobs require production")
	}
	store, err := r2.NewBackups(os.Getenv("R2_ACCOUNT_ID"), os.Getenv("R2_BACKUP_BUCKET"), os.Getenv("R2_BACKUP_ACCESS_KEY_ID"), os.Getenv("R2_BACKUP_SECRET_ACCESS_KEY"), clock)
	return archiveJob{store, clock, log, cfg.DatabaseURL}, err
}

func backup(ctx context.Context, cfg config.Config, log *slog.Logger) error {
	job, err := newArchive(cfg, log)
	if err != nil {
		return err
	}
	return job.save(ctx, os.Getenv("BACKUP_PUBLIC_KEY"), os.Getenv("IMAGE_DIGEST"))
}

func (m manifest) prefix() string { return m.Kind + "/" + m.Started.In(wib).Format(time.DateOnly) }
func (m manifest) object() string { return m.prefix() + "-" + m.SHA + ".age" }

func (j archiveJob) save(ctx context.Context, key, image string) error {
	recipient, err := age.ParseHybridRecipient(strings.TrimSpace(key))
	if err != nil || !digest.MatchString(image) {
		return errors.New("invalid hybrid backup recipient or image digest")
	}
	f, err := os.CreateTemp("", "backup-*.age")
	if err != nil {
		return errors.New("create encrypted backup file")
	}
	defer discard(f)
	m := manifest{Started: j.clock.Now(), Image: image, Kind: "daily"}
	if err := j.dump(ctx, &m, recipient, f); err != nil {
		return err
	}
	m.Finished = j.clock.Now()
	kinds := []string{"daily"}
	if m.Started.In(wib).Day() == 1 {
		kinds = append(kinds, "monthly")
	}
	for _, m.Kind = range kinds {
		// Immutable content keys keep a previous manifest usable if a retry stops halfway.
		if err := j.store.Put(ctx, m.object(), io.NewSectionReader(f, 0, m.Size), m.Size); err != nil {
			return err
		}
		if err := j.writeJSON(ctx, m.prefix()+".json", m); err != nil {
			return err
		}
	}
	j.log.InfoContext(ctx, "backup-complete", "size_bytes", m.Size, "copies", len(kinds))
	return nil
}

func discard(f *os.File) {
	_ = f.Close()
	_ = os.Remove(f.Name())
}

func (j archiveJob) writeJSON(ctx context.Context, key string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return errors.New("encode archive metadata")
	}
	return j.store.Put(ctx, key, bytes.NewReader(data), int64(len(data)))
}

// Pass only the direct connection settings to libpq. Never inherit the job's
// private key, bucket credentials or PG* overrides.
func pgCommand(ctx context.Context, raw, binary string, args ...string) (*exec.Cmd, error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Hostname() == "" || strings.Contains(strings.ToLower(u.Hostname()), "-pooler") || u.User.Username() == "" || len(u.Path) < 2 || strings.Contains(u.Host, ",") {
		return nil, errors.New("direct database URL required")
	}
	q := u.Query()
	for k := range q {
		if k != "sslmode" && k != "channel_binding" {
			return nil, errors.New("unsupported database URL option")
		}
	}
	mode := q.Get("sslmode")
	if mode == "" {
		mode = "require"
	}
	pass, _ := u.User.Password()
	var cmd *exec.Cmd
	switch binary {
	case "pg_dump":
		cmd = exec.CommandContext(ctx, "pg_dump")
	case "pg_restore":
		cmd = exec.CommandContext(ctx, "pg_restore")
	default:
		return nil, errors.New("unknown archive client")
	}
	cmd.Args = append(cmd.Args, args...)
	cmd.Env = []string{"PGHOST=" + u.Hostname(), "PGPORT=" + u.Port(), "PGUSER=" + u.User.Username(), "PGPASSWORD=" + pass, "PGDATABASE=" + u.Path[1:], "PGSSLMODE=" + mode, "PGCHANNELBINDING=" + cmp.Or(q.Get("channel_binding"), "prefer")}
	return cmd, nil
}

func (j archiveJob) dump(ctx context.Context, m *manifest, recipient age.Recipient, f *os.File) error {
	cmd, err := pgCommand(ctx, j.database, "pg_dump", "-Fc", "--no-password")
	if err != nil {
		return err
	}
	conn, err := pgx.Connect(ctx, j.database)
	if err != nil {
		return errors.New("connect to backup database")
	}
	defer func() { _ = conn.Close(context.WithoutCancel(ctx)) }()
	if CheckDatabaseMarker(ctx, conn, config.Production, j.database) != nil {
		return errors.New("production database marker required")
	}
	tx, err := conn.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return errors.New("begin backup transaction")
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	var snapshot string
	err = tx.QueryRow(ctx, `SELECT pg_export_snapshot(), current_setting('server_version_num') FROM pg_roles WHERE rolname=current_user AND rolbypassrls AND pg_has_role('pg_read_all_data','USAGE') AND NOT rolsuper`).Scan(&snapshot, &m.Version)
	if err != nil {
		return errors.New("backup snapshot requires the dedicated backup role")
	}
	m.Rows, m.Schemas, err = inventory(ctx, tx)
	if err != nil {
		return errors.New("read snapshot inventory")
	}
	hash := sha256.New()
	enc, err := age.Encrypt(io.MultiWriter(f, hash), recipient)
	if err != nil {
		return errors.New("initialize encryption")
	}
	cmd.Args = append(cmd.Args, "--snapshot="+snapshot)
	cmd.Stdout = enc
	if err = cmd.Run(); err != nil {
		return errors.New("pg_dump failed")
	}
	if err = enc.Close(); err != nil {
		return errors.New("finish encrypted dump")
	}
	m.SHA = hex.EncodeToString(hash.Sum(nil))
	m.Size, err = f.Seek(0, io.SeekCurrent)
	if err != nil {
		return errors.New("measure encrypted dump")
	}
	return nil
}

type readerDB interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

func inventory(ctx context.Context, db readerDB) (map[string]int64, map[string]int64, error) {
	rows, err := db.Query(ctx, `SELECT n.nspname,c.relname FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace
 WHERE c.relkind IN ('r','p') AND n.nspname !~ '^pg_' AND n.nspname <> 'information_schema' ORDER BY 1,2`)
	if err != nil {
		return nil, nil, errors.New("read table inventory")
	}
	type table struct{ Schema, Name string }
	tables, err := pgx.CollectRows(rows, pgx.RowToStructByPos[table])
	if err != nil {
		return nil, nil, errors.New("read table inventory")
	}
	counts, versions := map[string]int64{}, map[string]int64{}
	for _, t := range tables {
		name := pgx.Identifier{t.Schema, t.Name}.Sanitize()
		var n int64
		if err := db.QueryRow(ctx, "SELECT count(*) FROM "+name).Scan(&n); err != nil {
			return nil, nil, errors.New("read table inventory")
		}
		counts[t.Schema+"."+t.Name] = n
		if t.Name == "goose_db_version" {
			if err := db.QueryRow(ctx, "SELECT coalesce(max(version_id),0) FROM "+name+" WHERE is_applied").Scan(&n); err != nil {
				return nil, nil, errors.New("read table inventory")
			}
			versions[t.Schema] = n
		}
	}
	if len(versions) == 0 {
		return nil, nil, errors.New("no migrated schemas")
	}
	return counts, versions, nil
}
