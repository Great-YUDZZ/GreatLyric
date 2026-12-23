// Package player is the backend hub: it owns the current player state, fetches
// lyrics and theme colours, persists offsets, and exposes commands to the UI.
package player

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/Great-YUDZZ/GreatLyric/internal/google"
	"github.com/Great-YUDZZ/GreatLyric/internal/lyrics"
	"github.com/Great-YUDZZ/GreatLyric/internal/store"
	"github.com/Great-YUDZZ/GreatLyric/internal/theme"
	"github.com/Great-YUDZZ/GreatLyric/internal/ytm"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// Snapshot is what the UI asks for on mount.
type Snapshot struct {
	Player    ytm.State        `json:"player"`
	Lyrics    lyrics.Result    `json:"lyrics"`
	Theme     theme.Palette    `json:"theme"`
	OffsetMS  int64            `json:"offsetMs"`
	Playlists []store.Playlist `json:"playlists"`
}

// Service is bound to the frontend and also receives YouTube Music callbacks.
type Service struct {
	ui       *application.WebviewWindow
	ytm      *ytm.Controller
	cache    *lyrics.Cache
	local    *lyrics.LocalProvider
	lrclib   *lyrics.Client
	captions *lyrics.CaptionsProvider
	settings *store.SettingsStore
	offsets  *store.Offsets
	store    *store.Playlists
	theme    *theme.Engine
	google   *google.Manager

	mu           sync.Mutex
	fetcher      *lyrics.Fetcher
	last         ytm.State
	lastLog      time.Time
	lyricKey     string
	lyricRes     lyrics.Result
	view         string
	wallpaper    theme.Palette
	hasWallpaper bool
	cover        theme.Palette
	hasCover     bool
	palette      theme.Palette

	playlistContents map[string]ytm.PlaylistContents
}

// Deps groups the service dependencies to keep the constructor readable.
type Deps struct {
	UI        *application.WebviewWindow
	YTM       *ytm.Controller
	Cache     *lyrics.Cache
	Local     *lyrics.LocalProvider
	LRCLIB    *lyrics.Client
	Captions  *lyrics.CaptionsProvider
	Settings  *store.SettingsStore
	Offsets   *store.Offsets
	Playlists *store.Playlists
	Google    *google.Manager
	Theme     *theme.Engine
}

func New(d Deps) *Service {
	s := &Service{
		ui:       d.UI,
		ytm:      d.YTM,
		cache:    d.Cache,
		local:    d.Local,
		lrclib:   d.LRCLIB,
		captions: d.Captions,
		settings: d.Settings,
		offsets:  d.Offsets,
		store:    d.Playlists,
		theme:    d.Theme,
		google:   d.Google,
		view:     "home",
	}
	s.rebuildFetcher()
	return s
}

// rebuildFetcher applies the saved provider order and toggles.
func (s *Service) rebuildFetcher() {
	if s.settings == nil {
		return
	}
	cfg := s.settings.Get()
	providers := make([]lyrics.Provider, 0, len(cfg.Providers))
	for _, p := range cfg.Providers {
		if !p.Enabled {
			continue
		}
		switch p.ID {
		case "local":
			if s.local != nil {
				providers = append(providers, s.local)
			}
		case "lrclib":
			if s.lrclib != nil {
				providers = append(providers, s.lrclib)
			}
		case "youtube":
			if s.captions != nil {
				providers = append(providers, s.captions)
			}
		}
	}
	s.mu.Lock()
	s.fetcher = lyrics.NewFetcher(s.cache, providers...)
	s.mu.Unlock()
	log.Printf("lyrics: providers = %v", providers)
}

func (s *Service) emit(name string, data any) {
	if s.ui != nil {
		s.ui.EmitEvent(name, data)
	}
}

// OnPlayerState is called by the ytm controller twice per second.
func (s *Service) OnPlayerState(st ytm.State) {
	s.mu.Lock()
	prev := s.last
	s.last = st
	shouldLog := !strings.EqualFold(prev.Title, st.Title) || !strings.EqualFold(prev.Artist, st.Artist) || time.Since(s.lastLog) > 5*time.Second
	if shouldLog {
		s.lastLog = time.Now()
	}
	s.mu.Unlock()

	if shouldLog {
		log.Printf("player: %q by %q | %.1f/%.1fs | playing=%v | vid=%q", st.Title, st.Artist, st.PositionSec, st.DurationSec, st.Playing, st.VideoID)
	}

	s.emit("player:state", st)

	if st.Title == "" || st.Artist == "" {
		s.mu.Lock()
		s.hasCover = false
		s.mu.Unlock()
		s.ensureWallpaper()
		s.applyTheme()
		return
	}
	if strings.EqualFold(prev.Title, st.Title) && strings.EqualFold(prev.Artist, st.Artist) {
		return
	}
	key := strings.ToLower(st.Title) + "|" + strings.ToLower(st.Artist)

	s.mu.Lock()
	s.lyricKey = key
	s.lyricRes = lyrics.Result{}
	s.hasCover = false
	s.mu.Unlock()

	go s.fetchLyrics(st, key)
	go s.fetchCoverTheme(st, key)
}

func (s *Service) ensureWallpaper() theme.Palette {
	s.mu.Lock()
	if s.hasWallpaper {
		p := s.wallpaper
		s.mu.Unlock()
		return p
	}
	s.mu.Unlock()

	p := s.theme.Wallpaper()
	s.mu.Lock()
	s.wallpaper = p
	s.hasWallpaper = true
	s.mu.Unlock()
	return p
}

// applyTheme emits the palette that matches the active view: wallpaper on
// Home, album cover on the lyrics screen (falling back to the wallpaper).
func (s *Service) applyTheme() {
	s.mu.Lock()
	p := s.wallpaper
	if s.view == "lyrics" && s.hasCover {
		p = s.cover
	}
	changed := p.Source != "" && (p.Hue != s.palette.Hue || p.Luminance != s.palette.Luminance || p.Background != s.palette.Background)
	if changed {
		s.palette = p
	}
	s.mu.Unlock()

	if changed {
		log.Printf("theme: apply source=%s hue=%.0f sat=%.2f lum=%.2f", p.Source, p.Hue, p.Saturation, p.Luminance)
		s.emit("theme:changed", p)
	}
}

// SetView tells the backend which screen is visible so it can pick a palette.
func (s *Service) SetView(view string) {
	if view != "home" && view != "lyrics" {
		return
	}
	s.mu.Lock()
	s.view = view
	s.mu.Unlock()
	s.ensureWallpaper()
	s.applyTheme()
}

func (s *Service) fetchCoverTheme(st ytm.State, key string) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	p, err := s.theme.Cover(ctx, st.Cover)
	if err != nil {
		log.Printf("theme: cover failed: %v", err)
		return
	}
	s.mu.Lock()
	if s.lyricKey != key {
		s.mu.Unlock()
		return
	}
	s.cover = p
	s.hasCover = true
	s.mu.Unlock()
	s.applyTheme()
}

func (s *Service) fetchLyrics(st ytm.State, key string) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	s.mu.Lock()
	fetcher := s.fetcher
	s.mu.Unlock()
	if fetcher == nil {
		return
	}
	res, err := fetcher.Lookup(ctx, lyrics.Track{
		Title: st.Title, Artist: st.Artist, Album: st.Album, DurationSec: st.DurationSec,
	})
	if err != nil {
		log.Printf("lyrics: %v", err)
		return
	}
	s.mu.Lock()
	if s.lyricKey != key {
		s.mu.Unlock()
		log.Printf("lyrics: dropped stale result for %q", st.Title)
		return
	}
	s.lyricRes = res
	s.mu.Unlock()
	s.emit("lyrics:loaded", res)
}

// Snapshot returns the current state for the UI on mount.
func (s *Service) Snapshot() Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	offset := int64(0)
	if s.offsets != nil {
		offset = s.offsets.Get(s.last.Title, s.last.Artist)
	}
	var playlists []store.Playlist
	if s.store != nil {
		playlists = s.store.List()
	}
	return Snapshot{Player: s.last, Lyrics: s.lyricRes, Theme: s.palette, OffsetMS: offset, Playlists: playlists}
}

// PlayPause toggles playback.
func (s *Service) PlayPause() { s.ytm.PlayPause() }

// Next skips to the next track.
func (s *Service) Next() { s.ytm.Next() }

// Previous goes back to the previous track.
func (s *Service) Previous() { s.ytm.Previous() }

// Seek moves playback to an absolute position in seconds.
func (s *Service) Seek(sec float64) { s.ytm.Seek(sec) }

// ShowYouTubeMusic reveals the hidden window for login or browsing.
func (s *Service) ShowYouTubeMusic() { s.ytm.Show() }

// HideYouTubeMusic hides the YouTube Music window again.
func (s *Service) HideYouTubeMusic() { s.ytm.Hide() }

// GetOffset returns the saved lyric offset in milliseconds for a song.
func (s *Service) GetOffset(title, artist string) int64 {
	return s.offsets.Get(title, artist)
}

// SetOffset saves a lyric offset in milliseconds for a song.
func (s *Service) SetOffset(title, artist string, ms int64) error {
	return s.offsets.Set(title, artist, ms)
}

// ListPlaylists returns the saved playlists.
func (s *Service) ListPlaylists() []store.Playlist {
	return s.store.List()
}

// AddPlaylist saves a playlist from a YouTube Music link or a raw list ID.
func (s *Service) AddPlaylist(name, linkOrID string) error {
	id, err := ytm.ParsePlaylistID(linkOrID)
	if err != nil {
		return err
	}
	if err := s.store.Add(name, id); err != nil {
		return err
	}
	s.emit("playlists:changed", s.store.List())
	return nil
}

// RenamePlaylist changes the display name of a saved playlist.
func (s *Service) RenamePlaylist(id, name string) error {
	if err := s.store.Rename(id, name); err != nil {
		return err
	}
	s.emit("playlists:changed", s.store.List())
	return nil
}

// DeletePlaylist removes a saved playlist.
func (s *Service) DeletePlaylist(id string) error {
	if err := s.store.Delete(id); err != nil {
		return err
	}
	s.emit("playlists:changed", s.store.List())
	return nil
}

// PlayPlaylist starts a playlist in the hidden YouTube Music window.
func (s *Service) PlayPlaylist(id string) error {
	s.mu.Lock()
	_, scanned := s.playlistContents[id]
	s.mu.Unlock()
	if scanned {
		return s.ytm.PlayPlaylistDirect(id)
	}
	return s.ytm.PlayPlaylist(id)
}

// OnPlaylistContents stores a scanned playlist and notifies the UI.
func (s *Service) OnPlaylistContents(pc ytm.PlaylistContents) {
	if pc.ID == "" || len(pc.Items) == 0 {
		return
	}
	s.mu.Lock()
	if s.playlistContents == nil {
		s.playlistContents = map[string]ytm.PlaylistContents{}
	}
	s.playlistContents[pc.ID] = pc
	s.mu.Unlock()
	s.emit("playlist:contents", pc)
}

// GetPlaylistContents returns the last scan of a playlist, if any.
func (s *Service) GetPlaylistContents(id string) *ytm.PlaylistContents {
	s.mu.Lock()
	defer s.mu.Unlock()
	pc, ok := s.playlistContents[id]
	if !ok {
		return nil
	}
	return &pc
}

// PlayPlaylistItem plays one track from a playlist.
func (s *Service) PlayPlaylistItem(videoID, playlistID string) error {
	return s.ytm.PlayVideo(videoID, playlistID)
}

// GoogleStatus reports whether OAuth credentials and a token are available.
type GoogleStatus struct {
	Configured bool `json:"configured"`
	Authorized bool `json:"authorized"`
}

// GoogleStatus returns the connection state for the account integration.
func (s *Service) GoogleStatus() GoogleStatus {
	if s.google == nil {
		return GoogleStatus{}
	}
	return GoogleStatus{Configured: true, Authorized: s.google.Authorized()}
}

// ConnectGoogle opens the browser for the OAuth consent flow.
func (s *Service) ConnectGoogle() error {
	if s.google == nil {
		return fmt.Errorf("kredensial Google belum ada di ~/.config/greatlyric/google.json")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	return s.google.Authorize(ctx)
}

// ListAccountPlaylists returns the playlists of the signed-in account.
func (s *Service) ListAccountPlaylists() ([]google.PlaylistSummary, error) {
	if s.google == nil {
		return nil, fmt.Errorf("kredensial Google belum ada di ~/.config/greatlyric/google.json")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return s.google.ListAccountPlaylists(ctx)
}

// PublishInitialTheme emits the palette for the first paint.
func (s *Service) PublishInitialTheme() {
	s.ensureWallpaper()
	s.applyTheme()
}

// WatchWallpaper keeps the home palette in sync when the desktop wallpaper
// changes while the app is running.
func (s *Service) WatchWallpaper() {
	go func() {
		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			p, changed := s.theme.WallpaperCurrent()
			if !changed {
				continue
			}
			s.mu.Lock()
			s.wallpaper = p
			s.hasWallpaper = true
			s.mu.Unlock()
			s.applyTheme()
		}
	}()
}

// GetSettings returns the saved user settings.
func (s *Service) GetSettings() store.Settings {
	if s.settings == nil {
		return store.Settings{}
	}
	return s.settings.Get()
}

// SetProviderEnabled toggles a lyrics source.
func (s *Service) SetProviderEnabled(id string, enabled bool) error {
	if s.settings == nil {
		return nil
	}
	if err := s.settings.SetProviderEnabled(id, enabled); err != nil {
		return err
	}
	s.rebuildFetcher()
	return nil
}

// MoveProvider changes the priority of a lyrics source.
func (s *Service) MoveProvider(id string, delta int) error {
	if s.settings == nil {
		return nil
	}
	if err := s.settings.MoveProvider(id, delta); err != nil {
		return err
	}
	s.rebuildFetcher()
	return nil
}

// ImportLocalLRC stores an LRC file for a track and clears its cache.
func (s *Service) ImportLocalLRC(title, artist string, durationSec float64, content string) error {
	if s.local == nil {
		return fmt.Errorf("penyimpanan LRC lokal tidak tersedia")
	}
	if strings.TrimSpace(content) == "" {
		return fmt.Errorf("isi LRC kosong")
	}
	track := lyrics.Track{Title: title, Artist: artist, DurationSec: durationSec}
	if err := s.local.Save(track, content); err != nil {
		return err
	}
	if s.cache != nil {
		_ = s.cache.Delete(track)
	}
	return nil
}

// DeleteLocalLRC removes the stored LRC for a track.
func (s *Service) DeleteLocalLRC(title, artist string, durationSec float64) error {
	if s.local == nil {
		return fmt.Errorf("penyimpanan LRC lokal tidak tersedia")
	}
	track := lyrics.Track{Title: title, Artist: artist, DurationSec: durationSec}
	if err := s.local.Delete(track); err != nil {
		return err
	}
	if s.cache != nil {
		_ = s.cache.Delete(track)
	}
	return nil
}

// HasLocalLRC reports whether a local LRC exists for the track.
func (s *Service) HasLocalLRC(title, artist string, durationSec float64) bool {
	if s.local == nil {
		return false
	}
	return s.local.Has(lyrics.Track{Title: title, Artist: artist, DurationSec: durationSec})
}

// ReloadLyrics re-fetches lyrics for the current track, for example after
// importing a local LRC file.
func (s *Service) ReloadLyrics() {
	s.mu.Lock()
	st := s.last
	key := strings.ToLower(st.Title) + "|" + strings.ToLower(st.Artist)
	s.lyricKey = key
	s.lyricRes = lyrics.Result{}
	s.mu.Unlock()
	if st.Title != "" && st.Artist != "" {
		go s.fetchLyrics(st, key)
	}
}

// MinimiseWindow minimises the main window.
func (s *Service) MinimiseWindow() {
	if s.ui != nil {
		s.ui.Minimise()
	}
}

// ToggleFullscreen toggles fullscreen on the main window.
func (s *Service) ToggleFullscreen() {
	if s.ui != nil {
		s.ui.ToggleFullscreen()
	}
}

// SetFullscreen sets the main window fullscreen state.
func (s *Service) SetFullscreen(want bool) {
	if s.ui == nil {
		return
	}
	if want && !s.ui.IsFullscreen() {
		s.ui.Fullscreen()
	}
	if !want && s.ui.IsFullscreen() {
		s.ui.UnFullscreen()
	}
}

// Quit closes the application.
func (s *Service) Quit() {
	s.ytm.PrepareQuit()
	application.Get().Quit()
}
