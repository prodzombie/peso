package app

import (
	"net/url"
	"strings"
	"testing"
)

func TestDashboardGoalSummary(t *testing.T) {
	api := newTestAPI(t)
	summary := func() string {
		return api.request(t, "giada", "GET", "/users/giada/goal-summary", "", 200)
	}
	record := func(value string) {
		api.submit(t, "giada", "/api/weights", url.Values{"user_id": {"giada"}, "weight": {value}}, 200)
	}
	if got := summary(); !strings.Contains(got, "prima") || strings.Contains(got, "/goal-form") {
		t.Fatal("a goal requires a first weight")
	}
	record("78.4")
	if got := summary(); !strings.Contains(got, "Imposta un obiettivo") || !strings.Contains(got, "/goal-form") {
		t.Error("missing direct goal setup")
	}
	api.submit(t, "giada", "/api/goals", url.Values{
		"user_id": {"giada"}, "target_weight": {"75"}, "target_date": {"2099-12-01"},
	}, 200)
	row, details, ok := strings.Cut(summary(), "</summary>")
	if !ok || !strings.Contains(row, "75.0 kg") || !strings.Contains(row, "Mancano 3.4 kg") {
		t.Error("the collapsed summary must show both target and distance")
	}
	if !strings.Contains(details, "01/12/2099") || !strings.Contains(details, "/goal-form") {
		t.Error("missing deadline or edit action in the expanded goal")
	}
	record("75.0")
	if got := summary(); !strings.Contains(got, "Raggiunto") || strings.Contains(got, "Mancano") || strings.Contains(got, ">0%") {
		t.Error("reaching the goal should replace the remaining distance and incomplete progress")
	}
}
