package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Playlist is a saved YouTube Music playlist reference.
type Playlist struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

const maxPlaylistName = 80

// Playlists stores playlist references as a JSON file.
type Playlists struct {
	path  string
	mu    sync.Mutex
	items []Playlist
}

// NewPlaylists loads the file. A missing or corrupt file starts empty.
func NewPlaylists(path string) *Playlists {
	p := &Playlists{path: path}
	data, err := os.ReadFile(path)
	if err != nil {
		return p
	}
	var items []Playlist
	if json.Unmarshal(data, &items) == nil && items != nil {
		p.items = items
	}
	return p
}

// List returns a copy of the saved playlists.
func (p *Playlists) List() []Playlist {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]Playlist, len(p.items))
	copy(out, p.items)
	return out
}

// Add saves a playlist. Adding an existing ID updates its name.
func (p *Playlists) Add(name, id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return errors.New("playlist id kosong")
	}
	name = normalisePlaylistName(name, id)

	p.mu.Lock()
	defer p.mu.Unlock()
	for i := range p.items {
		if p.items[i].ID == id {
			p.items[i].Name = name
			return p.saveLocked()
		}
	}
	p.items = append(p.items, Playlist{ID: id, Name: name})
	return p.saveLocked()
}

// Rename changes the display name of a saved playlist.
func (p *Playlists) Rename(id, name string) error {
	name = normalisePlaylistName(name, "")
	if name == "" {
		return errors.New("nama playlist kosong")
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	for i := range p.items {
		if p.items[i].ID == id {
			p.items[i].Name = name
			return p.saveLocked()
		}
	}
	return errors.New("playlist tidak ditemukan")
}

// Delete removes a saved playlist.
func (p *Playlists) Delete(id string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	for i := range p.items {
		if p.items[i].ID == id {
			p.items = append(p.items[:i], p.items[i+1:]...)
			return p.saveLocked()
		}
	}
	return errors.New("playlist tidak ditemukan")
}

func normalisePlaylistName(name, fallback string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		name = fallback
	}
	runes := []rune(name)
	if len(runes) > maxPlaylistName {
		name = string(runes[:maxPlaylistName])
	}
	return name
}

func (p *Playlists) saveLocked() error {
	if err := os.MkdirAll(filepath.Dir(p.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(p.items, "", "  ")
	if err != nil {
		return err
	}
	tmp := p.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, p.path)
}
