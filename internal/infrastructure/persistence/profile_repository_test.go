package persistence

import (
	"os"
	"testing"

	"peso/internal/domain/goal"
	"peso/internal/domain/user"
	"peso/internal/domain/weight"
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

func TestFirstWeightAndGoalAreAtomic(t *testing.T) {
	db, err := NewDB(t.TempDir() + "/peso.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Migrate(os.DirFS("../../../migrations")); err != nil {
		t.Fatal(err)
	}
	profiles := NewProfileRepository(db)
	date, err := goal.NewTargetDate(2099, 12, 31)
	if err != nil {
		t.Fatal(err)
	}
	target, err := goal.NewGoal("new", "giada", 68, weight.WeightUnitKg, date, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("CREATE TRIGGER reject_goal BEFORE INSERT ON goals BEGIN SELECT RAISE(ABORT,'test'); END"); err != nil {
		t.Fatal(err)
	}
	if err := profiles.CompleteOnboarding("giada", "Gia", 70, target); err == nil {
		t.Fatal("expected goal insert to fail")
	}
	if _, err := db.Exec("DROP TRIGGER reject_goal"); err != nil {
		t.Fatal(err)
	}
	if err := profiles.CompleteOnboarding("giada", "Gia", 70, target); err != nil {
		t.Fatal(err)
	}
	if err := profiles.CompleteOnboarding("giada", "Duplicate", 75, nil); err != nil {
		t.Fatal(err)
	}
	var name string
	var count int
	var initial, desired float64
	err = db.QueryRow(`SELECT name, count(*), value, target_weight FROM users u
		JOIN weights w ON u.id=w.user_id JOIN goals g ON u.id=g.user_id
		WHERE u.id='giada' AND onboarded`).Scan(&name, &count, &initial, &desired)
	if err != nil || name != "Gia" || count != 1 || initial != 70 || desired != 68 {
		t.Fatalf("profile %q, %d records, %.1f -> %.1f: %v", name, count, initial, desired, err)
	}
}
