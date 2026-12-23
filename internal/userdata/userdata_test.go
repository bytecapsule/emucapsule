package userdata

import (
	"testing"
)

func TestFavoritesAndHistory(t *testing.T) {
	t.Setenv("EMUCAPSULE_HOME", t.TempDir())
	d, err := Load()
	if err != nil {
		t.Fatal(err)
	}

	if _, err := d.ToggleFavorite("a"); err != nil {
		t.Fatal(err)
	}
	if !d.IsFavorite("a") {
		t.Error("a should be favorited")
	}

	must := func(err error) {
		if err != nil {
			t.Fatal(err)
		}
	}
	must(d.RecordPlay("a"))
	must(d.RecordPlay("b"))
	must(d.RecordPlay("a"))
	must(d.SetDurationOnLast("a", 125))

	favs, hist := d.Snapshot(100)
	if len(favs) != 1 || favs[0] != "a" {
		t.Errorf("favorites: %v", favs)
	}
	if len(hist) != 3 {
		t.Fatalf("history: %+v", hist)
	}
	last := hist[len(hist)-1]
	if last.Slug != "a" || last.Duration != 125 {
		t.Errorf("last entry: %+v", last)
	}
	_, histAll := d.Snapshot(100)
	recent := []string{}
	seen := map[string]bool{}
	for _, h := range histAll {
		if !seen[h.Slug] {
			seen[h.Slug] = true
			recent = append(recent, h.Slug)
		}
	}
	if len(recent) != 2 || recent[0] != "a" || recent[1] != "b" {
		t.Errorf("recent: %v", recent)
	}

	// persistence roundtrip
	d2, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !d2.IsFavorite("a") || len(d2.History) != 3 {
		t.Errorf("roundtrip: fav=%v hist=%d", d2.IsFavorite("a"), len(d2.History))
	}
}
