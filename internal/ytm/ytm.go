// Package ytm owns the hidden YouTube Music window: the injected probe script,
// the validated raw message channel and the playback controls.
package ytm

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// State is the player snapshot sent by the injected script.
type State struct {
	Title       string  `json:"title"`
	Artist      string  `json:"artist"`
	Album       string  `json:"album"`
	Cover       string  `json:"cover"`
	VideoID     string  `json:"videoId"`
	Href        string  `json:"href"`
	DurationSec float64 `json:"durationSec"`
	PositionSec float64 `json:"positionSec"`
	Playing     bool    `json:"playing"`
	TS          int64   `json:"ts"`

	Selectors map[string]string `json:"selectors"`

	// Playlist scan
	PlaylistID string         `json:"playlistId"`
	Items      []PlaylistItem `json:"items"`

	// Seek diagnostics
	Kind       string  `json:"kind"`
	Requested  float64 `json:"requested"`
	Actual     float64 `json:"actual"`
	SeekPaused bool    `json:"seekPaused"`

	// Caption lookup
	RequestID string `json:"requestId"`
	URL       string `json:"url"`
}

// PlaylistItem is one track found in a playlist page.
type PlaylistItem struct {
	VideoID     string  `json:"videoId"`
	Title       string  `json:"title"`
	Artist      string  `json:"artist"`
	DurationSec float64 `json:"durationSec"`
}

// PlaylistContents is a scanned playlist.
type PlaylistContents struct {
	ID    string         `json:"id"`
	Items []PlaylistItem `json:"items"`
}

// Controller manages the hidden window.
type Controller struct {
	app      *application.App
	win      *application.WebviewWindow
	token    string
	injectJS string

	mu              sync.Mutex
	navigated       bool
	pendingAutoplay bool
	navGeneration   uint64
	currentURL      string
	lastNavAt       time.Time
	// Navigation serialization state. Rapid SetURL calls while a page
	// load is still in flight cancel each other in WebKitGTK and can
	// wedge the hidden page in a never-finishing load (no
	// WindowLoadFinished, no probe, dead controls). Loads are therefore
	// serialized: while loading, only the latest target is kept as
	// pendingTarget and applied when the current load finishes.
	loading         bool
	loadingSince    time.Time
	inflightURL     string
	loadedURL       string
	pendingTarget   string
	desiredURL      string // URL a recreated window must load first
	wedgeStrikes    int    // consecutive wedged loads; reset on load finish
	winSeq          int
	watchdogStarted bool
	last            State
	lastMsgAt       time.Time
	lastProbeNudge  time.Time
	lastAutoplayTry time.Time
	allowClose      atomic.Bool
	pendingPlaylist string

	onState    func(State)
	onPlaylist func(PlaylistContents)

	captionWait map[string]chan string
}

func New() *Controller {
	c := &Controller{token: newToken()}
	c.injectJS = strings.Replace(probeJS, "__GL_TOKEN__", c.token, 1)
	return c
}

func newToken() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic("ytm: cannot generate token: " + err.Error())
	}
	return hex.EncodeToString(b)
}

// SetOnState registers the playback callback. It runs on the message goroutine.
func (c *Controller) SetOnState(fn func(State)) {
	c.mu.Lock()
	c.onState = fn
	c.mu.Unlock()
}

// SetOnPlaylist registers the playlist scan callback.
func (c *Controller) SetOnPlaylist(fn func(PlaylistContents)) {
	c.mu.Lock()
	c.onPlaylist = fn
	c.mu.Unlock()
}

// Start creates the hidden window. The window first loads the local frontend
// so the Wails runtime becomes ready (ExecJS queues until then), then navigates
// to YouTube Music.
func (c *Controller) Start(app *application.App) {
	c.mu.Lock()
	c.app = app
	c.winSeq++
	seq := c.winSeq
	startWatchdog := !c.watchdogStarted
	c.watchdogStarted = true
	c.mu.Unlock()

	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:   fmt.Sprintf("ytm-%d", seq),
		Title:  "YouTube Music",
		URL:    "wails://localhost/yt-bootstrap",
		Width:  1280,
		Height: 800,
		Hidden: true,
		Zoom:   1.0,
	})
	c.mu.Lock()
	c.win = win
	c.mu.Unlock()

	win.OnWindowEvent(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if c.allowClose.Load() {
			return
		}
		// Closing the YT Music window should only hide it: the webview keeps
		// playing and the UI can show it again.
		log.Printf("ytm: close requested, hiding instead")
		e.Cancel()
		win.Hide()
	})
	win.OnWindowEvent(events.Common.WindowRuntimeReady, func(event *application.WindowEvent) {
		c.mu.Lock()
		if c.navigated {
			c.mu.Unlock()
			return
		}
		c.navigated = true
		dest := c.desiredURL
		if dest == "" {
			dest = "https://music.youtube.com"
		}
		c.navigateLocked(dest)
		c.inflightURL = dest
		c.loading = true
		c.loadingSince = time.Now()
		c.mu.Unlock()
		log.Printf("ytm: runtime ready, loading %q", dest)
		win.SetURL(dest)
	})
	win.OnWindowEvent(events.Linux.WindowLoadStarted, func(event *application.WindowEvent) {
		c.mu.Lock()
		if !c.loading {
			c.loading = true
			c.loadingSince = time.Now()
		}
		c.mu.Unlock()
	})
	win.OnWindowEvent(events.Linux.WindowLoadFinished, func(event *application.WindowEvent) {
		c.mu.Lock()
		navigated := c.navigated
		autoplay := c.pendingAutoplay
		generation := c.navGeneration
		// pendingAutoplay stays armed until playback is sustained
		// (cleared by the Go-level assurance in HandleRaw or by a
		// manual play/pause); the JS timer below is only the first
		// attempt, YouTube Music likes to pause shortly after it.
		c.wedgeStrikes = 0
		next := c.finishLoadLocked()
		c.mu.Unlock()
		if !navigated {
			return
		}
		log.Printf("ytm: page loaded, injecting probe script")
		win.ExecJS(c.injectJS)
		if autoplay {
			log.Printf("ytm: ensuring playback after navigation generation=%d", generation)
			win.ExecJS(autoplayJS(generation))
		}
		if next != "" {
			log.Printf("ytm: applying coalesced navigation %q", next)
			go c.loadAfterPause(next)
		}
	})
	if startWatchdog {
		go c.watchdog()
	}
}

// recreateWindow replaces the hidden window with a fresh one (new
// WebKitWebProcess) and loads target in it. This is the last-resort
// recovery for a wedged load: reloads through the old webview do not
// complete once it is stuck, but a fresh window loads normally. Login
// cookies persist in the shared persistent cookie storage.
func (c *Controller) recreateWindow(target string) {
	c.mu.Lock()
	app := c.app
	old := c.win
	c.desiredURL = target
	c.navigated = false
	c.loading = false
	c.inflightURL = ""
	c.loadedURL = ""
	c.pendingTarget = ""
	c.lastMsgAt = time.Time{}
	c.lastProbeNudge = time.Time{}
	c.wedgeStrikes = 0
	c.pendingAutoplay = true
	c.mu.Unlock()

	log.Printf("ytm: watchdog recreating hidden window for %q", target)
	if old != nil {
		c.allowClose.Store(true)
		old.Close()
		c.allowClose.Store(false)
	}
	if app != nil {
		c.Start(app)
	}
}

// HandleRaw validates and handles raw messages from the webview. It is wired to
// application.Options.RawMessageHandler.
func (c *Controller) HandleRaw(window application.Window, message string, originInfo *application.OriginInfo) {
	c.mu.Lock()
	win := c.win
	c.mu.Unlock()
	if win == nil || window != win {
		log.Printf("ytm: message from unexpected window")
		return
	}
	origin := ""
	if originInfo != nil {
		origin = originInfo.Origin
	}
	// On Linux Origin is the full page URI and frame info is not implemented,
	// so parse the URI and require the exact YouTube Music host.
	parsed, err := url.Parse(origin)
	if originInfo == nil || err != nil || parsed.Scheme != "https" || parsed.Host != "music.youtube.com" {
		log.Printf("ytm: rejected origin %q", origin)
		return
	}
	if len(message) > 64*1024 {
		log.Printf("ytm: rejected oversized message (%d bytes)", len(message))
		return
	}
	rest, ok := strings.CutPrefix(message, "greatlyric:")
	if !ok {
		return
	}
	token, payload, ok := strings.Cut(rest, ":")
	if !ok || subtle.ConstantTimeCompare([]byte(token), []byte(c.token)) != 1 {
		log.Printf("ytm: rejected message with bad token")
		return
	}
	var st State
	if err := json.Unmarshal([]byte(payload), &st); err != nil {
		log.Printf("ytm: invalid JSON: %v", err)
		return
	}
	if st.Kind == "seek" {
		log.Printf("ytm: seek requested=%.2f actual=%.2f paused=%v", st.Requested, st.Actual, st.SeekPaused)
		return
	}
	if st.Kind == "caption" {
		c.mu.Lock()
		ch := c.captionWait[st.RequestID]
		delete(c.captionWait, st.RequestID)
		c.mu.Unlock()
		if ch != nil {
			ch <- st.URL
		}
		return
	}
	if st.Kind == "diag" {
		log.Printf("ytm: diag %s", st.Album)
		return
	}
	if st.Kind == "playlist" {
		// Only leave the playlist page once most items carry a duration.
		// Early scans can arrive before YouTube hydrates the duration and
		// byline columns; navigating away then would freeze 0:00 durations
		// into the queue. The caller keeps an 8s timeout as a fallback.
		complete := false
		if len(st.Items) > 0 {
			withDuration := 0
			for _, item := range st.Items {
				if item.DurationSec > 0 {
					withDuration++
				}
			}
			complete = withDuration*2 >= len(st.Items)
		}
		c.mu.Lock()
		cb := c.onPlaylist
		pending := c.pendingPlaylist
		wasPending := pending != "" && pending == st.PlaylistID && complete
		if wasPending {
			c.pendingPlaylist = ""
		}
		c.lastMsgAt = time.Now()
		genBefore := c.navGeneration
		urlBefore := c.currentURL
		c.mu.Unlock()
		log.Printf("ytm: playlist scan id=%q items=%d complete=%v", st.PlaylistID, len(st.Items), complete)
		for i, item := range st.Items {
			if i >= 3 {
				break
			}
			log.Printf("  item %d: %q by %q %.0fs vid=%q", i, item.Title, item.Artist, item.DurationSec, item.VideoID)
		}
		if cb != nil {
			cb(PlaylistContents{ID: st.PlaylistID, Items: st.Items})
		}
		if wasPending {
			watch := "https://music.youtube.com/watch?list=" + url.QueryEscape(pending)
			c.mu.Lock()
			// The callback may already have navigated (for example a
			// shuffled first track). Only follow the scanned playlist
			// when it still owns the navigation, and arm autoplay for
			// the watch page: the playlist page load consumed the
			// earlier autoplay flag, which left playback paused at 0.
			callbackNavigated := c.navGeneration != genBefore || c.pendingTarget != "" || c.currentURL != urlBefore
			var loadURL string
			if !callbackNavigated {
				c.pendingAutoplay = true
				loadURL = c.requestLoadLocked(watch)
			}
			c.mu.Unlock()
			if loadURL != "" {
				go c.loadAfterPause(loadURL)
			}
		}
		return
	}
	if st.Kind == "seeked" {
		log.Printf("ytm: seeked actual=%.2f playing=%v", st.PositionSec, st.Playing)
	}
	now := time.Now()
	c.mu.Lock()
	c.last = st
	c.lastMsgAt = now
	cb := c.onState
	// Go-level autoplay assurance: after a navigation we expect sound.
	// YouTube Music frequently pauses a just-loaded/autoplayed track a
	// few seconds in (position still 0), which neither the JS timer
	// (already satisfied) nor a full reload recovers from. While an
	// autoplay intent is armed and playback has not sustained yet,
	// retry play from here based on real probe snapshots. A manual
	// play/pause disarms this (SetPlaying clears pendingAutoplay).
	autoplayRetry := false
	var retryGen uint64
	if c.pendingAutoplay && st.VideoID != "" {
		switch {
		case st.Playing && st.PositionSec > 0.5:
			c.pendingAutoplay = false
		case now.Sub(c.lastNavAt) > 25*time.Second:
			c.pendingAutoplay = false
		case !st.Playing && st.DurationSec > 0 && now.Sub(c.lastAutoplayTry) > 2*time.Second:
			c.lastAutoplayTry = now
			autoplayRetry = true
			retryGen = c.navGeneration
		}
	}
	c.mu.Unlock()
	if autoplayRetry {
		log.Printf("ytm: autoplay assurance retry for %q", st.VideoID)
		c.exec(setPlayingJS(true, retryGen))
	}
	if cb != nil {
		cb(st)
	}
}

// LastState returns the most recent player snapshot.
func (c *Controller) LastState() State {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.last
}

func (c *Controller) Show() {
	log.Printf("ytm: show window")
	if c.win != nil {
		c.win.Show()
		c.win.Focus()
	}
}

func (c *Controller) Hide() {
	log.Printf("ytm: hide window")
	if c.win != nil {
		c.win.Hide()
	}
}

// PrepareQuit lets the hidden window really close during application shutdown.
func (c *Controller) PrepareQuit() {
	c.allowClose.Store(true)
}

func (c *Controller) PlayPause() {
	// Legacy toggle entry point used by older bindings/tests. The service
	// normally calls SetPlaying with an explicit desired state.
	c.SetPlayingFromSnapshot()
}

// SetPlayingFromSnapshot toggles from the freshest probe snapshot held by the
// controller. The desired state is computed before unlocking so repeated
// calls based on the same snapshot converge instead of flip-flopping.
func (c *Controller) SetPlayingFromSnapshot() {
	c.mu.Lock()
	wasPlaying := c.last.Playing
	c.pendingAutoplay = false
	c.navGeneration++
	generation := c.navGeneration
	c.mu.Unlock()
	log.Printf("ytm: command playpause snapshotPlaying=%v generation=%d", wasPlaying, generation)
	c.exec(setPlayingJS(!wasPlaying, generation))
}

// SetPlaying requests an explicit playback state. The probe snapshot is only
// used as a hint: the injected script re-reads the video element and applies
// the requested state idempotently, so a stale snapshot cannot invert it.
func (c *Controller) SetPlaying(want bool) {
	c.mu.Lock()
	c.pendingAutoplay = false
	c.navGeneration++
	generation := c.navGeneration
	c.mu.Unlock()
	log.Printf("ytm: command setPlaying=%v generation=%d", want, generation)
	c.exec(setPlayingJS(want, generation))
}
func (c *Controller) Next() {
	log.Printf("ytm: command next")
	c.exec(controlJS("next"))
}
func (c *Controller) Previous() {
	log.Printf("ytm: command previous")
	c.exec(controlJS("prev"))
}

// Seek moves the video to an absolute position in seconds.
func (c *Controller) Seek(sec float64) {
	log.Printf("ytm: command seek %.2f", sec)
	c.exec(c.seekJS(sec))
}

// CaptionURL asks the page for the timedtext URL of the current track's
// captions. Returns an error when the track has none.
func (c *Controller) CaptionURL(timeout time.Duration) (string, error) {
	if c.win == nil {
		return "", fmt.Errorf("YouTube Music window is not ready")
	}
	id := fmt.Sprintf("%d", time.Now().UnixNano())
	ch := make(chan string, 1)
	c.mu.Lock()
	if c.captionWait == nil {
		c.captionWait = map[string]chan string{}
	}
	c.captionWait[id] = ch
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		delete(c.captionWait, id)
		c.mu.Unlock()
	}()

	c.exec(fmt.Sprintf(`(function(){
  var id=%q, url='';
  try {
    var mp=document.querySelector('#movie_player');
    var pr=mp&&mp.getPlayerResponse?mp.getPlayerResponse():null;
    if(!pr&&window.ytInitialPlayerResponse){pr=window.ytInitialPlayerResponse;}
    var tracks=pr&&pr.captions&&pr.captions.playerCaptionsTracklistRenderer&&pr.captions.playerCaptionsTracklistRenderer.captionTracks;
    if(tracks&&tracks.length){url=tracks[0].baseUrl||'';}
  } catch(e){}
  try{window.webkit.messageHandlers.external.postMessage('greatlyric:%s:'+JSON.stringify({kind:'caption',requestId:id,url:url}));}catch(e){}
})()`, id, c.token))

	select {
	case u := <-ch:
		if strings.TrimSpace(u) == "" {
			return "", fmt.Errorf("no captions available")
		}
		return u, nil
	case <-time.After(timeout):
		return "", fmt.Errorf("caption url timeout")
	}
}

// navigateLocked records a navigation target. Caller holds mu.
func (c *Controller) navigateLocked(target string) {
	c.currentURL = target
	c.lastNavAt = time.Now()
	c.navGeneration++
}

// beginLoadLocked marks target as the in-flight load. Caller holds mu.
func (c *Controller) beginLoadLocked(target string) {
	c.navigateLocked(target)
	c.inflightURL = target
	c.loading = true
	c.loadingSince = time.Now()
}

// requestLoadLocked decides the next navigation. It returns the URL to pass
// to SetURL now, or "" when the navigation must wait: either it is a
// duplicate of the loaded/in-flight target, or a load is already in flight
// (repeated SetURL calls cancel each other's loads in WebKitGTK and wedge
// the page in a never-finishing load). While loading, only the latest
// target is kept as pendingTarget and applied by finishLoadLocked.
// Caller holds mu.
func (c *Controller) requestLoadLocked(target string) string {
	if c.loading {
		if target == c.inflightURL {
			// Latest intent is the page already loading.
			c.pendingTarget = ""
			c.currentURL = target
			return ""
		}
		if target == c.pendingTarget {
			return ""
		}
		c.pendingTarget = target
		c.currentURL = target
		c.lastNavAt = time.Now()
		log.Printf("ytm: navigation %q coalesced behind in-flight load %q", target, c.inflightURL)
		return ""
	}
	if target == c.loadedURL && target != "" && (c.pendingAutoplay || time.Since(c.lastNavAt) < 3*time.Second) {
		return ""
	}
	c.beginLoadLocked(target)
	return target
}

// finishLoadLocked records a finished page load and returns the coalesced
// pending target to load next ("" when there is none). Caller holds mu.
func (c *Controller) finishLoadLocked() string {
	if c.inflightURL != "" {
		c.loadedURL = c.inflightURL
	}
	c.inflightURL = ""
	c.loading = false
	target := c.pendingTarget
	c.pendingTarget = ""
	if target == "" || target == c.loadedURL {
		return ""
	}
	c.beginLoadLocked(target)
	return target
}

// loadAfterPause pauses current playback, waits briefly for the media
// pipeline to tear down, then loads target. Navigating with load_uri
// while media is actively playing repeatedly wedged WebKitGTK page loads
// in the hidden window (load never finishes, probe dies, controls dead);
// navigations from a paused state load reliably.
func (c *Controller) loadAfterPause(target string) {
	c.mu.Lock()
	gen := c.navGeneration
	win := c.win
	c.mu.Unlock()
	if win == nil {
		return
	}
	c.exec(setPlayingJS(false, gen))
	time.Sleep(350 * time.Millisecond)
	c.mu.Lock()
	stillWin := c.win
	c.mu.Unlock()
	if stillWin != nil {
		stillWin.SetURL(target)
	}
}

// inPageNavigateJS switches tracks inside the loaded YouTube Music page:
// pause, click the target's anchor when present (SPA navigation, no page
// load, probe interval survives), otherwise fall back to a paused
// location load. A delayed check catches a click that did not switch.
func inPageNavigateJS(videoID, targetURL string) string {
	return fmt.Sprintf(`(function(){
  var vid=%q, full=%q;
  try{var v=document.querySelector('video'); if(v){v.pause();}}catch(e){}
  var found=false;
  try{
    var anchors=document.querySelectorAll('a[href*="watch?v="]');
    for(var i=0;i<anchors.length;i++){
      try{
        var u=new URL(anchors[i].href, location.href);
        if(u.searchParams.get('v')===vid){anchors[i].click(); found=true; break;}
      }catch(e){}
    }
  }catch(e){}
  if(!found){
    setTimeout(function(){try{location.href=full;}catch(e){}},350);
    return;
  }
  setTimeout(function(){
    try{
      var cur=''; try{cur=new URL(location.href).searchParams.get('v')||'';}catch(e){}
      var vd=''; try{var mp=document.querySelector('#movie_player'); if(mp&&mp.getVideoData){vd=(mp.getVideoData()||{}).video_id||'';}}catch(e){}
      if(cur!==vid && vd!==vid){try{location.href=full;}catch(e){}}
    }catch(e){}
  },2500);
})()`, videoID, targetURL)
}

// watchdog recovers a hidden page whose load never finishes or whose probe
// goes silent (both observed after rapid skip/shuffle clicks wedged
// WebKitGTK loads). Recovery escalates: a wedged load is first
// force-reloaded in place; if that load also wedges, the hidden window is
// recreated with a fresh web process. A silent probe is re-injected once
// and then force-reloaded.
func (c *Controller) watchdog() {
	for {
		time.Sleep(2 * time.Second)
		c.mu.Lock()
		win := c.win
		c.mu.Unlock()
		if win == nil {
			continue
		}
		now := time.Now()
		c.mu.Lock()
		if c.loading {
			if now.Sub(c.loadingSince) > 10*time.Second {
				c.wedgeStrikes++
				strikes := c.wedgeStrikes
				target := c.pendingTarget
				if target == "" {
					target = c.inflightURL
				}
				if target == "" {
					target = c.currentURL
				}
				inflight := c.inflightURL
				if strikes >= 2 {
					c.mu.Unlock()
					if target != "" {
						log.Printf("ytm: watchdog strike %d, recreating window for %q", strikes, target)
						c.recreateWindow(target)
					}
					continue
				}
				// First strike: force-reload the in-flight page and
				// keep any coalesced target for when it finishes.
				c.loadingSince = now
				c.mu.Unlock()
				log.Printf("ytm: watchdog force-reloading wedged load %q (strike %d)", inflight, strikes)
				win.ForceReload()
				continue
			}
			c.mu.Unlock()
			continue
		}
		stale := c.navigated && c.currentURL != "" && !c.lastMsgAt.IsZero() && now.Sub(c.lastMsgAt) > 12*time.Second
		if !stale {
			c.mu.Unlock()
			continue
		}
		if c.lastProbeNudge.IsZero() || now.Sub(c.lastProbeNudge) > 12*time.Second {
			if !c.lastProbeNudge.IsZero() && c.lastMsgAt.Before(c.lastProbeNudge) {
				// Already nudged once and still silent: force-reload.
				// If that wedged load also never finishes, the
				// loading branch above escalates to recreation.
				target := c.currentURL
				c.lastProbeNudge = now
				c.beginLoadLocked(target)
				c.mu.Unlock()
				log.Printf("ytm: watchdog force-reloading silent page %q", target)
				win.ForceReload()
				continue
			}
			c.lastProbeNudge = now
			c.mu.Unlock()
			log.Printf("ytm: watchdog re-injecting probe")
			win.ExecJS(c.injectJS)
			continue
		}
		c.mu.Unlock()
	}
}

// PlayPlaylist opens a playlist page briefly to scan its contents, then starts
// playback. If the scan never arrives, playback starts after a timeout.
func (c *Controller) PlayPlaylist(id string) error {
	if !playlistIDPattern.MatchString(id) {
		return fmt.Errorf("invalid playlist id")
	}
	if c.win == nil {
		return fmt.Errorf("YouTube Music window is not ready")
	}
	target := "https://music.youtube.com/playlist?list=" + url.QueryEscape(id)
	c.mu.Lock()
	if c.pendingPlaylist == id && c.currentURL == target {
		c.mu.Unlock()
		log.Printf("ytm: play playlist already pending %q, ignoring duplicate", id)
		return nil
	}
	if c.pendingPlaylist == id && time.Since(c.lastNavAt) < 3*time.Second {
		c.mu.Unlock()
		log.Printf("ytm: play playlist already navigating %q, ignoring duplicate", id)
		return nil
	}
	c.pendingPlaylist = id
	c.pendingAutoplay = true
	loadURL := c.requestLoadLocked(target)
	c.mu.Unlock()
	log.Printf("ytm: play playlist %q navigate=%v", id, loadURL != "")
	if loadURL != "" {
		c.loadAfterPause(loadURL)
	}

	go func(id string) {
		time.Sleep(8 * time.Second)
		watch := "https://music.youtube.com/watch?list=" + url.QueryEscape(id)
		c.mu.Lock()
		if c.pendingPlaylist != id {
			c.mu.Unlock()
			return
		}
		c.pendingPlaylist = ""
		c.pendingAutoplay = true
		loadURL := c.requestLoadLocked(watch)
		c.mu.Unlock()
		if loadURL != "" {
			c.loadAfterPause(loadURL)
		}
	}(id)
	return nil
}

// PlayVideo plays one video, optionally inside a playlist. When no load
// is in flight it navigates inside the loaded page (anchor click, SPA
// style) instead of reloading the whole webview: full loads via SetURL
// while media is playing routinely wedge in WebKitGTK, while in-page
// track switches keep the probe and player alive. The in-page script
// falls back to a paused full load when the target has no anchor in the
// DOM. While a load is in flight, the request coalesces onto it.
func (c *Controller) PlayVideo(videoID, playlistID string) error {
	if !videoIDPattern.MatchString(videoID) {
		return fmt.Errorf("invalid video id")
	}
	if playlistID != "" && !playlistIDPattern.MatchString(playlistID) {
		return fmt.Errorf("invalid playlist id")
	}
	if c.win == nil {
		return fmt.Errorf("YouTube Music window is not ready")
	}
	target := "https://music.youtube.com/watch?v=" + url.QueryEscape(videoID)
	if playlistID != "" {
		target += "&list=" + url.QueryEscape(playlistID)
	}
	c.mu.Lock()
	c.pendingPlaylist = ""
	c.pendingAutoplay = true
	c.lastAutoplayTry = time.Time{}
	if c.loading {
		loadURL := c.requestLoadLocked(target)
		c.mu.Unlock()
		log.Printf("ytm: play video %q list %q navigate=%v (coalesced-load)", videoID, playlistID, loadURL != "")
		if loadURL != "" {
			c.loadAfterPause(loadURL)
		}
		return nil
	}
	// Record intent without starting a load: the in-page script switches
	// the track (or falls back to a paused location load). The probe
	// keeps ticking either way, and the Go-level autoplay assurance
	// retries play until playback sustains.
	c.navigateLocked(target)
	c.mu.Unlock()
	log.Printf("ytm: play video %q list %q in-page", videoID, playlistID)
	c.exec(inPageNavigateJS(videoID, target))
	return nil
}

// PlayPlaylistDirect starts a playlist without rescanning its contents.
func (c *Controller) PlayPlaylistDirect(id string) error {
	if !playlistIDPattern.MatchString(id) {
		return fmt.Errorf("invalid playlist id")
	}
	if c.win == nil {
		return fmt.Errorf("YouTube Music window is not ready")
	}
	target := "https://music.youtube.com/watch?list=" + url.QueryEscape(id)
	c.mu.Lock()
	c.pendingPlaylist = ""
	c.pendingAutoplay = true
	loadURL := c.requestLoadLocked(target)
	c.mu.Unlock()
	log.Printf("ytm: play playlist direct %q navigate=%v", id, loadURL != "")
	if loadURL != "" {
		c.loadAfterPause(loadURL)
	}
	return nil
}

// seekJS sets the video position and reports whether the player accepted it.
func (c *Controller) seekJS(sec float64) string {
	return fmt.Sprintf(`(function(){
  var v=document.querySelector('video');
  if(!v){return;}
  if(!v.__greatlyricBound){
    v.addEventListener('seeked',function(){
      if(window.__greatlyricTick){window.__greatlyricTick('seeked');}
    },{once:true});
  }
  v.currentTime=%f;
  setTimeout(function(){
    try{
      window.webkit.messageHandlers.external.postMessage('greatlyric:%s:'+JSON.stringify({kind:'seek',requested:%f,actual:v.currentTime,seekPaused:v.paused}));
    }catch(e){}
  },400);
})()`, sec, c.token, sec)
}

func (c *Controller) exec(js string) {
	if c.win != nil {
		c.win.ExecJS(js)
	}
}

func setPlayingJS(want bool, generation uint64) string {
	wantJS := "false"
	if want {
		wantJS = "true"
	}
	return fmt.Sprintf(`(function(){
  var want=%s;
  var generation=%d;
  window.__greatlyricAutoplayGeneration=generation;
  if(window.__greatlyricAutoplayTimer){clearInterval(window.__greatlyricAutoplayTimer);window.__greatlyricAutoplayTimer=null;}
  var v=document.querySelector('video');
  function clickToggle(){
    var b=document.querySelector('#play-pause-button');
    if(b){(b.querySelector('button')||b).click();}
  }
  function report(){
    if(window.__greatlyricTick){window.__greatlyricTick('event');}
  }
  if(!v){clickToggle();setTimeout(report,50);return;}
  if(want){
    // A hidden WebView can report paused while a play() promise from a prior
    // navigation is still settling. Re-check after the promise so repeated
    // clicks converge on playing instead of toggling through the UI button.
    try{
      var p=v.play();
      if(p&&p.then){
        p.then(function(){
          if(window.__greatlyricAutoplayGeneration!==generation){return;}
          if(v.paused){try{v.play();}catch(e){clickToggle();}}
          report();
        }).catch(function(){
          if(window.__greatlyricAutoplayGeneration!==generation){return;}
          if(v.paused){clickToggle();}
          report();
        });
      } else {
        report();
      }
    }catch(e){clickToggle();setTimeout(report,50);}
  } else {
    v.pause();
    if(window.__greatlyricAutoplayGeneration===generation){report();}
  }
})()`, wantJS, generation)
}

func controlJS(action string) string {
	if action == "playpause" {
		// Kept for internal compatibility; PlayPause now routes through
		// SetPlayingFromSnapshot/setPlayingJS with an explicit desired state.
		return setPlayingJS(true, 0)
	}
	return fmt.Sprintf(`(function(){
  var sels={
    next:['ytmusic-player-bar yt-icon-button.next-button','.next-button'],
    prev:['ytmusic-player-bar yt-icon-button.previous-button','.previous-button']
  };
  var list=sels[%q]||[];
  for(var i=0;i<list.length;i++){
    var el=document.querySelector(list[i]);
    if(el){var b=el.querySelector?el.querySelector('button'):null;(b||el).click();return;}
  }
})()`, action)
}

// autoplayJSFor makes sure a track starts after we navigate to it. YouTube
// Music keeps the previous pause state across navigations, and a single early
// click gets undone when the new track finishes loading, so retry play() until
// the track is verifiably playing for a few consecutive checks. play() (unlike
// the toggle button) can never pause a track that already started. The
// generation guard stops this timer if the user manually pauses meanwhile.
func autoplayJS(generation uint64) string {
	return fmt.Sprintf(`(function () {
  var generation = %d;
  window.__greatlyricAutoplayGeneration = generation;
  if (window.__greatlyricAutoplayTimer) { clearInterval(window.__greatlyricAutoplayTimer); }
  var tries = 0;
  var stable = 0;
  var timer = setInterval(function () {
    if (window.__greatlyricAutoplayGeneration !== generation) { clearInterval(timer); return; }
    tries++;
    var v = document.querySelector('video');
    if (!v) {
      if (tries > 60) { clearInterval(timer); }
      return;
    }
    if (!v.paused) {
      // Only count as stable once playback actually advances: tracks
      // repeatedly report playing=true for a moment at position 0 and
      // then get paused by YouTube Music a few seconds in.
      if (v.currentTime > 0.3) {
        stable++;
        if (stable >= 4) { clearInterval(timer); }
      } else {
        stable = 0;
      }
      return;
    }
    stable = 0;
    if (v.duration > 0 && v.readyState >= 2) {
      try {
        var p = v.play();
        if (p && p.catch) {
          p.catch(function () {
            // Only the current navigation generation may use the toggle fallback.
            if (window.__greatlyricAutoplayGeneration !== generation) { return; }
            var b = document.querySelector('#play-pause-button');
            if (b && v.paused) { (b.querySelector('button') || b).click(); }
          });
        }
      } catch (e) {
        if (window.__greatlyricAutoplayGeneration === generation) {
          var b2 = document.querySelector('#play-pause-button');
          if (b2 && v.paused) { (b2.querySelector('button') || b2).click(); }
        }
      }
    }
    if (tries > 60) { clearInterval(timer); }
  }, 500);
  window.__greatlyricAutoplayTimer = timer;
})();`, generation)
}

// probeJS is injected into the YouTube Music page. It reads Media Session
// metadata and the <video> element, then posts compact JSON to Go. The page is
// untrusted, so every DOM access is guarded.
const probeJS = `(function () {
  var TOKEN = '__GL_TOKEN__';
  var post = function (payload) {
    try {
      window.webkit.messageHandlers.external.postMessage('greatlyric:' + TOKEN + ':' + JSON.stringify(payload));
    } catch (e) {}
  };
  if (window.__greatlyricProbe) {
    if (window.__greatlyricTick) { window.__greatlyricTick(); }
    return;
  }
  window.__greatlyricProbe = true;

  var first = function (selectors) {
    for (var i = 0; i < selectors.length; i++) {
      var el = document.querySelector(selectors[i]);
      if (el) { return selectors[i]; }
    }
    return '';
  };
  var playSels = ['#play-pause-button', 'ytmusic-player-bar #play-pause-button'];
  var nextSels = ['ytmusic-player-bar yt-icon-button.next-button', '.next-button'];
  var prevSels = ['ytmusic-player-bar yt-icon-button.previous-button', '.previous-button'];

  var bindVideo = function (v) {
    if (!v || v.__greatlyricBound) { return; }
    v.__greatlyricBound = true;
    v.addEventListener('seeked', function () { window.__greatlyricTick('seeked'); });
    v.addEventListener('play', function () { window.__greatlyricTick('event'); });
    v.addEventListener('pause', function () { window.__greatlyricTick('event'); });
    v.addEventListener('playing', function () { window.__greatlyricTick('event'); });
  };

  window.__greatlyricTick = function (kind) {
    var v = document.querySelector('video');
    bindVideo(v);
    var ms = navigator.mediaSession;
    var md = ms && ms.metadata;
    var art = null;
    if (md && md.artwork && md.artwork.length) {
      art = md.artwork[md.artwork.length - 1].src;
    }
    post({
      kind: kind || '',
      title: md ? md.title : null,
      artist: md ? md.artist : null,
      album: md ? md.album : null,
      cover: art,
      videoId: (function () {
        var fromUrl = function (raw) {
          try {
            var u = new URL(raw, location.href);
            return u.searchParams.get('v') || '';
          } catch (e) { return ''; }
        };
        var id = fromUrl(location.href);
        if (id) { return id; }
        try {
          var mp = document.querySelector('#movie_player') || document.querySelector('ytmusic-player #movie_player');
          if (mp && typeof mp.getVideoData === 'function') {
            var vd = mp.getVideoData();
            if (vd && vd.video_id) { return vd.video_id; }
          }
        } catch (e) {}
        var anchor = document.querySelector('ytmusic-player-bar a#thumbnail[href*="watch"]') ||
          document.querySelector('ytmusic-player-bar .title a[href*="watch"]') ||
          document.querySelector('ytmusic-player-bar a[href*="watch"]');
        if (anchor) { return fromUrl(anchor.href); }
        return '';
      })(),
      href: location.href,
      durationSec: v ? v.duration : 0,
      positionSec: v ? v.currentTime : 0,
      playing: v ? !v.paused : false,
      selectors: { play: first(playSels), next: first(nextSels), prev: first(prevSels) },
      ts: Date.now()
    });
  };
  window.__greatlyricTick();
  setInterval(window.__greatlyricTick, 500);

  var parseDuration = function (raw) {
    if (!raw) { return 0; }
    var parts = String(raw).trim().split(':').map(Number);
    var sec = 0;
    for (var i = 0; i < parts.length; i++) { sec = sec * 60 + (parts[i] || 0); }
    return sec;
  };
  var scanTries = 0;
  var collectTexts = function (node, out, depth) {
    if (!node || depth > 30) { return; }
    if (Array.isArray(node)) {
      for (var i = 0; i < node.length; i++) { collectTexts(node[i], out, depth + 1); }
      return;
    }
    if (typeof node !== 'object') { return; }
    if (typeof node.text === 'string') { out.push(node.text); }
    for (var k in node) {
      if (k !== 'text') { collectTexts(node[k], out, depth + 1); }
    }
  };
  var colText = function (col) {
    try {
      var rend = col.musicResponsiveListItemFlexColumnRenderer;
      if (rend && rend.text) {
        if (typeof rend.text.simpleText === 'string' && rend.text.simpleText) { return rend.text.simpleText.trim(); }
        if (rend.text.runs && rend.text.runs.length) {
          var joined = '';
          for (var i = 0; i < rend.text.runs.length; i++) { joined += rend.text.runs[i].text || ''; }
          return joined.trim();
        }
      }
    } catch (e) {}
    var texts = [];
    collectTexts(col, texts, 0);
    return texts.join('').trim();
  };
  var colDuration = function (col) {
    try {
      var t = col.musicResponsiveListItemFixedColumnRenderer.text;
      if (t) {
        if (typeof t.simpleText === 'string' && t.simpleText) { return parseDuration(t.simpleText); }
        if (t.runs && t.runs.length) {
          var s = '';
          for (var i = 0; i < t.runs.length; i++) { s += t.runs[i].text || ''; }
          if (s) { return parseDuration(s); }
        }
      }
    } catch (e) {}
    try {
      var m = JSON.stringify(col).match(/\d{1,2}:\d{2}(:\d{2})?/g);
      if (m && m.length) { return parseDuration(m[m.length - 1]); }
    } catch (e) {}
    return 0;
  };
  // The playlist page embeds ytInitialData with title runs, byline runs and
  // fixed-column duration text. That structured data is complete before the
  // columns finish hydrating in the DOM, so prefer it on /playlist pages and
  // fill any gaps from the DOM scan below.
  var initialItems = function () {
    try {
      var data = null;
      try {
        if (typeof window !== 'undefined' && window.ytInitialData) { data = window.ytInitialData; }
      } catch (e) {}
      if (!data) {
        var raw = '';
        var scripts = document.querySelectorAll('script');
        for (var s = 0; s < scripts.length; s++) {
          var t = scripts[s].textContent || '';
          if (t.indexOf('var ytInitialData =') === 0) { raw = t; break; }
        }
        if (!raw) { return []; }
        data = JSON.parse(raw.slice(raw.indexOf('{'), raw.lastIndexOf('}') + 1));
      }
      var found = [];
      var walk = function (node, depth) {
        if (!node || depth > 40) { return; }
        if (Array.isArray(node)) {
          for (var i = 0; i < node.length; i++) { walk(node[i], depth + 1); }
          return;
        }
        if (typeof node !== 'object') { return; }
        var r = node.musicResponsiveListItemRenderer;
        if (r) {
          var flex = r.flexColumns || [];
          var vid = '';
          try { vid = r.playlistItemData.videoId || ''; } catch (e) {}
          if (!vid) { try { vid = r.navigationEndpoint.watchEndpoint.videoId || ''; } catch (e) {} }
          var artist = flex.length > 1 ? colText(flex[1]) : '';
          found.push({
            videoId: vid,
            title: flex.length ? colText(flex[0]) : '',
            artist: artist.replace(/^\s*•\s*|\s*•\s*$/g, ''),
            durationSec: (r.fixedColumns && r.fixedColumns.length) ? colDuration(r.fixedColumns[0]) : 0
          });
          return;
        }
        for (var k in node) { walk(node[k], depth + 1); }
      };
      walk(data, 0);
      return found;
    } catch (e) { return []; }
  };
  var domScan = function (listID) {
    var els = document.querySelectorAll('ytmusic-playlist-panel-video-renderer');
    if (!els.length) { els = document.querySelectorAll('ytmusic-responsive-list-item-renderer'); }
    var items = [];
    if (!els.length) { return { items: items, listId: listID }; }
    for (var i = 0; i < els.length && i < 500; i++) {
      var el = els[i];
      var a = el.querySelector('a#thumbnail[href*="watch"], a[href*="watch"]');
      var vid = '';
      if (a) {
        try {
          var u = new URL(a.href, location.href);
          vid = u.searchParams.get('v') || '';
          if (!listID) { listID = u.searchParams.get('list') || ''; }
        } catch (e) {}
      }
      var titleEl = el.querySelector('#song-title, yt-formatted-string.title, .title, .title-column yt-formatted-string');
      // Artist names are channel links in the byline column; the old
      // #byline-only selector came up empty on the current layout.
      var artist = '';
      var artistLinks = el.querySelectorAll('a[href*="/channel/"]');
      var seen = {};
      for (var j = 0; j < artistLinks.length; j++) {
        var name = (artistLinks[j].textContent || '').trim();
        if (name && !seen[name]) { seen[name] = true; artist = artist ? artist + ' • ' + name : name; }
      }
      if (!artist) {
        var bylineEl = el.querySelector('#byline, yt-formatted-string.byline, .byline, .byline-column yt-formatted-string');
        artist = bylineEl ? bylineEl.textContent.trim() : '';
      }
      // Duration is a leaf text like 3:39; class names for the column have
      // changed before, so match the text shape instead.
      var durText = '';
      var leaves = el.querySelectorAll('yt-formatted-string, span');
      for (var m = 0; m < leaves.length; m++) {
        if (leaves[m].children.length === 0) {
          var tx = (leaves[m].textContent || '').trim();
          if (/^\d{1,2}:\d{2}(:\d{2})?$/.test(tx)) { durText = tx; }
        }
      }
      if (!durText) {
        var foundTimes = (el.textContent || '').match(/\d{1,2}:\d{2}(:\d{2})?/g);
        durText = foundTimes ? foundTimes[foundTimes.length - 1] : '';
      }
      items.push({
        videoId: vid,
        title: titleEl ? titleEl.textContent.trim() : '',
        artist: artist,
        durationSec: parseDuration(durText)
      });
    }
    return { items: items, listId: listID };
  };
  var scanPlaylist = function () {
    scanTries++;
    var listID = '';
    var onPlaylistPage = false;
    try {
      var here = new URL(location.href);
      listID = here.searchParams.get('list') || '';
      onPlaylistPage = here.pathname.indexOf('/playlist') >= 0;
    } catch (e) {}
    var dom = domScan(listID);
    listID = dom.listId || listID;
    var items = onPlaylistPage ? initialItems() : [];
    var initCount = items.length;
    if (items.length && dom.items.length) {
      var byVid = {};
      for (var a = 0; a < dom.items.length; a++) {
        if (dom.items[a].videoId && !byVid[dom.items[a].videoId]) { byVid[dom.items[a].videoId] = dom.items[a]; }
      }
      for (var b = 0; b < items.length; b++) {
        var d = byVid[items[b].videoId];
        if (d) {
          if (!items[b].artist) { items[b].artist = d.artist; }
          if (!items[b].durationSec) { items[b].durationSec = d.durationSec; }
          if (!items[b].title) { items[b].title = d.title; }
        }
      }
    } else if (!items.length) {
      items = dom.items;
    }
    if (!items.length) {
      if (scanTries === 4) { post({ kind: 'playlist', playlistId: listID, items: [] }); }
      return;
    }
    if (scanTries === 1) {
      var f = items[0];
      var d0 = dom.items.length ? dom.items[0] : { artist: '', durationSec: 0 };
      post({ kind: 'diag', album: 'init=' + initCount + ' dom=' + dom.items.length + ' title=' + (f ? f.title : '') + ' artist=' + (f ? f.artist : '') + ' dur=' + (f ? f.durationSec : 0) + ' domArtist=' + (d0.artist || '') + ' domDur=' + (d0.durationSec || 0) });
    }
    post({ kind: 'playlist', playlistId: listID, items: items });
  };
  setTimeout(scanPlaylist, 1500);
  setTimeout(scanPlaylist, 3500);
  setInterval(scanPlaylist, 5000);
})();`
