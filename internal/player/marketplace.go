package player

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/Great-YUDZZ/GreatLyric/internal/theme"
)

// MarketDeps groups marketplace settings for the service. Kept small: the
// index URL and HTTP client are enough; tests inject a local server.
type MarketDeps struct {
	IndexURL string
	HTTP     *http.Client
}

func (s *Service) marketHTTP() *http.Client {
	if s.marketHTTPClient != nil {
		return s.marketHTTPClient
	}
	return &http.Client{Timeout: 20 * time.Second}
}

func (s *Service) marketIndexURL() string {
	if s.marketURL != "" {
		return s.marketURL
	}
	return theme.DefaultMarketplaceIndexURL
}

// FetchMarketplace downloads the index and returns the catalog merged with
// local install state.
func (s *Service) FetchMarketplace() ([]theme.CatalogTheme, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	idx, err := theme.FetchIndex(ctx, s.marketHTTP(), s.marketIndexURL())
	if err != nil {
		return nil, err
	}
	return theme.BuildCatalog(idx, s.marketHistory.List()), nil
}

// SearchMarketplace filters the catalog by name, author, or ID.
func (s *Service) SearchMarketplace(query string) ([]theme.CatalogTheme, error) {
	catalog, err := s.FetchMarketplace()
	if err != nil {
		return nil, err
	}
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return catalog, nil
	}
	out := []theme.CatalogTheme{}
	for _, c := range catalog {
		if strings.Contains(strings.ToLower(c.Name+" "+c.Author+" "+c.ID), q) {
			out = append(out, c)
		}
	}
	return out, nil
}

// InstallMarketTheme downloads a theme from the index, validates it against
// the entry (ID must match), saves it, and records the install so updates are
// detectable later. The download URL is taken from the freshly fetched index,
// never from the caller, so a tampered client cannot point installs at
// arbitrary hosts.
func (s *Service) InstallMarketTheme(id string) (theme.Document, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	idx, err := theme.FetchIndex(ctx, s.marketHTTP(), s.marketIndexURL())
	if err != nil {
		return theme.Document{}, err
	}
	var entry *theme.IndexEntry
	removed := map[string]bool{}
	for _, t := range idx.Takedowns {
		removed[t.ID] = true
	}
	for i := range idx.Themes {
		if idx.Themes[i].ID == id {
			entry = &idx.Themes[i]
			break
		}
	}
	if entry == nil {
		return theme.Document{}, fmt.Errorf("tema tidak ada di marketplace")
	}
	if removed[id] {
		return theme.Document{}, fmt.Errorf("tema ini telah ditarik dari marketplace")
	}

	data, err := theme.DownloadTheme(ctx, s.marketHTTP(), entry.DownloadURL)
	if err != nil {
		return theme.Document{}, err
	}
	doc, err := theme.ParseDocument(data)
	if err != nil {
		return theme.Document{}, err
	}
	if doc.ID != id {
		return theme.Document{}, fmt.Errorf("file tema tidak cocok dengan index (id %q != %q)", doc.ID, id)
	}
	if err := s.themes.Save(doc); err != nil {
		return theme.Document{}, err
	}
	rec := theme.InstallRecord{
		ID: id, Version: entry.Version, DownloadURL: entry.DownloadURL,
		InstalledAt: time.Now().Format(time.RFC3339),
	}
	if err := s.marketHistory.Put(rec); err != nil {
		log.Printf("marketplace: history save failed: %v", err)
	}
	s.emitThemesChanged()
	s.emit("marketplace:changed", s.marketHistory.List())
	log.Printf("marketplace: installed %q v%s", id, entry.Version)
	return doc, nil
}

// UpdateMarketTheme reinstalls a theme when the index version differs.
func (s *Service) UpdateMarketTheme(id string) (theme.Document, error) {
	return s.InstallMarketTheme(id)
}

// UninstallMarketTheme removes an installed marketplace theme and its record.
// If it was active, the service falls back to the dynamic theme.
func (s *Service) UninstallMarketTheme(id string) error {
	if err := s.themes.Delete(id); err != nil {
		return err
	}
	_ = s.marketHistory.Remove(id)
	if s.activeThemeID == id {
		s.activeThemeID = "dynamic"
		_ = s.themes.SaveState(s.activeThemeID, s.language)
		s.emitActiveTheme()
	}
	s.emitThemesChanged()
	s.emit("marketplace:changed", s.marketHistory.List())
	return nil
}

// MarketInstalled lists locally installed marketplace themes.
func (s *Service) MarketInstalled() []theme.InstallRecord {
	return s.marketHistory.List()
}
