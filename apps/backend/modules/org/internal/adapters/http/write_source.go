package http

import (
	"context"
	"net/netip"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
)

type writeSource struct {
	ip    netip.Addr
	agent string
}

func (s *writeSource) Resolve(c huma.Context) []error {
	s.agent = c.Header("User-Agent")
	s.ip = server.ClientIP(c.Context())
	return nil
}

func (s writeSource) actor(ctx context.Context) context.Context {
	subject, ok := tenancy.SubjectFrom(ctx)
	if !ok {
		return ctx
	}
	actor, ok := tenancy.ActorFrom(ctx)
	if !ok {
		// The permission matrix grants profile and appointment writes only to
		// operators and console staff with an active write grant.
		role := "operator"
		if tenancy.IsConsoleIdentity(ctx) {
			role = "console_staff"
		}
		actor = tenancy.Actor{Kind: tenancy.ActorUser, Subject: subject, Role: role}
	}
	if !actor.IP.IsValid() {
		actor.IP = s.ip
	}
	if actor.UserAgent == "" {
		actor.UserAgent = s.agent
	}
	return tenancy.WithActor(ctx, actor)
}
