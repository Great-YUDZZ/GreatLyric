// Package google handles the OAuth flow and the YouTube Data API calls used to
// list the playlists of the signed-in account. Credentials and tokens live
// outside the repository.
package google

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/oauth2"
)

const youtubeReadonlyScope = "https://www.googleapis.com/auth/youtube.readonly"

// Endpoint is Google's OAuth 2.0 endpoint.
var Endpoint = oauth2.Endpoint{
	AuthURL:  "https://accounts.google.com/o/oauth2/v2/auth",
	TokenURL: "https://oauth2.googleapis.com/token",
}

// Credentials is the OAuth desktop client pair from Google Cloud Console.
type Credentials struct {
	ClientID     string `json:"clientId"`
	ClientSecret string `json:"clientSecret"`
}

// LoadCredentials reads the desktop client credentials. Environment variables
// GREATLYRIC_GOOGLE_CLIENT_ID and GREATLYRIC_GOOGLE_CLIENT_SECRET win when set.
func LoadCredentials(path string) (Credentials, error) {
	var c Credentials
	if id := strings.TrimSpace(os.Getenv("GREATLYRIC_GOOGLE_CLIENT_ID")); id != "" {
		c.ClientID = id
		c.ClientSecret = os.Getenv("GREATLYRIC_GOOGLE_CLIENT_SECRET")
		return c, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return c, fmt.Errorf("kredensial Google belum ada di %s", path)
	}
	if err := json.Unmarshal(data, &c); err != nil {
		return c, fmt.Errorf("kredensial Google tidak valid: %w", err)
	}
	if c.ClientID == "" {
		return c, errors.New("clientId kosong")
	}
	return c, nil
}

// TokenStore persists the OAuth token with owner-only permissions.
type TokenStore struct {
	path string
	mu   sync.Mutex
}

func NewTokenStore(path string) *TokenStore {
	return &TokenStore{path: path}
}

func (t *TokenStore) Load() (*oauth2.Token, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	data, err := os.ReadFile(t.path)
	if err != nil {
		return nil, err
	}
	var tok oauth2.Token
	if err := json.Unmarshal(data, &tok); err != nil {
		return nil, err
	}
	return &tok, nil
}

func (t *TokenStore) Save(tok *oauth2.Token) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.saveLocked(tok)
}

func (t *TokenStore) saveLocked(tok *oauth2.Token) error {
	if err := os.MkdirAll(filepath.Dir(t.path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(tok, "", "  ")
	if err != nil {
		return err
	}
	tmp := t.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, t.path)
}

// Manager owns the OAuth config and the API client.
type Manager struct {
	creds  Credentials
	tokens *TokenStore
	cfg    *oauth2.Config

	// Test seams.
	HTTPClient *http.Client
	APIBaseURL string
}

func NewManager(creds Credentials, tokens *TokenStore) *Manager {
	return &Manager{
		creds:  creds,
		tokens: tokens,
		cfg: &oauth2.Config{
			ClientID:     creds.ClientID,
			ClientSecret: creds.ClientSecret,
			Endpoint:     Endpoint,
			Scopes:       []string{youtubeReadonlyScope},
		},
		APIBaseURL: "https://www.googleapis.com/youtube/v3",
	}
}

// Authorized reports whether a stored token exists.
func (m *Manager) Authorized() bool {
	if m.HTTPClient != nil {
		return true // injected client (tests) is already authenticated by construction
	}
	if m.tokens == nil {
		return false
	}
	tok, err := m.tokens.Load()
	return err == nil && tok != nil && (tok.RefreshToken != "" || tok.AccessToken != "")
}

// Authorize runs the loopback OAuth flow in the system browser and stores the
// resulting token.
func (m *Manager) Authorize(ctx context.Context) error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port

	cfg := *m.cfg
	cfg.RedirectURL = fmt.Sprintf("http://127.0.0.1:%d/oauth2callback", port)

	state := randomString(16)
	verifier := oauth2.GenerateVerifier()
	authURL := cfg.AuthCodeURL(state,
		oauth2.AccessTypeOffline,
		oauth2.S256ChallengeOption(verifier),
		oauth2.SetAuthURLParam("prompt", "consent"),
	)

	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("/oauth2callback", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("state") != state {
			http.Error(w, "state tidak cocok", http.StatusBadRequest)
			errCh <- errors.New("state tidak cocok")
			return
		}
		if e := q.Get("error"); e != "" {
			http.Error(w, e, http.StatusBadRequest)
			errCh <- fmt.Errorf("oauth: %s", e)
			return
		}
		code := q.Get("code")
		if code == "" {
			http.Error(w, "code kosong", http.StatusBadRequest)
			errCh <- errors.New("code kosong")
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, `<!doctype html><html><body style="margin:0;height:100vh;display:grid;place-items:center;background:#141019;color:#fff;font-family:sans-serif"><div style="text-align:center"><h2>GreatLyric terhubung</h2><p>Kamu bisa menutup tab ini dan kembali ke aplikasi.</p></div></body></html>`)
		codeCh <- code
	})
	srv := &http.Server{Handler: mux}
	go func() { _ = srv.Serve(ln) }()
	defer func() { _ = srv.Shutdown(context.Background()) }()

	if err := openBrowser(authURL); err != nil {
		return fmt.Errorf("tidak bisa membuka browser: %w", err)
	}

	select {
	case code := <-codeCh:
		tok, err := cfg.Exchange(ctx, code, oauth2.VerifierOption(verifier))
		if err != nil {
			return err
		}
		return m.tokens.Save(tok)
	case err := <-errCh:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func openBrowser(target string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", target).Start()
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", target).Start()
	default:
		return exec.Command("xdg-open", target).Start()
	}
}

func randomString(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "state"
	}
	return hex.EncodeToString(b)
}

// persistSource saves refreshed tokens back to disk.
type persistSource struct {
	base   oauth2.TokenSource
	tokens *TokenStore
	last   *oauth2.Token
}

func (p *persistSource) Token() (*oauth2.Token, error) {
	tok, err := p.base.Token()
	if err != nil {
		return nil, err
	}
	if p.last == nil || tok.AccessToken != p.last.AccessToken {
		_ = p.tokens.Save(tok)
		p.last = tok
	}
	return tok, nil
}

func (m *Manager) client(ctx context.Context) (*http.Client, error) {
	if m.HTTPClient != nil {
		return m.HTTPClient, nil
	}
	tok, err := m.tokens.Load()
	if err != nil {
		return nil, errors.New("belum terhubung ke akun Google")
	}
	src := &persistSource{base: m.cfg.TokenSource(ctx, tok), tokens: m.tokens, last: tok}
	return oauth2.NewClient(ctx, src), nil
}

// PlaylistSummary is one playlist of the signed-in account.
type PlaylistSummary struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	ItemCount   int      `json:"itemCount"`
	CoverURL    string   `json:"coverUrl"`
	ItemCovers  []string `json:"itemCovers"`
}

type thumb struct {
	URL string `json:"url"`
}

type playlistsResponse struct {
	NextPageToken string `json:"nextPageToken"`
	Items         []struct {
		ID      string `json:"id"`
		Snippet struct {
			Title       string `json:"title"`
			Description string `json:"description"`
			Thumbnails  struct {
				Default thumb `json:"default"`
				Medium  thumb `json:"medium"`
				High    thumb `json:"high"`
			} `json:"thumbnails"`
		} `json:"snippet"`
		ContentDetails struct {
			ItemCount int `json:"itemCount"`
		} `json:"contentDetails"`
	} `json:"items"`
}

// ListAccountPlaylists returns every playlist of the signed-in account.
func (m *Manager) ListAccountPlaylists(ctx context.Context) ([]PlaylistSummary, error) {
	client, err := m.client(ctx)
	if err != nil {
		return nil, err
	}
	var out []PlaylistSummary
	pageToken := ""
	for {
		q := url.Values{}
		q.Set("part", "snippet,contentDetails")
		q.Set("mine", "true")
		q.Set("maxResults", "50")
		if pageToken != "" {
			q.Set("pageToken", pageToken)
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(m.APIBaseURL, "/")+"/playlists?"+q.Encode(), nil)
		if err != nil {
			return nil, err
		}
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		var page playlistsResponse
		decodeErr := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&page)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("youtube api: %s", resp.Status)
		}
		if decodeErr != nil {
			return nil, decodeErr
		}
		for _, it := range page.Items {
			cover := it.Snippet.Thumbnails.High.URL
			if cover == "" {
				cover = it.Snippet.Thumbnails.Medium.URL
			}
			if cover == "" {
				cover = it.Snippet.Thumbnails.Default.URL
			}
			out = append(out, PlaylistSummary{
				ID:          it.ID,
				Title:       it.Snippet.Title,
				Description: it.Snippet.Description,
				ItemCount:   it.ContentDetails.ItemCount,
				CoverURL:    cover,
			})
		}
		if page.NextPageToken == "" {
			break
		}
		pageToken = page.NextPageToken
	}

	// YouTube Music draws a 2x2 mosaic of the first tracks for generated
	// covers, while the API returns one thumbnail. Fetch the first items so
	// the UI can rebuild the same mosaic.
	sem := make(chan struct{}, 6)
	var wg sync.WaitGroup
	for i := range out {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			out[i].ItemCovers = m.firstItemCovers(ctx, client, out[i].ID)
		}(i)
	}
	wg.Wait()
	return out, nil
}

type playlistItemsResponse struct {
	Items []struct {
		Snippet struct {
			Thumbnails struct {
				Default thumb `json:"default"`
				Medium  thumb `json:"medium"`
			} `json:"thumbnails"`
		} `json:"snippet"`
	} `json:"items"`
}

// firstItemCovers returns up to four thumbnails of the playlist's first tracks.
func (m *Manager) firstItemCovers(ctx context.Context, client *http.Client, playlistID string) []string {
	q := url.Values{}
	q.Set("part", "snippet")
	q.Set("playlistId", playlistID)
	q.Set("maxResults", "4")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(m.APIBaseURL, "/")+"/playlistItems?"+q.Encode(), nil)
	if err != nil {
		return nil
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	var page playlistItemsResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&page); err != nil {
		return nil
	}
	var out []string
	for _, it := range page.Items {
		u := it.Snippet.Thumbnails.Medium.URL
		if u == "" {
			u = it.Snippet.Thumbnails.Default.URL
		}
		if u != "" {
			out = append(out, u)
		}
	}
	return out
}

// PlaylistItemDetail is one track of a playlist as reported by the YouTube
// Data API. DurationSec comes from the videos endpoint (ISO 8601
// contentDetails.duration); the playlistItems endpoint does not carry it.
type PlaylistItemDetail struct {
	VideoID     string  `json:"videoId"`
	Title       string  `json:"title"`
	Artist      string  `json:"artist"`
	DurationSec float64 `json:"durationSec"`
}

type playlistItemsDetailResponse struct {
	NextPageToken string `json:"nextPageToken"`
	Items         []struct {
		Snippet struct {
			Title                  string `json:"title"`
			ChannelTitle           string `json:"channelTitle"`
			VideoOwnerChannelTitle string `json:"videoOwnerChannelTitle"`
			ResourceID             struct {
				VideoID string `json:"videoId"`
			} `json:"resourceId"`
		} `json:"snippet"`
	} `json:"items"`
}

type videosResponse struct {
	Items []struct {
		ID      string `json:"id"`
		Snippet struct {
			Title        string `json:"title"`
			ChannelTitle string `json:"channelTitle"`
		} `json:"snippet"`
		ContentDetails struct {
			Duration string `json:"duration"`
		} `json:"contentDetails"`
	} `json:"items"`
}

// getJSON performs one authenticated API GET and decodes the JSON body.
func (m *Manager) getJSON(ctx context.Context, client *http.Client, path string, q url.Values, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(m.APIBaseURL, "/")+path+"?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("youtube api: %s", resp.Status)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(out)
}

// maxPlaylistItems bounds one enrichment fetch. Generated radio/mix
// playlists (RDAMVM...) paginate effectively forever; without a cap a
// single enrichment pulled in thousands of tracks and burned API quota.
const maxPlaylistItems = 500

// ListPlaylistItems returns the ordered tracks of one playlist with artist
// and duration filled from the videos endpoint. The DOM scan of YouTube
// Music frequently arrives before the byline/duration columns hydrate, so
// these API values backfill the scanned contents.
func (m *Manager) ListPlaylistItems(ctx context.Context, playlistID string) ([]PlaylistItemDetail, error) {
	client, err := m.client(ctx)
	if err != nil {
		return nil, err
	}
	var items []PlaylistItemDetail
	seen := map[string]bool{}
	var ids []string
	pageToken := ""
	for {
		q := url.Values{}
		q.Set("part", "snippet")
		q.Set("playlistId", playlistID)
		q.Set("maxResults", "50")
		if pageToken != "" {
			q.Set("pageToken", pageToken)
		}
		var page playlistItemsDetailResponse
		if err := m.getJSON(ctx, client, "/playlistItems", q, &page); err != nil {
			return nil, err
		}
		for _, it := range page.Items {
			vid := it.Snippet.ResourceID.VideoID
			if vid == "" {
				continue
			}
			artist := it.Snippet.VideoOwnerChannelTitle
			if artist == "" {
				artist = it.Snippet.ChannelTitle
			}
			items = append(items, PlaylistItemDetail{
				VideoID: vid,
				Title:   it.Snippet.Title,
				Artist:  artist,
			})
			if !seen[vid] {
				seen[vid] = true
				ids = append(ids, vid)
			}
		}
		if len(items) >= maxPlaylistItems {
			items = items[:maxPlaylistItems]
			break
		}
		if page.NextPageToken == "" {
			break
		}
		pageToken = page.NextPageToken
	}
	if len(ids) > maxPlaylistItems {
		ids = ids[:maxPlaylistItems]
	}

	details := m.videoDetails(ctx, client, ids)
	for i := range items {
		d, ok := details[items[i].VideoID]
		if !ok {
			continue
		}
		if d.DurationSec > 0 {
			items[i].DurationSec = d.DurationSec
		}
		if items[i].Artist == "" {
			items[i].Artist = d.Artist
		}
		if items[i].Title == "" {
			items[i].Title = d.Title
		}
	}
	return items, nil
}

// videoDetails batches the videos endpoint (50 ids per call) for durations
// and channel titles. A failed batch is skipped so partial metadata still
// fills what it can.
func (m *Manager) videoDetails(ctx context.Context, client *http.Client, ids []string) map[string]PlaylistItemDetail {
	out := map[string]PlaylistItemDetail{}
	for start := 0; start < len(ids); start += 50 {
		end := start + 50
		if end > len(ids) {
			end = len(ids)
		}
		q := url.Values{}
		q.Set("part", "snippet,contentDetails")
		q.Set("id", strings.Join(ids[start:end], ","))
		var page videosResponse
		if err := m.getJSON(ctx, client, "/videos", q, &page); err != nil {
			continue
		}
		for _, it := range page.Items {
			out[it.ID] = PlaylistItemDetail{
				VideoID:     it.ID,
				Title:       it.Snippet.Title,
				Artist:      it.Snippet.ChannelTitle,
				DurationSec: parseISO8601Duration(it.ContentDetails.Duration),
			}
		}
	}
	return out
}

// parseISO8601Duration parses YouTube durations such as PT3M39S, PT1H2M3S
// or P1DT2H15M. Unparseable input yields 0.
func parseISO8601Duration(s string) float64 {
	s = strings.TrimSpace(strings.ToUpper(s))
	if !strings.HasPrefix(s, "P") {
		return 0
	}
	body := s[1:]
	daysPart, timePart := body, ""
	if i := strings.IndexByte(body, 'T'); i >= 0 {
		daysPart, timePart = body[:i], body[i+1:]
	}
	var total float64
	scan := func(part string, unitDays, unitHours, unitMins, unitSecs float64) {
		num := ""
		flush := func(unit float64) {
			if num == "" || unit == 0 {
				num = ""
				return
			}
			n, err := strconv.Atoi(num)
			if err == nil {
				total += float64(n) * unit
			}
			num = ""
		}
		for _, r := range part {
			switch {
			case r >= '0' && r <= '9':
				num += string(r)
			case r == 'W':
				flush(unitDays * 7)
			case r == 'D':
				flush(unitDays)
			case r == 'H':
				flush(unitHours)
			case r == 'M':
				flush(unitMins)
			case r == 'S':
				flush(unitSecs)
			default:
				num = ""
			}
		}
	}
	scan(daysPart, 86400, 0, 0, 0)
	scan(timePart, 0, 3600, 60, 1)
	return total
}
