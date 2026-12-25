// Package messaging brings signed messages to the systems a school works with.
package messaging

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"syscall"
	"time"

	"github.com/cendekia-app/platform/apps/backend/modules/integration/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/integration/internal/domain"
)

// timeout covers the whole attempt, from the name lookup to the status line (FR-009).
const timeout = 10 * time.Second

// Carrier posts messages to addresses other people chose, so it trusts none of them (BR-003).
type Carrier struct{ client http.Client }

// New returns a Carrier that connects only where allowed says yes. It asks about the address a name leads to, at the moment
// of connecting, so a name that changes afterwards cannot lead into our own network. No roots means those of the system.
func New(allowed func(netip.Addr) bool, roots *x509.CertPool) Carrier {
	dialer := net.Dialer{Timeout: timeout, Control: func(_, address string, _ syscall.RawConn) error {
		to, err := netip.ParseAddrPort(address)
		if err != nil || !allowed(to.Addr()) {
			return domain.ErrAddress
		}
		return nil
	}}
	return Carrier{http.Client{
		Timeout:       timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		// Without Proxy the settings of our own host cannot send a message past the check, and without kept connections
		// every message is checked again.
		Transport: &http.Transport{DialContext: dialer.DialContext, DisableKeepAlives: true, MaxResponseHeaderBytes: 16 << 10,
			TLSClientConfig: &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}},
	}}
}

// Post answers with the HTTP status, or 0 when there was none. What the other side writes back is not read.
func (c Carrier) Post(ctx context.Context, address string, m application.Message) int32 {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, address, bytes.NewReader(m.Body))
	if err != nil || req.URL.Scheme != "https" {
		return 0
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Cendekia-Webhooks/1")
	req.Header.Set("Webhook-Id", m.ID)
	req.Header.Set("Webhook-Timestamp", strconv.FormatInt(m.At.Unix(), 10))
	req.Header.Set("Webhook-Signature", m.Signature)
	res, err := c.client.Do(req)
	if err != nil {
		return 0
	}
	_ = res.Body.Close()
	return int32(res.StatusCode) //nolint:gosec // net/http reads three digits
}
