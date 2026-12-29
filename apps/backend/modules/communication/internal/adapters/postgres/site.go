package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	a "github.com/cendekia-app/platform/apps/backend/modules/communication/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/communication/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy"
)

// Files keeps the photos of a site in private storage.
type Files interface {
	Stage(ctx context.Context, tx pgx.Tx, key string, data []byte) error
	Delete(ctx context.Context, key string) error
	DownloadURL(ctx context.Context, key string) (string, error)
}

// Sites keeps the site of a school. Files is nil without storage and Consent without the module that knows it.
type Sites struct {
	Pool    *pgxpool.Pool
	Audit   Trail
	Files   Files
	Consent privacy.ChildProcessing
}

type siteSession struct {
	Sites
	unit value.ID
	tx   db.TenantTx
}

func (s Sites) Within(ctx context.Context, fn func(a.SiteSession) error) error {
	if s.Audit == nil || s.Consent == nil {
		return d.ErrUnavailable
	}
	return db.InTenantTx(ctx, s.Pool, "site transaction", func(tx db.TenantTx) error {
		var unit value.ID
		if err := tx.QueryRow(ctx, `SELECT tenancy.current_unit()`).Scan(&unit); err != nil {
			return failed("find unit", err)
		}
		return fn(siteSession{s, unit, tx})
	})
}

func sitePhotoKey(unit, photo value.ID) string {
	return "units/" + unit.String() + "/communication.site_photo/" + photo.String()
}

func (s Sites) PhotoLink(ctx context.Context, unit, photo value.ID) (string, error) {
	if s.Files == nil {
		return "", d.ErrNoStorage
	}
	link, err := s.Files.DownloadURL(ctx, sitePhotoKey(unit, photo))
	return link, failed("open photo", err)
}

func (s siteSession) Site(ctx context.Context) (*d.Site, error) {
	var x d.Site
	err := s.tx.QueryRow(ctx, `SELECT unit_id,foundation_id,name,address,tagline,open,version FROM communication.site WHERE unit_id=tenancy.current_unit()`).Scan(&x.Unit, &x.Foundation, &x.Name, &x.Address, &x.Tagline, &x.Open, &x.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil //nolint:nilnil // no site yet
	}
	return &x, failed("read site", err)
}

func (s siteSession) SaveSite(ctx context.Context, x d.Site) error {
	sql := `UPDATE communication.site SET name=$1,address=$2,tagline=$3,open=$4,version=$5,foundation_id=$6 WHERE unit_id=tenancy.current_unit() AND version=$5-1`
	if x.Version == 1 {
		sql = `INSERT INTO communication.site(name,address,tagline,open,version,foundation_id) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT (unit_id) DO NOTHING`
	}
	n, err := s.tx.Run(ctx, "save site", sql, x.Name, x.Address, x.Tagline, x.Open, x.Version, x.Foundation)
	if pg, ok := errors.AsType[*pgconn.PgError](err); ok && pg.ConstraintName == "site_address" {
		return d.ErrAddressTaken
	}
	if err != nil || n > 0 {
		return err
	}
	now, err := s.Site(ctx)
	if err != nil {
		return err
	}
	if now == nil {
		return d.ErrNoSite
	}
	return &d.VersionError{Current: now.Version}
}

func scanSitePage(row pgx.CollectableRow) (d.SitePage, error) {
	var p d.SitePage
	var title, body *string
	var at *time.Time
	err := row.Scan(&p.ID, &p.Version, &p.Slug, &p.Place, &p.Title, &p.Body, &title, &body, &at)
	if at != nil {
		p.Live = &d.LivePage{Title: *title, Body: *body, At: *at}
	}
	return p, failed("scan page", err)
}

const readSitePages = `SELECT page_id,version,slug,place,title,body,live_title,live_body,live_at FROM communication.site_page WHERE unit_id=tenancy.current_unit()`

func (s siteSession) PageForUpdate(ctx context.Context, slug string) (*d.SitePage, error) {
	pages, err := db.List(ctx, s.tx, "lock page", readSitePages+` AND slug=$1 FOR UPDATE`, []any{slug}, scanSitePage)
	if err != nil {
		return nil, err
	}
	if len(pages) == 0 {
		return nil, d.ErrNotFound
	}
	return &pages[0], nil
}

func (s siteSession) Pages(ctx context.Context) ([]d.SitePage, error) {
	return db.List(ctx, s.tx, "read pages", readSitePages+` ORDER BY place,slug`, nil, scanSitePage)
}

func (s siteSession) SavePage(ctx context.Context, p d.SitePage) error {
	var title, body *string
	var at *time.Time
	if p.Live != nil {
		title, body, at = &p.Live.Title, &p.Live.Body, &p.Live.At
	}
	_, err := s.tx.Run(ctx, "save page", `INSERT INTO communication.site_page(slug,place,title,body,live_title,live_body,live_at) VALUES($1,$2,$3,$4,$5,$6,$7)
 ON CONFLICT (unit_id,slug) DO UPDATE SET version=site_page.version+1,place=excluded.place,title=excluded.title,body=excluded.body,live_title=excluded.live_title,live_body=excluded.live_body,live_at=excluded.live_at`, p.Slug, p.Place, p.Title, p.Body, title, body, at)
	return err
}

func (s siteSession) RemovePage(ctx context.Context, slug string) error {
	_, err := s.tx.Run(ctx, "remove page", `DELETE FROM communication.site_page WHERE unit_id=tenancy.current_unit() AND slug=$1`, slug)
	return err
}

// Offers and Photos read the newest 100 on the site and the newest 100 off it: what visitors see can always be taken down.
func (s siteSession) Offers(ctx context.Context) ([]a.Offered, error) {
	return db.List(ctx, s.tx, "read news", `SELECT id,title,body,published_at,shown FROM (
  SELECT a.id,a.title,a.body,a.published_at,n.announcement_id IS NOT NULL AS shown,
   row_number() OVER (PARTITION BY n.announcement_id IS NOT NULL ORDER BY a.published_at DESC,a.id DESC) AS place
  FROM communication.announcement a
  LEFT JOIN communication.site_news n ON (n.unit_id,n.announcement_id)=(a.unit_id,a.id)
  WHERE a.unit_id=tenancy.current_unit() AND a.status='published' AND a.audience='school') x
 WHERE place<=100 ORDER BY published_at DESC,id DESC`, nil, func(row pgx.CollectableRow) (a.Offered, error) {
		var o a.Offered
		return o, failed("scan news", row.Scan(&o.ID, &o.Title, &o.Body, &o.At, &o.On))
	})
}

func (s siteSession) SetNews(ctx context.Context, id value.ID, on bool, at time.Time) error {
	if !on {
		_, err := s.tx.Run(ctx, "take news off", `DELETE FROM communication.site_news WHERE unit_id=tenancy.current_unit() AND announcement_id=$1`, id)
		return err
	}
	_, err := s.tx.Run(ctx, "put news on", `INSERT INTO communication.site_news(announcement_id,added_at) VALUES($1,$2) ON CONFLICT DO NOTHING`, id, at)
	return err
}

func (s siteSession) Photos(ctx context.Context) ([]d.SitePhoto, error) {
	out, err := db.List(ctx, s.tx, "read photos", `SELECT id,caption,width,height,live,added_at FROM (
  SELECT *,row_number() OVER (PARTITION BY live ORDER BY added_at DESC,id DESC) AS place
  FROM communication.site_photo WHERE unit_id=tenancy.current_unit()) x
 WHERE place<=100 ORDER BY added_at DESC,id DESC`, nil, scanSitePhoto)
	if err != nil {
		return nil, err
	}
	children, err := s.Children(ctx)
	for i, p := range out {
		out[i].Children = children[d.PhotoItem(p.ID)]
	}
	return out, err
}

func scanSitePhoto(row pgx.CollectableRow) (d.SitePhoto, error) {
	var p d.SitePhoto
	return p, failed("scan photo", row.Scan(&p.ID, &p.Caption, &p.Width, &p.Height, &p.Live, &p.At))
}

func (s siteSession) AddPhoto(ctx context.Context, p d.SitePhoto, data []byte) error {
	if s.Files == nil {
		return d.ErrNoStorage
	}
	if _, err := s.tx.Run(ctx, "add photo", `INSERT INTO communication.site_photo(id,caption,width,height,added_at) VALUES($1,$2,$3,$4,$5)`, p.ID, p.Caption, p.Width, p.Height, p.At); err != nil {
		return err
	}
	return failed("store photo", s.Files.Stage(ctx, s.tx, sitePhotoKey(s.unit, p.ID), data))
}

func (s siteSession) SetPhoto(ctx context.Context, id value.ID, live bool) error {
	_, err := s.tx.Run(ctx, "set photo", `UPDATE communication.site_photo SET live=$2 WHERE unit_id=tenancy.current_unit() AND id=$1`, id, live)
	return err
}

// RemovePhoto also takes the bytes away, as the last step, so that a failure keeps the photo.
func (s siteSession) RemovePhoto(ctx context.Context, id value.ID) error {
	if s.Files == nil {
		return d.ErrNoStorage
	}
	if _, err := s.tx.Run(ctx, "remove photo", `DELETE FROM communication.site_photo WHERE unit_id=tenancy.current_unit() AND id=$1`, id); err != nil {
		return err
	}
	return failed("delete photo", s.Files.Delete(ctx, sitePhotoKey(s.unit, id)))
}

func (s siteSession) SetChildren(ctx context.Context, item string, children []value.ID) error {
	if _, err := s.tx.Run(ctx, "forget children", `DELETE FROM communication.site_child WHERE unit_id=tenancy.current_unit() AND item=$1`, item); err != nil {
		return err
	}
	_, err := s.tx.Run(ctx, "remember children", `INSERT INTO communication.site_child(item,student_id) SELECT DISTINCT $1::text,unnest($2::uuid[])`, item, children)
	return err
}

func (s siteSession) Children(ctx context.Context) (map[string][]value.ID, error) {
	out := map[string][]value.ID{}
	_, err := db.List(ctx, s.tx, "read children", `SELECT item,student_id FROM communication.site_child WHERE unit_id=tenancy.current_unit() ORDER BY item,student_id`, nil, func(row pgx.CollectableRow) (value.ID, error) {
		var item string
		var id value.ID
		err := row.Scan(&item, &id)
		out[item] = append(out[item], id)
		return id, failed("scan child", err)
	})
	return out, err
}

func (s siteSession) Agreed(ctx context.Context, children []value.ID) (map[value.ID]bool, error) {
	if len(children) == 0 {
		return nil, nil
	}
	out, err := s.Consent.CheckChildrenProcessing(ctx, s.tx, children, d.PublicMedia)
	return out, failed("check consent", err)
}

func (s siteSession) Linked(ctx context.Context) ([]a.Linked, error) {
	return db.List(ctx, s.tx, "read sites of the foundation", `SELECT address,name FROM communication.open_sites()`, nil, pgx.RowToStructByPos[a.Linked])
}

func (s siteSession) Note(ctx context.Context, c a.SiteChange) error {
	e := audit.Entry{Action: c.Action, TargetType: "communication.site", TargetID: c.ID}
	for name, v := range c.Fields {
		raw, err := json.Marshal(v)
		if err != nil {
			return fmt.Errorf("audit site: %w", err)
		}
		e.Changes = append(e.Changes, audit.Change{Field: name, New: raw})
	}
	return failed("audit site", s.Audit.Record(ctx, s.tx, e))
}

// visitorScope closes every staff setting and names the one site the visitor asked for.
const visitorScope = `SELECT set_config('app.unit_id','',true),set_config('app.unit_ids','',true),set_config('app.foundation_id','',true),
 set_config('app.tenant_foundation_id','',true),set_config('app.site_address',$1,true),set_config('role','cendekia_applicant',true)`

func (s Sites) Visit(ctx context.Context, address string) (a.Visit, error) {
	var out a.Visit
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, visitorScope, address); err != nil {
			return failed("scope visitor", err)
		}
		err := tx.QueryRow(ctx, `SELECT unit_id,foundation_id,name,address,tagline FROM communication.site`).Scan(&out.Site.Unit, &out.Site.Foundation, &out.Site.Name, &out.Site.Address, &out.Site.Tagline)
		if errors.Is(err, pgx.ErrNoRows) {
			return d.ErrNoSite
		}
		if err != nil {
			return failed("read site", err)
		}
		return visited(ctx, tx, &out)
	})
	if err != nil {
		return a.Visit{}, fmt.Errorf("visitor transaction: %w", err)
	}
	return out, nil
}

func visited(ctx context.Context, tx pgx.Tx, out *a.Visit) error {
	rows, err := tx.Query(ctx, `SELECT slug,place,live_title,live_body,live_at FROM communication.site_page ORDER BY place,slug`)
	if err != nil {
		return failed("read pages", err)
	}
	if out.Pages, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (d.SitePage, error) {
		p := d.SitePage{Live: &d.LivePage{}}
		err := row.Scan(&p.Slug, &p.Place, &p.Live.Title, &p.Live.Body, &p.Live.At)
		return p, failed("scan published page", err)
	}); err != nil {
		return failed("read pages", err)
	}
	if rows, err = tx.Query(ctx, `SELECT id,title,body,published_at FROM communication.announcement ORDER BY published_at DESC,id DESC LIMIT 50`); err != nil {
		return failed("read news", err)
	}
	if out.News, err = pgx.CollectRows(rows, pgx.RowToStructByPos[d.SiteNews]); err != nil {
		return failed("read news", err)
	}
	if rows, err = tx.Query(ctx, `SELECT id,caption,width,height,live,added_at FROM communication.site_photo ORDER BY added_at DESC,id DESC LIMIT 60`); err != nil {
		return failed("read photos", err)
	}
	out.Photos, err = pgx.CollectRows(rows, scanSitePhoto)
	return failed("read photos", err)
}
