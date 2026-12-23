package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSettingsDefaultsAndPersist(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	s := NewSettings(path)
	got := s.Get()
	if len(got.Providers) != 3 || got.Providers[0].ID != "local" || !got.Providers[0].Enabled {
		t.Fatalf("unexpected defaults: %+v", got)
	}

	if err := s.SetProviderEnabled("lrclib", false); err != nil {
		t.Fatal(err)
	}
	if err := s.MoveProvider("youtube", -1); err != nil {
		t.Fatal(err)
	}

	reloaded := NewSettings(path).Get()
	if reloaded.Providers[0].ID != "local" || reloaded.Providers[1].ID != "youtube" || reloaded.Providers[2].ID != "lrclib" {
		t.Fatalf("unexpected order: %+v", reloaded.Providers)
	}
	if reloaded.Providers[2].Enabled {
		t.Fatal("lrclib should stay disabled")
	}

	// Moving beyond the edge is a no-op.
	if err := s.MoveProvider("local", -1); err != nil {
		t.Fatal(err)
	}
	if NewSettings(path).Get().Providers[0].ID != "local" {
		t.Fatal("order should not change")
	}
}

func TestSettingsMergesUnknownEntries(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"providers":[{"id":"bogus","enabled":true},{"id":"lrclib","enabled":false}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got := NewSettings(path).Get()
	if len(got.Providers) != 3 {
		t.Fatalf("providers = %+v, want 3", got.Providers)
	}
	if got.Providers[0].ID != "lrclib" || got.Providers[0].Enabled {
		t.Fatalf("saved entry should win: %+v", got.Providers[0])
	}
	for _, p := range got.Providers {
		if p.ID == "bogus" {
			t.Fatal("unknown provider should be dropped")
		}
	}
}
