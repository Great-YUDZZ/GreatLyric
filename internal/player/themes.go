package player

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Great-YUDZZ/GreatLyric/internal/theme"
)

// ThemeState is the active custom theme sent to the UI. Active is false for
// the dynamic builtin, which lets the wallpaper/cover palette drive colors.
type ThemeState struct {
	ID     string            `json:"id"`
	Active bool              `json:"active"`
	Vars   map[string]string `json:"vars"`
}

// ListThemes returns summaries of builtin and user themes.
func (s *Service) ListThemes() []theme.Summary {
	return s.themes.List()
}

// GetTheme returns one theme document by ID.
func (s *Service) GetTheme(id string) (theme.Document, error) {
	return s.themes.Get(id)
}

// SaveTheme validates and persists a user theme, then re-applies it if it is
// the active one.
func (s *Service) SaveTheme(doc theme.Document) error {
	doc.UpdatedAt = time.Now().Format(time.RFC3339)
	if err := s.themes.Save(doc); err != nil {
		return err
	}
	s.emitThemesChanged()
	if s.activeThemeID == doc.ID {
		s.emitActiveTheme()
	}
	return nil
}

// DeleteTheme removes a user theme. Deleting the active theme falls back to
// the dynamic builtin.
func (s *Service) DeleteTheme(id string) error {
	if err := s.themes.Delete(id); err != nil {
		return err
	}
	s.emitThemesChanged()
	if s.activeThemeID == id {
		s.activeThemeID = "dynamic"
		_ = s.themes.SaveState(s.activeThemeID, s.language)
		s.emitActiveTheme()
	}
	return nil
}

// ImportTheme parses and saves a .gltheme document from raw JSON.
func (s *Service) ImportTheme(content string) (theme.Document, error) {
	doc, err := s.themes.Import([]byte(content))
	if err != nil {
		return theme.Document{}, err
	}
	s.emitThemesChanged()
	if s.activeThemeID == doc.ID {
		s.emitActiveTheme()
	}
	return doc, nil
}

// ExportTheme returns the .gltheme JSON for a theme.
func (s *Service) ExportTheme(id string) (string, error) {
	data, err := s.themes.Export(id)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// ExportThemeToFile writes a theme to a user-chosen destination path.
func (s *Service) ExportThemeToFile(id, dest string) error {
	dest = filepath.Clean(dest)
	if dest == "." || filepath.IsAbs(dest) == false {
		return fmt.Errorf("path tujuan tidak valid")
	}
	data, err := s.themes.Export(id)
	if err != nil {
		return err
	}
	return os.WriteFile(dest, data, 0o644)
}

// ActivateTheme selects the active custom theme (or "dynamic" for none) and
// persists the choice.
func (s *Service) ActivateTheme(id string) error {
	if _, err := s.themes.Get(id); err != nil {
		return err
	}
	s.activeThemeID = id
	if err := s.themes.SaveState(id, s.language); err != nil {
		return err
	}
	s.emitActiveTheme()
	log.Printf("theme: active = %q", id)
	return nil
}

// ActiveTheme returns the current custom theme state.
func (s *Service) ActiveTheme() ThemeState {
	return s.activeThemeState()
}

func (s *Service) activeThemeState() ThemeState {
	if s.activeThemeID == "" || s.activeThemeID == "dynamic" {
		return ThemeState{ID: "dynamic", Active: false, Vars: map[string]string{}}
	}
	doc, err := s.themes.Get(s.activeThemeID)
	if err != nil {
		return ThemeState{ID: "dynamic", Active: false, Vars: map[string]string{}}
	}
	return ThemeState{ID: doc.ID, Active: true, Vars: doc.Vars}
}

func (s *Service) emitActiveTheme() {
	s.emit("theme:active", s.activeThemeState())
}

func (s *Service) emitThemesChanged() {
	s.emit("theme:list", s.themes.List())
}

// ThemeAllowedVars returns the CSS variables a theme may override.
func (s *Service) ThemeAllowedVars() []string {
	return theme.AllowedVars()
}

// --- Language (shared persistence with the active theme state) ---

// GetLanguage returns the persisted UI language ("id" or "en").
func (s *Service) GetLanguage() string {
	if s.language == "" {
		return "id"
	}
	return s.language
}

// SetLanguage persists the UI language choice.
func (s *Service) SetLanguage(lang string) error {
	lang = strings.ToLower(strings.TrimSpace(lang))
	if lang != "id" && lang != "en" {
		return fmt.Errorf("bahasa tidak didukung: %q", lang)
	}
	s.language = lang
	return s.themes.SaveState(s.activeThemeID, lang)
}
