package theme

import (
	"strings"
	"testing"
)

const sampleRics = "@lyrics {\n  line { color: #ffffff; }\n}\n"

func TestRicsStoreCRUD(t *testing.T) {
	s := NewRicsStore(t.TempDir())

	doc, err := ParseRicsDocument("my-lyrics", "Lirik Saya", "Yuda", "1.0.0", "GPL-3.0-only", sampleRics)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Save(doc); err != nil {
		t.Fatal(err)
	}
	got, err := s.Get("my-lyrics")
	if err != nil || got.Name != "Lirik Saya" || got.Source != sampleRics {
		t.Fatalf("get: %+v err=%v", got, err)
	}
	if got.Summary().SHA256 == "" {
		t.Fatal("summary must carry a sha256")
	}

	list := s.List()
	foundBuiltin, foundUser := false, false
	for _, sm := range list {
		if sm.ID == "default" && sm.Builtin {
			foundBuiltin = true
		}
		if sm.ID == "my-lyrics" {
			foundUser = true
		}
	}
	if !foundBuiltin || !foundUser {
		t.Fatalf("list missing entries: %+v", list)
	}

	if err := s.Save(RicsDocument{ID: "default", Name: "Timpa", Source: sampleRics}); err == nil {
		t.Fatal("saving over a builtin must fail")
	}
	if err := s.Delete("default"); err == nil {
		t.Fatal("deleting a builtin must fail")
	}
	if err := s.Delete("my-lyrics"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get("my-lyrics"); err == nil {
		t.Fatal("deleted theme must not be gettable")
	}
	if _, err := s.Get("../secret"); err == nil {
		t.Fatal("traversal id must fail")
	}
}

func TestRicsValidation(t *testing.T) {
	if _, err := ParseRicsDocument("ok-id", "Ok", "", "", "", sampleRics); err != nil {
		t.Fatal(err)
	}
	bad := []struct {
		name string
		id   string
		src  string
	}{
		{"bad id", "a/b", sampleRics},
		{"empty source", "ok-id", "   "},
		{"nul byte", "ok-id", "@lyrics {}\x00"},
		{"oversized", "ok-id", strings.Repeat("x", MaxRicsBytes+1)},
	}
	for _, c := range bad {
		if _, err := ParseRicsDocument(c.id, "Ok", "", "", "", c.src); err == nil {
			t.Errorf("%s: expected error", c.name)
		}
	}
}

func TestRicsActivePersistence(t *testing.T) {
	s := NewRicsStore(t.TempDir())
	if got := s.LoadActive(); got != "dom" {
		t.Fatalf("default active = %q, want dom", got)
	}
	if err := s.SaveActive("sunset-fm"); err != nil {
		t.Fatal(err)
	}
	if got := NewRicsStore(s.Dir()).LoadActive(); got != "sunset-fm" {
		t.Fatalf("active = %q, want sunset-fm", got)
	}
}
