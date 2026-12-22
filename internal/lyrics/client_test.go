package lyrics

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
)

func serveFile(t *testing.T, w http.ResponseWriter, name string) {
	t.Helper()
	data, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Errorf("fixture %s: %v", name, err)
		http.Error(w, "fixture missing", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(data)
}

func TestLookupCleansTitleAndCaches(t *testing.T) {
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if got := r.Header.Get("User-Agent"); got != DefaultUserAgent {
			t.Errorf("user agent = %q, want %q", got, DefaultUserAgent)
		}
		switch r.URL.Path {
		case "/api/get":
			// Raw title fails, cleaned title succeeds.
			if r.URL.Query().Get("track_name") != "Song Name" {
				http.NotFound(w, r)
				return
			}
			if got := r.URL.Query().Get("artist_name"); got != "Artist" {
				t.Errorf("artist = %q, want Artist", got)
			}
			serveFile(t, w, "lrclib_get.json")
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := NewClient(NewCache(t.TempDir()))
	c.BaseURL = srv.URL
	track := Track{Title: "Song Name (Official Video)", Artist: "Artist - Topic", DurationSec: 200}

	res, err := c.Lookup(context.Background(), track)
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != StatusSynced || len(res.Synced) != 2 {
		t.Fatalf("unexpected result: %+v", res)
	}
	before := requests.Load()

	// Second lookup must come from the cache, no new requests.
	if _, err := c.Lookup(context.Background(), track); err != nil {
		t.Fatal(err)
	}
	if after := requests.Load(); after != before {
		t.Fatalf("cache miss, requests went %d -> %d", before, after)
	}
}

func TestLookupSearchFallbackPicksClosestSynced(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/get":
			http.NotFound(w, r)
		case "/api/search":
			serveFile(t, w, "lrclib_search.json")
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := NewClient(nil)
	c.BaseURL = srv.URL
	res, err := c.Lookup(context.Background(), Track{Title: "Song Name", Artist: "Artist", DurationSec: 200})
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != StatusSynced || res.Source != "lrclib:2" {
		t.Fatalf("expected closest synced record lrclib:2, got %+v", res)
	}
}

func TestLookupNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/search" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte("[]"))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	c := NewClient(NewCache(t.TempDir()))
	c.BaseURL = srv.URL
	res, err := c.Lookup(context.Background(), Track{Title: "Unknown", Artist: "Nobody", DurationSec: 123})
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != StatusNotFound {
		t.Fatalf("status = %q, want not_found", res.Status)
	}
}

func TestLookupPlainOnly(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":9,"trackName":"T","artistName":"A","duration":100,"plainLyrics":"just text","syncedLyrics":""}`))
	}))
	defer srv.Close()

	c := NewClient(nil)
	c.BaseURL = srv.URL
	res, err := c.Lookup(context.Background(), Track{Title: "T", Artist: "A", DurationSec: 100})
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != StatusPlainOnly || res.Plain != "just text" {
		t.Fatalf("unexpected result: %+v", res)
	}
}
