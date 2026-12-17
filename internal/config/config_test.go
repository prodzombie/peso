package config

import (
	"os"
	"testing"
)

func TestHomelabRequiresCompleteSettings(t *testing.T) {
	path := t.TempDir() + "/client-secret"
	t.Setenv("OIDC_CLIENT_ID", "peso")
	t.Setenv("OIDC_ISSUER", "https://id.test")
	t.Setenv("OIDC_REDIRECT_URL", "https://peso.test/auth/oidc/callback")
	t.Setenv("OIDC_CLIENT_SECRET_FILE", path)
	if _, err := Load(); err == nil {
		t.Fatal("configured provider accepted missing secret file")
	}
	if err := os.WriteFile(path, []byte("fixture\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load()
	if err != nil || cfg.OIDC == nil || cfg.OIDC.ClientSecret != "fixture" {
		t.Fatalf("secret file not loaded: %v", err)
	}
	for _, k := range []string{"OIDC_CLIENT_ID", "OIDC_ISSUER", "OIDC_REDIRECT_URL", "OIDC_CLIENT_SECRET_FILE"} {
		t.Run(k, func(t *testing.T) {
			t.Setenv(k, "")
			if _, err := Load(); err == nil {
				t.Fatal("incomplete Homelab configuration enabled a different login")
			}
		})
	}
}
