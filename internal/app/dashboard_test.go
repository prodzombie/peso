package app

import (
	"html"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestDashboardRecentWeights(t *testing.T) {
	api := newTestAPI(t)
	now := time.Now()
	for i, id := range []string{"today", "yesterday", "older"} {
		measured := now.AddDate(0, 0, -i)
		_, err := api.db.Exec(`INSERT INTO weights(id,user_id,value,unit,measured_at,notes)
			VALUES (?, 'giada', 78.4, 'kg', ?, 'Prima di colazione')`, id, measured)
		if err != nil {
			t.Fatal(err)
		}
	}
	got := api.request(t, "giada", "GET", "/users/giada/recent-weights", "", 200)
	for _, want := range []string{"Oggi", "Ieri", now.AddDate(0, 0, -2).Format("02/01/2006"),
		now.Format("15:04"), "78.4 kg", "Prima di colazione", "/api/weights/giada/today"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in recent weights", want)
		}
	}
}

func TestDashboardWeightChange(t *testing.T) {
	api := newTestAPI(t)
	for _, step := range []struct{ weight, change string }{
		{"78.4", ""},
		{"78.5", "+0.1 kg"},
		{"78.2", "-0.3 kg"},
		{"78.2", "0.0 kg"},
	} {
		api.submit(t, "giada", "/api/weights", url.Values{"user_id": {"giada"}, "weight": {step.weight}}, 200)
		got := html.UnescapeString(api.request(t, "giada", "GET", "/users/giada/stat-hero", "", 200))
		if !strings.Contains(got, "Oggi") {
			t.Error("missing the date of the current measurement")
		}
		if step.change == "" {
			if strings.Contains(got, "pesata precedente") {
				t.Error("first weight has no comparison")
			}
			continue
		}
		if !strings.Contains(got, step.change+" rispetto alla pesata precedente") {
			t.Errorf("missing comparison for %s kg, want %s", step.weight, step.change)
		}
	}
}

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
