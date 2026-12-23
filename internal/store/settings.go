package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// ProviderSetting is one lyrics source in the user's priority list.
type ProviderSetting struct {
	ID      string `json:"id"`
	Enabled bool   `json:"enabled"`
}

// Settings holds user preferences that must survive restarts.
type Settings struct {
	Providers []ProviderSetting `json:"providers"`
}

var defaultProviders = []ProviderSetting{
	{ID: "local", Enabled: true},
	{ID: "lrclib", Enabled: true},
	{ID: "youtube", Enabled: true},
}

// SettingsStore persists settings as JSON.
type SettingsStore struct {
	path string
	mu   sync.Mutex
	val  Settings
}

func NewSettings(path string) *SettingsStore {
	s := &SettingsStore{path: path}
	data, err := os.ReadFile(path)
	if err == nil {
		var loaded Settings
		if json.Unmarshal(data, &loaded) == nil {
			s.val = loaded
		}
	}
	s.val.Providers = mergeProviders(s.val.Providers)
	return s
}

// mergeProviders keeps known providers, fills missing ones from the defaults,
// and drops unknown entries.
func mergeProviders(current []ProviderSetting) []ProviderSetting {
	byID := map[string]ProviderSetting{}
	for _, p := range current {
		byID[p.ID] = p
	}
	out := make([]ProviderSetting, 0, len(defaultProviders))
	for _, p := range current {
		if _, known := providerKnown(p.ID); known {
			out = append(out, p)
		}
	}
	for _, d := range defaultProviders {
		if _, ok := byID[d.ID]; !ok {
			out = append(out, d)
		}
	}
	return out
}

func providerKnown(id string) (ProviderSetting, bool) {
	for _, p := range defaultProviders {
		if p.ID == id {
			return p, true
		}
	}
	return ProviderSetting{}, false
}

func (s *SettingsStore) Get() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := Settings{Providers: make([]ProviderSetting, len(s.val.Providers))}
	copy(out.Providers, s.val.Providers)
	return out
}

func (s *SettingsStore) SetProviderEnabled(id string, enabled bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.val.Providers {
		if s.val.Providers[i].ID == id {
			s.val.Providers[i].Enabled = enabled
			return s.saveLocked()
		}
	}
	return nil
}

// MoveProvider shifts a provider up (-1) or down (+1) in priority.
func (s *SettingsStore) MoveProvider(id string, delta int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	idx := -1
	for i := range s.val.Providers {
		if s.val.Providers[i].ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return nil
	}
	target := idx + delta
	if target < 0 || target >= len(s.val.Providers) {
		return nil
	}
	s.val.Providers[idx], s.val.Providers[target] = s.val.Providers[target], s.val.Providers[idx]
	return s.saveLocked()
}

func (s *SettingsStore) saveLocked() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s.val, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
