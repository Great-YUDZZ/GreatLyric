package lyrics

import "sort"

// LineState describes where playback is inside the lyrics.
type LineState struct {
	Index        int     `json:"index"`
	LineProgress float64 `json:"lineProgress"`
	WordIndex    int     `json:"wordIndex"`
	WordProgress float64 `json:"wordProgress"`
}

// FindState returns the active line and the word being sung. Word progress is
// 0 when the line has no word timings.
func FindState(lines []Line, positionSec float64) LineState {
	idx := FindActiveLine(lines, positionSec)
	if idx < 0 {
		return LineState{Index: -1}
	}
	line := lines[idx]
	span := line.EndSec - line.TimeSec
	if span <= 0 {
		span = 0.001
	}
	st := LineState{Index: idx, LineProgress: clamp01((positionSec - line.TimeSec) / span)}
	if len(line.Words) == 0 {
		return st
	}
	wi := sort.Search(len(line.Words), func(j int) bool {
		return line.Words[j].StartSec > positionSec
	}) - 1
	if wi < 0 {
		wi = 0
	}
	word := line.Words[wi]
	wSpan := word.EndSec - word.StartSec
	if wSpan <= 0 {
		wSpan = 0.001
	}
	st.WordIndex = wi
	st.WordProgress = clamp01((positionSec - word.StartSec) / wSpan)
	return st
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
