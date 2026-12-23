package lyrics

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Cache stores lookup results as JSON files on disk, so a song is never
// fetched twice.
type Cache struct {
	dir string
	mu  sync.Mutex
}

func NewCache(dir string) *Cache {
	return &Cache{dir: dir}
}

// CacheKey hashes the normalised track identity. Duration is rounded to the
// nearest second because sources disagree by a fraction.
func CacheKey(t Track) string {
	norm := strings.ToLower(strings.TrimSpace(t.Title)) + "|" +
		strings.ToLower(strings.TrimSpace(t.Artist)) + "|" +
		fmt.Sprintf("%d", int(math.Round(t.DurationSec)))
	sum := sha256.Sum256([]byte(norm))
	return hex.EncodeToString(sum[:16])
}

func (c *Cache) Get(t Track) (Result, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	data, err := os.ReadFile(filepath.Join(c.dir, CacheKey(t)+".json"))
	if err != nil {
		return Result{}, false
	}
	var r Result
	if json.Unmarshal(data, &r) != nil {
		return Result{}, false
	}
	// A negative result may become positive when a provider is added or fixed,
	// so it expires instead of being cached forever.
	if r.Status == StatusNotFound && !r.FetchedAt.IsZero() && time.Since(r.FetchedAt) > 24*time.Hour {
		return Result{}, false
	}
	r.Source = "cache"
	return r, true
}

func (c *Cache) Put(t Track, r Result) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := os.MkdirAll(c.dir, 0o755); err != nil {
		return err
	}
	r.FetchedAt = time.Now()
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	final := filepath.Join(c.dir, CacheKey(t)+".json")
	tmp := final + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, final)
}

// Delete removes the cached result for a track.
func (c *Cache) Delete(t Track) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	err := os.Remove(filepath.Join(c.dir, CacheKey(t)+".json"))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
