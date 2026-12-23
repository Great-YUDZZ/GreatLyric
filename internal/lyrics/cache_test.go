package lyrics

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCacheRoundTrip(t *testing.T) {
	c := NewCache(t.TempDir())
	track := Track{Title: "Song", Artist: "Artist", DurationSec: 199.6}

	if _, ok := c.Get(track); ok {
		t.Fatal("expected cache miss on empty cache")
	}
	res := Result{Status: StatusSynced, Synced: []Line{{TimeSec: 10, Text: "hello"}}}
	if err := c.Put(track, res); err != nil {
		t.Fatal(err)
	}
	// Same identity: different case and whitespace, duration rounded.
	got, ok := c.Get(Track{Title: " song ", Artist: "ARTIST", DurationSec: 200})
	if !ok {
		t.Fatal("expected cache hit")
	}
	if got.Status != StatusSynced || len(got.Synced) != 1 || got.Synced[0].Text != "hello" {
		t.Fatalf("unexpected cached result: %+v", got)
	}
	if got.Source != "cache" {
		t.Errorf("source = %q, want cache", got.Source)
	}
}

func TestCacheIgnoresCorruptFile(t *testing.T) {
	dir := t.TempDir()
	c := NewCache(dir)
	track := Track{Title: "Song", Artist: "Artist", DurationSec: 100}
	if err := os.WriteFile(filepath.Join(dir, CacheKey(track)+".json"), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := c.Get(track); ok {
		t.Fatal("expected corrupt cache entry to be ignored")
	}
}

func TestCacheKeyDiffersByTrack(t *testing.T) {
	a := CacheKey(Track{Title: "A", Artist: "X", DurationSec: 100})
	b := CacheKey(Track{Title: "B", Artist: "X", DurationSec: 100})
	c := CacheKey(Track{Title: "A", Artist: "Y", DurationSec: 100})
	if a == b || a == c {
		t.Fatalf("keys should differ: %q %q %q", a, b, c)
	}
}

func TestCacheExpiresNotFound(t *testing.T) {
	dir := t.TempDir()
	c := NewCache(dir)
	track := Track{Title: "S", Artist: "A", DurationSec: 1}
	path := filepath.Join(dir, CacheKey(track)+".json")

	write := func(r Result) {
		data, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	write(Result{Status: StatusNotFound, FetchedAt: time.Now().Add(-25 * time.Hour)})
	if _, ok := c.Get(track); ok {
		t.Fatal("expired not_found should be a miss")
	}

	write(Result{Status: StatusNotFound, FetchedAt: time.Now()})
	if _, ok := c.Get(track); !ok {
		t.Fatal("fresh not_found should be a hit")
	}

	write(Result{Status: StatusSynced, Synced: []Line{{TimeSec: 1, Text: "x"}}, FetchedAt: time.Now().Add(-1000 * time.Hour)})
	if _, ok := c.Get(track); !ok {
		t.Fatal("synced results never expire")
	}
}
