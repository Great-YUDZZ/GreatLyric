package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Offsets stores per-song lyric offsets in milliseconds as a JSON file.
type Offsets struct {
	path   string
	mu     sync.Mutex
	values map[string]int64
}

// SongKey is the stable identity used for offsets: title plus artist.
func SongKey(title, artist string) string {
	return strings.ToLower(strings.TrimSpace(title)) + "|" + strings.ToLower(strings.TrimSpace(artist))
}

// NewOffsets loads the offsets file. A missing or corrupt file starts empty.
func NewOffsets(path string) *Offsets {
	o := &Offsets{path: path, values: map[string]int64{}}
	data, err := os.ReadFile(path)
	if err != nil {
		return o
	}
	var values map[string]int64
	if json.Unmarshal(data, &values) == nil && values != nil {
		o.values = values
	}
	return o
}

func (o *Offsets) Get(title, artist string) int64 {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.values[SongKey(title, artist)]
}

// Set saves an offset in milliseconds and writes the file immediately.
func (o *Offsets) Set(title, artist string, ms int64) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	key := SongKey(title, artist)
	if ms == 0 {
		delete(o.values, key)
	} else {
		o.values[key] = ms
	}
	return o.saveLocked()
}

func (o *Offsets) saveLocked() error {
	if err := os.MkdirAll(filepath.Dir(o.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(o.values, "", "  ")
	if err != nil {
		return err
	}
	tmp := o.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, o.path)
}
