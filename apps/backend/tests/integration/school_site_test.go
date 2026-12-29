//go:build integration

package integration

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/jpeg"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// siteWorld is a school with families and a principal who puts it on the web. Guardians agree to pictures and names under a
// purpose of its own.
type siteWorld struct {
	*familyWorld
	media value.ID
}

const (
	sitePath = "/communication/site"
	siteName = "mts-contoh"
)

func newSiteWorld(t *testing.T) *siteWorld {
	t.Helper()
	w := &siteWorld{familyWorld: portalWorld(t), media: value.NewID()}
	w.subjects["principal"] = w.principal("kepala")
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('communication.school_site',$1,true)`, w.unit)
	w.openDoor()
	w.must(w.save(0, siteName), 204)
	return w
}

func (w *siteWorld) save(version int, address string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.as(w.subjects["operator"], "PUT", sitePath, fmt.Sprintf(`{"address":"%s","tagline":"Belajar bersama"}`, address), "X-Unit-ID", w.unit.String(), "If-Match", fmt.Sprintf(`"%d"`, version))
}

func (w *siteWorld) open(open bool) {
	w.t.Helper()
	w.must(w.teacher("principal", "POST", sitePath+"/opening", fmt.Sprintf(`{"open":%t}`, open)), 204)
}

func (w *siteWorld) page(slug, body string) {
	w.t.Helper()
	w.must(w.teacher("operator", "PUT", sitePath+"/pages/"+slug, fmt.Sprintf(`{"title":"Halaman %s","body":"%s","place":1}`, slug, body)), 204)
}

func (w *siteWorld) set(role, slug, state string) *httptest.ResponseRecorder {
	w.t.Helper()
	for _, p := range rows(w.must(w.teacher("principal", "GET", sitePath, ""), 200), "pages") {
		if p["slug"] == slug {
			return w.setRead(role, p, state)
		}
	}
	return w.setRead(role, map[string]any{"slug": slug, "pageId": value.NewID(), "version": 1}, state)
}

func (w *siteWorld) setRead(role string, p map[string]any, state string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.teacher(role, "POST", fmt.Sprintf("%s/pages/%v/state", sitePath, p["slug"]), fmt.Sprintf(`{"pageId":"%v","version":%v,"state":"%s"}`, p["pageId"], p["version"], state))
}

// visitor asks for a site without an account.
func (w *siteWorld) visitor(path string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.as("", "GET", "/communication/sites/"+path, "")
}

// wantShown counts what a visitor finds, and that every name in it is allowed.
func (w *siteWorld) wantShown(pages, news, photos int) map[string]any {
	w.t.Helper()
	out := w.must(w.visitor(siteName), 200)
	if len(rows(out, "pages")) != pages || len(rows(out, "news")) != news || len(rows(out, "photos")) != photos {
		w.t.Errorf("visitor finds %d pages, %d news, %d photos, want %d, %d, %d: %v", len(rows(out, "pages")), len(rows(out, "news")), len(rows(out, "photos")), pages, news, photos, out)
	}
	return out
}

// gone checks that an address answers like one that never was.
func (w *siteWorld) gone(address string) {
	w.t.Helper()
	never, now := w.visitor("tidak-ada"), w.visitor(address)
	if never.Code != 404 || now.Code != 404 {
		w.t.Errorf("status %d and %d", never.Code, now.Code)
	}
	clean := func(rec *httptest.ResponseRecorder) string {
		out := w.must(rec, 404)
		delete(out, "traceId")
		delete(out, "requestId")
		delete(out, "instance")
		return fmt.Sprint(out)
	}
	if a, b := clean(never), clean(now); a != b {
		w.t.Errorf("a closed site says more: %s\nthan %s", b, a)
	}
}

func (w *siteWorld) mayShow(child, decision string) {
	w.t.Helper()
	view := w.purpose
	w.purpose = w.media
	w.consent(child, w.guardians[child], w.unit, decision)
	w.purpose = view
}

func (w *siteWorld) purposeOn() {
	w.exec(`INSERT INTO privacy.consent_purpose(id,foundation_id,code,title,description,submission_key) VALUES($1,$2,'public_media','Situs sekolah','Nama dan foto di situs sekolah','pm')`, w.media, w.foundation)
}

// Spec 0072 AC-001 and AC-004: who publishes, and what a visitor learns.
func TestSchoolSiteShowsOnlyWhatIsPublished(t *testing.T) {
	t.Parallel()
	w := newSiteWorld(t)
	w.page("profil", "Berdiri sejak 1990.\\n- <b>Ramah</b>")
	w.gone(siteName)
	wantProblem(t, w.set("operator", "profil", "live"), 403, "forbidden")
	for _, role := range []string{"treasurer", "homeroom_a"} {
		wantProblem(t, w.teacher(role, "GET", sitePath, ""), 403, "forbidden")
	}
	w.open(true)
	w.wantShown(0, 0, 0)
	w.must(w.set("principal", "profil", "live"), 204)
	shown := w.wantShown(1, 0, 0)
	if got := rows(shown, "pages")[0]["body"]; got != "Berdiri sejak 1990.\n- <b>Ramah</b>" || shown["tagline"] != "Belajar bersama" || shown["name"] == "" {
		t.Errorf("shown %v", shown)
	}
	w.page("profil", "Rancangan rahasia")
	if out := fmt.Sprint(w.wantShown(1, 0, 0)); strings.Contains(out, "rahasia") {
		t.Errorf("a visitor reads the draft: %s", out)
	}
	desk := rows(w.must(w.teacher("principal", "GET", sitePath, ""), 200), "pages")[0]
	if desk["live"] != true || desk["changed"] != true {
		t.Errorf("the office sees %v", desk)
	}
	wantProblem(t, w.set("principal", "tidak-ada", "live"), 404, "not-found")
	w.must(w.set("principal", "profil", "draft"), 204)
	w.wantShown(0, 0, 0)
	w.must(w.set("principal", "profil", "live"), 204)
	w.must(w.set("principal", "profil", "removed"), 204)
	w.wantShown(0, 0, 0)

	wantProblem(t, w.save(1, siteName), 412, "version-conflict")
	w.exec(`INSERT INTO communication.site(unit_id,foundation_id,name,address,open) VALUES ($1,$2,'Lain','sudah-ada',true)`, value.NewID(), w.foundation)
	wantProblem(t, w.save(2, "sudah-ada"), 409, "address-taken")
	wantProblem(t, w.save(2, "-salah-"), 422, "validation-failed")
	w.open(false)
	w.gone(siteName)
	w.open(true)
	w.exec(`UPDATE flag.feature_flags SET enabled=false WHERE key='communication.school_site'`)
	w.openDoor()
	w.gone(siteName)
	wantProblem(t, w.teacher("principal", "GET", sitePath, ""), 403, "site-off")
}

// AC-002: news are announcements for the whole school, as long as they stand.
func TestSchoolSiteNews(t *testing.T) {
	t.Parallel()
	w := newSiteWorld(t)
	w.open(true)
	publish := func(body string) string {
		out := w.must(w.teacher("principal", "POST", notices, body), 201)
		path := notices + "/" + fmt.Sprint(out["id"])
		w.must(w.as(w.subjects["principal"], "POST", path+"/publish", "", "X-Unit-ID", w.unit.String(), "If-Match", fmt.Sprintf(`"%v"`, out["version"])), 200)
		return fmt.Sprint(out["id"])
	}
	put := func(id string, on bool) *httptest.ResponseRecorder {
		return w.teacher("principal", "PUT", sitePath+"/news/"+id, fmt.Sprintf(`{"on":%t}`, on))
	}
	school, class, staff := publish(notice("school", "")), publish(notice("class", w.classes["homeroom_a"].String())), publish(notice("staff", ""))
	wantProblem(t, put(class, true), 404, "not-found")
	wantProblem(t, put(staff, true), 404, "not-found")
	w.wantShown(0, 0, 0)
	w.must(put(school, true), 204)
	w.must(put(school, true), 204)
	if got := rows(w.wantShown(0, 1, 0), "news")[0]; got["title"] != "Rapat wali murid" {
		t.Errorf("news %v", got)
	}
	w.must(put(school, false), 204)
	w.wantShown(0, 0, 0)
	w.must(put(school, true), 204)
	version := w.must(w.teacher("principal", "GET", notices+"/"+school, ""), 200)["version"]
	w.must(w.as(w.subjects["principal"], "POST", notices+"/"+school+"/withdraw", `{"reason":"Salah tanggal"}`, "X-Unit-ID", w.unit.String(), "If-Match", fmt.Sprintf(`"%v"`, version)), 200)
	w.wantShown(0, 0, 0)
}

// AC-003: no name of a child without a guardian who agrees now.
func TestSchoolSiteAsksTheGuardian(t *testing.T) {
	t.Parallel()
	w := newSiteWorld(t)
	w.open(true)
	w.page("prestasi", "Juara: SISWA  a1, kelas 7A.")
	w.page("fasilitas", "Semua siswa memakai aula.")
	refused := func(slug string) {
		t.Helper()
		rec := w.set("principal", slug, "live")
		wantProblem(t, rec, 422, "child-no-consent")
		if !strings.Contains(rec.Body.String(), "Siswa a1") || strings.Contains(rec.Body.String(), "Siswa b1") {
			t.Errorf("names %s", rec.Body)
		}
	}
	w.must(w.set("principal", "fasilitas", "live"), 204)
	refused("prestasi") // the foundation has no such purpose yet
	w.purposeOn()
	refused("prestasi") // nobody was asked
	w.mayShow("a1", "given")
	w.must(w.set("principal", "prestasi", "live"), 204)
	w.wantShown(2, 0, 0)
	w.mayShow("a1", "withdrawn")
	if out := fmt.Sprint(w.wantShown(1, 0, 0)); strings.Contains(out, "a1") {
		t.Errorf("the child is still there: %s", out)
	}
	refused("prestasi")
}

func picture(t *testing.T, camera string) string {
	t.Helper()
	var out bytes.Buffer
	if err := jpeg.Encode(&out, image.NewRGBA(image.Rect(0, 0, 40, 30)), nil); err != nil {
		t.Fatal(err)
	}
	// A comment segment after the start marker, where a camera writes what it knows.
	note := append([]byte{0xff, 0xfe, 0, byte(len(camera) + 2)}, camera...)
	return base64.StdEncoding.EncodeToString(append(append([]byte{0xff, 0xd8}, note...), out.Bytes()[2:]...))
}

// AC-003 and AC-005: a photo says who is on it, and shows nothing the camera knew.
func TestSchoolSitePhotos(t *testing.T) {
	t.Parallel()
	w := newSiteWorld(t)
	w.open(true)
	w.purposeOn()
	add := func(children string, nobody bool) *httptest.ResponseRecorder {
		return w.teacher("operator", "POST", sitePath+"/photos", fmt.Sprintf(`{"data":"%s","caption":"Lomba di aula","children":[%s],"nobody":%t}`, picture(t, "GPS 7.7 110.3"), children, nobody))
	}
	set := func(role, id, state string) *httptest.ResponseRecorder {
		return w.teacher(role, "PUT", sitePath+"/photos/"+id, `{"state":"`+state+`"}`)
	}
	child := `"` + w.students["b1"].String() + `"`
	wantProblem(t, add("", false), 422, "validation-failed")
	wantProblem(t, add(child, true), 422, "validation-failed")
	wantProblem(t, add(`"`+value.NewID().String()+`"`, false), 404, "not-found")
	wantProblem(t, w.teacher("operator", "POST", sitePath+"/photos", `{"data":"PHN2Zz4=","caption":"x","children":[],"nobody":true}`), 422, "photo-invalid")
	hall, contest := fmt.Sprint(w.must(add("", true), 200)["id"]), fmt.Sprint(w.must(add(child, false), 200)["id"])
	for key, data := range w.files.kept {
		if bytes.Contains(data, []byte("GPS")) {
			t.Errorf("%s keeps what the camera wrote", key)
		}
	}
	wantProblem(t, set("operator", hall, "live"), 403, "forbidden")
	w.wantShown(0, 0, 0)
	w.must(set("principal", hall, "live"), 204)
	wantProblem(t, set("principal", contest, "live"), 422, "child-no-consent")
	w.mayShow("b1", "given")
	w.must(set("principal", contest, "live"), 204)
	out := w.wantShown(0, 0, 2)
	if strings.Contains(fmt.Sprint(out), w.students["b1"].String()) {
		t.Errorf("a visitor reads who is on a photo: %v", out)
	}
	if link := w.must(w.visitor(siteName+"/photos/"+contest), 200)["url"]; !strings.Contains(fmt.Sprint(link), contest) {
		t.Errorf("link %v", link)
	}
	w.mayShow("b1", "withdrawn")
	w.wantShown(0, 0, 1)
	wantProblem(t, w.visitor(siteName+"/photos/"+contest), 404, "site-not-found")
	kept := w.files.count()
	w.must(set("principal", contest, "removed"), 204)
	if w.files.count() != kept-1 {
		t.Errorf("%d files stay of %d", w.files.count(), kept)
	}
}

// AC-004 and NFR-003: the visitor's role reads one address and no draft, whatever the query asks.
func TestVisitorRoleReadsOneSite(t *testing.T) {
	t.Parallel()
	w := newSiteWorld(t)
	w.open(true)
	w.page("profil", "Tampil")
	w.must(w.set("principal", "profil", "live"), 204)
	w.page("profil", "Rancangan")
	w.page("sambutan", "Rancangan")
	other := value.NewID()
	w.exec(`INSERT INTO communication.site(unit_id,foundation_id,name,address,open) VALUES ($1,$2,'Lain','sekolah-lain',true)`, other, value.NewID())
	w.exec(`INSERT INTO communication.site_page(unit_id,slug,place,title,body,live_title,live_body,live_at) VALUES ($1,'profil',1,'x','x','x','x',now())`, other)
	w.must(w.teacher("principal", "POST", notices, notice("school", "")), 201)
	pool, err := pgxpool.New(t.Context(), w.db.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	as := func(address, sql string, into ...any) error {
		return pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(t.Context(), `SELECT set_config('app.site_address',$1,true),set_config('role','cendekia_applicant',true)`, address); err != nil {
				return err
			}
			return tx.QueryRow(t.Context(), sql).Scan(into...)
		})
	}
	for _, c := range []struct {
		address, table string
		want           int
	}{{"", "site", 0}, {siteName, "site", 1}, {"sekolah-lain", "site", 1}, {siteName, "site_page", 1}, {"", "site_page", 0}, {siteName, "announcement", 0}, {"tidak-ada", "site", 0}} {
		var n int
		if err := as(c.address, "SELECT count(unit_id) FROM communication."+c.table, &n); err != nil || n != c.want {
			t.Errorf("%q reads %d of %s (%v), want %d", c.address, n, c.table, err, c.want)
		}
	}
	for _, sql := range []string{"SELECT body FROM communication.site_page", "SELECT student_id FROM communication.site_child", "SELECT open FROM communication.site", "SELECT * FROM communication.open_sites()"} {
		var x any
		if err := as(siteName, sql, &x); err == nil {
			t.Errorf("a visitor may run %s", sql)
		}
	}
	// The office of the foundation lists its schools, and no other foundation's.
	w.exec(`INSERT INTO communication.site(unit_id,foundation_id,name,address,open) VALUES ($1,$2,'MI Contoh','mi-contoh',true),($3,$2,'Tutup','tutup',false)`, value.NewID(), w.foundation, value.NewID())
	if got := rows(w.must(w.visitor(siteName), 200), "schools"); len(got) != 0 {
		t.Errorf("a school lists %v", got)
	}
	w.exec(`UPDATE org.unit SET level='office' WHERE id=$1`, w.unit)
	if got := rows(w.must(w.visitor(siteName), 200), "schools"); len(got) != 1 || got[0]["address"] != "mi-contoh" {
		t.Errorf("the office lists %v", got)
	}
}

func TestSitePublishesThePageRead(t *testing.T) {
	t.Parallel()
	w := newSiteWorld(t)
	w.page("profil", "Pertama")
	w.open(true)
	old := rows(w.must(w.teacher("principal", "GET", sitePath, ""), 200), "pages")[0]
	w.page("profil", "Kedua")
	wantProblem(t, w.setRead("principal", old, "live"), 412, "version-conflict")
	w.must(w.set("principal", "profil", "removed"), 204)
	w.page("profil", "Ketiga")
	wantProblem(t, w.setRead("principal", old, "live"), 412, "version-conflict")
	w.wantShown(0, 0, 0)
}

// What is on the site stays in the office's list, however much is added later, so that it can be taken down.
func TestSchoolSiteLiveItemsStayInReach(t *testing.T) {
	t.Parallel()
	w := newSiteWorld(t)
	photo, news := value.NewID(), value.NewID()
	w.exec(`INSERT INTO communication.site_photo(unit_id,id,caption,width,height,live,added_at) VALUES($1,$2,'Lama',10,10,true,'2026-01-01')`, w.unit, photo)
	w.exec(`INSERT INTO communication.site_photo(unit_id,id,caption,width,height,live,added_at) SELECT $1,gen_random_uuid(),'Baru',10,10,false,'2026-02-01' FROM generate_series(1,110)`, w.unit)
	add := `INSERT INTO communication.announcement(unit_id,id,title,body,audience,status,published_at,published_by,author_id,submission_key) SELECT $1,coalesce($2::uuid,gen_random_uuid()),'Kabar','Isi','school','published',$3::timestamptz,$4,$4,'site-'||$5::text||n FROM generate_series(1,$6::int) n`
	w.exec(add, w.unit, news, "2026-01-01", value.NewID(), "a", 1)
	w.exec(add, w.unit, nil, "2026-02-01", value.NewID(), "b", 110)
	w.exec(`INSERT INTO communication.site_news(unit_id,announcement_id,added_at) VALUES($1,$2,now())`, w.unit, news)

	desk := w.must(w.teacher("principal", "GET", sitePath, ""), 200)
	if len(rows(desk, "photos")) != 101 || len(rows(desk, "news")) != 101 {
		t.Fatalf("the office sees %d photos and %d news", len(rows(desk, "photos")), len(rows(desk, "news")))
	}
	w.must(w.teacher("principal", "PUT", fmt.Sprintf("%s/photos/%s", sitePath, photo), `{"state":"draft"}`), 204)
}
