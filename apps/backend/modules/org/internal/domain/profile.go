package domain

import "encoding/json"

type PostalAddress struct{ Street, Village, District, Regency, Province, PostalCode string }
type Profile struct {
	Unit                                                       Summary
	Address                                                    *PostalAddress
	Phone, Email, Website, Tagline, LogoKey, LogoType, LogoURL string
}

func (p Profile) Fields() map[string]string {
	address, _ := json.Marshal(p.Address)
	return map[string]string{"address": string(address), "phone": p.Phone, "email": p.Email, "website": p.Website, "letterheadTagline": p.Tagline, "timeZone": p.Unit.TimeZone, "logoKey": p.LogoKey}
}

type InvalidLogo struct{ Reason string }

func (e InvalidLogo) Error() string { return "invalid logo: " + e.Reason }
