package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"peso/internal/config"
	"peso/internal/domain/marker"
	"peso/internal/domain/session"
	"peso/internal/domain/user"
	"peso/internal/infrastructure/middleware"
	"peso/internal/infrastructure/persistence"
	"peso/internal/interfaces"
)

type testAPI struct {
	http.Handler
	db       *persistence.DB
	repo     interfaces.MarkerRepository
	sessions interfaces.SessionRepository
}

func newTestAPI(t *testing.T) testAPI {
	t.Helper()
	app, err := New(&config.Config{DBPath: t.TempDir() + "/peso.db"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { app.Close() })
	if _, err := app.db.Exec("UPDATE users SET onboarded=TRUE"); err != nil {
		t.Fatal(err)
	}
	return testAPI{
		db:       app.db,
		Handler:  app.server.Handler,
		repo:     persistence.NewMarkerRepository(app.db),
		sessions: persistence.NewSessionRepository(app.db, false),
	}
}

func (api testAPI) request(t *testing.T, owner user.UserID, method, path, body string, status int) string {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if owner != "" {
		s, err := session.NewSession(owner)
		if err != nil {
			t.Fatal(err)
		}
		if err := api.sessions.Save(s); err != nil {
			t.Fatal(err)
		}
		req.AddCookie(&http.Cookie{Name: middleware.CookieName, Value: s.Token()})
	}
	res := httptest.NewRecorder()
	api.ServeHTTP(res, req)
	if res.Code != status {
		t.Fatalf("%s %s as %q: got %d, want %d: %.160s", method, path, owner, res.Code, status, res.Body.String())
	}
	return strings.TrimSpace(res.Body.String())
}

func TestCreateMarker(t *testing.T) {
	api := newTestAPI(t)
	const data = `{"name":"  Dieta  ","date":"2096-02-29","user_id":"emilio","id":"other"}`
	api.request(t, "", "POST", "/api/markers", data, 401)
	for _, bad := range []string{"{", `{"name":" ","date":"2026-03-12"}`, `{"name":"Dieta","date":"2026-02-29"}`} {
		api.request(t, "giada", "POST", "/api/markers", bad, 400)
	}
	body := api.request(t, "giada", "POST", "/api/markers", data, 201)
	var m marker.Marker
	if err := json.Unmarshal([]byte(body), &m); err != nil || m.ID == "" || m.ID == "other" ||
		m.Name != "Dieta" || m.Date != "2096-02-29" {
		t.Fatalf("unexpected marker: %s", body)
	}
	got, err := api.repo.FindByUserID("giada")
	if err != nil || len(got) != 1 || got[0] != m {
		t.Fatalf("persisted markers: %v, %v", got, err)
	}
}

func TestUpdateMarker(t *testing.T) {
	api := newTestAPI(t)
	original := marker.Marker{ID: "m1", Name: "Dieta", Date: "2026-03-12"}
	if err := api.repo.Create("giada", original); err != nil {
		t.Fatal(err)
	}
	const data = `{"name":"Nuova dieta","date":"2026-03-13"}`
	api.request(t, "", "PUT", "/api/markers/m1", data, 401)
	api.request(t, "emilio", "PUT", "/api/markers/m1", data, 404)
	api.request(t, "giada", "PUT", "/api/markers/missing", data, 404)
	api.request(t, "giada", "PUT", "/api/markers/m1", `{"name":"Dieta","date":"bad"}`, 400)
	got, err := api.repo.FindByUserID("giada")
	if err != nil || len(got) != 1 || got[0] != original {
		t.Fatalf("rejected update changed markers: %v, %v", got, err)
	}

	body := api.request(t, "giada", "PUT", "/api/markers/m1", data, 200)
	want := marker.Marker{ID: "m1", Name: "Nuova dieta", Date: "2026-03-13"}
	var updated marker.Marker
	if err := json.Unmarshal([]byte(body), &updated); err != nil || updated != want {
		t.Fatalf("unexpected updated marker: %s", body)
	}
	got, err = api.repo.FindByUserID("giada")
	if err != nil || len(got) != 1 || got[0] != want {
		t.Fatalf("persisted markers: %v, %v", got, err)
	}
}

func TestDeleteMarker(t *testing.T) {
	api := newTestAPI(t)
	first := marker.Marker{ID: "m1", Name: "Dieta", Date: "2026-03-12"}
	second := marker.Marker{ID: "m2", Name: "Camminata", Date: first.Date}
	for _, m := range []marker.Marker{first, second} {
		if err := api.repo.Create("giada", m); err != nil {
			t.Fatal(err)
		}
	}
	api.request(t, "", "DELETE", "/api/markers/m1", "", 401)
	api.request(t, "emilio", "DELETE", "/api/markers/m1", "", 404)
	api.request(t, "giada", "DELETE", "/api/markers/m1", "", 204)
	api.request(t, "giada", "DELETE", "/api/markers/m1", "", 404)
	got, err := api.repo.FindByUserID("giada")
	if err != nil || len(got) != 1 || got[0] != second {
		t.Fatalf("remaining markers: %v, %v", got, err)
	}
}

func TestListMarkers(t *testing.T) {
	api := newTestAPI(t)
	want := marker.Marker{ID: "m1", Name: "Dieta", Date: "2026-03-12"}
	if err := api.repo.Create("giada", want); err != nil {
		t.Fatal(err)
	}
	api.request(t, "", "GET", "/api/markers", "", 401)
	if body := api.request(t, "emilio", "GET", "/api/markers?user_id=giada", "", 200); body != "[]" {
		t.Fatalf("expected empty list, got %s", body)
	}
	body := api.request(t, "giada", "GET", "/api/markers", "", 200)
	var got []map[string]string
	if err := json.Unmarshal([]byte(body), &got); err != nil || len(got) != 1 ||
		got[0]["id"] != want.ID || got[0]["date"] != want.Date || got[0]["name"] != want.Name {
		t.Fatalf("unexpected markers: %s", body)
	}
}
