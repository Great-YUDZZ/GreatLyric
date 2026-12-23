package lyrics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	DefaultBaseURL   = "https://lrclib.net"
	DefaultUserAgent = "GreatLyric/0.1.0 (https://github.com/Great-YUDZZ/GreatLyric)"
	maxResponseBytes = 2 << 20
)

var errNotFound = errors.New("lyrics not found")

// Client talks to LRCLIB and optionally caches results.
type Client struct {
	HTTP      *http.Client
	BaseURL   string
	UserAgent string
	Cache     *Cache
}

// ID implements Provider.
func (c *Client) ID() string { return "lrclib" }

// Fetch implements Provider: it looks up lyrics without touching the cache.
func (c *Client) Fetch(ctx context.Context, track Track) (Result, error) {
	return c.lookup(ctx, track)
}

func NewClient(cache *Cache) *Client {
	return &Client{
		HTTP:      &http.Client{Timeout: 15 * time.Second},
		BaseURL:   DefaultBaseURL,
		UserAgent: DefaultUserAgent,
		Cache:     cache,
	}
}

// lrclibRecord mirrors the fields we use from LRCLIB responses.
type lrclibRecord struct {
	ID           int64   `json:"id"`
	TrackName    string  `json:"trackName"`
	ArtistName   string  `json:"artistName"`
	AlbumName    string  `json:"albumName"`
	Duration     float64 `json:"duration"`
	Instrumental bool    `json:"instrumental"`
	PlainLyrics  string  `json:"plainLyrics"`
	SyncedLyrics string  `json:"syncedLyrics"`
}

// Lookup returns lyrics for a track, using the cache when possible.
func (c *Client) Lookup(ctx context.Context, t Track) (Result, error) {
	if c.Cache != nil {
		if r, ok := c.Cache.Get(t); ok {
			return r, nil
		}
	}
	r, err := c.lookup(ctx, t)
	if err != nil {
		return Result{}, err
	}
	if c.Cache != nil {
		_ = c.Cache.Put(t, r)
	}
	return r, nil
}

func (c *Client) lookup(ctx context.Context, t Track) (Result, error) {
	artist := CleanArtist(t.Artist)
	titles := []string{t.Title}
	if cleaned := CleanTitle(t.Title); cleaned != "" && cleaned != t.Title {
		titles = append(titles, cleaned)
	}

	for _, title := range titles {
		rec, err := c.get(ctx, title, artist, t.Album, t.DurationSec)
		if err == nil {
			return toResult(rec), nil
		}
		if !errors.Is(err, errNotFound) {
			return Result{}, err
		}
	}
	for _, title := range titles {
		rec, err := c.search(ctx, title, artist, t.DurationSec)
		if err == nil {
			return toResult(rec), nil
		}
		if !errors.Is(err, errNotFound) {
			return Result{}, err
		}
	}
	return Result{Status: StatusNotFound}, nil
}

func (c *Client) get(ctx context.Context, title, artist, album string, duration float64) (lrclibRecord, error) {
	q := url.Values{}
	q.Set("track_name", title)
	q.Set("artist_name", artist)
	if album != "" {
		q.Set("album_name", album)
	}
	if duration > 0 {
		q.Set("duration", strconv.Itoa(int(math.Round(duration))))
	}
	var rec lrclibRecord
	if err := c.getJSON(ctx, "/api/get?"+q.Encode(), &rec); err != nil {
		return lrclibRecord{}, err
	}
	return rec, nil
}

// search asks LRCLIB for candidates and picks the one with synced lyrics whose
// duration is closest to the track we are playing.
func (c *Client) search(ctx context.Context, title, artist string, duration float64) (lrclibRecord, error) {
	q := url.Values{}
	q.Set("track_name", title)
	q.Set("artist_name", artist)
	var recs []lrclibRecord
	if err := c.getJSON(ctx, "/api/search?"+q.Encode(), &recs); err != nil {
		return lrclibRecord{}, err
	}
	best := -1
	bestScore := math.MaxFloat64
	for i, rec := range recs {
		if strings.TrimSpace(rec.SyncedLyrics) == "" {
			continue
		}
		score := math.Abs(rec.Duration - duration)
		if duration <= 0 {
			score = 0
		}
		if score < bestScore {
			best, bestScore = i, score
		}
	}
	if best < 0 {
		return lrclibRecord{}, errNotFound
	}
	return recs[best], nil
}

func (c *Client) getJSON(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(c.BaseURL, "/")+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", c.UserAgent)
	req.Header.Set("Accept", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return errNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("lrclib: %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	return json.NewDecoder(io.LimitReader(resp.Body, maxResponseBytes)).Decode(out)
}

func toResult(rec lrclibRecord) Result {
	r := Result{Source: fmt.Sprintf("lrclib:%d", rec.ID)}
	if lines := ParseLRC(rec.SyncedLyrics); len(lines) > 0 {
		if IsInstrumentalLines(lines) {
			r.Status = StatusInstrumental
			return r
		}
		r.Status = StatusSynced
		r.Synced = lines
		return r
	}
	if plain := strings.TrimSpace(rec.PlainLyrics); plain != "" {
		if IsInstrumentalText(plain) {
			r.Status = StatusInstrumental
			return r
		}
		r.Status = StatusPlainOnly
		r.Plain = plain
		return r
	}
	r.Status = StatusNotFound
	return r
}
