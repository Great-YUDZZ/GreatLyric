package lyrics

import "sort"

// FindActiveLine returns the index of the line active at positionSec, or -1
// before the first line. lines must be sorted by TimeSec (ParseLRC does that).
func FindActiveLine(lines []Line, positionSec float64) int {
	return sort.Search(len(lines), func(i int) bool {
		return lines[i].TimeSec > positionSec
	}) - 1
}

// FindActiveLineWithOffset applies a per-song offset before searching.
// A positive offset delays the lyrics, a negative one advances them.
func FindActiveLineWithOffset(lines []Line, positionSec, offsetSec float64) int {
	return FindActiveLine(lines, positionSec+offsetSec)
}
