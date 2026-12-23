// Package config reads process configuration from environment variables.
package config

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
)

// Environments. local is a developer machine; the other three are deployed:
// development and staging in the cendekia-dev Google Cloud project,
// production in cendekia-prod.
const (
	Local       = "local"
	Development = "development"
	Staging     = "staging"
	Production  = "production"
)

// Defaults that only make sense on a developer machine. A deployed
// environment must set these variables itself.
const (
	// LocalDatabaseURL is compose.yaml's local PostgreSQL URL.
	LocalDatabaseURL = "postgres://cendekia:cendekia@localhost:5432/cendekia?sslmode=disable" //nolint:gosec // compose.yaml's throwaway local database, never deployed.
	localCORSOrigin  = "http://localhost:5173"
)

// Config holds every setting the backend reads at startup. Secrets come from
// Secret Manager in the cloud and from .env (via compose) locally.
type Config struct {
	PrivacyResponseHours   map[string]int `env:"PRIVACY_RESPONSE_HOURS"`
	AuditViewerEnabled     bool           `env:"AUDIT_VIEWER_ENABLED" envDefault:"false"`
	PrivacyEnabled         bool           `env:"PRIVACY_ENABLED" envDefault:"false"`
	PrivacyConsentEnabled  bool           `env:"PRIVACY_CONSENT_ENABLED" envDefault:"false"`
	PrivacyRequestsEnabled bool           `env:"PRIVACY_REQUESTS_ENABLED" envDefault:"false"`

	Env                string        `env:"APP_ENV" envDefault:"local"`
	Version            string        `env:"APP_VERSION" envDefault:"dev"`
	Port               int           `env:"PORT" envDefault:"8080"`
	DatabaseURL        string        `env:"DATABASE_URL"`
	ConsoleDatabaseURL string        `env:"CONSOLE_DATABASE_URL"`
	DBMaxConns         int32         `env:"DB_MAX_CONNS_PER_MODULE" envDefault:"4"`
	ReqTimeout         time.Duration `env:"HTTP_REQUEST_TIMEOUT" envDefault:"15s"`
	CORSOrigins        []string      `env:"CORS_ORIGINS" envSeparator:","`

	// CloudRunService is set by the runtime on services behind Google ingress.
	CloudRunService              string `env:"K_SERVICE"`
	CloudRunBalancerIP           string `env:"CLOUD_RUN_BALANCER_IP"`
	RelayURL                     string `env:"RELAY_URL"`
	RelayInvoker                 string `env:"RELAY_INVOKER"`
	RelayQueue                   string `env:"RELAY_QUEUE"`
	RelayDatabaseURL             string `env:"RELAY_DATABASE_URL"`
	ClerkSecretKey               string `env:"CLERK_SECRET_KEY"`
	R2AccountID                  string `env:"R2_ACCOUNT_ID"`
	R2FilesBucket                string `env:"R2_FILES_BUCKET"`
	R2AccessKeyID                string `env:"R2_ACCESS_KEY_ID"`
	R2SecretAccessKey            string `env:"R2_SECRET_ACCESS_KEY"`
	PeopleIdentifierPurgeEnabled bool   `env:"PEOPLE_IDENTIFIER_PURGE_ENABLED" envDefault:"false"`
	PeoplePINPepperV1            string `env:"PEOPLE_PIN_PEPPER_V1"`
	PeoplePINPepperV2            string `env:"PEOPLE_PIN_PEPPER_V2"`
	PeopleDigestKey              string `env:"PEOPLE_DIGEST_KEY"`
	ImporterDigestKey            string `env:"IMPORTER_DIGEST_KEY"`
	PeopleEncryptionKeyV1        string `env:"PEOPLE_ENCRYPTION_KEY_V1"`

	OTLPEndpoint string `env:"OTEL_EXPORTER_OTLP_ENDPOINT"`
	LogLevel     string `env:"LOG_LEVEL" envDefault:"info"`
}

// Load parses the environment into a Config and refuses a deployed
// environment that is missing a setting or still points at a developer
// machine.
func Load() (Config, error) {
	var c Config
	if err := env.Parse(&c); err != nil {
		return Config{}, fmt.Errorf("config: %w", err)
	}
	if c.CloudRunBalancerIP != "" && net.ParseIP(c.CloudRunBalancerIP) == nil {
		return Config{}, errors.New("CLOUD_RUN_BALANCER_IP must be an IP address")
	}
	if c.IsLocal() {
		if c.DatabaseURL == "" {
			c.DatabaseURL = LocalDatabaseURL
		}
		if len(c.CORSOrigins) == 0 {
			c.CORSOrigins = []string{localCORSOrigin}
		}
	}
	if err := c.validate(); err != nil {
		return Config{}, fmt.Errorf("config (APP_ENV=%s): %w", c.Env, err)
	}
	return c, nil
}

func (c Config) validate() error {
	switch c.Env {
	case Local:
		return nil
	case Development, Staging, Production:
	default:
		return fmt.Errorf("unknown APP_ENV %q: use local, development, staging or production", c.Env)
	}
	var errs []error
	if c.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	} else if strings.Contains(c.DatabaseURL, "@localhost") || strings.Contains(c.DatabaseURL, "@127.0.0.1") {
		errs = append(errs, errors.New("DATABASE_URL points at localhost"))
	}
	switch {
	case strings.TrimSpace(c.ClerkSecretKey) == "":
		// An empty key turns authentication off, which only a laptop may do.
		errs = append(errs, errors.New("CLERK_SECRET_KEY is required"))
	case c.Env == Production && strings.HasPrefix(c.ClerkSecretKey, "sk_test_"):
		errs = append(errs, errors.New("CLERK_SECRET_KEY is a test key in production"))
	case c.Env != Production && strings.HasPrefix(c.ClerkSecretKey, "sk_live_"):
		errs = append(errs, errors.New("CLERK_SECRET_KEY is a live (production) key outside production"))
	}
	if len(c.CORSOrigins) == 0 {
		errs = append(errs, errors.New("CORS_ORIGINS is required"))
	}
	for _, o := range c.CORSOrigins {
		if c.Env == Production && !strings.HasPrefix(o, "https://") {
			errs = append(errs, fmt.Errorf("CORS origin %q is not https", o))
		}
	}
	return errors.Join(append(errs, c.validatePeopleKeys())...)
}
func (c Config) validatePeopleKeys() error {
	var errs []error
	digest, err := base64.StdEncoding.DecodeString(c.PeopleDigestKey)
	if err != nil || len(digest) != 32 {
		errs = append(errs, errors.New("PEOPLE_DIGEST_KEY must encode 32 bytes in base64"))
	}
	key, err := base64.StdEncoding.DecodeString(c.PeopleEncryptionKeyV1)
	if err != nil || len(key) != 32 {
		errs = append(errs, errors.New("PEOPLE_ENCRYPTION_KEY_V1 must encode 32 bytes in base64"))
	} else if bytes.Equal(digest, key) {
		errs = append(errs, errors.New("PEOPLE_DIGEST_KEY and PEOPLE_ENCRYPTION_KEY_V1 must differ"))
	}
	return errors.Join(errs...)
}

// IsLocal reports whether the process runs on a developer machine.
func (c Config) IsLocal() bool { return c.Env == Local }
