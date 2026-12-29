package theme

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
)

// FormatVersion is the current .gltheme document version.
const FormatVersion = 1

// MaxThemeBytes bounds imported theme files.
const MaxThemeBytes = 256 << 10

var (
	themeIDPattern  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{1,63}$`)
	unsafeCSSChars  = regexp.MustCompile(`(?i)(url\s*\(|expression\s*\(|javascript:|@import|</style|behavior\s*:|-moz-binding)`)
	cssValuePattern = regexp.MustCompile(`^[A-Za-z0-9\s#%(),.+\-_/]+$`)
)

// cssVarAllowed is the allowlist of CSS variables a theme may override. Any
// other key is rejected rather than silently applied, so a theme can never
// smuggle arbitrary page CSS through the editor or marketplace.
var cssVarAllowed = map[string]bool{
	"--h": true, "--s": true,
	"--text": true, "--text-muted": true, "--text-dim": true,
	"--glass": true, "--glass-strong": true, "--glass-soft": true,
	"--border": true, "--border-strong": true,
	"--shadow": true, "--tint": true, "--glow": true,
	"--accent": true, "--on-accent": true, "--singer-2": true,
	"--radius-card": true, "--radius-panel": true,
}

// Document is a .gltheme file: metadata plus a set of CSS variable overrides.
type Document struct {
	Format    int               `json:"format"`
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Author    string            `json:"author,omitempty"`
	Version   string            `json:"version,omitempty"`
	License   string            `json:"license,omitempty"`
	Vars      map[string]string `json:"vars"`
	Builtin   bool              `json:"builtin,omitempty"`
	ReadOnly  bool              `json:"readOnly,omitempty"`
	UpdatedAt string            `json:"updatedAt,omitempty"`
}

// Summary is the lightweight listing shape sent to the UI.
type Summary struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Author    string `json:"author,omitempty"`
	Version   string `json:"version,omitempty"`
	License   string `json:"license,omitempty"`
	Builtin   bool   `json:"builtin,omitempty"`
	ReadOnly  bool   `json:"readOnly,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
}

func (d Document) Summary() Summary {
	return Summary{
		ID: d.ID, Name: d.Name, Author: d.Author, Version: d.Version,
		License: d.License, Builtin: d.Builtin, ReadOnly: d.ReadOnly, UpdatedAt: d.UpdatedAt,
	}
}

// Validate checks a theme document: format, identity and every CSS variable.
func (d Document) Validate() error {
	if d.Format != FormatVersion {
		return fmt.Errorf("format tema tidak didukung: %d (harap %d)", d.Format, FormatVersion)
	}
	if !themeIDPattern.MatchString(d.ID) {
		return fmt.Errorf("id tema tidak valid: %q", d.ID)
	}
	if strings.TrimSpace(d.Name) == "" {
		return fmt.Errorf("nama tema kosong")
	}
	for key, value := range d.Vars {
		if !cssVarAllowed[key] {
			return fmt.Errorf("variabel CSS tidak diizinkan: %s", key)
		}
		if err := validateCSSValue(value); err != nil {
			return fmt.Errorf("nilai %s tidak valid: %w", key, err)
		}
	}
	return nil
}

func validateCSSValue(value string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return fmt.Errorf("kosong")
	}
	if strings.ContainsAny(value, ";{}<>\"'`\\") {
		return fmt.Errorf("mengandung karakter terlarang")
	}
	if unsafeCSSChars.MatchString(value) {
		return fmt.Errorf("mengandung pola berbahaya")
	}
	if !cssValuePattern.MatchString(value) {
		return fmt.Errorf("mengandung karakter di luar daftar yang diizinkan")
	}
	return nil
}

// ParseDocument parses and validates .gltheme JSON bytes.
func ParseDocument(data []byte) (Document, error) {
	if len(data) > MaxThemeBytes {
		return Document{}, fmt.Errorf("file tema terlalu besar")
	}
	var doc Document
	if err := json.Unmarshal(data, &doc); err != nil {
		return Document{}, fmt.Errorf("JSON tema tidak valid: %w", err)
	}
	if doc.Vars == nil {
		doc.Vars = map[string]string{}
	}
	for k := range doc.Vars {
		doc.Vars[k] = strings.TrimSpace(doc.Vars[k])
	}
	if err := doc.Validate(); err != nil {
		return Document{}, err
	}
	return doc, nil
}

// Marshal renders the document as .gltheme JSON.
func (d Document) Marshal() ([]byte, error) {
	if err := d.Validate(); err != nil {
		return nil, err
	}
	out := d
	if out.Vars == nil {
		out.Vars = map[string]string{}
	}
	return json.MarshalIndent(out, "", "  ")
}

// LoadFileDocument reads and validates a .gltheme file from disk.
func LoadFileDocument(path string) (Document, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Document{}, err
	}
	return ParseDocument(data)
}

// AllowedVars returns the sorted allowlist for the editor UI.
func AllowedVars() []string {
	out := make([]string, 0, len(cssVarAllowed))
	for k := range cssVarAllowed {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// BuiltinDocuments are the themes shipped with the app. "dinamis" is the
// identity theme: it overrides nothing, so the wallpaper/cover palette keeps
// driving --h/--s/--text as before.
func BuiltinDocuments() []Document {
	return []Document{
		{
			Format: FormatVersion, ID: "dynamic", Name: "Dinamis (wallpaper dan cover)",
			Author: "GreatLyric", Version: "1.0.0", License: "GPL-3.0-only",
			Vars: map[string]string{}, Builtin: true, ReadOnly: true,
		},
		{
			Format: FormatVersion, ID: "midnight", Name: "Midnight Plum",
			Author: "GreatLyric", Version: "1.0.0", License: "GPL-3.0-only",
			Vars: map[string]string{
				"--h": "265", "--s": "45%",
				"--glass": "hsl(265 32% 18% / 0.62)", "--glass-strong": "hsl(265 32% 13% / 0.78)",
				"--glass-soft": "hsl(265 32% 24% / 0.36)", "--tint": "hsl(265 45% 6% / 0.75)",
				"--glow": "hsl(280 60% 24% / 0.45)", "--accent": "#ffffff", "--on-accent": "#150e28",
				"--radius-card": "24px", "--radius-panel": "28px",
			},
			Builtin: true, ReadOnly: true,
		},
		{
			Format: FormatVersion, ID: "porcelain", Name: "Porcelain Light",
			Author: "GreatLyric", Version: "1.0.0", License: "GPL-3.0-only",
			Vars: map[string]string{
				"--h": "220", "--s": "35%",
				"--text": "#171321", "--text-muted": "rgba(23, 19, 33, 0.62)", "--text-dim": "rgba(23, 19, 33, 0.42)",
				"--glass": "hsl(220 45% 99% / 0.58)", "--glass-strong": "hsl(220 45% 100% / 0.74)",
				"--glass-soft": "hsl(220 45% 96% / 0.42)", "--tint": "hsl(220 55% 94% / 0.82)",
				"--glow": "hsl(220 60% 86% / 0.35)", "--accent": "#171321", "--on-accent": "#ffffff",
			},
			Builtin: true, ReadOnly: true,
		},
	}
}

// BuiltinByID returns a shipped theme by ID.
func BuiltinByID(id string) (Document, bool) {
	for _, d := range BuiltinDocuments() {
		if d.ID == id {
			return d, true
		}
	}
	return Document{}, false
}
