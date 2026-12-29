package theme

import (
	"context"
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
}
