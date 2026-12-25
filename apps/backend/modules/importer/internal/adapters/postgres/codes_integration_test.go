//go:build integration

package postgres_test

import "testing"

func TestCommitFailureCode(t *testing.T) {
	ctx, s, _ := fixture(t)
	i := queued(t, ctx, s, true)
	if e := s.Fail(ctx, i.JobID); e != nil {
		t.Fatal(e)
	}
	j, e := s.Job(ctx, i.JobID)
	if e != nil || j.Code != "commit-failed" {
		t.Fatal(j.Code, e)
	}
}
