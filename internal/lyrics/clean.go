package lyrics

import (
	"regexp"
	"strings"
)

// titleNoise matches decorations that never identify a song. Rules are
// applied repeatedly so combinations such as "(Official Video) [HD]" go away.
// "feat." and "(Remix)" are intentionally kept, they are part of the track
// identity on LRCLIB.
var titleNoise = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\s*[\(\[]\s*official\s*(music\s*)?(video|audio|lyric[s]?|visuali[sz]er)\s*[\)\]]`),
	regexp.MustCompile(`(?i)\s*[\(\[]\s*lyric[s]?\s*(video)?\s*[\)\]]`),
	regexp.MustCompile(`(?i)\s*[\(\[]\s*(hd|hq|4k|8k|1080p|720p)\s*[\)\]]`),
	regexp.MustCompile(`(?i)\s*[\(\[]\s*(official\s*)?visuali[sz]er\s*[\)\]]`),
	regexp.MustCompile(`(?i)\s*[\(\[]\s*audio\s*[\)\]]`),
	regexp.MustCompile(`(?i)\s*-\s*topic\s*$`),
}

var multiSpace = regexp.MustCompile(`\s{2,}`)

// CleanTitle removes video and quality decorations from a track title.
func CleanTitle(title string) string {
	out := strings.TrimSpace(title)
	for changed := true; changed; {
		changed = false
		for _, re := range titleNoise {
			next := re.ReplaceAllString(out, "")
			if next != out {
				out = next
				changed = true
			}
		}
	}
	out = strings.TrimSpace(strings.Trim(out, "-"))
	return multiSpace.ReplaceAllString(out, " ")
}

// CleanArtist removes the "- Topic" suffix that YouTube adds to auto-generated
// artist channels.
func CleanArtist(artist string) string {
	out := strings.TrimSpace(artist)
	out = strings.TrimSuffix(out, " - Topic")
	return strings.TrimSpace(out)
}
