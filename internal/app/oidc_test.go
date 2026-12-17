package app

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"golang.org/x/oauth2"

	"peso/internal/config"
)

func TestHomelabLogin(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.ES256, Key: key}, nil)
	if err != nil {
		t.Fatal(err)
	}
	idp := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		issuer := "http://" + r.Host
		w.Header().Set("Content-Type", "application/json")
		out := json.NewEncoder(w)
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			out.Encode(map[string]any{"issuer": issuer, "authorization_endpoint": issuer + "/authorize",
				"token_endpoint": issuer + "/token", "jwks_uri": issuer + "/keys", "id_token_signing_alg_values_supported": []string{"ES256"}})
		case "/keys":
			out.Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &key.PublicKey}}})
		case "/token":
			// This issuer encodes the requested group, nonce and challenge in the test code.
			code := strings.Split(r.FormValue("code"), ".")
			id, secret, ok := r.BasicAuth()
			if !ok || id != "peso" || secret != "test" || len(code) != 3 || oauth2.S256ChallengeFromVerifier(r.FormValue("code_verifier")) != code[2] {
				w.WriteHeader(400)
				return
			}
			token, err := jwt.Signed(signer).Claims(map[string]any{"iss": issuer, "sub": "alice", "aud": "peso", "exp": time.Now().Add(time.Minute).Unix(),
				"nonce": code[1], "groups": []string{code[0]}, "peso_uid": "giada"}).Serialize()
			if err != nil {
				t.Error(err)
			}
			out.Encode(map[string]string{"access_token": "test", "token_type": "Bearer", "id_token": token})
		default:
			http.NotFound(w, r)
		}
	}))
	defer idp.Close()
	a, err := New(&config.Config{DBPath: t.TempDir() + "/peso.db", OIDC: &config.OIDC{
		Issuer: idp.URL, ClientID: "peso", ClientSecret: "test", RedirectURL: "https://peso.test/auth/oidc/callback",
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	if _, err := a.db.Exec("UPDATE users SET onboarded=TRUE WHERE id='giada'"); err != nil {
		t.Fatal(err)
	}
	get := func(path string, cookie *http.Cookie, status int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest("GET", path, nil)
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		a.server.Handler.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s: got %d, want %d", path, w.Code, status)
		}
		return w
	}
	if !strings.Contains(get("/login", nil, 200).Body.String(), "/auth/oidc") {
		t.Fatal("missing Homelab login")
	}
	get("/register", nil, 404)
	get("/set-password", nil, 404)
	password := httptest.NewRecorder()
	a.server.Handler.ServeHTTP(password, httptest.NewRequest("POST", "/login", nil))
	if password.Code != http.StatusNotFound {
		t.Fatalf("password endpoint returned %d in Homelab mode", password.Code)
	}
	login := get("/auth/oidc", nil, 302).Result()
	location, err := login.Location()
	if err != nil {
		t.Fatal(err)
	}
	q := location.Query()
	if q.Get("scope") != "openid profile email groups peso" || q.Get("code_challenge_method") != "S256" || q.Get("nonce") == "" || q.Get("state") == "" {
		t.Fatal("incomplete Homelab authorization request")
	}
	flow := login.Cookies()[0]
	if !flow.Secure || !flow.HttpOnly || flow.MaxAge != 600 {
		t.Fatal("unprotected login flow")
	}
	callback := "/auth/oidc/callback?state=" + url.QueryEscape(q.Get("state")) + "&code="
	code := q.Get("nonce") + "." + q.Get("code_challenge")
	get(callback+"family."+code, nil, 400)
	get(callback+"family.bad."+q.Get("code_challenge"), flow, 403)
	get(callback+"guest."+code, flow, 403)
	result := get(callback+"family."+code, flow, 303).Result()
	if result.Header.Get("Location") != "/users/giada" {
		t.Fatal("wrong profile")
	}
	var session *http.Cookie
	for _, c := range result.Cookies() {
		if c.Name == "__Host-peso_session" {
			session = c
		}
	}
	if session == nil || !session.HttpOnly || !session.Secure || session.Path != "/" || session.SameSite != http.SameSiteLaxMode {
		t.Fatal("invalid session cookie")
	}
	get("/api/markers", session, 200)
	get("/logout", session, 303)
	get("/api/markers", session, 401)
}
