package ytm

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
)

// Playlist IDs are alphanumeric with dashes and underscores, bounded in size.
var playlistIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{2,128}$`)

// YouTube video IDs are exactly 11 URL-safe characters.
var videoIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)

var allowedPlaylistHosts = map[string]bool{
	"music.youtube.com": true,
	"www.youtube.com":   true,
	"youtube.com":       true,
	"m.youtube.com":     true,
}

// ParsePlaylistID accepts a raw playlist ID or a YouTube/YouTube Music link and
// returns the validated list ID. Only the ID is ever used to build a URL.
func ParsePlaylistID(input string) (string, error) {
	s := strings.TrimSpace(input)
	if s == "" {
		return "", errors.New("link atau ID playlist kosong")
	}

	// Raw ID: no URL separators.
	if !strings.Contains(s, "://") && !strings.ContainsAny(s, "/?&") {
		if playlistIDPattern.MatchString(s) {
			return s, nil
		}
		return "", errors.New("ID playlist tidak valid")
	}

	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil {
		return "", errors.New("link tidak valid")
	}
	if !allowedPlaylistHosts[strings.ToLower(u.Hostname())] {
		return "", errors.New("bukan link YouTube Music")
	}
	id := u.Query().Get("list")
	if id == "" {
		return "", errors.New("link tidak berisi ID playlist")
	}
	if !playlistIDPattern.MatchString(id) {
		return "", errors.New("ID playlist tidak valid")
	}
	return id, nil
}
