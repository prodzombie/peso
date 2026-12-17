package app

import (
	"testing"

	"peso/internal/config"
)

func TestLoopbackListener(t *testing.T) {
	t.Setenv("BIND_ADDRESS", "127.0.0.1")
	t.Setenv("PORT", "8082")
	t.Setenv("DB_PATH", t.TempDir()+"/peso.db")
	a, err := New(config.Load())
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	if a.server.Addr != "127.0.0.1:8082" {
		t.Fatalf("unexpected listener %q", a.server.Addr)
	}
}
