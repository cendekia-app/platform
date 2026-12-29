package http

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/communication/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/communication/internal/domain"
)

type SiteForm struct {
	Address string `json:"address" minLength:"3" maxLength:"40" pattern:"^[A-Za-z0-9-]*$" doc:"The last part of the address of the site. Unique across Cendekia."`
	Tagline string `json:"tagline" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"One line under the name of the school."`
}

type SiteSettings struct {
	SiteForm
	Open    bool  `json:"open" doc:"Visitors can read it."`
	Version int32 `json:"version" minimum:"1" maximum:"2147483647"`
}

type SitePageForm struct {
	Title string `json:"title" minLength:"1" maxLength:"80" pattern:"^[^\\x00-\\x1f]*$"`
	Body  string `json:"body" maxLength:"10000" pattern:"^[^\\x00-\\x08\\x0b-\\x1f]*$" doc:"Plain text. A line that starts with ## is a heading, one with - an entry of a list."`
	Place int32  `json:"place" minimum:"0" maximum:"1000" doc:"Lower ones come first."`
}

type SitePageRevision struct {
	PageID  value.ID `json:"pageId" format:"uuid" maxLength:"36"`
	Version int32    `json:"version" minimum:"1" maximum:"2147483647"`
}
type SitePageState struct {
	SiteItemState
	SitePageRevision
}
type SitePage struct {
	SitePageRevision
	Slug string `json:"slug" maxLength:"40" pattern:"^[a-z0-9-]*$"`
	SitePageForm
	Live        bool       `json:"live" doc:"Visitors read a version of it."`
	Changed     bool       `json:"changed" doc:"The draft differs from what visitors read."`
	PublishedAt *time.Time `json:"publishedAt,omitempty" format:"date-time" maxLength:"64" nullable:"false"`
}

type SiteNewsOffer struct {
	ID          value.ID  `json:"id" format:"uuid" maxLength:"36"`
	Title       string    `json:"title" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$"`
	PublishedAt time.Time `json:"publishedAt" format:"date-time" maxLength:"64"`
	On          bool      `json:"on" doc:"It is on the site."`
}

type SitePupil struct {
	ID   value.ID `json:"id" format:"uuid" maxLength:"36"`
	Name string   `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
}

type SitePhoto struct {
	ID       value.ID    `json:"id" format:"uuid" maxLength:"36"`
	Caption  string      `json:"caption" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	URL      string      `json:"url" format:"uri-reference" maxLength:"2048" pattern:"^[^\\x00-\\x1f]*$" doc:"Opens the photo for a few minutes."`
	Live     bool        `json:"live"`
	Children []SitePupil `json:"children" maxItems:"50" nullable:"false" doc:"Who can be recognised."`
}

type SchoolSite struct {
	Name     string          `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Of the school, as its profile says."`
	Settings *SiteSettings   `json:"settings,omitempty" nullable:"false" doc:"Absent until somebody chooses an address."`
	Pages    []SitePage      `json:"pages" maxItems:"200" nullable:"false"`
	News     []SiteNewsOffer `json:"news" maxItems:"200" nullable:"false" doc:"The announcements for the whole school, newest first."`
	Photos   []SitePhoto     `json:"photos" maxItems:"200" nullable:"false" doc:"Newest first."`
}

type SiteOpening struct {
	Open bool `json:"open"`
}

type SiteItemState struct {
	State string `json:"state" enum:"live,draft,removed" doc:"live shows the draft to visitors, draft takes it down, removed deletes it."`
}

type SiteNewsChange struct {
	On bool `json:"on"`
}

type SitePhotoUpload struct {
	Data     []byte     `json:"data" minLength:"4" maxLength:"2796204" format:"byte" contentEncoding:"base64" doc:"A JPEG or PNG of at most 2 MB and 2,400 pixels a side, in base64."`
	Caption  string     `json:"caption" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Children []value.ID `json:"children" maxItems:"50" maxLength:"36" nullable:"false" format:"uuid" doc:"The pupils who can be recognised."`
	Nobody   bool       `json:"nobody" doc:"States that no pupil can be recognised. Needed when children is empty."`
}

type SitePhotoAdded struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
}

type VisitedPage struct {
	Slug        string    `json:"slug" maxLength:"40" pattern:"^[a-z0-9-]*$"`
	Title       string    `json:"title" maxLength:"80" pattern:"^[^\\x00-\\x1f]*$"`
	Body        string    `json:"body" maxLength:"10000" pattern:"^[^\\x00-\\x08\\x0b-\\x1f]*$"`
	PublishedAt time.Time `json:"publishedAt" format:"date-time" maxLength:"64"`
}

type VisitedNews struct {
	ID          value.ID  `json:"id" format:"uuid" maxLength:"36"`
	Title       string    `json:"title" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$"`
	Body        string    `json:"body" maxLength:"4000" pattern:"^[^\\x00-\\x08\\x0b-\\x1f]*$"`
	PublishedAt time.Time `json:"publishedAt" format:"date-time" maxLength:"64"`
}

type VisitedPhoto struct {
	ID      value.ID `json:"id" format:"uuid" maxLength:"36"`
	Caption string   `json:"caption" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Width   int32    `json:"width" minimum:"1" maximum:"4000"`
	Height  int32    `json:"height" minimum:"1" maximum:"4000"`
}

type VisitedSchool struct {
	Address string `json:"address" maxLength:"40" pattern:"^[a-z0-9-]*$"`
	Name    string `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
}

type VisitedSite struct {
	Address        string          `json:"address" maxLength:"40" pattern:"^[a-z0-9-]*$"`
	Name           string          `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Tagline        string          `json:"tagline" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	FoundationName string          `json:"foundationName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Level          string          `json:"level" maxLength:"16" pattern:"^[a-z_]*$" doc:"Of the school, as listLevels names it."`
	SchoolNumber   string          `json:"schoolNumber" maxLength:"20" pattern:"^[^\\x00-\\x1f]*$" doc:"NPSN, or NSM without one."`
	Location       []string        `json:"location" maxItems:"5" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$" nullable:"false" doc:"The postal address, line by line."`
	Phone          string          `json:"phone" maxLength:"40" pattern:"^[^\\x00-\\x1f]*$"`
	Email          string          `json:"email" maxLength:"254" pattern:"^[^\\x00-\\x1f]*$"`
	Pages          []VisitedPage   `json:"pages" maxItems:"200" nullable:"false"`
	News           []VisitedNews   `json:"news" maxItems:"50" nullable:"false" doc:"Newest first."`
	Photos         []VisitedPhoto  `json:"photos" maxItems:"60" nullable:"false" doc:"Newest first."`
	Schools        []VisitedSchool `json:"schools" maxItems:"200" nullable:"false" doc:"The other open sites of the foundation, on the site of its office."`
}

type VisitedPhotoLink struct {
	URL string `json:"url" format:"uri-reference" maxLength:"2048" pattern:"^[^\\x00-\\x1f]*$" doc:"Opens the photo for a few minutes."`
}

type (
	SitePagePath struct {
		Slug string `path:"slug" minLength:"1" maxLength:"40" pattern:"^[a-z0-9-]+$" doc:"The last part of the address of the page."`
	}
	SiteAddressPath struct {
		Address string `path:"address" minLength:"3" maxLength:"40" pattern:"^[a-z0-9-]+$" doc:"The address of the site."`
	}
	saveSiteInput struct {
		Match string `header:"If-Match" maxLength:"20" pattern:"^\"[0-9]+\"$" required:"true" doc:"The version that was read, \"0\" for the first time."`
		Body  SiteForm
	}
	openSiteInput     struct{ Body SiteOpening }
	saveSitePageInput struct {
		SitePagePath
		Body SitePageForm
	}
	setSitePageInput struct {
		SitePagePath
		Body SitePageState
	}
	setSiteNewsInput struct {
		ID   value.ID `path:"announcementId" format:"uuid" maxLength:"36" doc:"Announcement ID."`
		Body SiteNewsChange
	}
	addSitePhotoInput struct{ Body SitePhotoUpload }
	setSitePhotoInput struct {
		ID   value.ID `path:"photoId" format:"uuid" maxLength:"36" doc:"Photo ID."`
		Body SiteItemState
	}
	showSitePhotoInput struct {
		SiteAddressPath
		ID value.ID `path:"photoId" format:"uuid" maxLength:"36" doc:"Photo ID."`
	}
)

const (
	siteProblems = " Problems: site-off, communication-unavailable"
	visitors     = " Public. Problems: rate-limited, site-not-found."
	maxSitePhoto = 3 << 20
)

// visits slows down who tries addresses. A site is built with one request and one for each photo.
func newVisits() *server.RollingLimit { return server.NewRollingLimit(120, time.Minute) }

func siteProblem(err error) error {
	var children *domain.ChildError
	var stale *domain.VersionError
	switch {
	case errors.As(err, &stale):
		return &app.VersionConflict{ProblemDetails: *fault(412, "version-conflict", "Isi situs berubah. Buka lagi dan baca versi terbaru."), CurrentVersion: stale.Current}
	case errors.As(err, &children):
		p := fault(422, "child-no-consent", "Ada murid yang walinya belum menyetujui")
		for _, name := range children.Names {
			p.Errors = append(p.Errors, app.ProblemDetail{Location: "body", Message: name})
		}
		return p
	case errors.Is(err, domain.ErrSiteOff):
		return fault(403, "site-off", "Situs sekolah belum dibuka untuk sekolah ini")
	case errors.Is(err, domain.ErrNoSite):
		return fault(404, "site-not-found", "Situs tidak ditemukan")
	case errors.Is(err, domain.ErrNotFound):
		return fault(404, "not-found", "Data tidak ditemukan")
	case errors.Is(err, domain.ErrAddressTaken):
		return fault(409, "address-taken", "Alamat ini sudah dipakai sekolah lain")
	case errors.Is(err, domain.ErrPhoto):
		return fault(422, "photo-invalid", "Pakai foto JPG atau PNG, paling besar 2 MB")
	case errors.Is(err, domain.ErrNoStorage):
		return fault(503, "communication-unavailable", "Foto belum bisa disimpan")
	}
	return problem(err)
}

func siteWrite(h Handler, run func(*application.Sites) error) (*struct{}, error) {
	if h.sites == nil {
		return nil, errNoDatabase
	}
	if err := run(h.sites); err != nil {
		return nil, siteProblem(err)
	}
	return &struct{}{}, nil
}

func (h Handler) siteContracts(c app.Contracts) {
	const read, update, publish = "communication.site.read", "communication.site.update", "communication.site.publish"
	app.Handle[struct{}, result[SchoolSite]](c, "unit", read, huma.Operation{
		OperationID: "getSite", Method: "GET", Path: "/site", Summary: "Read the site with its drafts", Description: "Pages, announcements that can be news, and photos." + siteProblems + ".",
	}, h.site)
	app.Handle[saveSiteInput, struct{}](c, "unit", update, huma.Operation{
		OperationID: "saveSite", Method: "PUT", Path: "/site", Summary: "Save the address of the site", DefaultStatus: 204, RequestBody: body("The address and the line under the name."),
		Description: "The first time makes the site. It stays closed." + siteProblems + ", address-taken, version-conflict.", Errors: []int{409, 412, 428},
	}, func(ctx context.Context, in *saveSiteInput) (*struct{}, error) {
		return siteWrite(h, func(s *application.Sites) error {
			return s.Save(ctx, domain.Site{Address: in.Body.Address, Tagline: in.Body.Tagline, Version: version(in.Match)})
		})
	})
	app.Handle[openSiteInput, struct{}](c, "unit", publish, huma.Operation{
		OperationID: "openSite", Method: "POST", Path: "/site/opening", Summary: "Open or close the site", DefaultStatus: 204, RequestBody: body("Whether visitors can read it."),
		Description: "All of it at once." + siteProblems + ", site-not-found.", Errors: []int{404},
	}, func(ctx context.Context, in *openSiteInput) (*struct{}, error) {
		return siteWrite(h, func(s *application.Sites) error { return s.SetOpen(ctx, in.Body.Open) })
	})
	app.Handle[saveSitePageInput, struct{}](c, "unit", update, huma.Operation{
		OperationID: "saveSitePage", Method: "PUT", Path: "/site/pages/{slug}", Summary: "Save the draft of a page", DefaultStatus: 204, RequestBody: body("The title and the text."),
		Description: "Visitors go on reading what was published." + siteProblems + ", site-not-found.", Errors: []int{404},
	}, func(ctx context.Context, in *saveSitePageInput) (*struct{}, error) {
		return siteWrite(h, func(s *application.Sites) error {
			return s.SavePage(ctx, domain.SitePage{Slug: in.Slug, Title: in.Body.Title, Body: in.Body.Body, Place: in.Body.Place})
		})
	})
	app.Handle[setSitePageInput, struct{}](c, "unit", publish, huma.Operation{
		OperationID: "publishSitePage", Method: "POST", Path: "/site/pages/{slug}/state", Summary: "Publish a page, take it down or remove it", DefaultStatus: 204, RequestBody: body("The new state."),
		Description: "Send the pageId and version read. A name of a pupil without consent refuses it and is named." + siteProblems + ", site-not-found, not-found, child-no-consent, version-conflict.", Errors: []int{404, 412},
	}, func(ctx context.Context, in *setSitePageInput) (*struct{}, error) {
		return siteWrite(h, func(s *application.Sites) error {
			return s.SetPage(ctx, in.Slug, in.Body.State, in.Body.PageID, in.Body.Version)
		})
	})
	app.Handle[setSiteNewsInput, struct{}](c, "unit", publish, huma.Operation{
		OperationID: "setSiteNews", Method: "PUT", Path: "/site/news/{announcementId}", Summary: "Put an announcement on the site or take it off", DefaultStatus: 204, RequestBody: body("Whether it is news."),
		Description: "Only a published one for the whole school." + siteProblems + ", site-not-found, not-found, child-no-consent.", Errors: []int{404},
	}, func(ctx context.Context, in *setSiteNewsInput) (*struct{}, error) {
		return siteWrite(h, func(s *application.Sites) error { return s.SetNews(ctx, in.ID, in.Body.On) })
	})
	app.Handle[addSitePhotoInput, result[SitePhotoAdded]](c, "unit", update, huma.Operation{
		OperationID: "addSitePhoto", Method: "POST", Path: "/site/photos", Summary: "Add a photo", RequestBody: body("The photo, its caption and who can be recognised."), MaxBodyBytes: maxSitePhoto,
		Description: "It is drawn again, so nothing the camera wrote stays. The principal publishes it." + siteProblems + ", site-not-found, not-found, photo-invalid.", Errors: []int{404, 413},
	}, h.addPhoto)
	app.Handle[setSitePhotoInput, struct{}](c, "unit", publish, huma.Operation{
		OperationID: "changeSitePhoto", Method: "PUT", Path: "/site/photos/{photoId}", Summary: "Publish a photo, take it down or remove it", DefaultStatus: 204, RequestBody: body("The new state."),
		Description: "A pupil on it without consent refuses it and is named." + siteProblems + ", site-not-found, not-found, child-no-consent.", Errors: []int{404},
	}, func(ctx context.Context, in *setSitePhotoInput) (*struct{}, error) {
		return siteWrite(h, func(s *application.Sites) error { return s.SetPhoto(ctx, in.ID, in.Body.State) })
	})
	visit(c, h, huma.Operation{
		OperationID: "showSite", Method: "GET", Path: "/sites/{address}", Summary: "Read what a school published", Description: "What is about a child whose guardian does not agree now is left out." + visitors,
	}, h.show)
	visit(c, h, huma.Operation{
		OperationID: "showSitePhoto", Method: "GET", Path: "/sites/{address}/photos/{photoId}", Summary: "Open a photo a school published", Description: "The link lasts for a few minutes." + visitors,
	}, func(ctx context.Context, in *showSitePhotoInput) (VisitedPhotoLink, error) {
		url, err := h.sites.Photo(ctx, in.Address, in.ID)
		return VisitedPhotoLink{URL: url}, err
	})
}

// visit registers an operation for people without an account.
func visit[I, O any](c app.Contracts, h Handler, op huma.Operation, fn func(context.Context, *I) (O, error)) {
	op.Metadata, op.Security = map[string]any{app.Public: true}, []map[string][]string{}
	app.Handle(c, "global", "communication.public_site.read", op, func(ctx context.Context, in *I) (*result[O], error) {
		if h.sites == nil {
			return nil, errNoDatabase
		}
		wait := h.visits.Take(time.Now(), server.PeerKey(server.ClientIP(ctx).String()))
		if retry := server.RetryAfter(wait); retry != "" {
			return nil, huma.ErrorWithHeaders(fault(429, "rate-limited", "Terlalu banyak permintaan. Coba lagi sebentar"), map[string][]string{"Retry-After": {retry}})
		}
		out, err := fn(ctx, in)
		if err != nil {
			return nil, siteProblem(err)
		}
		return private(out), nil
	})
}

func (h Handler) site(ctx context.Context, _ *struct{}) (*result[SchoolSite], error) {
	if h.sites == nil {
		return nil, errNoDatabase
	}
	w, err := h.sites.Workshop(ctx)
	if err != nil {
		return nil, siteProblem(err)
	}
	out := SchoolSite{Name: w.Name, Pages: make([]SitePage, len(w.Pages)), News: make([]SiteNewsOffer, len(w.News)), Photos: make([]SitePhoto, len(w.Photos))}
	if w.Site != nil {
		out.Settings = &SiteSettings{SiteForm: SiteForm{Address: w.Site.Address, Tagline: w.Site.Tagline}, Open: w.Site.Open, Version: w.Site.Version}
	}
	for i, p := range w.Pages {
		out.Pages[i] = SitePage{SitePageRevision: SitePageRevision{PageID: p.ID, Version: p.Version}, Slug: p.Slug, SitePageForm: SitePageForm{Title: p.Title, Body: p.Body, Place: p.Place}}
		if p.Live != nil {
			out.Pages[i].Live, out.Pages[i].PublishedAt = true, &p.Live.At
			out.Pages[i].Changed = p.Live.Title != p.Title || p.Live.Body != p.Body
		}
	}
	for i, n := range w.News {
		out.News[i] = SiteNewsOffer{ID: n.ID, Title: n.Title, PublishedAt: n.At, On: n.On}
	}
	for i, p := range w.Photos {
		out.Photos[i] = SitePhoto{ID: p.ID, Caption: p.Caption, URL: w.Links[p.ID], Live: p.Live, Children: make([]SitePupil, len(p.Children))}
		for j, id := range p.Children {
			out.Photos[i].Children[j] = SitePupil{ID: id, Name: w.Pupils[id]}
		}
	}
	return private(out), nil
}

func (h Handler) addPhoto(ctx context.Context, in *addSitePhotoInput) (*result[SitePhotoAdded], error) {
	if h.sites == nil {
		return nil, errNoDatabase
	}
	id, err := h.sites.AddPhoto(ctx, application.NewPhoto{Data: in.Body.Data, Caption: strings.TrimSpace(in.Body.Caption), Children: in.Body.Children, Nobody: in.Body.Nobody})
	if err != nil {
		return nil, siteProblem(err)
	}
	return private(SitePhotoAdded{ID: id}), nil
}

func (h Handler) show(ctx context.Context, in *SiteAddressPath) (VisitedSite, error) {
	v, err := h.sites.Show(ctx, in.Address)
	if err != nil {
		return VisitedSite{}, err
	}
	out := VisitedSite{
		Address: v.Site.Address, Name: v.Card.Name, Tagline: v.Site.Tagline, FoundationName: v.Card.Foundation, Level: v.Card.Level, SchoolNumber: v.Card.Number, Location: append([]string{}, v.Card.Address...), Phone: v.Card.Phone, Email: v.Card.Email,
		Pages: make([]VisitedPage, len(v.Pages)), News: make([]VisitedNews, len(v.News)), Photos: make([]VisitedPhoto, len(v.Photos)), Schools: make([]VisitedSchool, len(v.Linked)),
	}
	for i, p := range v.Pages {
		out.Pages[i] = VisitedPage{Slug: p.Slug, Title: p.Live.Title, Body: p.Live.Body, PublishedAt: p.Live.At}
	}
	for i, n := range v.News {
		out.News[i] = VisitedNews{ID: n.ID, Title: n.Title, Body: n.Body, PublishedAt: n.At}
	}
	for i, p := range v.Photos {
		out.Photos[i] = VisitedPhoto{ID: p.ID, Caption: p.Caption, Width: p.Width, Height: p.Height}
	}
	for i, s := range v.Linked {
		out.Schools[i] = VisitedSchool(s)
	}
	return out, nil
}
