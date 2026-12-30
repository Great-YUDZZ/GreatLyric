package theme

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func validIndex() MarketIndex {
	return MarketIndex{
		Format: 1,
		Themes: []IndexEntry{
			{ID: "neon-rain", Name: "Neon Rain", Author: "Yuda", Version: "1.2.0", License: "MIT",
				DownloadURL: "https://example.com/neon-rain.gltheme"},
		},
	}
}

func TestParseIndexValidates(t *testing.T) {
	idx := validIndex()
	data := []byte(`{"format":1,"themes":[{"id":"neon-rain","name":"Neon Rain","downloadUrl":"https://example.com/neon-rain.gltheme"}]}`)
	got, err := ParseIndex(data)
	if err != nil || len(got.Themes) != 1 || got.Themes[0].ID != "neon-rain" {
		t.Fatalf("parse: %+v err=%v", got, err)
	}
	_ = idx

	bad := []string{
		`{"format":2,"themes":[]}`,
		`{"format":1,"themes":[{"id":"dynamic","name":"X","downloadUrl":"https://e.com/x.gltheme"}]}`,
		`{"format":1,"themes":[{"id":"ok-id","name":"X","downloadUrl":"http://e.com/x.gltheme"}]}`,
		`{"format":1,"themes":[{"id":"bad/id","name":"X","downloadUrl":"https://e.com/x.gltheme"}]}`,
		`{nope`,
	}
	for _, b := range bad {
		if _, err := ParseIndex([]byte(b)); err == nil {
			t.Errorf("expected error for %s", b)
		}
	}
}

func TestBuildCatalogInstallState(t *testing.T) {
	idx := validIndex()
	idx.Takedowns = []Takedown{{ID: "gone-theme", Reason: "plagiarisme"}}
	idx.Themes = append(idx.Themes,
		IndexEntry{ID: "gone-theme", Name: "Gone", Version: "1.0.0", DownloadURL: "https://example.com/gone.gltheme"})

	catalog := BuildCatalog(idx, []InstallRecord{{ID: "neon-rain", Version: "1.0.0"}})
	if len(catalog) != 2 {
		t.Fatalf("catalog size = %d", len(catalog))
	}
	byID := map[string]CatalogTheme{}
	for _, c := range catalog {
		byID[c.ID] = c
	}
	if !byID["neon-rain"].Installed || !byID["neon-rain"].UpdateAvail {
		t.Fatalf("neon-rain should be installed with update: %+v", byID["neon-rain"])
	}
	if !byID["gone-theme"].Removed || byID["gone-theme"].RemoveReason == "" {
		t.Fatalf("gone-theme should be removed with reason: %+v", byID["gone-theme"])
	}
}

func TestInstallHistoryRoundTrip(t *testing.T) {
	h := NewInstallHistory(t.TempDir())
	if err := h.Put(InstallRecord{ID: "neon-rain", Version: "1.0.0"}); err != nil {
		t.Fatal(err)
	}
	h2 := NewInstallHistory(h.path[:len(h.path)-len("/.marketplace-installed.json")])
	rec, ok := h2.Get("neon-rain")
	if !ok || rec.Version != "1.0.0" {
		t.Fatalf("history: %+v ok=%v", rec, ok)
	}
	if err := h2.Remove("neon-rain"); err != nil {
		t.Fatal(err)
	}
	if _, ok := h2.Get("neon-rain"); ok {
		t.Fatal("removed record must be gone")
	}
}

func TestCatalogJSONIsFlatForUI(t *testing.T) {
	// Regression: Wails flattened the TS type but the runtime payload nested
	// the embedded IndexEntry, so the UI received entries without id/name.
	catalog := BuildCatalog(BuiltinMarketIndex(), nil)
	if len(catalog) != 4 {
		t.Fatalf("builtin catalog = %d, want 4", len(catalog))
	}
	data, err := json.Marshal(catalog)
	if err != nil {
		t.Fatal(err)
	}
	var raw []map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	for _, e := range raw {
		id, _ := e["id"].(string)
		name, _ := e["name"].(string)
		kind, _ := e["kind"].(string)
		if id == "" || name == "" || kind != ThemeKindLyric {
			t.Fatalf("flat fields missing in payload entry: %v", e)
		}
		if _, nested := e["IndexEntry"]; nested {
			t.Fatalf("payload still nests IndexEntry: %v", e)
		}
		ids[id] = true
	}
	for _, want := range []string{"default", "material-pulse", "material-pulse-timeline", "sunset-fm"} {
		if !ids[want] {
			t.Fatalf("missing builtin theme %q in payload %v", want, ids)
		}
	}
}

func TestMergeCatalogIndexesBuiltinFallback(t *testing.T) {
	empty := MarketIndex{Format: 1}
	merged := MergeCatalogIndexes(BuiltinMarketIndex(), empty)
	if len(merged.Themes) != 4 {
		t.Fatalf("empty remote should keep 4 builtin themes, got %d", len(merged.Themes))
	}
	remote := MarketIndex{Format: 1, Themes: []IndexEntry{
		{ID: "sunset-fm", Name: "Sunset FM Baru", Kind: ThemeKindLyric, DownloadURL: "https://example.com/sunset.rics"},
		{ID: "extra-app", Name: "Extra", DownloadURL: "https://example.com/extra.gltheme"},
	}}
	merged = MergeCatalogIndexes(BuiltinMarketIndex(), remote)
	if len(merged.Themes) != 5 {
		t.Fatalf("merged = %d, want 5: %+v", len(merged.Themes), merged.Themes)
	}
	byID := map[string]IndexEntry{}
	for _, e := range merged.Themes {
		byID[e.ID] = e
	}
	if byID["sunset-fm"].Name != "Sunset FM Baru" {
		t.Fatal("remote metadata should win over builtin")
	}
	// Takedowns remove builtin entries entirely.
	removed := MarketIndex{Format: 1, Takedowns: []Takedown{{ID: "default"}}}
	merged = MergeCatalogIndexes(BuiltinMarketIndex(), removed)
	for _, e := range merged.Themes {
		if e.ID == "default" {
			t.Fatal("taken-down builtin must be removed from merged catalog")
		}
	}
}

func TestBuildCatalogBuiltinIncludedFlag(t *testing.T) {
	catalog := BuildCatalog(BuiltinMarketIndex(), nil)
	for _, c := range catalog {
		if !c.BuiltinIncluded {
			t.Fatalf("%q should be marked builtinIncluded", c.ID)
		}
		if c.Installed {
			t.Fatalf("%q must not pretend to be marketplace-installed", c.ID)
		}
	}
}

func TestFetchAndDownloadOverHTTPS(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/index.json", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"format":1,"themes":[{"id":"neon-rain","name":"Neon Rain","version":"1.2.0","downloadUrl":"` +
			"http://" + r.Host + `/neon-rain.gltheme"}]}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	// Plain HTTP test server: index fetch works, but theme download URLs must
	// be https, so the parsed index entry is rejected at validation only via
	// ParseIndex; FetchIndex surfaces that error path.
	if _, err := FetchIndex(context.Background(), srv.Client(), srv.URL+"/index.json"); err == nil {
		// http URL in test payload -> validateDownloadURL rejects.
		t.Fatal("http downloadUrl must be rejected")
	}

	// Direct download of an http URL must also be refused.
	if _, err := DownloadTheme(context.Background(), srv.Client(), srv.URL+"/x.gltheme"); err == nil {
		t.Fatal("http download must be refused")
	}
	if !strings.Contains(DefaultMarketplaceIndexURL, "githubusercontent.com") {
		t.Fatal("default index URL should be the GitHub raw content host")
	}
	if !strings.Contains(DefaultMarketplaceIndexURL, "cachebust=") {
		t.Fatal("default index URL should carry a cache buster")
	}
}
