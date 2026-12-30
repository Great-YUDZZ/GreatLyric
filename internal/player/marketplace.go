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
// local install state. The four Better Lyrics themes shipped with the app are
// always present as a builtin fallback; remote entries overlay them and
// remote takedowns remove them. Results are logged so a stale CDN cache is
// visible in the app log.
func (s *Service) FetchMarketplace() ([]theme.CatalogTheme, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	idx, err := theme.FetchIndex(ctx, s.marketHTTP(), s.marketIndexURL())
	if err != nil {
		log.Printf("marketplace: index fetch failed (%v), showing builtin catalog", err)
		builtin := theme.BuildCatalog(theme.BuiltinMarketIndex(), s.marketHistory.List())
		log.Printf("marketplace: builtin catalog has %d themes", len(builtin))
		return builtin, nil
	}
	merged := theme.MergeCatalogIndexes(theme.BuiltinMarketIndex(), idx)
	catalog := theme.BuildCatalog(merged, s.marketHistory.List())
	log.Printf("marketplace: index OK, %d themes in catalog", len(catalog))
	return catalog, nil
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

func (s *Service) marketEntry(id string) (*theme.IndexEntry, string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	idx, err := theme.FetchIndex(ctx, s.marketHTTP(), s.marketIndexURL())
	if err != nil {
		return nil, "", err
	}
	removed := map[string]bool{}
	for _, t := range idx.Takedowns {
		removed[t.ID] = true
	}
	var entry *theme.IndexEntry
	for i := range idx.Themes {
		if idx.Themes[i].ID == id {
			entry = &idx.Themes[i]
			break
		}
	}
	if entry == nil {
		return nil, "", fmt.Errorf("tema tidak ada di marketplace")
	}
	if removed[id] {
		return nil, "", fmt.Errorf("tema ini telah ditarik dari marketplace")
	}
	data, err := theme.DownloadTheme(ctx, s.marketHTTP(), entry.DownloadURL)
	if err != nil {
		return nil, "", err
	}
	return entry, string(data), nil
}

func (s *Service) recordInstall(entry *theme.IndexEntry) {
	rec := theme.InstallRecord{
		ID: entry.ID, Kind: entry.NormalizedKind(), Version: entry.Version,
		DownloadURL: entry.DownloadURL, InstalledAt: time.Now().Format(time.RFC3339),
	}
	if err := s.marketHistory.Put(rec); err != nil {
		log.Printf("marketplace: history save failed: %v", err)
	}
}

// InstallMarketTheme downloads an app (.gltheme) theme from the index,
// validates it against the entry (ID must match), saves it, and records the
// install so updates are detectable later. The download URL is taken from the
// freshly fetched index, never from the caller.
func (s *Service) InstallMarketTheme(id string) (theme.Document, error) {
	entry, raw, err := s.marketEntry(id)
	if err != nil {
		return theme.Document{}, err
	}
	if entry.NormalizedKind() == theme.ThemeKindLyric {
		return theme.Document{}, fmt.Errorf("tema %q adalah tema lirik, gunakan InstallMarketRicsTheme", id)
	}
	doc, err := theme.ParseDocument([]byte(raw))
	if err != nil {
		return theme.Document{}, err
	}
	if doc.ID != id {
		return theme.Document{}, fmt.Errorf("file tema tidak cocok dengan index (id %q != %q)", doc.ID, id)
	}
	if err := s.themes.Save(doc); err != nil {
		return theme.Document{}, err
	}
	s.recordInstall(entry)
	s.emitThemesChanged()
	s.emit("marketplace:changed", s.marketHistory.List())
	log.Printf("marketplace: installed %q v%s", id, entry.Version)
	return doc, nil
}

// InstallMarketRicsTheme downloads a lyric (.rics) theme from the index and
// saves it into the lyric-theme store. The index metadata wins for display
// fields so marketplace entries stay authoritative.
func (s *Service) InstallMarketRicsTheme(id string) (theme.RicsDocument, error) {
	entry, raw, err := s.marketEntry(id)
	if err != nil {
		return theme.RicsDocument{}, err
	}
	if entry.NormalizedKind() != theme.ThemeKindLyric {
		return theme.RicsDocument{}, fmt.Errorf("tema %q bukan tema lirik", id)
	}
	doc, err := theme.ParseRicsDocument(id, entry.Name, entry.Author, entry.Version, entry.License, raw)
	if err != nil {
		return theme.RicsDocument{}, err
	}
	if err := s.ricsStore.Save(doc); err != nil {
		return theme.RicsDocument{}, err
	}
	s.recordInstall(entry)
	s.emit("rics:list", s.ricsStore.List())
	s.emit("marketplace:changed", s.marketHistory.List())
	log.Printf("marketplace: installed lyric theme %q v%s", id, entry.Version)
	return doc, nil
}

// UpdateMarketTheme reinstalls an app theme when the index version differs.
func (s *Service) UpdateMarketTheme(id string) (theme.Document, error) {
	return s.InstallMarketTheme(id)
}

// UpdateMarketRicsTheme reinstalls a lyric theme when the index version differs.
func (s *Service) UpdateMarketRicsTheme(id string) (theme.RicsDocument, error) {
	return s.InstallMarketRicsTheme(id)
}

// UninstallMarketTheme removes an installed marketplace theme and its record.
// Lyric themes are routed to the lyric store; app themes to the .gltheme store.
func (s *Service) UninstallMarketTheme(id string) error {
	if rec, ok := s.marketHistory.Get(id); ok && rec.Kind == theme.ThemeKindLyric {
		return s.UninstallMarketRicsTheme(id)
	}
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

// UninstallMarketRicsTheme removes an installed lyric theme. If it was active,
// playback falls back to the built-in DOM stage.
func (s *Service) UninstallMarketRicsTheme(id string) error {
	if err := s.ricsStore.Delete(id); err != nil {
		return err
	}
	_ = s.marketHistory.Remove(id)
	if s.activeRicsID == id {
		s.activeRicsID = "dom"
		_ = s.ricsStore.SaveActive("dom")
		s.emit("rics:active", "dom")
	}
	s.emit("rics:list", s.ricsStore.List())
	s.emit("marketplace:changed", s.marketHistory.List())
	return nil
}

// BuiltinRicsInstalled reports whether a builtin lyric theme should be shown
// as installed in the marketplace. The frontend uses it to label the shipped
// Better Lyrics themes without a network install.
func (s *Service) BuiltinRicsInstalled(id string) bool {
	_, ok := theme.BuiltinRicsByID(id)
	return ok
}

// MarketInstalled lists locally installed marketplace themes.
func (s *Service) MarketInstalled() []theme.InstallRecord {
	return s.marketHistory.List()
}
