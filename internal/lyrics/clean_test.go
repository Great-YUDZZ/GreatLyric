package lyrics

import "testing"

func TestCleanTitle(t *testing.T) {
	tests := map[string]string{
		"Song Name (Official Video)":            "Song Name",
		"Song Name (Official Music Video) [HD]": "Song Name",
		"Song Name (Lyrics)":                    "Song Name",
		"Song Name [Lyric Video]":               "Song Name",
		"Song Name (Official Audio)":            "Song Name",
		"Song Name (Visualizer)":                "Song Name",
		"Song Name (4K)":                        "Song Name",
		"Song Name - Topic":                     "Song Name",
		"Song Name (Remix)":                     "Song Name (Remix)",
		"Song Name feat. Someone":               "Song Name feat. Someone",
		"Song  Name":                            "Song Name",
		"  Song Name  ":                         "Song Name",
	}
	for in, want := range tests {
		if got := CleanTitle(in); got != want {
			t.Errorf("CleanTitle(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCleanArtist(t *testing.T) {
	tests := map[string]string{
		"Real Artist - Topic": "Real Artist",
		"Real Artist":         "Real Artist",
		"  Real Artist  ":     "Real Artist",
	}
	for in, want := range tests {
		if got := CleanArtist(in); got != want {
			t.Errorf("CleanArtist(%q) = %q, want %q", in, got, want)
		}
	}
}
