package player

import (
	"testing"

	"github.com/Great-YUDZZ/GreatLyric/internal/theme"
)

func TestRicsServiceLifecycle(t *testing.T) {
	dir := t.TempDir()
	s := New(Deps{RicsThemes: theme.NewRicsStore(dir)})

	if got := s.ActiveRicsTheme(); got != "dom" {
		t.Fatalf("default active rics = %q, want dom", got)
	}
	list := s.ListRicsThemes()
	found := false
	for _, sm := range list {
		if sm.ID == "sunset-fm" && sm.Builtin {
			found = true
		}
	}
	if !found {
		t.Fatalf("builtin sunset-fm missing from list: %+v", list)
	}

	if err := s.ActivateRicsTheme("sunset-fm"); err != nil {
		t.Fatal(err)
	}
	if got := s.ActiveRicsTheme(); got != "sunset-fm" {
		t.Fatalf("active = %q", got)
	}
	// Persistence across service instances sharing the same store dir.
	s2 := New(Deps{RicsThemes: theme.NewRicsStore(dir)})
	if got := s2.ActiveRicsTheme(); got != "sunset-fm" {
		t.Fatalf("persisted active = %q", got)
	}

	src := "@lyrics {\n  line { color: #ffffff; }\n}\n"
	doc, err := s.ImportRicsTheme("mine", "Milikku", "Yuda", "1.0.0", "GPL-3.0-only", src)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Source != src {
		t.Fatal("imported source mismatch")
	}
	got, err := s.GetRicsTheme("mine")
	if err != nil || got.Source != src {
		t.Fatalf("get imported: %+v err=%v", got, err)
	}

	if err := s.ActivateRicsTheme("mine"); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteRicsTheme("mine"); err != nil {
		t.Fatal(err)
	}
	if got := s.ActiveRicsTheme(); got != "dom" {
		t.Fatalf("deleting active should fall back to dom, got %q", got)
	}
	if err := s.ActivateRicsTheme("nope-theme"); err == nil {
		t.Fatal("activating unknown theme must fail")
	}
	if err := s.DeleteRicsTheme("default"); err == nil {
		t.Fatal("deleting a builtin must fail")
	}
}
