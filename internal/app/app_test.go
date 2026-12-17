package app

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"peso/internal/config"
	"peso/internal/domain/session"
	"peso/internal/infrastructure/middleware"
	"peso/internal/infrastructure/persistence"
)

func TestWeightAndGoalRoutesRequireOwner(t *testing.T) {
	api := newTestAPI(t)
	api.request(t, "", "GET", "/api/weights/giada", "", 401)
	api.request(t, "", "GET", "/users/giada/stat-hero", "", 303)
	api.request(t, "emilio", "GET", "/users/giada/stat-hero", "", 403)
	api.request(t, "emilio", "GET", "/api/weights/giada", "", 403)
	api.request(t, "emilio", "DELETE", "/api/weights/giada/w", "", 403)
	s, err := session.NewSession("giada")
	if err != nil {
		t.Fatal(err)
	}
	if err := api.sessions.Save(s); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/api/weights", "/api/goals"} {
		form := url.Values{"user_id": {"emilio"}, "weight": {"70"}}
		req := httptest.NewRequest("POST", path, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.AddCookie(&http.Cookie{Name: middleware.CookieName, Value: s.Token()})
		w := httptest.NewRecorder()
		api.ServeHTTP(w, req)
		if w.Code != 403 {
			t.Errorf("%s as a different user: %d", path, w.Code)
		}
	}
	api.request(t, "emilio", "GET", "/api/weights/emilio", "", 200)
}

func TestLoopbackListener(t *testing.T) {
	t.Setenv("BIND_ADDRESS", "127.0.0.1")
	t.Setenv("PORT", "8082")
	t.Setenv("DB_PATH", t.TempDir()+"/peso.db")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	a, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	if a.server.Addr != "127.0.0.1:8082" {
		t.Fatalf("unexpected listener %q", a.server.Addr)
	}
}

func TestSessionBoundToLoginMethod(t *testing.T) {
	a, err := New(&config.Config{DBPath: t.TempDir() + "/peso.db"})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	for _, oidc := range []bool{false, true} {
		repo := persistence.NewSessionRepository(a.db, oidc)
		s, err := session.NewSession("giada")
		if err != nil {
			t.Fatal(err)
		}
		if err := repo.Save(s); err != nil {
			t.Fatal(err)
		}
		if saved, err := repo.FindByToken(s.Token()); err != nil || saved.UserID() != s.UserID() {
			t.Fatalf("session lost after login: %v", err)
		}
		other := persistence.NewSessionRepository(a.db, !oidc)
		if _, err := other.FindByToken(s.Token()); err == nil {
			t.Fatal("session accepted by the other login method")
		}
	}
}
