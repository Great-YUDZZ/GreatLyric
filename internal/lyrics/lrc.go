package lyrics

import (
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var (
	// [mm:ss], [mm:ss.xx], [mm:ss.xxx] and the rare [mm:ss:xx] form.
	lrcTimestamp = regexp.MustCompile(`^\[(\d{1,3}):(\d{2})(?:[.:](\d{1,3}))?\]`)
	// Word-level timestamps used by enhanced LRC, e.g. <00:12.34>.
	lrcWordTimestamp = regexp.MustCompile(`<\d{1,3}:\d{2}(?:[.:]\d{1,3})?>`)
)

// ParseLRC converts LRC text into sorted, timestamped lines.
// It handles multiple timestamps on one line, ignores metadata tags such as
// [ar:] and [offset:], strips word-level timestamps, and drops empty lines.
func ParseLRC(input string) []Line {
	var lines []Line
	for _, raw := range strings.Split(input, "\n") {
		raw = strings.TrimRight(raw, "\r")
		rest := raw
		var times []float64
		for {
			m := lrcTimestamp.FindStringSubmatch(rest)
			if m == nil {
				break
			}
			times = append(times, lrcTimeToSeconds(m))
			rest = rest[len(m[0]):]
		}
		text := strings.TrimSpace(lrcWordTimestamp.ReplaceAllString(rest, ""))
		if len(times) == 0 || text == "" {
			continue
		}
		for _, t := range times {
			lines = append(lines, Line{TimeSec: t, Text: text})
		}
	}
	sort.SliceStable(lines, func(i, j int) bool { return lines[i].TimeSec < lines[j].TimeSec })
	return lines
}

func lrcTimeToSeconds(m []string) float64 {
	minutes, _ := strconv.Atoi(m[1])
	seconds, _ := strconv.Atoi(m[2])
	value := float64(minutes*60 + seconds)
	if m[3] != "" {
		frac, _ := strconv.Atoi(m[3])
		value += float64(frac) / math.Pow(10, float64(len(m[3])))
	}
	return value
}
