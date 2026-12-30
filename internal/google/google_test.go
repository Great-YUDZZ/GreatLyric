package google

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/oauth2"
)

func TestTokenStoreRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "token.json")
	store := NewTokenStore(path)
	if _, err := store.Load(); err == nil {
		t.Fatal("expected error on missing token")
	}
	want := &oauth2.Token{AccessToken: "access", RefreshToken: "refresh", TokenType: "Bearer"}
	if err := store.Save(want); err != nil {
		t.Fatal(err)
	}
	got, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got.AccessToken != want.AccessToken || got.RefreshToken != want.RefreshToken {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("permissions = %o, want 600", info.Mode().Perm())
	}
}

func TestLoadCredentials(t *testing.T) {
	path := filepath.Join(t.TempDir(), "google.json")
	if _, err := LoadCredentials(path); err == nil {
		t.Fatal("expected error when the file is missing")
	}
	if err := os.WriteFile(path, []byte(`{"clientId":"id","clientSecret":"secret"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := LoadCredentials(path)
	if err != nil {
		t.Fatal(err)
	}
	if c.ClientID != "id" || c.ClientSecret != "secret" {
		t.Fatalf("unexpected credentials: %+v", c)
	}

	t.Setenv("GREATLYRIC_GOOGLE_CLIENT_ID", "env-id")
	t.Setenv("GREATLYRIC_GOOGLE_CLIENT_SECRET", "env-secret")
	c, err = LoadCredentials(path)
	if err != nil {
		t.Fatal(err)
	}
	if c.ClientID != "env-id" || c.ClientSecret != "env-secret" {
		t.Fatalf("environment should win: %+v", c)
	}
}

func TestListAccountPlaylists(t *testing.T) {
	var playlistCalls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/playlistItems" {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{
					{"snippet": map[string]any{"thumbnails": map[string]any{"medium": map[string]string{"url": "https://img/a.jpg"}}}},
					{"snippet": map[string]any{"thumbnails": map[string]any{"medium": map[string]string{"url": "https://img/b.jpg"}}}},
				},
			})
			return
		}
		if r.URL.Path != "/playlists" {
			http.NotFound(w, r)
			return
		}
		playlistCalls++
		if r.URL.Query().Get("mine") != "true" {
			t.Errorf("mine param missing")
		}
		w.Header().Set("Content-Type", "application/json")
		if playlistCalls == 1 {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"nextPageToken": "page2",
				"items": []map[string]any{{
					"id": "PL1",
					"snippet": map[string]any{
						"title":       "Pertama",
						"description": "desc",
						"thumbnails":  map[string]any{"high": map[string]string{"url": "https://img/1.jpg"}},
					},
					"contentDetails": map[string]any{"itemCount": 12},
				}},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"items": []map[string]any{{
				"id":             "PL2",
				"snippet":        map[string]any{"title": "Kedua", "thumbnails": map[string]any{}},
				"contentDetails": map[string]any{"itemCount": 3},
			}},
		})
	}))
	defer srv.Close()

	m := &Manager{HTTPClient: srv.Client(), APIBaseURL: srv.URL}
	got, err := m.ListAccountPlaylists(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != "PL1" || got[0].ItemCount != 12 || got[0].CoverURL != "https://img/1.jpg" || got[1].Title != "Kedua" {
		t.Fatalf("unexpected playlists: %+v", got)
	}
	if len(got[0].ItemCovers) != 2 || got[0].ItemCovers[0] != "https://img/a.jpg" {
		t.Fatalf("unexpected item covers: %+v", got[0].ItemCovers)
	}
	if playlistCalls != 2 {
		t.Fatalf("playlist calls = %d, want 2 (pagination)", playlistCalls)
	}
}

func TestListPlaylistItems(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/playlistItems":
			if r.URL.Query().Get("playlistId") != "PLreal" {
				t.Errorf("playlistId param = %q", r.URL.Query().Get("playlistId"))
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{
					{"snippet": map[string]any{
						"title":                  "Tampar",
						"channelTitle":           "YouTube Music",
						"videoOwnerChannelTitle": "Juicy Luicy",
						"resourceId":             map[string]string{"videoId": "DqJN5Pg3As4"},
					}},
					{"snippet": map[string]any{
						"title":        "Kedua",
						"channelTitle": "Penyanyi B",
						"resourceId":   map[string]string{"videoId": "bbbbbbbbbbb"},
					}},
				},
			})
		case "/videos":
			ids := r.URL.Query().Get("id")
			if ids != "DqJN5Pg3As4,bbbbbbbbbbb" {
				t.Errorf("videos id param = %q", ids)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{
					{"id": "DqJN5Pg3As4", "snippet": map[string]any{"title": "Tampar", "channelTitle": "Juicy Luicy"}, "contentDetails": map[string]string{"duration": "PT3M23S"}},
					{"id": "bbbbbbbbbbb", "snippet": map[string]any{"title": "Kedua", "channelTitle": "Penyanyi B"}, "contentDetails": map[string]string{"duration": "PT1H2S"}},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	m := &Manager{HTTPClient: srv.Client(), APIBaseURL: srv.URL}
	got, err := m.ListPlaylistItems(context.Background(), "PLreal")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("items = %+v", got)
	}
	if got[0].VideoID != "DqJN5Pg3As4" || got[0].Artist != "Juicy Luicy" || got[0].DurationSec != 203 {
		t.Fatalf("first item wrong: %+v", got[0])
	}
	if got[1].VideoID != "bbbbbbbbbbb" || got[1].Artist != "Penyanyi B" || got[1].DurationSec != 3602 {
		t.Fatalf("second item wrong: %+v", got[1])
	}
}

func TestParseISO8601Duration(t *testing.T) {
	cases := map[string]float64{
		"PT3M39S":  219,
		"PT1H2M3S": 3723,
		"PT45S":    45,
		"P1DT2H":   93600,
		"PT0S":     0,
		"":         0,
		"abc":      0,
	}
	for in, want := range cases {
		if got := parseISO8601Duration(in); got != want {
			t.Errorf("parseISO8601Duration(%q) = %v, want %v", in, got, want)
		}
	}
}

// Generated radio playlists paginate forever; enrichment must stop at
// the cap instead of fetching thousands of tracks.
func TestListPlaylistItemsCapsInfinitePlaylists(t *testing.T) {
	page := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/playlistItems":
			page++
			items := make([]map[string]any, 0, 50)
			for i := 0; i < 50; i++ {
				vid := fmt.Sprintf("vid%04d", (page-1)*50+i)
				items = append(items, map[string]any{"snippet": map[string]any{
					"title":      vid,
					"resourceId": map[string]string{"videoId": vid},
				}})
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"nextPageToken": "next", "items": items})
		case "/videos":
			var items []map[string]any
			for _, id := range strings.Split(r.URL.Query().Get("id"), ",") {
				if id == "" {
					continue
				}
				items = append(items, map[string]any{
					"id":             id,
					"snippet":        map[string]any{"title": id, "channelTitle": "X"},
					"contentDetails": map[string]string{"duration": "PT1M"},
				})
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"items": items})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	m := &Manager{HTTPClient: srv.Client(), APIBaseURL: srv.URL}
	got, err := m.ListPlaylistItems(context.Background(), "RDAMVMinfinite")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != maxPlaylistItems {
		t.Fatalf("items = %d, want cap %d (pages fetched %d)", len(got), maxPlaylistItems, page)
	}
	if page > maxPlaylistItems/50+1 {
		t.Fatalf("fetched %d pages, cap not enforced", page)
	}
}

func TestListAccountPlaylistsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "forbidden", http.StatusForbidden)
	}))
	defer srv.Close()
	m := &Manager{HTTPClient: srv.Client(), APIBaseURL: srv.URL}
	if _, err := m.ListAccountPlaylists(context.Background()); err == nil {
		t.Fatal("expected an error for a non-200 response")
	}
}
