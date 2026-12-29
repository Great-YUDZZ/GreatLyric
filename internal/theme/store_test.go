package theme

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStoreCRUDAndState(t *testing.T) {
	s := NewStore(t.TempDir())

	doc := validDoc()
	if err := s.Save(doc); err != nil {
		t.Fatal(err)
	}
	got, err := s.Get("my-theme")
	if err != nil || got.Name != "Theme Saya" {
		t.Fatalf("get: %+v err=%v", got, err)
	}

	list := s.List()
	foundBuiltin, foundUser := false, false
	for _, sm := range list {
		if sm.ID == "dynamic" && sm.Builtin {
			foundBuiltin = true
		}
		if sm.ID == "my-theme" {
			foundUser = true
		}
	}
	if !foundBuiltin || !foundUser {
		t.Fatalf("list missing entries: %+v", list)
	}

	// Builtin themes cannot be overwritten or deleted.
	if err := s.Save(Document{Format: 1, ID: "dynamic", Name: "Timpa"}); err == nil {
		t.Fatal("saving over a builtin must fail")
	}
	if err := s.Delete("dynamic"); err == nil {
		t.Fatal("deleting a builtin must fail")
	}

	// Import/export round trip.
	data, err := s.Export("my-theme")
	if err != nil {
		t.Fatal(err)
	}
	s2 := NewStore(t.TempDir())
	imported, err := s2.Import(data)
	if err != nil || imported.ID != "my-theme" {
		t.Fatalf("import: %+v err=%v", imported, err)
	}

	if err := s.Delete("my-theme"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get("my-theme"); err == nil {
		t.Fatal("deleted theme must not be gettable")
	}

	// Active state persists across store instances.
	if err := s.SaveState("midnight", "en"); err != nil {
		t.Fatal(err)
	}
	themeID, lang := NewStore(s.Dir()).LoadState()
	if themeID != "midnight" || lang != "en" {
		t.Fatalf("state = %q/%q", themeID, lang)
	}

	// Corrupt state file falls back to defaults.
	if err := os.WriteFile(s.StatePath(), []byte("{oops"), 0o644); err != nil {
		t.Fatal(err)
	}
	themeID, lang = s.LoadState()
	if themeID != "dynamic" || lang != "id" {
		t.Fatalf("corrupt state fallback = %q/%q", themeID, lang)
	}

	// Path traversal IDs are rejected before touching the disk.
	if _, err := s.Get("../secret"); err == nil {
		t.Fatal("traversal id must fail")
	}
	if _, err := os.Stat(filepath.Join(s.Dir(), "..", "secret.gltheme")); err == nil {
		t.Fatal("traversal must not touch files outside the store")
	}
}
