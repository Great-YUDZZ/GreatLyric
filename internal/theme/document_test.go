package theme

import (
	"strings"
	"testing"
)

func validDoc() Document {
	return Document{
		Format: FormatVersion, ID: "my-theme", Name: "Theme Saya",
		Vars: map[string]string{"--accent": "#ffffff", "--radius-card": "24px"},
	}
}

func TestDocumentValidateAcceptsValid(t *testing.T) {
	if err := validDoc().Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestDocumentValidateRejectsBadDocs(t *testing.T) {
	cases := []struct {
		name string
		mut  func(*Document)
	}{
		{"wrong format", func(d *Document) { d.Format = 99 }},
		{"slash id", func(d *Document) { d.ID = "a/b" }},
		{"empty id", func(d *Document) { d.ID = "" }},
		{"empty name", func(d *Document) { d.Name = "  " }},
		{"unknown var", func(d *Document) { d.Vars["--evil"] = "red" }},
		{"semicolon injection", func(d *Document) { d.Vars["--accent"] = "red; background:url(x)" }},
		{"url function", func(d *Document) { d.Vars["--accent"] = "url(http://x)" }},
		{"style close", func(d *Document) { d.Vars["--accent"] = "</style><script>" }},
		{"empty value", func(d *Document) { d.Vars["--accent"] = "" }},
	}
	for _, c := range cases {
		d := validDoc()
		c.mut(&d)
		if err := d.Validate(); err == nil {
			t.Errorf("%s: expected validation error", c.name)
		}
	}
}

func TestParseAndMarshalRoundTrip(t *testing.T) {
	doc := validDoc()
	data, err := doc.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	back, err := ParseDocument(data)
	if err != nil {
		t.Fatal(err)
	}
	if back.ID != doc.ID || back.Vars["--accent"] != "#ffffff" {
		t.Fatalf("round trip mismatch: %+v", back)
	}
	if _, err := ParseDocument([]byte("{not json")); err == nil {
		t.Fatal("invalid JSON must fail")
	}
	if _, err := ParseDocument([]byte(strings.Repeat(" ", MaxThemeBytes+1))); err == nil {
		t.Fatal("oversized theme must fail")
	}
}

func TestBuiltinDocumentsValid(t *testing.T) {
	docs := BuiltinDocuments()
	if len(docs) < 3 {
		t.Fatalf("expected at least 3 builtin themes, got %d", len(docs))
	}
	for _, d := range docs {
		if err := d.Validate(); err != nil {
			t.Fatalf("builtin %q invalid: %v", d.ID, err)
		}
		if !d.Builtin || !d.ReadOnly {
			t.Fatalf("builtin %q must be builtin and read-only", d.ID)
		}
	}
	if _, ok := BuiltinByID("dynamic"); !ok {
		t.Fatal("dynamic builtin missing")
	}
	if vars := AllowedVars(); len(vars) == 0 {
		t.Fatal("allowlist must not be empty")
	}
}
