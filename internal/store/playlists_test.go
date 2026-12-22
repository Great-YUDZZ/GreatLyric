package store

import (
	"path/filepath"
	"testing"
)

func TestPlaylistsCRUD(t *testing.T) {
	path := filepath.Join(t.TempDir(), "playlists.json")
	p := NewPlaylists(path)
	if got := p.List(); len(got) != 0 {
		t.Fatalf("expected empty, got %+v", got)
	}
	if err := p.Add("Favorit", "PLabc123"); err != nil {
		t.Fatal(err)
	}
	if err := p.Add("Chill", "PLxyz789"); err != nil {
		t.Fatal(err)
	}

	reloaded := NewPlaylists(path)
	list := reloaded.List()
	if len(list) != 2 || list[0].Name != "Favorit" || list[1].ID != "PLxyz789" {
		t.Fatalf("unexpected reloaded list: %+v", list)
	}

	// Same ID updates the name instead of duplicating.
	if err := reloaded.Add("Favorit Baru", "PLabc123"); err != nil {
		t.Fatal(err)
	}
	if list := NewPlaylists(path).List(); len(list) != 2 || list[0].Name != "Favorit Baru" {
		t.Fatalf("expected renamed entry, got %+v", list)
	}

	if err := reloaded.Rename("PLxyz789", "Malam"); err != nil {
		t.Fatal(err)
	}
	if err := reloaded.Delete("PLabc123"); err != nil {
		t.Fatal(err)
	}
	final := NewPlaylists(path).List()
	if len(final) != 1 || final[0].Name != "Malam" {
		t.Fatalf("unexpected final list: %+v", final)
	}
}

func TestPlaylistsValidation(t *testing.T) {
	p := NewPlaylists(filepath.Join(t.TempDir(), "playlists.json"))
	if err := p.Add("X", "  "); err == nil {
		t.Fatal("expected error for empty id")
	}
	if err := p.Rename("nope", "X"); err == nil {
		t.Fatal("expected error for unknown id")
	}
	if err := p.Delete("nope"); err == nil {
		t.Fatal("expected error for unknown id")
	}
	if err := p.Add("", "PL123"); err != nil {
		t.Fatal(err)
	}
	if got := p.List()[0].Name; got != "PL123" {
		t.Fatalf("empty name should fall back to id, got %q", got)
	}
}

func TestPlaylistsNameLimit(t *testing.T) {
	p := NewPlaylists(filepath.Join(t.TempDir(), "playlists.json"))
	long := make([]rune, 200)
	for i := range long {
		long[i] = 'a'
	}
	if err := p.Add(string(long), "PL123"); err != nil {
		t.Fatal(err)
	}
	if got := len([]rune(p.List()[0].Name)); got != maxPlaylistName {
		t.Fatalf("name length = %d, want %d", got, maxPlaylistName)
	}
}
