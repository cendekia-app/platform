package http

import (
	"net/netip"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// InvitationLimits shares the same rolling minute across both operations.
type InvitationLimits struct {
	clock        value.Clock
	trustIngress bool
	window       *server.RollingLimit
}

// NewInvitationLimits trusts one forwarded hop only on hosted Cloud Run services.
func NewInvitationLimits(clock value.Clock, cfg config.Config) *InvitationLimits {
	return &InvitationLimits{clock: clock, trustIngress: !cfg.IsLocal() && cfg.CloudRunService != "", window: server.NewRollingLimit(10, time.Minute)}
}

type limitedKey struct{}

const limitTitle = "Terlalu banyak permintaan. Coba lagi sebentar."

func (l *InvitationLimits) retryAfter(peer, forwarded, user string) string {
	if l.trustIngress {
		// Earlier entries can be supplied by the caller.
		last := strings.TrimSpace(forwarded[strings.LastIndexByte(forwarded, ',')+1:])
		if ip, err := netip.ParseAddr(last); err == nil {
			peer = ip.String()
		}
	}
	keys := []string{server.PeerKey(peer)}
	if user != "" {
		keys = append(keys, "user:"+user)
	}
	return server.RetryAfter(l.window.Take(l.clock.Now(), keys...))
}

func (l *InvitationLimits) invitationLimit(api huma.API) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		switch ctx.Operation().OperationID {
		case "inspectInvitation", "acceptInvitation", "inspectGuardianInvitation", "acceptGuardianInvitation",
			"inspectStudentInvitation", "acceptStudentInvitation":
			if ctx.Context().Value(limitedKey{}) == nil {
				user, _ := ctx.Context().Value(clerkUserKey{}).(string)
				var forwarded string
				if l.trustIngress {
					ctx.EachHeader(func(k, v string) {
						if strings.EqualFold(k, "X-Forwarded-For") {
							forwarded = v
						}
					})
				}
				if retry := l.retryAfter(ctx.RemoteAddr(), forwarded, user); retry != "" {
					ctx.SetHeader("Retry-After", retry)
					_ = huma.WriteErr(api, ctx, 429, limitTitle, problem(429, "rate-limited", limitTitle))
					return
				}
			}
		}
		next(ctx)
	}
}
