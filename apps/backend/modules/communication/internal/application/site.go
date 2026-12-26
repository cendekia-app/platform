package application

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/communication/internal/domain"
)

type (
	// Card is how to reach a school, as its profile says.
	Card struct {
		Name, Foundation, Level, Number, Phone, Email string
		Address                                       []string
		FoundationID                                  value.ID
		Office                                        bool // the office of a foundation
	}
	// Linked is another school of the foundation with an open site.
	Linked struct{ Address, Name string }
	// Offered is an announcement that can be news. On says that it is.
	Offered struct {
		d.SiteNews
		On bool
	}
	// Workshop is everything the office and the principal work with. Site is nil before it is saved.
	Workshop struct {
		Site   *d.Site
		Name   string // of the school
		Pages  []d.SitePage
		News   []Offered
		Photos []d.SitePhoto
		Links  map[value.ID]string // photos open for some minutes
		Pupils map[value.ID]string // who is on the photos
	}
	// Visit is a site as a visitor reads it.
	Visit struct {
		Site   d.Site
		Card   Card
		Pages  []d.SitePage
		News   []d.SiteNews
		Photos []d.SitePhoto
		Linked []Linked
	}
	// NewPhoto is a photo with who can be recognised on it. Nobody has to be said, so that it is not forgotten.
	NewPhoto struct {
		Data     []byte
		Caption  string
		Children []value.ID
		Nobody   bool
	}
	// SiteChange is one audited write. It carries no text.
	SiteChange struct {
		Action string
		ID     value.ID
		Fields map[string]any
	}
)

// SiteSchool answers what other modules know. It refuses a unit without the flag.
type SiteSchool interface {
	Open(ctx context.Context) (unit value.ID, now time.Time, err error)
	Card(ctx context.Context) (Card, error)
	// Pupils names everybody who has a class today.
	Pupils(ctx context.Context) (map[value.ID]string, error)
	// Named names pupils of the unit, also those who left.
	Named(ctx context.Context, ids []value.ID) (map[value.ID]string, error)
	// As is ctx for the school of a site that a visitor asked for.
	As(ctx context.Context, unit, foundation value.ID) context.Context
}

type SiteSession interface {
	Site(ctx context.Context) (*d.Site, error)
	// SaveSite stores version s.Version over the one before it, and answers ErrAddressTaken.
	SaveSite(ctx context.Context, s d.Site) error
	Pages(ctx context.Context) ([]d.SitePage, error)
	SavePage(ctx context.Context, p d.SitePage) error
	RemovePage(ctx context.Context, slug string) error
	// Offers lists the newest announcements for the whole school.
	Offers(ctx context.Context) ([]Offered, error)
	SetNews(ctx context.Context, id value.ID, on bool, at time.Time) error
	Photos(ctx context.Context) ([]d.SitePhoto, error)
	AddPhoto(ctx context.Context, p d.SitePhoto, data []byte) error
	SetPhoto(ctx context.Context, id value.ID, live bool) error
	RemovePhoto(ctx context.Context, id value.ID) error
	// SetChildren remembers whose name or face an item holds.
	SetChildren(ctx context.Context, item string, children []value.ID) error
	Children(ctx context.Context) (map[string][]value.ID, error)
	// Agreed answers which children may be published now.
	Agreed(ctx context.Context, children []value.ID) (map[value.ID]bool, error)
	// Linked lists the other open sites of the foundation.
	Linked(ctx context.Context) ([]Linked, error)
	Note(ctx context.Context, c SiteChange) error
}

type SiteStore interface {
	Within(ctx context.Context, fn func(SiteSession) error) error
	// Visit reads what is published under an address as somebody without an account. It answers ErrNoSite.
	Visit(ctx context.Context, address string) (Visit, error)
	// PhotoLink opens a photo for some minutes.
	PhotoLink(ctx context.Context, unit, photo value.ID) (string, error)
}

// Sites is the public site of a school: the office writes it and the principal publishes it.
type Sites struct {
	School SiteSchool
	Store  SiteStore
}

func (s *Sites) Workshop(ctx context.Context) (Workshop, error) {
	unit, _, err := s.School.Open(ctx)
	if err != nil {
		return Workshop{}, err
	}
	card, err := s.School.Card(ctx)
	if err != nil {
		return Workshop{}, err
	}
	out := Workshop{Name: card.Name, Links: map[value.ID]string{}}
	if err := s.Store.Within(ctx, func(tx SiteSession) (err error) {
		if out.Site, err = tx.Site(ctx); err != nil {
			return err
		}
		if out.Pages, err = tx.Pages(ctx); err != nil {
			return err
		}
		if out.News, err = tx.Offers(ctx); err != nil {
			return err
		}
		out.Photos, err = tx.Photos(ctx)
		return err
	}); err != nil {
		return out, err
	}
	var children []value.ID
	for _, p := range out.Photos {
		children = append(children, p.Children...)
		if out.Links[p.ID], err = s.Store.PhotoLink(ctx, unit, p.ID); err != nil {
			return out, err
		}
	}
	out.Pupils, err = s.School.Named(ctx, children)
	return out, err
}

// write runs a change of a unit that has a site, and notes it.
func (s *Sites) write(ctx context.Context, fn func(tx SiteSession, site d.Site, now time.Time) (SiteChange, error)) error {
	_, now, err := s.School.Open(ctx)
	if err != nil {
		return err
	}
	return s.Store.Within(ctx, func(tx SiteSession) error {
		site, err := tx.Site(ctx)
		if err != nil {
			return err
		}
		if site == nil {
			return d.ErrNoSite
		}
		change, err := fn(tx, *site, now)
		if err != nil {
			return err
		}
		return tx.Note(ctx, change)
	})
}

// Save keeps the address and the line under the name (FR-001).
func (s *Sites) Save(ctx context.Context, x d.Site) error {
	unit, _, err := s.School.Open(ctx)
	if err != nil {
		return err
	}
	if x, err = x.Clean(); err != nil {
		return err
	}
	card, err := s.School.Card(ctx)
	if err != nil {
		return err
	}
	x.Unit, x.Foundation, x.Name = unit, card.FoundationID, card.Name
	x.Version++
	return s.Store.Within(ctx, func(tx SiteSession) error {
		if before, err := tx.Site(ctx); err != nil {
			return err
		} else if before != nil {
			x.Open = before.Open
		}
		if err := tx.SaveSite(ctx, x); err != nil {
			return err
		}
		return tx.Note(ctx, SiteChange{Action: "communication.site.update", ID: unit, Fields: map[string]any{"address": x.Address}})
	})
}

// SetOpen shows or hides everything at once (FR-006).
func (s *Sites) SetOpen(ctx context.Context, open bool) error {
	return s.write(ctx, func(tx SiteSession, site d.Site, _ time.Time) (SiteChange, error) {
		site.Open = open
		site.Version++
		return SiteChange{Action: "communication.site.publish", ID: site.Unit, Fields: map[string]any{"open": open}}, tx.SaveSite(ctx, site)
	})
}

func pageOf(ctx context.Context, tx SiteSession, slug string) (*d.SitePage, error) {
	pages, err := tx.Pages(ctx)
	if err != nil {
		return nil, err
	}
	if i := slices.IndexFunc(pages, func(p d.SitePage) bool { return p.Slug == slug }); i >= 0 {
		return &pages[i], nil
	}
	return nil, d.ErrNotFound
}

// SavePage keeps a draft. What visitors read stays as it is (FR-002).
func (s *Sites) SavePage(ctx context.Context, p d.SitePage) error {
	p, err := p.Clean()
	if err != nil {
		return err
	}
	return s.write(ctx, func(tx SiteSession, site d.Site, _ time.Time) (SiteChange, error) {
		before, err := pageOf(ctx, tx, p.Slug)
		if err != nil && !errors.Is(err, d.ErrNotFound) {
			return SiteChange{}, err
		}
		if before != nil {
			p.Live = before.Live
		}
		return SiteChange{Action: "communication.site_page.update", ID: site.Unit, Fields: map[string]any{"slug": p.Slug}}, tx.SavePage(ctx, p)
	})
}

// SetPage publishes a draft, takes a page down or removes it (FR-003).
func (s *Sites) SetPage(ctx context.Context, slug, state string) error {
	return s.write(ctx, func(tx SiteSession, site d.Site, now time.Time) (SiteChange, error) {
		change := SiteChange{Action: "communication.site_page." + state, ID: site.Unit, Fields: map[string]any{"slug": slug}}
		p, err := pageOf(ctx, tx, slug)
		if err != nil {
			return change, err
		}
		if state == d.SiteRemoved {
			return change, errors.Join(tx.RemovePage(ctx, slug), tx.SetChildren(ctx, d.PageItem(slug), nil))
		}
		p.Live = nil
		if state == d.SiteLive {
			if p.Body == "" {
				return change, &d.FieldError{Field: "body.state", Message: "Isi halamannya dulu"}
			}
			p.Live = &d.LivePage{Title: p.Title, Body: p.Body, At: now}
		}
		if err := s.about(ctx, tx, d.PageItem(slug), state == d.SiteLive, p.Title+"\n"+p.Body, nil); err != nil {
			return change, err
		}
		return change, tx.SavePage(ctx, *p)
	})
}

// about remembers which children an item is about, and refuses to publish it when one of them may not be (FR-007, FR-008).
func (s *Sites) about(ctx context.Context, tx SiteSession, item string, live bool, text string, shown []value.ID) error {
	if !live {
		return tx.SetChildren(ctx, item, shown)
	}
	pupils, err := s.School.Pupils(ctx)
	if err != nil {
		return err
	}
	children := slices.Clone(shown)
	for _, id := range d.NamedIn(text, pupils) {
		if !slices.Contains(children, id) {
			children = append(children, id)
		}
	}
	agreed, err := tx.Agreed(ctx, children)
	if err != nil {
		return err
	}
	refused := slices.DeleteFunc(slices.Clone(children), func(id value.ID) bool { return agreed[id] })
	if len(refused) > 0 {
		names, err := s.School.Named(ctx, refused)
		if err != nil {
			return err
		}
		out := make([]string, 0, len(refused))
		for _, id := range refused {
			out = append(out, names[id])
		}
		slices.Sort(out)
		return &d.ChildError{Names: out}
	}
	return tx.SetChildren(ctx, item, children)
}

// SetNews puts a published announcement for the whole school on the site, or takes it off (FR-004).
func (s *Sites) SetNews(ctx context.Context, id value.ID, on bool) error {
	return s.write(ctx, func(tx SiteSession, _ d.Site, now time.Time) (SiteChange, error) {
		change := SiteChange{Action: "communication.site_news.update", ID: id, Fields: map[string]any{"on": on}}
		offers, err := tx.Offers(ctx)
		if err != nil {
			return change, err
		}
		i := slices.IndexFunc(offers, func(o Offered) bool { return o.ID == id })
		if i < 0 {
			return change, d.ErrNotFound
		}
		if err := s.about(ctx, tx, d.NewsItem(id), on, offers[i].Title+"\n"+offers[i].Body, nil); err != nil {
			return change, err
		}
		return change, tx.SetNews(ctx, id, on, now)
	})
}

// AddPhoto keeps a photo that the principal can publish (FR-005).
func (s *Sites) AddPhoto(ctx context.Context, x NewPhoto) (value.ID, error) {
	id := value.NewID()
	drawn, width, height, err := d.Redraw(x.Data)
	if err != nil {
		return id, err
	}
	if x.Nobody != (len(x.Children) == 0) {
		return id, &d.FieldError{Field: "body.children", Message: "Pilih murid yang terlihat jelas, atau nyatakan tidak ada"}
	}
	known, err := s.School.Named(ctx, x.Children)
	if err != nil {
		return id, err
	}
	if len(known) != len(x.Children) {
		return id, d.ErrNotFound
	}
	return id, s.write(ctx, func(tx SiteSession, _ d.Site, now time.Time) (SiteChange, error) {
		change := SiteChange{Action: "communication.site_photo.create", ID: id, Fields: map[string]any{"children": len(x.Children)}}
		if err := tx.AddPhoto(ctx, d.SitePhoto{ID: id, Caption: x.Caption, Width: width, Height: height, At: now}, drawn); err != nil {
			return change, err
		}
		return change, tx.SetChildren(ctx, d.PhotoItem(id), x.Children)
	})
}

// SetPhoto publishes a photo, takes it down or removes it.
func (s *Sites) SetPhoto(ctx context.Context, id value.ID, state string) error {
	return s.write(ctx, func(tx SiteSession, _ d.Site, _ time.Time) (SiteChange, error) {
		change := SiteChange{Action: "communication.site_photo." + state, ID: id, Fields: map[string]any{}}
		photos, err := tx.Photos(ctx)
		if err != nil {
			return change, err
		}
		i := slices.IndexFunc(photos, func(p d.SitePhoto) bool { return p.ID == id })
		if i < 0 {
			return change, d.ErrNotFound
		}
		if state == d.SiteRemoved {
			return change, errors.Join(tx.RemovePhoto(ctx, id), tx.SetChildren(ctx, d.PhotoItem(id), nil))
		}
		if state == d.SiteLive {
			// Who was named in the caption is found again each time, so only who was recognised is kept.
			if err := s.about(ctx, tx, d.PhotoItem(id), true, photos[i].Caption, photos[i].Children); err != nil {
				return change, err
			}
		}
		return change, tx.SetPhoto(ctx, id, state == d.SiteLive)
	})
}

// Show answers a visitor (FR-010). Whatever is wrong, the answer is ErrNoSite.
func (s *Sites) Show(ctx context.Context, address string) (Visit, error) {
	out, err := s.Store.Visit(ctx, address)
	if err != nil {
		return out, err
	}
	ctx = s.School.As(ctx, out.Site.Unit, out.Site.Foundation)
	if _, _, err := s.School.Open(ctx); errors.Is(err, d.ErrSiteOff) {
		return Visit{}, d.ErrNoSite
	} else if err != nil {
		return Visit{}, err
	}
	if out.Card, err = s.School.Card(ctx); err != nil {
		return Visit{}, err
	}
	err = s.Store.Within(ctx, func(tx SiteSession) error {
		// Reading the site again proves that this scope sees the unit. One that sees nothing would hide nobody.
		if site, err := tx.Site(ctx); err != nil {
			return err
		} else if site == nil || !site.Open {
			return d.ErrNoSite
		}
		hidden, err := withheld(ctx, tx)
		if err != nil {
			return err
		}
		out.Pages = slices.DeleteFunc(out.Pages, func(p d.SitePage) bool { return hidden[d.PageItem(p.Slug)] })
		out.News = slices.DeleteFunc(out.News, func(n d.SiteNews) bool { return hidden[d.NewsItem(n.ID)] })
		out.Photos = slices.DeleteFunc(out.Photos, func(p d.SitePhoto) bool { return hidden[d.PhotoItem(p.ID)] })
		if out.Card.Office {
			out.Linked, err = tx.Linked(ctx)
		}
		return err
	})
	if err != nil {
		return Visit{}, fmt.Errorf("check consent: %w", err)
	}
	return out, nil
}

// withheld lists the items about a child whose guardian does not agree now (FR-009).
func withheld(ctx context.Context, tx SiteSession) (map[string]bool, error) {
	items, err := tx.Children(ctx)
	if err != nil {
		return nil, err
	}
	var all []value.ID
	for _, children := range items {
		all = append(all, children...)
	}
	agreed, err := tx.Agreed(ctx, all)
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for item, children := range items {
		out[item] = slices.ContainsFunc(children, func(id value.ID) bool { return !agreed[id] })
	}
	return out, nil
}

// Photo opens a photo of a site for a visitor.
func (s *Sites) Photo(ctx context.Context, address string, id value.ID) (string, error) {
	visit, err := s.Show(ctx, address)
	if err != nil {
		return "", err
	}
	if !slices.ContainsFunc(visit.Photos, func(p d.SitePhoto) bool { return p.ID == id }) {
		return "", d.ErrNoSite
	}
	return s.Store.PhotoLink(ctx, visit.Site.Unit, id)
}
