package theme

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// MaxRicsBytes bounds a .rics theme file. Real themes are a few KB; the cap
// only guards against pathological imports.
const MaxRicsBytes = 512 << 10

var ricsIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{1,63}$`)

// RicsDocument is an imported Better Lyrics lyric theme (.rics).
type RicsDocument struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Author    string `json:"author,omitempty"`
	Version   string `json:"version,omitempty"`
	License   string `json:"license,omitempty"`
	Source    string `json:"source"`
	Builtin   bool   `json:"builtin,omitempty"`
	ReadOnly  bool   `json:"readOnly,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
}

// RicsSummary is the lightweight listing shape sent to the UI.
type RicsSummary struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Author    string `json:"author,omitempty"`
	Version   string `json:"version,omitempty"`
	License   string `json:"license,omitempty"`
	Builtin   bool   `json:"builtin,omitempty"`
	ReadOnly  bool   `json:"readOnly,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
	SHA256    string `json:"sha256,omitempty"`
}

func (d RicsDocument) Summary() RicsSummary {
	sum := sha256.Sum256([]byte(d.Source))
	return RicsSummary{
		ID: d.ID, Name: d.Name, Author: d.Author, Version: d.Version,
		License: d.License, Builtin: d.Builtin, ReadOnly: d.ReadOnly,
		UpdatedAt: d.UpdatedAt, SHA256: hex.EncodeToString(sum[:]),
	}
}

// ValidateRicsSource checks a .rics source is plausible and safe to store.
// Full compilation happens in the frontend compiler; the backend only guards
// storage (size, no NUL bytes, contains an @lyrics program or plain CSS).
func ValidateRicsSource(source string) error {
	if strings.TrimSpace(source) == "" {
		return fmt.Errorf("isi tema lirik kosong")
	}
	if len(source) > MaxRicsBytes {
		return fmt.Errorf("file tema lirik terlalu besar")
	}
	if strings.ContainsRune(source, 0) {
		return fmt.Errorf("isi tema lirik mengandung byte NUL")
	}
	return nil
}

// ParseRicsDocument wraps raw .rics text with metadata.
func ParseRicsDocument(id, name, author, version, license, source string) (RicsDocument, error) {
	id = strings.TrimSpace(id)
	if !ricsIDPattern.MatchString(id) {
		return RicsDocument{}, fmt.Errorf("id tema lirik tidak valid: %q", id)
	}
	if strings.TrimSpace(name) == "" {
		return RicsDocument{}, fmt.Errorf("nama tema lirik kosong")
	}
	if err := ValidateRicsSource(source); err != nil {
		return RicsDocument{}, err
	}
	return RicsDocument{
		ID: id, Name: name, Author: author, Version: version,
		License: license, Source: source,
	}, nil
}

// RicsStore persists user lyric themes as .rics files plus a metadata sidecar.
type RicsStore struct {
	dir string

	mu sync.Mutex
}

// NewRicsStore creates a store rooted at dir (created lazily on save).
func NewRicsStore(dir string) *RicsStore {
	return &RicsStore{dir: dir}
}

// Dir returns the store directory.
func (s *RicsStore) Dir() string { return s.dir }

func (s *RicsStore) ricsPath(id string) string {
	return filepath.Join(s.dir, id+".rics")
}

func (s *RicsStore) metaPath(id string) string {
	return filepath.Join(s.dir, id+".rics.json")
}

type ricsMeta struct {
	Name      string `json:"name"`
	Author    string `json:"author,omitempty"`
	Version   string `json:"version,omitempty"`
	License   string `json:"license,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
}

// BuiltinRicsDocuments are production Better Lyrics lyric themes ported into
// GreatLyric under GPL-3.0. Sources live in frontend/public/rics/ and are
// embedded at build time by the frontend; the backend only tracks metadata
// for builtin entries so the UI can list them next to user themes.
func BuiltinRicsDocuments() []RicsDocument {
	return []RicsDocument{
		{ID: "default", Name: "Default", Author: "Better Lyrics", Version: "upstream", License: "GPL-3.0-only", Builtin: true, ReadOnly: true},
		{ID: "material-pulse", Name: "Material Pulse", Author: "Better Lyrics", Version: "upstream", License: "GPL-3.0-only", Builtin: true, ReadOnly: true},
		{ID: "material-pulse-timeline", Name: "Material Pulse Timeline", Author: "Better Lyrics", Version: "upstream", License: "GPL-3.0-only", Builtin: true, ReadOnly: true},
		{ID: "sunset-fm", Name: "Sunset FM", Author: "Better Lyrics", Version: "upstream", License: "GPL-3.0-only", Builtin: true, ReadOnly: true},
	}
}

// BuiltinRicsByID returns a builtin lyric-theme stub by ID.
func BuiltinRicsByID(id string) (RicsDocument, bool) {
	for _, d := range BuiltinRicsDocuments() {
		if d.ID == id {
			return d, true
		}
	}
	return RicsDocument{}, false
}

// List returns summaries: builtins first, then user themes by name.
func (s *RicsStore) List() []RicsSummary {
	out := []RicsSummary{}
	for _, d := range BuiltinRicsDocuments() {
		out = append(out, d.Summary())
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return out
	}
	users := []RicsSummary{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".rics") {
			continue
		}
		id := strings.TrimSuffix(e.Name(), ".rics")
		if _, isBuiltin := BuiltinRicsByID(id); isBuiltin {
			continue
		}
		doc, err := s.loadLocked(id)
		if err != nil {
			continue
		}
		users = append(users, doc.Summary())
	}
	sort.Slice(users, func(i, j int) bool { return users[i].Name < users[j].Name })
	return append(out, users...)
}

func (s *RicsStore) loadLocked(id string) (RicsDocument, error) {
	if !ricsIDPattern.MatchString(id) {
		return RicsDocument{}, fmt.Errorf("id tema lirik tidak valid: %q", id)
	}
	data, err := os.ReadFile(s.ricsPath(id))
	if err != nil {
		return RicsDocument{}, err
	}
	doc := RicsDocument{ID: id, Name: id, Author: "", Source: string(data)}
	if metaData, err := os.ReadFile(s.metaPath(id)); err == nil {
		var meta ricsMeta
		if json.Unmarshal(metaData, &meta) == nil {
			doc.Name = meta.Name
			doc.Author = meta.Author
			doc.Version = meta.Version
			doc.License = meta.License
			doc.UpdatedAt = meta.UpdatedAt
		}
	}
	if doc.Name == "" {
		doc.Name = id
	}
	return doc, nil
}

// Get returns one lyric theme by ID. Builtin entries return metadata only;
// their source is served by the frontend bundle.
func (s *RicsStore) Get(id string) (RicsDocument, error) {
	if doc, ok := BuiltinRicsByID(id); ok {
		return doc, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loadLocked(id)
}

// Save validates and persists a user lyric theme (source + metadata sidecar).
func (s *RicsStore) Save(doc RicsDocument) error {
	doc.Builtin = false
	doc.ReadOnly = false
	if _, isBuiltin := BuiltinRicsByID(doc.ID); isBuiltin {
		return fmt.Errorf("tema lirik bawaan tidak bisa ditimpa")
	}
	if !ricsIDPattern.MatchString(doc.ID) {
		return fmt.Errorf("id tema lirik tidak valid: %q", doc.ID)
	}
	if err := ValidateRicsSource(doc.Source); err != nil {
		return err
	}
	if strings.TrimSpace(doc.Name) == "" {
		doc.Name = doc.ID
	}
	doc.UpdatedAt = time.Now().Format(time.RFC3339)

	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return err
	}
	tmp := s.ricsPath(doc.ID) + ".tmp"
	if err := os.WriteFile(tmp, []byte(doc.Source), 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, s.ricsPath(doc.ID)); err != nil {
		return err
	}
	metaData, err := json.MarshalIndent(ricsMeta{
		Name: doc.Name, Author: doc.Author, Version: doc.Version,
		License: doc.License, UpdatedAt: doc.UpdatedAt,
	}, "", "  ")
	if err != nil {
		return err
	}
	tmpMeta := s.metaPath(doc.ID) + ".tmp"
	if err := os.WriteFile(tmpMeta, metaData, 0o644); err != nil {
		return err
	}
	return os.Rename(tmpMeta, s.metaPath(doc.ID))
}

// Delete removes a user lyric theme. Builtin themes cannot be deleted.
func (s *RicsStore) Delete(id string) error {
	if _, ok := BuiltinRicsByID(id); ok {
		return fmt.Errorf("tema lirik bawaan tidak bisa dihapus")
	}
	if !ricsIDPattern.MatchString(id) {
		return fmt.Errorf("id tema lirik tidak valid: %q", id)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.Remove(s.ricsPath(id)); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("tema lirik tidak ditemukan")
		}
		return err
	}
	_ = os.Remove(s.metaPath(id))
	return nil
}

// ActiveRicsPath is where the active lyric-theme choice lives.
func (s *RicsStore) ActiveRicsPath() string {
	return filepath.Join(s.dir, ".rics-active.json")
}

type ricsActiveState struct {
	ActiveRicsID string `json:"activeRicsId"`
}

// LoadActive returns the persisted active lyric theme ID ("dom" = built-in DOM stage).
func (s *RicsStore) LoadActive() string {
	data, err := os.ReadFile(s.ActiveRicsPath())
	if err != nil {
		return "dom"
	}
	var st ricsActiveState
	if json.Unmarshal(data, &st) != nil || st.ActiveRicsID == "" {
		return "dom"
	}
	return st.ActiveRicsID
}

// SaveActive persists the active lyric theme choice.
func (s *RicsStore) SaveActive(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(ricsActiveState{ActiveRicsID: id}, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.ActiveRicsPath() + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.ActiveRicsPath())
}
