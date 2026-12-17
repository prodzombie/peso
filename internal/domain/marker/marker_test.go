package marker

import "testing"

func TestInvalidDate(t *testing.T) {
	for _, date := range []string{"", "2026-02-29", "12/03/2026", "0000-01-01", "2026-03-12T00:00:00Z"} {
		if _, err := New("m1", "Camminata", date); err == nil {
			t.Errorf("accepted date %q", date)
		}
	}
}

func TestBlankName(t *testing.T) {
	if _, err := New("m1", "  \t ", "2026-03-12"); err == nil {
		t.Fatal("accepted a blank marker name")
	}
}

func TestPlannedMarker(t *testing.T) {
	got, err := New("m1", "Camminata", "2096-02-29")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "m1" || got.Name != "Camminata" || got.Date != "2096-02-29" {
		t.Fatalf("unexpected marker: %+v", got)
	}
}
