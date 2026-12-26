package main

import (
	"cmp"
	"context"
	"errors"
	"net"
	"net/url"
	"os/exec"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
)

const roots = "/etc/ssl/certs/ca-certificates.crt"

type archivePolicy struct {
	backupLogin, drillLogin, serving, maintenance string
}

var dbName = regexp.MustCompile("^[a-zA-Z_][a-zA-Z0-9_-]{0,62}$")

func (p archivePolicy) target(raw string, drill bool) error {
	u, err := url.Parse(raw)
	if err != nil || p.backupLogin == "" || p.drillLogin == "" || p.backupLogin == p.drillLogin || !dbName.MatchString(p.serving) || !dbName.MatchString(p.maintenance) || p.serving == p.maintenance || strings.HasPrefix(p.serving, "drill_") || strings.HasPrefix(p.maintenance, "drill_") {
		return errors.New("distinct archive logins and databases required")
	}
	login, db := p.backupLogin, p.serving
	if drill {
		login, db = p.drillLogin, p.maintenance
	}
	if u.User.Username() != login || u.Path != "/"+db {
		return errors.New("unexpected archive database or login")
	}
	return nil
}

// Every network path, including the scratch pool, gets the same canonical URL.
// No caller-provided roots, service files, fallback hosts or transport downgrade.
func archiveURL(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Hostname() == "" || strings.Contains(strings.ToLower(u.Hostname()), "-pooler") || u.User.Username() == "" || !dbName.MatchString(strings.TrimPrefix(u.Path, "/")) || strings.ContainsAny(u.Host, ",/") || u.Fragment != "" {
		return "", errors.New("direct database URL required")
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return "", errors.New("invalid archive database options")
	}
	for k, v := range q {
		if !archiveOption(k, v) {
			return "", errors.New("unsupported archive database option")
		}
	}
	// Without a port, pgx would read PGPORT and the archive client would not.
	u.Host = net.JoinHostPort(u.Hostname(), cmp.Or(u.Port(), "5432"))
	q.Set("sslmode", "verify-full")
	q.Set("sslrootcert", "system")
	q.Set("channel_binding", cmp.Or(q.Get("channel_binding"), "prefer"))
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func archiveOption(k string, v []string) bool {
	return len(v) == 1 && (k == "sslmode" && v[0] == "verify-full" || k == "channel_binding" && (v[0] == "prefer" || v[0] == "require"))
}

func clientCommand(ctx context.Context, direct, binary string, args ...string) (*exec.Cmd, error) {
	u, err := url.Parse(direct)
	if err != nil {
		return nil, errors.New("invalid database URL")
	}
	q := u.Query()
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
	cmd.Env = []string{"PGHOST=" + u.Hostname(), "PGPORT=" + u.Port(), "PGUSER=" + u.User.Username(), "PGPASSWORD=" + pass, "PGDATABASE=" + u.Path[1:], "PGSSLMODE=" + q.Get("sslmode"), "PGCHANNELBINDING=" + cmp.Or(q.Get("channel_binding"), "prefer"), "PGSSLROOTCERT=" + q.Get("sslrootcert"), "SSL_CERT_FILE=" + roots}
	return cmd, nil
}

func (j archiveJob) connect(ctx context.Context, drill bool) (*pgx.Conn, error) {
	if err := j.policy.target(j.database, drill); err != nil {
		return nil, err
	}
	conn, err := pgx.Connect(ctx, j.database)
	if err != nil {
		return nil, errors.New("archive connection failed")
	}
	login, name := j.policy.backupLogin, j.policy.serving
	if drill {
		login, name = j.policy.drillLogin, j.policy.maintenance
	}
	var ok bool
	err = conn.QueryRow(ctx, `SELECT current_database()=$1 AND session_user=$2 AND current_user=session_user
 AND rolcanlogin AND NOT rolsuper AND NOT rolcreaterole AND NOT rolreplication AND rolbypassrls
 AND rolcreatedb=$3 AND pg_has_role('pg_read_all_data','USAGE')=NOT $3
 AND NOT EXISTS(SELECT FROM pg_roles other WHERE other.oid<>r.oid
   AND ($3 OR other.rolname<>'pg_read_all_data') AND pg_has_role(other.oid,'MEMBER'))
 AND NOT EXISTS(SELECT FROM pg_auth_members WHERE member=r.oid AND admin_option)
 AND EXISTS(SELECT FROM pg_database WHERE datname=$4 AND datdba<>r.oid AND NOT has_database_privilege(oid,'CREATE')
  AND (NOT $3 OR NOT has_database_privilege(oid,'CONNECT')))
 AND NOT EXISTS(SELECT FROM pg_shdepend d JOIN pg_database db ON db.oid=d.dbid
  WHERE db.datname=$4 AND d.refclassid='pg_authid'::regclass AND d.refobjid=r.oid AND d.deptype='o')
 FROM pg_roles r WHERE rolname=session_user`, name, login, drill, j.policy.serving).Scan(&ok)
	if err != nil || !ok || CheckDatabaseMarker(ctx, conn, "production", j.database) != nil {
		_ = conn.Close(ctx)
		return nil, errors.New("dedicated archive role and production marker required")
	}
	return conn, nil
}

func checkReadOnly(ctx context.Context, db readerDB) error {
	var writes bool
	err := db.QueryRow(ctx, `SELECT EXISTS(SELECT FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace
 WHERE n.nspname !~ '^pg_' AND n.nspname<>'information_schema' AND
 ((c.relkind IN ('r','p','v','f') AND (has_table_privilege(c.oid,'INSERT,UPDATE,DELETE,TRUNCATE,TRIGGER')
 OR has_any_column_privilege(c.oid,'INSERT,UPDATE'))) OR (c.relkind='S' AND has_sequence_privilege(c.oid,'UPDATE,USAGE'))))
 OR EXISTS(SELECT FROM pg_namespace WHERE nspname !~ '^pg_' AND has_schema_privilege(oid,'CREATE'))`).Scan(&writes)
	if err != nil || writes {
		return errors.New("backup login must be read only")
	}
	return nil
}
