package postgres

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type Objects interface {
	CreateDigest(context.Context, string, []byte) error
	ReadDigest(context.Context, string) ([]byte, error)
}
type Nightly struct {
	Pool    *pgxpool.Pool
	Store   Objects
	Clock   value.Clock
	Log     *slog.Logger
	Publish func(context.Context, pgx.Tx, Finding) error
}

type digest struct {
	Unit     value.ID   `json:"unitId"`
	Day      value.Date `json:"day"`
	Count    int64      `json:"entryCount"`
	First    int64      `json:"firstSeq"`
	Last     int64      `json:"lastSeq"`
	Hash     string     `json:"lastHash"`
	Previous string     `json:"previousDigestSha256"`
}

func (d digest) key() string {
	return "audit/" + d.Unit.String() + "/" + strings.ReplaceAll(d.Day.String(), "-", "/") + ".json"
}
func (d digest) sum() (string, error) {
	b, err := json.Marshal(d)
	if err != nil {
		return "", fmt.Errorf("encode previous digest: %w", err)
	}
	return fmt.Sprintf("%x", sha256.Sum256(b)), nil
}

type Finding struct {
	Unit value.ID
	Day  value.Date
	Seq  int64
	Kind string
	ID   value.ID
	At   time.Time
}
type daily struct {
	digest
	Key      string
	Recorded bool
	Matches  bool
}

// A full join makes the loss of a whole day's entries or its database digest visible.
func (n Nightly) days(ctx context.Context, from, to value.Date) ([]daily, error) {
	rows, err := n.Pool.Query(ctx, `SELECT coalesce(e.unit_id,d.unit_id),coalesce(e.day,d.day),
 coalesce(e.entry_count,0),coalesce(e.first_seq,0),coalesce(e.last_seq,0),coalesce(encode(e.last_hash,'hex'),''),
 coalesce(encode(d.previous_digest_sha256,'hex'),''),coalesce(d.object_key,''),d.day IS NOT NULL,
 coalesce((e.entry_count,e.first_seq,e.last_seq,e.last_hash)=(d.entry_count,d.first_seq,d.last_seq,d.last_hash),false)
 FROM audit.chain_days($1,$2) e FULL JOIN (SELECT * FROM audit.daily_digest WHERE day BETWEEN $1 AND $2) d USING(unit_id,day)
 ORDER BY 1,2`, from, to)
	if err != nil {
		return nil, fmt.Errorf("query digest days: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (daily, error) {
		var d daily
		err := r.Scan(&d.Unit, &d.Day, &d.Count, &d.First, &d.Last, &d.Hash, &d.Previous, &d.Key, &d.Recorded, &d.Matches)
		if err != nil {
			return d, fmt.Errorf("days: %w", err)
		}
		return d, nil
	})
	if err != nil {
		return nil, fmt.Errorf("collect digest days: %w", err)
	}
	return out, nil
}

func (n Nightly) write(ctx context.Context, d digest) error {
	var prev digest
	err := n.Pool.QueryRow(ctx, `SELECT unit_id,day,entry_count,first_seq,last_seq,encode(last_hash,'hex'),
 coalesce(encode(previous_digest_sha256,'hex'),'') FROM audit.daily_digest WHERE unit_id=$1 AND day<$2 ORDER BY day DESC LIMIT 1`, d.Unit, d.Day).Scan(&prev.Unit, &prev.Day, &prev.Count, &prev.First, &prev.Last, &prev.Hash, &prev.Previous)
	if err == nil {
		d.Previous, err = prev.sum()
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("previous digest: %w", err)
	}
	data, err := json.Marshal(d)
	if err != nil {
		return fmt.Errorf("encode digest: %w", err)
	}
	if err := n.Store.CreateDigest(ctx, d.key(), data); err != nil {
		return fmt.Errorf("store digest: %w", err)
	}
	hash, err := hex.DecodeString(d.Hash)
	if err != nil {
		return fmt.Errorf("decode hash: %w", err)
	}
	_, err = n.Pool.Exec(ctx, `INSERT INTO audit.daily_digest(unit_id,day,entry_count,first_seq,last_seq,last_hash,previous_digest_sha256,object_key)
 VALUES ($1,$2,$3,$4,$5,$6,decode(nullif($7,''),'hex'),$8) ON CONFLICT(unit_id,day) DO NOTHING`, d.Unit, d.Day, d.Count, d.First, d.Last, hash, d.Previous, d.key())
	if err != nil {
		return fmt.Errorf("record digest: %w", err)
	}
	return nil
}

func (n Nightly) Write(ctx context.Context, day value.Date) error {
	days, err := n.days(ctx, day, day)
	if err != nil {
		return err
	}
	var failures error
	for _, d := range days {
		if !d.Recorded {
			failures = errors.Join(failures, n.write(ctx, d.digest))
		}
	}
	return failures
}

func (n Nightly) compare(ctx context.Context, d daily, previous string) (string, error) {
	if !d.Recorded {
		return "digest_missing", nil
	}
	if !d.Matches || d.Previous != previous || d.Key != d.key() {
		return "digest_mismatch", nil
	}
	got, err := n.Store.ReadDigest(ctx, d.key())
	if errors.Is(err, fs.ErrNotExist) {
		return "digest_missing", nil
	}
	if err != nil {
		return "", fmt.Errorf("read digest: %w", err)
	}
	want, err := json.Marshal(d.digest)
	if err != nil {
		return "", fmt.Errorf("encode digest: %w", err)
	}
	if !bytes.Equal(got, want) {
		return "digest_mismatch", nil
	}
	return "", nil
}

func (n Nightly) Verify(ctx context.Context) error {
	rows, err := n.Pool.Query(ctx, "SELECT * FROM audit.chain_errors()")
	if err != nil {
		return fmt.Errorf("verify chain: %w", err)
	}
	findings, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Finding, error) {
		var f Finding
		err := row.Scan(&f.Unit, &f.Day, &f.Seq, &f.Kind)
		if err != nil {
			return f, fmt.Errorf("verify: %w", err)
		}
		return f, nil
	})
	if err != nil {
		return fmt.Errorf("collect chain errors: %w", err)
	}
	first, _ := value.ParseDate("0001-01-01")
	days, err := n.days(ctx, first, value.Today(n.Clock).AddDays(-1))
	if err != nil {
		return err
	}
	prev := map[value.ID]string{}
	var failed error
	for _, d := range days {
		kind, err := n.compare(ctx, d, prev[d.Unit])
		if err != nil {
			failed = errors.Join(failed, err)
		}
		if kind != "" {
			findings = append(findings, Finding{Unit: d.Unit, Day: d.Day, Kind: kind})
		}
		prev[d.Unit], err = d.sum()
		if err != nil {
			return err
		}
	}
	for _, f := range findings {
		if err := n.record(ctx, f); err != nil {
			return err
		}
	}
	if failed != nil {
		return failed
	}
	for unit := range prev {
		if _, err := n.Pool.Exec(ctx, "INSERT INTO audit.verification(unit_id,verified_at) VALUES($1,$2) ON CONFLICT DO NOTHING", unit, n.Clock.Now()); err != nil {
			return fmt.Errorf("save verification: %w", err)
		}
	}
	return nil
}

func (n Nightly) record(ctx context.Context, f Finding) error {
	f.ID, f.At = value.NewID(), n.Clock.Now()
	n.Log.ErrorContext(ctx, "audit-chain-broken", "severity", "CRITICAL", "kind", f.Kind, "day", f.Day.String(), "unit_id", f.Unit)
	err := pgx.BeginFunc(ctx, n.Pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `INSERT INTO audit.chain_break(id,unit_id,day,seq,kind,detected_at)
 VALUES($1,$2,$3,nullif($4::bigint,0),$5,$6) ON CONFLICT DO NOTHING`, f.ID, f.Unit, f.Day, f.Seq, f.Kind, f.At)
		if err != nil {
			return fmt.Errorf("record break: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return nil
		}
		return n.Publish(ctx, tx, f)
	})
	if err != nil {
		return fmt.Errorf("record: %w", err)
	}
	return nil
}
