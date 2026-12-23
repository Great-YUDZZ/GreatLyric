package lyrics

import "time"

// Word is one timed token inside a line. Sources with word-level timing fill
// StartSec/EndSec precisely; other lines get estimated timings.
type Word struct {
	Text     string  `json:"text"`
	StartSec float64 `json:"startSec"`
	EndSec   float64 `json:"endSec"`
}

// Line is one timestamped lyric line.
type Line struct {
	TimeSec        float64 `json:"timeSec"`
	EndSec         float64 `json:"endSec"`
	Text           string  `json:"text"`
	Words          []Word  `json:"words,omitempty"`
	WordsEstimated bool    `json:"wordsEstimated,omitempty"`
	Singer         int     `json:"singer,omitempty"`
	Backing        bool    `json:"backing,omitempty"`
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
	Provider  string    `json:"provider,omitempty"`
	FetchedAt time.Time `json:"fetchedAt,omitempty"`
}

// HasSynced reports whether the result has usable timestamped lines.
func (r Result) HasSynced() bool {
	return r.Status == StatusSynced && len(r.Synced) > 0
}
