package player

import (
	"log"
	"strings"

	"github.com/Great-YUDZZ/GreatLyric/internal/theme"
)

// ListRicsThemes returns summaries of builtin and user lyric themes (.rics).
func (s *Service) ListRicsThemes() []theme.RicsSummary {
	return s.ricsStore.List()
}

// GetRicsTheme returns one lyric theme by ID. Builtin entries return
// metadata with an empty Source; the frontend bundle carries their text.
func (s *Service) GetRicsTheme(id string) (theme.RicsDocument, error) {
	return s.ricsStore.Get(id)
}

// SaveRicsTheme persists a user lyric theme.
func (s *Service) SaveRicsTheme(doc theme.RicsDocument) error {
	if err := s.ricsStore.Save(doc); err != nil {
		return err
	}
	s.emit("rics:list", s.ricsStore.List())
	return nil
}

// ImportRicsTheme parses and saves a .rics document from raw text. Metadata
// is inferred from the file name the user picked.
func (s *Service) ImportRicsTheme(id, name, author, version, license, source string) (theme.RicsDocument, error) {
	doc, err := theme.ParseRicsDocument(id, name, author, version, license, source)
	if err != nil {
		return theme.RicsDocument{}, err
	}
	if err := s.ricsStore.Save(doc); err != nil {
		return theme.RicsDocument{}, err
	}
	s.emit("rics:list", s.ricsStore.List())
	return doc, nil
}

// DeleteRicsTheme removes a user lyric theme. Deleting the active theme falls
// back to the built-in DOM stage ("dom").
func (s *Service) DeleteRicsTheme(id string) error {
	if err := s.ricsStore.Delete(id); err != nil {
		return err
	}
	s.emit("rics:list", s.ricsStore.List())
	if s.activeRicsID == id {
		s.activeRicsID = "dom"
		_ = s.ricsStore.SaveActive("dom")
		s.emit("rics:active", s.activeRicsID)
	}
	return nil
}

// ActivateRicsTheme selects the active lyric theme: "dom" for the built-in
// DOM stage, or a .rics theme ID. The choice is persisted.
func (s *Service) ActivateRicsTheme(id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		id = "dom"
	}
	if id != "dom" {
		if _, err := s.ricsStore.Get(id); err != nil {
			return err
		}
	}
	s.activeRicsID = id
	if err := s.ricsStore.SaveActive(id); err != nil {
		return err
	}
	s.emit("rics:active", id)
	log.Printf("rics: active = %q", id)
	return nil
}

// ActiveRicsTheme returns the persisted active lyric theme ID.
func (s *Service) ActiveRicsTheme() string {
	if s.activeRicsID == "" {
		return "dom"
	}
	return s.activeRicsID
}
