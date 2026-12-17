package app

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"peso/internal/domain/session"
	"peso/internal/domain/user"
	"peso/internal/infrastructure/middleware"
)

func (api testAPI) submit(t *testing.T, owner user.UserID, path string, form url.Values, status int) *httptest.ResponseRecorder {
	t.Helper()
	s, err := session.NewSession(owner)
	if err != nil {
		t.Fatal(err)
	}
	if err := api.sessions.Save(s); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(&http.Cookie{Name: middleware.CookieName, Value: s.Token()})
	w := httptest.NewRecorder()
	api.ServeHTTP(w, req)
	if w.Code != status {
		t.Fatalf("POST %s: got %d, want %d", path, w.Code, status)
	}
	return w
}

func TestEditOwnProfileName(t *testing.T) {
	api := newTestAPI(t)
	const profile = "/users/giada/profile"
	if dashboard := api.request(t, "giada", "GET", "/users/giada", "", 200); !strings.Contains(dashboard, profile) {
		t.Fatal("profile is missing from dashboard")
	}
	form := url.Values{"name": {"  Già  "}, "email": {"changed@peso.test"}}
	api.submit(t, "emilio", profile, form, 403)
	saved := api.submit(t, "giada", profile, form, 303).Header().Get("Location")
	if saved != profile+"?saved=1" {
		t.Fatalf("redirect to %q", saved)
	}
	for _, name := range []string{" ", strings.Repeat("a", 101)} {
		api.submit(t, "giada", profile, url.Values{"name": {name}}, 400)
	}
	page := api.request(t, "giada", "GET", saved, "", 200)
	if !strings.Contains(page, `value="Già"`) || !strings.Contains(page, "Nome salvato.") || strings.Contains(page, "changed@peso.test") {
		t.Fatal("profile did not preserve the saved name and original account")
	}
}
