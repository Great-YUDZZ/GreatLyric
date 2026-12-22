// Package player is the backend hub: it owns the current player state, fetches
// lyrics and theme colours, persists offsets, and exposes commands to the UI.
package player

import (
	"context"
	"fmt"
	"log"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/Great-YUDZZ/GreatLyric/internal/lyrics"
	"github.com/Great-YUDZZ/GreatLyric/internal/store"
	"github.com/Great-YUDZZ/GreatLyric/internal/theme"
	"github.com/Great-YUDZZ/GreatLyric/internal/ytm"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// Snapshot is what the UI asks for on mount.
type Snapshot struct {
	Player   ytm.State     `json:"player"`
	Lyrics   lyrics.Result `json:"lyrics"`
	Theme    theme.Palette `json:"theme"`
	OffsetMS int64         `json:"offsetMs"`
}

// Service is bound to the frontend and also receives YouTube Music callbacks.
type Service struct {
	ui      *application.WebviewWindow
	ytm     *ytm.Controller
	lyrics  *lyrics.Client
	offsets *store.Offsets
	theme   *theme.Engine

	mu           sync.Mutex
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

	videoMu  sync.Mutex
	videoWin *application.WebviewWindow
}

var videoIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)

func New(ui *application.WebviewWindow, ytmCtl *ytm.Controller, lyricClient *lyrics.Client, offsets *store.Offsets, themeEngine *theme.Engine) *Service {
	return &Service{ui: ui, ytm: ytmCtl, lyrics: lyricClient, offsets: offsets, theme: themeEngine, view: "home"}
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
	res, err := s.lyrics.Lookup(ctx, lyrics.Track{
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
	return Snapshot{Player: s.last, Lyrics: s.lyricRes, Theme: s.palette, OffsetMS: offset}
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

// OpenVideo shows the song video in a dedicated app window. The YouTube embed
// iframe is rejected from the wails:// origin, so the watch page is loaded
// directly instead. No API key or Google Cloud project is needed.
func (s *Service) OpenVideo(videoID string) error {
	if !videoIDPattern.MatchString(videoID) {
		return fmt.Errorf("invalid video id")
	}
	target := "https://www.youtube.com/watch?v=" + videoID

	s.videoMu.Lock()
	defer s.videoMu.Unlock()
	if s.videoWin != nil {
		s.videoWin.SetURL(target)
		s.videoWin.Show()
		s.videoWin.Focus()
		return nil
	}
	win := application.Get().Window.NewWithOptions(application.WebviewWindowOptions{
		Name:   "video",
		Title:  "GreatLyric video",
		URL:    target,
		Width:  960,
		Height: 600,
	})
	win.OnWindowEvent(events.Common.WindowClosing, func(e *application.WindowEvent) {
		s.videoMu.Lock()
		s.videoWin = nil
		s.videoMu.Unlock()
	})
	s.videoWin = win
	return nil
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

// Quit closes the application.
func (s *Service) Quit() {
	s.ytm.PrepareQuit()
	application.Get().Quit()
}
