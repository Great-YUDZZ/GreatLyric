package main

import (
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed all:frontend/dist
var assets embed.FS

// playerState is the payload the injected script sends from YouTube Music.
type playerState struct {
	Kind          string            `json:"kind"`
	Title         string            `json:"title"`
	Artist        string            `json:"artist"`
	Album         string            `json:"album"`
	Cover         string            `json:"cover"`
	DurationSec   float64           `json:"durationSec"`
	PositionSec   float64           `json:"positionSec"`
	Playing       bool              `json:"playing"`
	PlaybackState string            `json:"playbackState"`
	PageTitle     string            `json:"pageTitle"`
	Selectors     map[string]string `json:"selectors"`
	WailsRuntime  string            `json:"wailsRuntime"`
	GoBindings    string            `json:"goBindings"`
	TS            int64             `json:"ts"`

	// Control replies
	Action       string `json:"action"`
	OK           bool   `json:"ok"`
	Reason       string `json:"reason"`
	Selector     string `json:"selector"`
	Fallback     string `json:"fallback"`
	BeforePaused *bool  `json:"beforePaused"`
	AfterPaused  *bool  `json:"afterPaused"`
	TitleChanged bool   `json:"titleChanged"`

	// Boot diagnostics
	Href      string           `json:"href"`
	Handlers  []string         `json:"handlers"`
	HasWails  string           `json:"hasWails"`
	HasWebkit string           `json:"hasWebkit"`
	HasGo     string           `json:"hasGo"`
	Keys      []string         `json:"keys"`
	Items     []map[string]any `json:"items"`
	PlayerBar bool             `json:"playerBar"`
}

var (
	stateMu     sync.Mutex
	lastState   playerState
	lastMsgAt   time.Time
	msgCount    int
	ytShownOnce bool
	probeToken  = newToken()
	injectJS    = strings.Replace(probeJS, "__GL_TOKEN__", probeToken, 1)
)

func newToken() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		log.Fatalf("cannot generate probe token: %v", err)
	}
	return hex.EncodeToString(b)
}

func main() {
	initLyrics()
	var ytWindow *application.WebviewWindow

	app := application.New(application.Options{
		Name:        "GreatLyric Probe",
		Description: "Phase 0 probe: hidden YouTube Music window and data channel",
		Services: []application.Service{
			application.NewService(&GreetService{}),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		RawMessageHandler: func(window application.Window, message string, originInfo *application.OriginInfo) {
			origin, top, mainFrame := "", "", false
			if originInfo != nil {
				origin, top, mainFrame = originInfo.Origin, originInfo.TopOrigin, originInfo.IsMainFrame
			}

			// Only the hidden YouTube Music window may talk to the backend.
			if ytWindow == nil || window != ytWindow {
				log.Printf("REJECT: message from unexpected window (origin=%q)", origin)
				return
			}
			// On Linux Origin is the full page URI and frame info is not
			// implemented, so parse the URI and require the exact YT Music host.
			parsed, err := url.Parse(origin)
			if originInfo == nil || err != nil || parsed.Scheme != "https" || parsed.Host != "music.youtube.com" {
				log.Printf("REJECT: bad origin (origin=%q top=%q main=%v)", origin, top, mainFrame)
				return
			}
			if len(message) > 64*1024 {
				log.Printf("REJECT: message too large (%d bytes)", len(message))
				return
			}
			rest, ok := strings.CutPrefix(message, "greatlyric:")
			if !ok {
				log.Printf("IGNORE: unprefixed raw message (%d bytes)", len(message))
				return
			}
			token, payload, ok := strings.Cut(rest, ":")
			if !ok || subtle.ConstantTimeCompare([]byte(token), []byte(probeToken)) != 1 {
				log.Printf("REJECT: bad token from origin %q", origin)
				return
			}

			var st playerState
			if err := json.Unmarshal([]byte(payload), &st); err != nil {
				log.Printf("REJECT: invalid JSON: %v", err)
				return
			}

			stateMu.Lock()
			msgCount++
			lastMsgAt = time.Now()
			if st.Kind == "state" {
				lastState = st
			}
			count := msgCount
			stateMu.Unlock()

			if st.Kind == "dom" {
				log.Printf("DOM SCAN | href=%q | playerBar=%v | %d items", st.Href, st.PlayerBar, len(st.Items))
				for _, it := range st.Items {
					log.Printf("  tag=%-22v id=%-28q cls=%q label=%q", it["tag"], it["id"], it["cls"], it["label"])
				}
				return
			}

			if st.Kind == "e5" {
				log.Printf("E5 | href=%q | hasWails=%q hasGo=%q | keys=%v", st.Href, st.HasWails, st.HasGo, st.Keys)
				return
			}

			if st.Kind == "boot" {
				log.Printf("BOOT | href=%q | hasWebkit=%q hasWails=%q | handlers=%v", st.Href, st.HasWebkit, st.HasWails, st.Handlers)
				return
			}

			if st.Kind == "control" {
				log.Printf("CONTROL #%d action=%q ok=%v selector=%q reason=%q fallback=%q paused %v->%v titleChanged=%v",
					count, st.Action, st.OK, st.Selector, st.Reason, st.Fallback, deref(st.BeforePaused), deref(st.AfterPaused), st.TitleChanged)
				return
			}

			log.Printf("STATE #%d | %q by %q | %.1f/%.1fs | playing=%v (%s) | sel play=%q next=%q prev=%q | wails=%q go=%q",
				count, st.Title, st.Artist, st.PositionSec, st.DurationSec, st.Playing, st.PlaybackState,
				st.Selectors["play"], st.Selectors["next"], st.Selectors["prev"], st.WailsRuntime, st.GoBindings)

			go ensureLyrics(st)
			printActiveLine(st)
		},
	})

	// The hidden window hosts YouTube Music. It first loads the local frontend
	// so the Wails runtime becomes ready (ExecJS queues until then), then it
	// navigates to YouTube Music. The runtime flag is not reset on navigation.
	ytWindow = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:   "ytm",
		Title:  "YouTube Music",
		Width:  1280,
		Height: 800,
		Hidden: true,
		Zoom:   1.0,
	})

	stage := 0
	ytWindow.OnWindowEvent(events.Linux.WindowLoadFinished, func(event *application.WindowEvent) {
		stage++
		log.Printf("page load finished (stage %d)", stage)
		switch stage {
		case 1:
			// Local page is ready, now load the real site.
			ytWindow.SetURL("https://music.youtube.com")
		default:
			// Show only while the user needs to log in or pick a song.
			if !ytShownOnce {
				ytShownOnce = true
				ytWindow.Show()
				ytWindow.Focus()
			}
			ytWindow.ExecJS(injectJS)
		}
	})

	go commandLoop(app, ytWindow)

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

// commandLoop reads one-letter commands from stdin so the probe stays UI-free.
// s=show, h=hide, p=play/pause, n=next, b=previous, i=inject, t=state, q=quit
func commandLoop(app *application.App, yt *application.WebviewWindow) {
	commands := map[rune]func(){
		's': func() { yt.Show(); yt.Focus() },
		'h': func() { yt.Hide() },
		'p': func() { yt.ExecJS(`window.__greatlyricControl && window.__greatlyricControl("playpause")`) },
		'n': func() { yt.ExecJS(`window.__greatlyricControl && window.__greatlyricControl("next")`) },
		'b': func() { yt.ExecJS(`window.__greatlyricControl && window.__greatlyricControl("prev")`) },
		'i': func() { yt.ExecJS(injectJS) },
		'd': func() { yt.ExecJS(domScanJS) },
		'e': func() { yt.ExecJS(e5JS) },
		't': func() {
			stateMu.Lock()
			defer stateMu.Unlock()
			log.Printf("LAST STATE: %+v (last message %s ago)", lastState, time.Since(lastMsgAt).Round(time.Millisecond))
		},
		'q': func() { app.Quit() },
	}

	buf := make([]byte, 1)
	for {
		n, err := stdinRead(buf)
		if err != nil {
			log.Printf("stdin closed: %v", err)
			return
		}
		if n == 0 {
			continue
		}
		if fn, ok := commands[rune(buf[0])]; ok {
			log.Printf("command: %q", buf[0])
			fn()
		}
	}
}
