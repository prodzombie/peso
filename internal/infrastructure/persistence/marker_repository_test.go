package persistence

import (
	"os"
	"slices"
	"testing"

	"peso/internal/domain/marker"
)

func TestMarkersPersistByUser(t *testing.T) {
	path := t.TempDir() + "/peso.db"
	db, err := NewDB(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(os.DirFS("../../../migrations")); err != nil {
		t.Fatal(err)
	}
	repo := NewMarkerRepository(db)
	want := []marker.Marker{
		{ID: "a", Name: "Dieta", Date: "2026-03-12"},
		{ID: "b", Name: "Camminata", Date: "2026-03-12"},
	}
	for _, m := range want {
		if err := repo.Create("giada", m); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := NewDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	repo = NewMarkerRepository(reopened)
	got, err := repo.FindByUserID("giada")
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("owner got %v, %v, want %v", got, err, want)
	}
	other, err := repo.FindByUserID("emilio")
	if err != nil || len(other) != 0 {
		t.Fatalf("other user got %v, %v, want no markers", other, err)
	}
}
