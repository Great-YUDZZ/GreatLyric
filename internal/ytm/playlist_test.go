package ytm

import (
	"testing"
	"time"
)

func TestParsePlaylistID(t *testing.T) {
	tests := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{in: "PLabc123_-", want: "PLabc123_-"},
		{in: "  PLabc123  ", want: "PLabc123"},
		{in: "https://music.youtube.com/watch?v=abc&list=PLxyz789", want: "PLxyz789"},
		{in: "https://music.youtube.com/playlist?list=PLxyz789", want: "PLxyz789"},
		{in: "https://www.youtube.com/playlist?list=PLxyz789", want: "PLxyz789"},
		{in: "music.youtube.com/watch?list=PLxyz789", want: "PLxyz789"},
		{in: "https://music.youtube.com/watch?list=PLxyz789&next=javascript:alert(1)", want: "PLxyz789"},
		{in: "", wantErr: true},
		{in: "   ", wantErr: true},
		{in: "bad id!", wantErr: true},
		{in: "https://evil.example.com/watch?list=PLxyz789", wantErr: true},
		{in: "https://music.youtube.com/watch?v=abc", wantErr: true},
		{in: "https://music.youtube.com/watch?list=../etc/passwd", wantErr: true},
	}
	for _, tt := range tests {
		got, err := ParsePlaylistID(tt.in)
		if tt.wantErr {
			if err == nil {
				t.Errorf("ParsePlaylistID(%q) = %q, want error", tt.in, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParsePlaylistID(%q) error: %v", tt.in, err)
			continue
		}
		if got != tt.want {
			t.Errorf("ParsePlaylistID(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestLoadTargetLockedDeduplicates(t *testing.T) {
	c := New()
	target := "https://music.youtube.com/watch?v=aaaaaaaaaaa&list=PLtest123"

	c.mu.Lock()
	c.pendingAutoplay = true
	if !c.loadTargetLocked(target) {
		t.Fatal("first load must proceed")
	}
	if c.currentURL != target {
		t.Fatalf("currentURL = %q", c.currentURL)
	}
	if c.loadTargetLocked(target) {
		t.Fatal("duplicate load while autoplay pending must be suppressed")
	}
	// Once the load has settled and autoplay was consumed, the same
	// target may load again (explicit replay after >3s).
	c.pendingAutoplay = false
	c.lastNavAt = time.Now().Add(-10 * time.Second)
	if !c.loadTargetLocked(target) {
		t.Fatal("settled duplicate should load again")
	}
	if c.loadTargetLocked("https://music.youtube.com/watch?v=bbbbbbbbbbb") != true {
		t.Fatal("different target must always load")
	}
	c.mu.Unlock()
}
