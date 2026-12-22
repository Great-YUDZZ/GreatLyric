package lyrics

import "time"

// Line is one timestamped lyric line.
type Line struct {
	TimeSec float64 `json:"timeSec"`
	Text    string  `json:"text"`
}

// Status describes what kind of lyrics we managed to get.
type Status string

const (
	StatusSynced    Status = "synced"
	StatusPlainOnly Status = "plain_only"
	StatusNotFound  Status = "not_found"
)

// Track identifies the song whose lyrics we want.
type Track struct {
	Title       string
	Artist      string
	Album       string
	DurationSec float64
}

// Result is the outcome of a lyrics lookup, cached as JSON.
type Result struct {
	Status    Status    `json:"status"`
	Synced    []Line    `json:"synced,omitempty"`
	Plain     string    `json:"plain,omitempty"`
	Source    string    `json:"source,omitempty"`
	FetchedAt time.Time `json:"fetchedAt,omitempty"`
}

// HasSynced reports whether the result has usable timestamped lines.
func (r Result) HasSynced() bool {
	return r.Status == StatusSynced && len(r.Synced) > 0
}
