package app

import "go.uber.org/fx"

// Kind is where a module sits in the product, which decides how it is sold.
type Kind string

// The kinds of module, as the PRD names them.
const (
	// Platform modules come with every school: sign-in, access, audit, privacy.
	Platform Kind = "platform"
	// Foundation modules hold the free core data: the organisation, people,
	// classes and imports.
	Foundation Kind = "foundation"
	// Daily modules are the twelve paid modules (finance, attendance, ...).
	Daily Kind = "daily"
	// Pack modules extend Cendekia to one institution type or operation.
	Pack Kind = "pack"
)

// Manifest says what a module is and which modules it needs to run.
type Manifest struct {
	// Name is the module's name: its schema, URL segment and log field.
	Name string
	Kind Kind
	// Requires names the modules whose contracts or providers this module
	// uses. Each module boots with only these in its tests, which proves it
	// could run as its own service.
	Requires []string
}

// Unit is a module's fx option together with its manifest. It is an
// fx.Option, so it can be passed to fx.New directly.
type Unit struct {
	fx.Option
	Manifest Manifest
}
