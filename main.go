package main

import (
	"context"
	"embed"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Great-YUDZZ/GreatLyric/internal/google"
	"github.com/Great-YUDZZ/GreatLyric/internal/lyrics"
	"github.com/Great-YUDZZ/GreatLyric/internal/player"
	"github.com/Great-YUDZZ/GreatLyric/internal/store"
	"github.com/Great-YUDZZ/GreatLyric/internal/theme"
	"github.com/Great-YUDZZ/GreatLyric/internal/ytm"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	application.RegisterEvent[ytm.State]("player:state")
	application.RegisterEvent[lyrics.Result]("lyrics:loaded")
	application.RegisterEvent[theme.Palette]("theme:changed")
	application.RegisterEvent[[]store.Playlist]("playlists:changed")
	application.RegisterEvent[ytm.PlaylistContents]("playlist:contents")
	application.RegisterEvent[player.ThemeState]("theme:active")
	application.RegisterEvent[[]theme.Summary]("theme:list")
	application.RegisterEvent[[]theme.InstallRecord]("marketplace:changed")
	application.RegisterEvent[[]theme.RicsSummary]("rics:list")
	application.RegisterEvent[string]("rics:active")

	ytmCtl := ytm.New()
	var ui *application.WebviewWindow

	app := application.New(application.Options{
		Name:        "greatlyric",
		Description: "Synced lyrics companion for YouTube Music",
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
			// A tiny page for the hidden YouTube Music window: it only exists so
			// the Wails runtime becomes ready (ExecJS queues until then). It must
			// not run the React app.
			Middleware: func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path == "/yt-bootstrap" {
						w.Header().Set("Content-Type", "text/html; charset=utf-8")
						_, _ = io.WriteString(w, `<!doctype html><html><head><meta charset="utf-8"></head><body><script>
(function () {
  var tries = 0;
  var timer = setInterval(function () {
    if (window._wails && typeof window._wails.invoke === 'function') {
      window._wails.invoke('wails:runtime:ready');
      clearInterval(timer);
    }
    if (++tries > 200) { clearInterval(timer); }
  }, 25);
})();
</script></body></html>`)
						return
					}
					next.ServeHTTP(w, r)
				})
			},
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "app.greatlyric",
			OnSecondInstanceLaunch: func(data application.SecondInstanceData) {
				if ui != nil {
					ui.Show()
					ui.Focus()
				}
			},
		},
		RawMessageHandler: ytmCtl.HandleRaw,
	})

	ui = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "main",
		Title:            "GreatLyric",
		Width:            1280,
		Height:           800,
		MinWidth:         960,
		MinHeight:        640,
		Frameless:        true,
		BackgroundColour: application.NewRGB(10, 8, 18),
	})

	// Closing the main window quits the app, including the hidden YT window.
	ui.OnWindowEvent(events.Common.WindowClosing, func(e *application.WindowEvent) {
		ytmCtl.PrepareQuit()
		go application.Get().Quit()
	})

	offsets := store.NewOffsets(filepath.Join(appDataDir(), "offsets.json"))
	playlists := store.NewPlaylists(filepath.Join(appDataDir(), "playlists.json"))
	settings := store.NewSettings(filepath.Join(appDataDir(), "settings.json"))
	cache := lyrics.NewCache(filepath.Join(appCacheDir(), "lyrics"))
	localLyrics := &lyrics.LocalProvider{Dir: filepath.Join(appDataDir(), "lyrics-local")}
	lrclibClient := lyrics.NewClient(nil)
	captions := &lyrics.CaptionsProvider{
		URL: func(ctx context.Context) (string, error) { return ytmCtl.CaptionURL(5 * time.Second) },
	}

	var googleMgr *google.Manager
	if creds, err := google.LoadCredentials(filepath.Join(appConfigDir(), "google.json")); err == nil {
		googleMgr = google.NewManager(creds, google.NewTokenStore(filepath.Join(appDataDir(), "google-token.json")))
	} else {
		log.Printf("google: %v", err)
	}

	svc := player.New(player.Deps{
		UI:        ui,
		YTM:       ytmCtl,
		Cache:     cache,
		Local:     localLyrics,
		LRCLIB:    lrclibClient,
		Captions:  captions,
		Settings:  settings,
		Offsets:   offsets,
		Playlists: playlists,
		Google:    googleMgr,
		Theme:     theme.NewEngine(),

		PlaylistCachePath: filepath.Join(appDataDir(), "playlist-contents-cache.json"),
		Themes:            theme.NewStore(filepath.Join(appDataDir(), "themes")),
		RicsThemes:        theme.NewRicsStore(filepath.Join(appDataDir(), "rics-themes")),
	})
	ytmCtl.SetOnState(svc.OnPlayerState)
	ytmCtl.SetOnPlaylist(svc.OnPlaylistContents)
	app.RegisterService(application.NewService(svc))

	ytmCtl.Start(app)
	go svc.PublishInitialTheme()
	svc.WatchWallpaper()

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

func appDataDir() string {
	if dir := os.Getenv("XDG_DATA_HOME"); dir != "" {
		return filepath.Join(dir, "greatlyric")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "greatlyric")
}

func appCacheDir() string {
	if dir := os.Getenv("XDG_CACHE_HOME"); dir != "" {
		return filepath.Join(dir, "greatlyric")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".cache", "greatlyric")
}

func appConfigDir() string {
	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
		return filepath.Join(dir, "greatlyric")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "greatlyric")
}
