package http

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/org/internal/domain"
)

type ProfileStore interface {
	Current(context.Context) (domain.Profile, error)
	Update(context.Context, int32, func(*domain.Profile), *value.ID) (domain.Profile, error)
}
type profileHandlers struct{ store ProfileStore }

func profileResult(p domain.Profile, err error) (*result[UnitProfile], error) {
	var invalid domain.InvalidLogo
	if errors.As(err, &invalid) {
		return nil, &app.ProblemDetails{Status: 422, Type: "https://cendekia.app/problems/logo-invalid", Title: "Logo harus PNG atau JPEG dan paling besar 1 MB", Errors: []app.ProblemDetail{{Location: "body.logoUploadId", Message: invalid.Reason}}}
	}
	if err != nil {
		return nil, officialProblem(err)
	}
	out := UnitProfile{Unit: summary(p.Unit), FoundationName: p.Unit.FoundationName, Address: (*Address)(p.Address), TimeZone: p.Unit.TimeZone, Version: p.Unit.Version}
	if p.Phone != "" {
		out.Phone = &p.Phone
	}
	if p.Email != "" {
		out.Email = &p.Email
	}
	if p.Website != "" {
		out.Website = new(website(p.Website))
	}
	if p.Tagline != "" {
		out.LetterheadTagline = &p.Tagline
	}
	if p.LogoURL != "" {
		out.LogoURL = &p.LogoURL
	}
	return &result[UnitProfile]{Body: out}, nil
}
func (h profileHandlers) get(ctx context.Context, _ *struct{}) (*result[UnitProfile], error) {
	return profileResult(h.store.Current(ctx))
}
func (h profileHandlers) update(ctx context.Context, in *updateUnitProfileInput) (*result[UnitProfile], error) {
	b := in.Body
	return profileResult(h.store.Update(in.Source.actor(ctx), in.version(), func(p *domain.Profile) {
		if b.Address.Set {
			p.Address = (*domain.PostalAddress)(b.Address.Value)
		}
		if b.Phone.Set {
			p.Phone = profileString(b.Phone.Value)
		}
		if b.Email.Set {
			p.Email = profileString(b.Email.Value)
		}
		if b.Website.Set {
			p.Website = profileString(b.Website.Value)
		}
		if b.LetterheadTagline.Set {
			p.Tagline = profileString(b.LetterheadTagline.Value)
		}
		if b.TimeZone.Value != nil {
			p.Unit.TimeZone = *b.TimeZone.Value
		}
		if b.LogoUploadID.Set && b.LogoUploadID.Value == nil {
			p.LogoKey, p.LogoType = "", ""
		}
	}, b.LogoUploadID.Value))
}
func profileString[T ~string](v *T) string {
	if v == nil {
		return ""
	}
	return string(*v)
}
