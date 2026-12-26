package domain

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Material is what pupils read in a lesson: a text that prints, a link, or both.
type Material struct {
	Title string `json:"title"`
	Text  string `json:"text,omitempty"`
	Link  string `json:"link,omitempty"`
}

// Plan is what a teacher means to do in one or more meetings.
type Plan struct {
	ID, Author, Subject      value.ID
	Grade, Title             string
	Meetings                 int32
	Goals, Steps, Assessment string
	Materials                []Material
	Shared, Archived         bool
	CreatedAt                time.Time
	Version                  int32
}

// Clean trims the texts and checks what the contract cannot.
func (p Plan) Clean() (Plan, error) {
	p.Grade, p.Title = strings.TrimSpace(p.Grade), strings.TrimSpace(p.Title)
	p.Goals, p.Steps, p.Assessment = strings.TrimSpace(p.Goals), strings.TrimSpace(p.Steps), strings.TrimSpace(p.Assessment)
	if p.Title == "" {
		return p, &FieldError{"body.title", "Isi materi pokok"}
	}
	if p.Grade == "" {
		return p, &FieldError{"body.grade", "Pilih tingkat"}
	}
	materials := make([]Material, len(p.Materials))
	for i, m := range p.Materials {
		m.Title, m.Text, m.Link = strings.TrimSpace(m.Title), strings.TrimSpace(m.Text), strings.TrimSpace(m.Link)
		at := fmt.Sprintf("body.materials[%d].", i)
		switch {
		case m.Title == "":
			return p, &FieldError{at + "title", "Isi nama bahan ajar"}
		case m.Text == "" && m.Link == "":
			return p, &FieldError{at + "text", "Isi teks atau tautan bahan ajar"}
		case m.Link != "" && !webLink(m.Link):
			return p, &FieldError{at + "link", "Tautan harus diawali https://"}
		}
		materials[i] = m
	}
	p.Materials = materials
	return p, nil
}

// webLink accepts only addresses a browser opens safely, never a script or a password.
func webLink(link string) bool {
	u, err := url.Parse(link)
	return err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil
}

// Complete tells whether the plan holds what the national process standard asks for at least: goals, steps and assessment.
func (p Plan) Complete() bool { return p.Goals != "" && p.Steps != "" && p.Assessment != "" }
