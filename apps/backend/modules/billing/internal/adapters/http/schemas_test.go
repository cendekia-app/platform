package http

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"
)

// An omitted active defaults to true; an explicit false is kept.
func TestCreatePlanActive(t *testing.T) {
	_, api := humatest.New(t)
	var got *bool
	huma.Register(api, huma.Operation{Method: http.MethodPost, Path: "/plans"},
		func(_ context.Context, in *struct{ Body CreatePlan }) (*struct{}, error) {
			got = in.Body.Active
			return nil, nil
		})
	const plan = `"code":"tahunan_2027","name":"Paket Tahunan","term":"one_year","ratePerStudentMonth":5000,` +
		`"termMultiplierBp":9000,"unitFloorMonth":250000,"onboardingFee":0`
	for body, want := range map[string]bool{"{" + plan + "}": true, "{" + plan + `,"active":false}`: false, "{" + plan + `,"active":true}`: true} {
		got = nil
		if w := api.Post("/plans", strings.NewReader(body)); w.Code >= 300 {
			t.Fatalf("%s: %d %s", body, w.Code, w.Body)
		}
		if got == nil || *got != want {
			t.Errorf("%s: active %v, want %v", body, got, want)
		}
	}
}
