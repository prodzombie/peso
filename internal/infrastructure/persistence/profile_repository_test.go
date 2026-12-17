package persistence

import (
	"os"
	"testing"

	"peso/internal/domain/user"
)

func TestHomelabIdentityKeepsItsProfile(t *testing.T) {
	db, err := NewDB(t.TempDir() + "/peso.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Migrate(os.DirFS("../../../migrations")); err != nil {
		t.Fatal(err)
	}
	profiles := NewProfileRepository(db)
	identity := user.Identity{Issuer: "https://id.test", Subject: "one", ProfileID: "giada", Name: "Other"}
	id, err := profiles.ResolveIdentity(identity)
	if err != nil || id != "giada" {
		t.Fatalf("first link: %q, %v", id, err)
	}
	identity.ProfileID = "emilio"
	if got, err := profiles.ResolveIdentity(identity); got != id || err != nil {
		t.Fatalf("a changed claim moved an existing link: %q, %v", got, err)
	}
	u, err := NewUserRepository(db).FindByID(id)
	if err != nil || u.Name() != "Giada" {
		t.Fatalf("existing profile overwritten: %v, %v", u, err)
	}
	if _, err := db.Exec("UPDATE users SET active=FALSE WHERE id='emilio'"); err != nil {
		t.Fatal(err)
	}
	identity.Subject = "two"
	for _, invalid := range []string{"giada", "emilio", "", "a/b"} {
		identity.ProfileID = invalid
		if _, err := profiles.ResolveIdentity(identity); err == nil {
			t.Errorf("linked a second identity to %q", invalid)
		}
	}
	identity.ProfileID = "new"
	if got, err := profiles.ResolveIdentity(identity); got != "new" || err != nil {
		t.Fatalf("new profile: %q, %v", got, err)
	}
}
