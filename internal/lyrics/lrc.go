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
	// Word-level timestamps, e.g. <00:12.34>.
	lrcWordTimestamp = regexp.MustCompile(`<(\d{1,3}):(\d{2})(?:[.:](\d{1,3}))?>`)
	// Singer tags, e.g. [v1], [v2:].
	lrcSingerTag = regexp.MustCompile(`^\[v(\d+)(?::\s*)?\]`)
	// Tokens with their trailing space, so estimated words rebuild the text.
	wordToken = regexp.MustCompile(`\S+\s*`)
)

// ParseLRC converts LRC text into sorted, timestamped lines with word timings
// when the source provides them. Metadata tags are ignored, empty lines drop,
// singer tags and parenthesised backing lines are recognised.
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
			times = append(times, lrcTimeToSeconds(m[1], m[2], m[3]))
			rest = rest[len(m[0]):]
		}
		if len(times) == 0 {
			continue
		}

		singer := 0
		if m := lrcSingerTag.FindStringSubmatch(rest); m != nil {
			if n, err := strconv.Atoi(m[1]); err == nil {
				singer = n
			}
			rest = rest[len(m[0]):]
		}

		words, text := splitWords(rest, times[0])
		text = strings.TrimSpace(text)
		if text == "" {
			continue
		}
		backing := isFullyParenthesised(text)

		for _, ts := range times {
			line := Line{TimeSec: ts, Text: text, Singer: singer, Backing: backing}
			// Word timestamps are absolute, so they only make sense for a line
			// with a single timestamp.
			if len(times) == 1 && len(words) > 0 {
				line.Words = words
			}
			lines = append(lines, line)
		}
	}
	sort.SliceStable(lines, func(i, j int) bool { return lines[i].TimeSec < lines[j].TimeSec })
	finalizeTimings(lines)
	return lines
}

// splitWords separates inline word timestamps from the plain text.
func splitWords(s string, lineTime float64) ([]Word, string) {
	matches := lrcWordTimestamp.FindAllStringSubmatch(s, -1)
	if len(matches) == 0 {
		return nil, s
	}
	parts := lrcWordTimestamp.Split(s, -1)

	var words []Word
	if pre := parts[0]; strings.TrimSpace(pre) != "" {
		words = append(words, Word{Text: pre, StartSec: lineTime})
	}
	for i, m := range matches {
		words = append(words, Word{Text: parts[i+1], StartSec: lrcTimeToSeconds(m[1], m[2], m[3])})
	}
	return words, strings.Join(parts, "")
}

func isFullyParenthesised(text string) bool {
	t := strings.TrimSpace(text)
	return strings.HasPrefix(t, "(") && strings.HasSuffix(t, ")") && strings.Count(t, "(") == 1
}

// finalizeTimings fills line ends and word ends, and estimates word timings for
// lines that only have a line timestamp.
func finalizeTimings(lines []Line) {
	for i := range lines {
		line := &lines[i]
		if i+1 < len(lines) {
			line.EndSec = lines[i+1].TimeSec
		} else if line.EndSec <= line.TimeSec {
			line.EndSec = line.TimeSec + 6
		}
		if line.EndSec <= line.TimeSec {
			line.EndSec = line.TimeSec + 0.5
		}

		if len(line.Words) == 0 {
			line.Words = estimateWords(line.Text, line.TimeSec, line.EndSec)
			line.WordsEstimated = len(line.Words) > 0
			continue
		}
		for j := range line.Words {
			if j+1 < len(line.Words) {
				line.Words[j].EndSec = line.Words[j+1].StartSec
			} else {
				line.Words[j].EndSec = line.EndSec
			}
			if line.Words[j].EndSec <= line.Words[j].StartSec {
				line.Words[j].EndSec = line.Words[j].StartSec + 0.15
			}
		}
	}
}

// estimateWords distributes the line duration across its tokens by length.
func estimateWords(text string, start, end float64) []Word {
	tokens := wordToken.FindAllString(text, -1)
	if len(tokens) == 0 {
		return nil
	}
	total := 0
	for _, tok := range tokens {
		total += len(strings.TrimSpace(tok))
	}
	if total == 0 {
		total = len(tokens)
	}
	span := math.Max(end-start, 0.3)
	cur := start
	words := make([]Word, 0, len(tokens))
	for i, tok := range tokens {
		weight := float64(len(strings.TrimSpace(tok)))
		if weight == 0 {
			weight = 1
		}
		d := span * weight / float64(total)
		if i == len(tokens)-1 {
			d = end - cur
		}
		words = append(words, Word{Text: tok, StartSec: cur, EndSec: cur + d})
		cur += d
	}
	return words
}

func lrcTimeToSeconds(mm, ss, frac string) float64 {
	minutes, _ := strconv.Atoi(mm)
	seconds, _ := strconv.Atoi(ss)
	value := float64(minutes*60 + seconds)
	if frac != "" {
		f, _ := strconv.Atoi(frac)
		value += float64(f) / math.Pow(10, float64(len(frac)))
	}
	return value
}
