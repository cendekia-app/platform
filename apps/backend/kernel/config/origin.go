package config

import (
	"net/url"
	"strings"
)

// SchoolOrigin selects a trusted origin. Units share the school web app. Select its first configured origin, excluding the console.
func SchoolOrigin(cfg Config) string {
	for _, origin := range cfg.CORSOrigins {
		u, err := url.Parse(origin)
		if err != nil || u.Hostname() == "" || u.User != nil {
			continue
		}
		host := strings.ToLower(u.Hostname())
		if strings.HasPrefix(host, "admin.") || strings.HasPrefix(host, "console.") {
			continue
		}
		if u.Scheme == "https" || (cfg.Env == Local && u.Scheme == "http") {
			return u.Scheme + "://" + u.Host
		}
	}
	return ""
}
