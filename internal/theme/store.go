package theme

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

// Store persists user themes as individual .gltheme files in a directory.
// Builtin themes are never stored on disk.
type Store struct {
	dir string

	mu sync.Mutex
}

// NewStore creates a store rooted at dir (created lazily on save).
func NewStore(dir string) *Store {
	return &Store{dir: dir}
}

// Dir returns the store directory.
func (s *Store) Dir() string { return s.dir }

func (s *Store) pathFor(id string) string {
	return filepath.Join(s.dir, id+".gltheme")
}

// List returns summaries of all themes: builtins first, then user themes by name.
func (s *Store) List() []Summary {
	out := []Summary{}
	for _, d := range BuiltinDocuments() {
		out = append(out, d.Summary())
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return out
	}
	users := []Summary{}
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".gltheme" {
			continue
		}
		doc, err := LoadFileDocument(filepath.Join(s.dir, e.Name()))
		if err != nil {
			continue
		}
		users = append(users, doc.Summary())
	}
	sort.Slice(users, func(i, j int) bool { return users[i].Name < users[j].Name })
	return append(out, users...)
}

// Get returns one theme document by ID (builtin or user).
func (s *Store) Get(id string) (Document, error) {
	if doc, ok := BuiltinByID(id); ok {
		return doc, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !themeIDPattern.MatchString(id) {
		return Document{}, fmt.Errorf("id tema tidak valid: %q", id)
	}
	return LoadFileDocument(s.pathFor(id))
}

// Save validates and persists a user theme. Builtin/read-only IDs are refused.
func (s *Store) Save(doc Document) error {
	doc.Builtin = false
	doc.ReadOnly = false
	if _, isBuiltin := BuiltinByID(doc.ID); isBuiltin {
		return fmt.Errorf("tema bawaan tidak bisa ditimpa")
	}
	if err := doc.Validate(); err != nil {
		return err
	}
	data, err := doc.Marshal()
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return err
	}
	tmp := s.pathFor(doc.ID) + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.pathFor(doc.ID))
}

// Delete removes a user theme. Builtin themes cannot be deleted.
func (s *Store) Delete(id string) error {
	if _, ok := BuiltinByID(id); ok {
		return fmt.Errorf("tema bawaan tidak bisa dihapus")
	}
	if !themeIDPattern.MatchString(id) {
		return fmt.Errorf("id tema tidak valid: %q", id)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.Remove(s.pathFor(id)); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("tema tidak ditemukan")
		}
		return err
	}
	return nil
}

// Import parses .gltheme bytes and saves them as a user theme.
func (s *Store) Import(data []byte) (Document, error) {
	doc, err := ParseDocument(data)
	if err != nil {
		return Document{}, err
	}
	doc.UpdatedAt = time.Now().Format(time.RFC3339)
	if err := s.Save(doc); err != nil {
		return Document{}, err
	}
	return doc, nil
}

// Export returns the .gltheme bytes for a theme.
func (s *Store) Export(id string) ([]byte, error) {
	doc, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	return doc.Marshal()
}

// --- Active theme state (persisted next to the themes) ---

type activeState struct {
	ActiveThemeID string `json:"activeThemeId"`
	Language      string `json:"language"`
}

// StatePath is where the active theme + language choice live.
func (s *Store) StatePath() string {
	return filepath.Join(s.dir, ".themes-state.json")
}

// LoadState reads the persisted active theme ID and language.
func (s *Store) LoadState() (themeID, language string) {
	data, err := os.ReadFile(s.StatePath())
	if err != nil {
		return "dynamic", "id"
	}
	var st activeState
	if json.Unmarshal(data, &st) != nil {
		return "dynamic", "id"
	}
	if st.ActiveThemeID == "" {
		st.ActiveThemeID = "dynamic"
	}
	if st.Language != "en" && st.Language != "id" {
		st.Language = "id"
	}
	return st.ActiveThemeID, st.Language
}

// SaveState persists the active theme ID and language.
func (s *Store) SaveState(themeID, language string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(activeState{ActiveThemeID: themeID, Language: language}, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.StatePath() + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.StatePath())
}
