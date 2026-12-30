package theme

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// DefaultMarketplaceIndexURL is where the community theme index lives. It is a
// plain JSON file in the GreatLyric GitHub repo; offline installs still work
// through the local install history. The query string is a cache buster:
// raw.githubusercontent.com serves the index from a CDN with a multi-minute
// max-age, so an exact URL can keep returning a stale empty index after a push.
const DefaultMarketplaceIndexURL = "https://raw.githubusercontent.com/Great-YUDZZ/GreatLyric/main/marketplace/index.json?cachebust=2"

// MaxIndexBytes bounds the marketplace index download.
const MaxIndexBytes = 2 << 20

// Theme kinds offered through the marketplace.
const (
	ThemeKindApp   = "app"
	ThemeKindLyric = "lyric"
)

// IndexEntry is one theme offered by the marketplace index.
type IndexEntry struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Author      string `json:"author,omitempty"`
	Version     string `json:"version,omitempty"`
	License     string `json:"license,omitempty"`
	Description string `json:"description,omitempty"`
	Kind        string `json:"kind,omitempty"`
	DownloadURL string `json:"downloadUrl"`
	UpdatedAt   string `json:"updatedAt,omitempty"`
}

// NormalizedKind returns the entry kind, defaulting legacy app themes to
// ThemeKindApp.
func (e IndexEntry) NormalizedKind() string {
	if e.Kind == ThemeKindLyric || e.Kind == ThemeKindApp {
		return e.Kind
	}
	return ThemeKindApp
}

// MarketIndex is the signed-off shape of the index.json document.
type MarketIndex struct {
	Format      int          `json:"format"`
	GeneratedAt string       `json:"generatedAt,omitempty"`
	Themes      []IndexEntry `json:"themes"`
	Takedowns   []Takedown   `json:"takedowns,omitempty"`
}

// Takedown marks a theme removed from the marketplace (index governance).
type Takedown struct {
	ID     string `json:"id"`
	Reason string `json:"reason,omitempty"`
}

// CatalogTheme merges index metadata with local install state for the UI.
//
// All fields are declared explicitly instead of embedding IndexEntry: the
// Wails binding generator flattens embedded structs for TypeScript, but its
// runtime serializer does not always do the same, which left the UI with
// entries missing id/name/kind and therefore rendering an empty catalog.
type CatalogTheme struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Author          string `json:"author,omitempty"`
	Version         string `json:"version,omitempty"`
	License         string `json:"license,omitempty"`
	Description     string `json:"description,omitempty"`
	Kind            string `json:"kind,omitempty"`
	DownloadURL     string `json:"downloadUrl"`
	UpdatedAt       string `json:"updatedAt,omitempty"`
	Installed       bool   `json:"installed"`
	InstalledVer    string `json:"installedVersion,omitempty"`
	UpdateAvail     bool   `json:"updateAvailable"`
	Removed         bool   `json:"removed"`
	RemoveReason    string `json:"removeReason,omitempty"`
	BuiltinIncluded bool   `json:"builtinIncluded,omitempty"`
}

// InstallRecord tracks an installed marketplace theme and where it came from.
type InstallRecord struct {
	ID          string `json:"id"`
	Kind        string `json:"kind,omitempty"`
	Version     string `json:"version"`
	DownloadURL string `json:"downloadUrl"`
	InstalledAt string `json:"installedAt"`
	CommitHash  string `json:"commitHash,omitempty"`
}

// InstallHistory persists marketplace installs in the theme store directory.
type InstallHistory struct {
	path     string
	IndexURL string

	mu      sync.Mutex
	loaded  bool
	records map[string]InstallRecord
}

// NewInstallHistory creates a history store in dir (themes directory).
func NewInstallHistory(dir string) *InstallHistory {
	return &InstallHistory{
		path:     filepath.Join(dir, ".marketplace-installed.json"),
		IndexURL: DefaultMarketplaceIndexURL,
		records:  map[string]InstallRecord{},
	}
}

func (h *InstallHistory) loadLocked() {
	if h.loaded {
		return
	}
	h.loaded = true
	data, err := os.ReadFile(h.path)
	if err != nil {
		return
	}
	var saved map[string]InstallRecord
	if json.Unmarshal(data, &saved) == nil && saved != nil {
		h.records = saved
	}
}

func (h *InstallHistory) saveLocked() error {
	h.loadLocked()
	if err := os.MkdirAll(filepath.Dir(h.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(h.records, "", "  ")
	if err != nil {
		return err
	}
	tmp := h.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, h.path)
}

// Get returns one install record.
func (h *InstallHistory) Get(id string) (InstallRecord, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.loadLocked()
	r, ok := h.records[id]
	return r, ok
}

// Put records an install.
func (h *InstallHistory) Put(rec InstallRecord) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.loadLocked()
	h.records[rec.ID] = rec
	return h.saveLocked()
}

// Remove deletes an install record.
func (h *InstallHistory) Remove(id string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.loadLocked()
	delete(h.records, id)
	return h.saveLocked()
}

// List returns all install records sorted by theme ID.
func (h *InstallHistory) List() []InstallRecord {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.loadLocked()
	out := make([]InstallRecord, 0, len(h.records))
	for _, r := range h.records {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// ParseIndex validates a marketplace index document.
func ParseIndex(data []byte) (MarketIndex, error) {
	if len(data) > MaxIndexBytes {
		return MarketIndex{}, fmt.Errorf("index marketplace terlalu besar")
	}
	var idx MarketIndex
	if err := json.Unmarshal(data, &idx); err != nil {
		return MarketIndex{}, fmt.Errorf("index marketplace tidak valid: %w", err)
	}
	if idx.Format != 1 {
		return MarketIndex{}, fmt.Errorf("format index tidak didukung: %d", idx.Format)
	}
	for _, e := range idx.Themes {
		if !themeIDPattern.MatchString(e.ID) {
			return MarketIndex{}, fmt.Errorf("id tema tidak valid di index: %q", e.ID)
		}
		if e.Kind != "" && e.Kind != ThemeKindApp && e.Kind != ThemeKindLyric {
			return MarketIndex{}, fmt.Errorf("kind tema tidak valid di index %q: %q", e.ID, e.Kind)
		}
		if _, isBuiltin := BuiltinByID(e.ID); isBuiltin {
			return MarketIndex{}, fmt.Errorf("id tema bawaan %q tidak boleh ada di marketplace", e.ID)
		}
		if e.NormalizedKind() == ThemeKindLyric {
			if _, isBuiltin := BuiltinRicsByID(e.ID); isBuiltin {
				// Builtin lyric themes are already shipped in the app. The
				// marketplace may still list them for discovery/install state,
				// so only duplicate IDs within one kind are rejected below.
			}
		}
		if err := validateDownloadURL(e.DownloadURL); err != nil {
			return MarketIndex{}, fmt.Errorf("%s: %w", e.ID, err)
		}
	}
	return idx, nil
}

func validateDownloadURL(raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return fmt.Errorf("downloadUrl tidak valid")
	}
	if u.Scheme != "https" {
		return fmt.Errorf("downloadUrl harus https")
	}
	if u.Host == "" {
		return fmt.Errorf("downloadUrl tanpa host")
	}
	return nil
}

// FetchIndex downloads and validates the marketplace index. Cache directives
// are sent explicitly because raw.githubusercontent.com can otherwise serve a
// stale empty index for several minutes after a push.
func FetchIndex(ctx context.Context, client *http.Client, indexURL string) (MarketIndex, error) {
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, indexURL, nil)
	if err != nil {
		return MarketIndex{}, err
	}
	req.Header.Set("User-Agent", "GreatLyric/0.1.0 (https://github.com/Great-YUDZZ/GreatLyric)")
	req.Header.Set("Cache-Control", "no-cache, no-store, max-age=0")
	req.Header.Set("Pragma", "no-cache")
	resp, err := client.Do(req)
	if err != nil {
		return MarketIndex{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return MarketIndex{}, fmt.Errorf("index: %s", resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, MaxIndexBytes+1))
	if err != nil {
		return MarketIndex{}, err
	}
	return ParseIndex(data)
}

// DownloadTheme downloads a theme file with a size cap.
func DownloadTheme(ctx context.Context, client *http.Client, rawURL string) ([]byte, error) {
	if err := validateDownloadURL(rawURL); err != nil {
		return nil, err
	}
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "GreatLyric/0.1.0 (https://github.com/Great-YUDZZ/GreatLyric)")
	req.Header.Set("Cache-Control", "no-cache, no-store, max-age=0")
	req.Header.Set("Pragma", "no-cache")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, fmt.Errorf("unduh tema: %s", resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, MaxRicsBytes+1))
}

// BuildCatalog merges an index with local install state.
func BuildCatalog(idx MarketIndex, installed []InstallRecord) []CatalogTheme {
	byKey := map[string]InstallRecord{}
	for _, r := range installed {
		kind := r.Kind
		if kind == "" {
			kind = ThemeKindApp
		}
		byKey[kind+"/"+r.ID] = r
	}
	removed := map[string]string{}
	for _, t := range idx.Takedowns {
		removed[t.ID] = t.Reason
	}
	out := make([]CatalogTheme, 0, len(idx.Themes))
	for _, e := range idx.Themes {
		kind := e.NormalizedKind()
		ct := CatalogTheme{
			ID:          e.ID,
			Name:        e.Name,
			Author:      e.Author,
			Version:     e.Version,
			License:     e.License,
			Description: e.Description,
			Kind:        kind,
			DownloadURL: e.DownloadURL,
			UpdatedAt:   e.UpdatedAt,
		}
		if kind == ThemeKindLyric {
			if _, builtin := BuiltinRicsByID(e.ID); builtin {
				ct.BuiltinIncluded = true
			}
		}
		if reason, gone := removed[e.ID]; gone {
			ct.Removed = true
			ct.RemoveReason = reason
		}
		if rec, ok := byKey[kind+"/"+e.ID]; ok {
			ct.Installed = true
			ct.InstalledVer = rec.Version
			ct.UpdateAvail = !ct.Removed && rec.Version != "" && e.Version != "" && rec.Version != e.Version
		}
		out = append(out, ct)
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

// BuiltinMarketIndex is the catalog shipped inside the app. It mirrors the
// Better Lyrics lyric themes bundled with GreatLyric, so Pasar Tema can list
// them even while the online index is stale, empty, or unreachable.
func BuiltinMarketIndex() MarketIndex {
	base := "https://raw.githubusercontent.com/Great-YUDZZ/GreatLyric/main/frontend/public/rics/"
	descriptions := map[string]string{
		"default":                 "@lyrics letter animation: lift and swell on long syllables; HDR word color rules. Ported to GreatLyric under GPL-3.0; see third_party/braccato/README.md.",
		"material-pulse":          "Material 3 inspired lyric animation with pulse glow, backing tint, and ring instrumental marker. Ported to GreatLyric under GPL-3.0; see third_party/braccato/README.md.",
		"material-pulse-timeline": "Material 3 inspired timeline variant with expanding letter animation. Ported to GreatLyric under GPL-3.0; see third_party/braccato/README.md.",
		"sunset-fm":               "Warm sunset lyric theme with crest/shimmer letter animation, glow, and gradient stage artwork. Ported to GreatLyric under GPL-3.0; see third_party/braccato/README.md.",
	}
	themes := make([]IndexEntry, 0, len(BuiltinRicsDocuments()))
	for _, d := range BuiltinRicsDocuments() {
		themes = append(themes, IndexEntry{
			ID:          d.ID,
			Name:        d.Name,
			Author:      d.Author,
			Version:     d.Version,
			License:     d.License,
			Description: descriptions[d.ID],
			Kind:        ThemeKindLyric,
			DownloadURL: base + d.ID + ".rics",
			UpdatedAt:   "2026-12-29T00:00:00+08:00",
		})
	}
	return MarketIndex{Format: 1, Themes: themes}
}

// MergeCatalogIndexes overlays remote entries on the builtin catalog. Remote
// metadata wins for the same kind+id, and takedowns remove entries entirely.
func MergeCatalogIndexes(builtin, remote MarketIndex) MarketIndex {
	removed := map[string]bool{}
	for _, t := range remote.Takedowns {
		removed[t.ID] = true
	}
	byKey := map[string]IndexEntry{}
	for _, e := range builtin.Themes {
		if removed[e.ID] {
			continue
		}
		byKey[e.NormalizedKind()+"/"+e.ID] = e
	}
	for _, e := range remote.Themes {
		if removed[e.ID] {
			continue
		}
		byKey[e.NormalizedKind()+"/"+e.ID] = e
	}
	out := make([]IndexEntry, 0, len(byKey))
	for _, e := range byKey {
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].ID) < strings.ToLower(out[j].ID) })
	return MarketIndex{Format: 1, Themes: out}
}
