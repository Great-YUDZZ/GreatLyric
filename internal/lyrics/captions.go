package lyrics

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
)

// CaptionsProvider downloads YouTube timedtext captions. URL resolves the
// timedtext base URL from the hidden YouTube Music window.
type CaptionsProvider struct {
	URL  func(ctx context.Context) (string, error)
	HTTP *http.Client
}

func (p *CaptionsProvider) ID() string { return "youtube" }

type captionsJSON struct {
	Events []struct {
		TStartMs float64 `json:"tStartMs"`
		Segs     []struct {
			UTF8      string   `json:"utf8"`
			TOffsetMs *float64 `json:"tOffsetMs"`
		} `json:"segs"`
	} `json:"events"`
}

func (p *CaptionsProvider) Fetch(ctx context.Context, track Track) (Result, error) {
	if p.URL == nil {
		return Result{Status: StatusNotFound}, nil
	}
	base, err := p.URL(ctx)
	if err != nil || strings.TrimSpace(base) == "" {
		return Result{Status: StatusNotFound}, nil
	}
	sep := "?"
	if strings.Contains(base, "?") {
		sep = "&"
	}

	client := p.HTTP
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+sep+"fmt=json3", nil)
	if err != nil {
		return Result{}, err
	}
	req.Header.Set("User-Agent", DefaultUserAgent)
	resp, err := client.Do(req)
	if err != nil {
		return Result{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Result{Status: StatusNotFound}, nil
	}
	var doc captionsJSON
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBytes)).Decode(&doc); err != nil {
		return Result{}, fmt.Errorf("captions: %w", err)
	}

	var lines []Line
	lastText := ""
	for _, ev := range doc.Events {
		var text strings.Builder
		var words []Word
		for _, seg := range ev.Segs {
			text.WriteString(seg.UTF8)
			if seg.TOffsetMs != nil {
				words = append(words, Word{Text: seg.UTF8, StartSec: ev.TStartMs/1000 + *seg.TOffsetMs/1000})
			}
		}
		t := strings.TrimSpace(text.String())
		if t == "" || t == lastText {
			continue
		}
		lastText = t
		line := Line{TimeSec: ev.TStartMs / 1000, Text: t}
		if len(words) > 0 {
			for i := range words {
				if i+1 < len(words) {
					words[i].EndSec = words[i+1].StartSec
				}
			}
			line.Words = words
		}
		lines = append(lines, line)
	}
	if len(lines) == 0 {
		return Result{Status: StatusNotFound}, nil
	}
	sort.SliceStable(lines, func(i, j int) bool { return lines[i].TimeSec < lines[j].TimeSec })
	finalizeTimings(lines)
	if IsInstrumentalLines(lines) {
		return Result{Status: StatusInstrumental, Source: "youtube"}, nil
	}
	return Result{Status: StatusSynced, Synced: lines, Source: "youtube"}, nil
}
