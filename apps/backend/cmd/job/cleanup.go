package main

import (
	"context"
	"errors"
	"io"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type scratchDB struct {
	name, execution string
	oid, owner      uint32
}

func (j archiveJob) checkScratch(ctx context.Context, r *drillResult, m manifest, plain io.Reader) (err error) {
	admin, err := j.connect(ctx, true)
	if err != nil {
		return err
	}
	defer func() { _ = admin.Close(context.WithoutCancel(ctx)) }()
	s := scratchDB{name: "drill_" + strings.ReplaceAll(value.NewID().String(), "-", ""), execution: value.NewID().String()}
	if err := ctx.Err(); err != nil {
		return err
	}
	j.log.InfoContext(ctx, "scratch planned", "database", s.name, "execution", s.execution, "cloud_run_execution", j.execution)
	// Register before CREATE. A lost response must leave a trace for manual verification.
	defer func() {
		if s.oid == 0 || j.cleanup(ctx, s) != nil {
			r.Step = "cleanup"
			j.log.ErrorContext(context.WithoutCancel(ctx), "scratch cleanup requires verification", "database", s.name, "execution", s.execution, "oid", s.oid, "owner", s.owner)
			err = errors.New("scratch cleanup unconfirmed")
		}
	}()
	if err := s.create(ctx, admin); err != nil {
		return err
	}
	u, err := url.Parse(j.database)
	if err != nil {
		return errors.New("invalid maintenance URL")
	}
	u.Path = "/" + s.name
	u.RawPath = ""
	cmd, err := clientCommand(ctx, u.String(), "pg_restore", "--no-password", "--exit-on-error", "--no-owner", "--no-privileges", "--dbname="+s.name)
	if err != nil {
		return err
	}
	j.step(ctx, r, "restore")
	cmd.Stdin = plain
	if err := cmd.Run(); err != nil {
		return errors.New("restore archive")
	}
	return j.verify(ctx, r, m, u.String())
}

func (s *scratchDB) create(ctx context.Context, admin *pgx.Conn) error {
	create, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	ident := pgx.Identifier{s.name}.Sanitize()
	if _, err := admin.Exec(create, "CREATE DATABASE "+ident+" TEMPLATE template0 ALLOW_CONNECTIONS false"); err != nil {
		return errors.New("create scratch")
	}
	if err := admin.QueryRow(create, `SELECT oid,datdba FROM pg_database WHERE datname=$1 AND NOT datallowconn AND datdba=current_user::regrole`, s.name).Scan(&s.oid, &s.owner); err != nil {
		return errors.New("verify scratch identity")
	}
	if _, err := admin.Exec(create, "REVOKE CONNECT ON DATABASE "+ident+" FROM PUBLIC; ALTER DATABASE "+ident+" ALLOW_CONNECTIONS true"); err != nil {
		return errors.New("restrict scratch")
	}
	return nil
}

func (j archiveJob) cleanup(ctx context.Context, s scratchDB) error {
	// Use independent connections even on the first attempt. Maintenance may have
	// disconnected while the restore ran. Never infer ownership from the name.
	for range 2 {
		drop, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		err := j.dropScratch(drop, s)
		cancel()
		if err == nil {
			return nil
		}
	}
	return errors.New("scratch cleanup failed")
}

func (j archiveJob) dropScratch(ctx context.Context, s scratchDB) error {
	if s.oid == 0 || s.owner == 0 || !strings.HasPrefix(s.name, "drill_") || s.name == j.policy.serving || s.name == j.policy.maintenance {
		return errors.New("invalid scratch identity")
	}
	admin, err := j.connect(ctx, true)
	if err != nil {
		return err
	}
	defer func() { _ = admin.Close(ctx) }()
	var matches bool
	err = admin.QueryRow(ctx, `SELECT oid=$2 AND datdba=$3 AND datdba=current_user::regrole FROM pg_database WHERE datname=$1`, s.name, s.oid, s.owner).Scan(&matches)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil || !matches {
		return errors.New("scratch identity changed")
	}
	if _, err := admin.Exec(ctx, "DROP DATABASE "+pgx.Identifier{s.name}.Sanitize()+" WITH (FORCE)"); err != nil {
		return errors.New("drop scratch")
	}
	return nil
}
