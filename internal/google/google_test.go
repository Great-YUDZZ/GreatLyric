package google

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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
