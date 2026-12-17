package persistence

import (
	"io/fs"
	"os"
	"testing"
	"testing/fstest"
)

func TestExistingHistorySkipsOnboarding(t *testing.T) {
	db, err := NewDB(t.TempDir() + "/peso.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	migrations := os.DirFS("../../../migrations")
	old := fstest.MapFS{}
	names, err := fs.Glob(migrations, "00[1-6]_*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		sql, err := fs.ReadFile(migrations, name)
		if err != nil {
			t.Fatal(err)
		}
		old[name] = &fstest.MapFile{Data: sql}
	}
	if err := db.Migrate(old); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO weights(id,user_id,value,unit,measured_at) VALUES ('w','giada',65,'kg',CURRENT_TIMESTAMP)"); err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(migrations); err != nil {
		t.Fatal(err)
	}
	var done, empty bool
	var value float64
	err = db.QueryRow(`SELECT u.onboarded, w.value, (SELECT onboarded FROM users WHERE id='emilio')
		FROM users u JOIN weights w ON u.id=w.user_id WHERE w.id='w'`).Scan(&done, &value, &empty)
	if err != nil || !done || value != 65 || empty {
		t.Fatalf("existing onboarded=%t weight=%g empty onboarded=%t: %v", done, value, empty, err)
	}
}
