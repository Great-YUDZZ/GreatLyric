package lyrics

import (
	"regexp"
	"strings"
)

// StatusInstrumental means the source only had instrumental markers.
const StatusInstrumental Status = "instrumental"

var instrumentalMarker = regexp.MustCompile(`(?i)^[\s♪♫♬\[\](){}·•\-–—]*(instrumental|interlude|music|musik|solo|break)?[\s♪♫♬\[\](){}·•\-–—]*$`)

// IsInstrumentalText reports whether every non-empty line is only an
// instrumental marker such as "♪" or "[Instrumental]".
func IsInstrumentalText(text string) bool {
	seen := false
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if !instrumentalMarker.MatchString(line) {
			return false
		}
		seen = true
	}
	return seen
}

// IsInstrumentalLines applies the same check to parsed lines.
func IsInstrumentalLines(lines []Line) bool {
	if len(lines) == 0 {
		return false
	}
	for _, line := range lines {
		if !instrumentalMarker.MatchString(strings.TrimSpace(line.Text)) {
			return false
		}
	}
	return true
}
