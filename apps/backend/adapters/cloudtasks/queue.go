// Package cloudtasks schedules outbox delivery on the private worker service.
package cloudtasks

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/job"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var queuePath = regexp.MustCompile("^projects/[a-z0-9-]+/locations/[a-z0-9-]+/queues/relay$")

type Queue struct {
	job.Queue
	cfg                config.Config
	clock              value.Clock
	client             *http.Client
	turn               chan struct{} // holds one: guards the fields below
	scheduled, refresh time.Time
	access             string
}

func New(cfg config.Config, clock value.Clock, other job.Queue) (*Queue, error) {
	u, err := url.Parse(cfg.RelayURL)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || cfg.RelayInvoker == "" || !queuePath.MatchString(cfg.RelayQueue) {
		return nil, errors.New("invalid relay configuration")
	}
	return &Queue{Queue: other, cfg: cfg, clock: clock, turn: make(chan struct{}, 1), client: &http.Client{Timeout: 3 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

func (q *Queue) Enqueue(ctx context.Context, kind string, payload any) error {
	if kind != "relay" {
		return q.Queue.Enqueue(ctx, kind, payload)
	}
	// Callers have returned their database connections before this network call.
	// One limit covers the wait and the call, so a slow provider cannot queue up the responses of every write.
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	select {
	case q.turn <- struct{}{}:
		defer func() { <-q.turn }()
	case <-ctx.Done():
		return errors.New("wait for relay task")
	}
	end := q.clock.Now().UTC().Truncate(5 * time.Second).Add(5 * time.Second)
	if end.Equal(q.scheduled) {
		return nil
	}
	token, err := q.token(ctx)
	if err != nil {
		return err
	}
	// Dispatch at the end of the window, after every coalesced transaction commits.

	task := map[string]any{"name": fmt.Sprintf("%s/tasks/relay-%d", q.cfg.RelayQueue, end.Unix()), "scheduleTime": end,
		"httpRequest": map[string]any{"httpMethod": "POST", "url": q.cfg.RelayURL + "/internal/relay", "oidcToken": map[string]string{"serviceAccountEmail": q.cfg.RelayInvoker, "audience": q.cfg.RelayURL}}}
	body, err := json.Marshal(map[string]any{"task": task})
	if err != nil {
		return errors.New("encode relay task")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://cloudtasks.googleapis.com/v2/"+q.cfg.RelayQueue+"/tasks", bytes.NewReader(body))
	if err != nil {
		return errors.New("build relay task")
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	res, err := q.client.Do(req)
	if err != nil {
		return errors.New("enqueue relay task")
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode == http.StatusOK || res.StatusCode == http.StatusConflict {
		q.scheduled = end
		return nil
	}
	if res.StatusCode == http.StatusUnauthorized {
		q.access = ""
	}
	return fmt.Errorf("enqueue relay task: status %d", res.StatusCode)
}

func (q *Queue) token(ctx context.Context) (string, error) {
	now := q.clock.Now()
	if q.access != "" && now.Before(q.refresh) {
		return q.access, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://metadata.google.internal/computeMetadata/v1/instance/service-accounts/default/token", nil)
	if err != nil {
		return "", errors.New("build metadata request")
	}
	req.Header.Set("Metadata-Flavor", "Google")
	res, err := q.client.Do(req)
	if err != nil {
		return "", errors.New("request metadata token")
	}
	defer func() { _ = res.Body.Close() }()
	var token struct {
		Access  string `json:"access_token"`
		Expires int32  `json:"expires_in"`
	}
	if res.StatusCode != http.StatusOK || res.Header.Get("Metadata-Flavor") != "Google" || json.NewDecoder(io.LimitReader(res.Body, 16384)).Decode(&token) != nil || token.Access == "" {
		return "", errors.New("invalid metadata response")
	}
	q.refresh = now.Add(time.Duration(token.Expires)*time.Second - time.Minute)
	q.access = token.Access
	return token.Access, nil
}
