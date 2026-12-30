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

func TestRequestLoadCoalescesWhileLoading(t *testing.T) {
	c := New()
	a := "https://music.youtube.com/watch?v=aaaaaaaaaaa&list=PLtest123"
	b := "https://music.youtube.com/watch?v=bbbbbbbbbbb&list=PLtest123"
	d := "https://music.youtube.com/watch?v=ccccccccccc&list=PLtest123"

	c.mu.Lock()
	defer c.mu.Unlock()

	// First navigation loads immediately.
	if got := c.requestLoadLocked(a); got != a {
		t.Fatalf("first load = %q, want %q", got, a)
	}
	if !c.loading || c.inflightURL != a {
		t.Fatalf("state after first load: loading=%v inflight=%q", c.loading, c.inflightURL)
	}
	// While loading, further navigations coalesce (latest wins) instead
	// of cancelling the in-flight load with another SetURL.
	if got := c.requestLoadLocked(b); got != "" {
		t.Fatalf("coalesced load b = %q, want deferred", got)
	}
	if got := c.requestLoadLocked(d); got != "" {
		t.Fatalf("coalesced load d = %q, want deferred", got)
	}
	if c.pendingTarget != d {
		t.Fatalf("pendingTarget = %q, want latest %q", c.pendingTarget, d)
	}
	// Asking for the in-flight target again drops the pending one.
	if got := c.requestLoadLocked(a); got != "" {
		t.Fatalf("in-flight duplicate = %q, want deferred", got)
	}
	if c.pendingTarget != "" {
		t.Fatalf("pendingTarget must be dropped, got %q", c.pendingTarget)
	}
	// Coalesce b again, then finish a: b must be applied next.
	if got := c.requestLoadLocked(b); got != "" {
		t.Fatalf("coalesced load b = %q, want deferred", got)
	}
	if next := c.finishLoadLocked(); next != b {
		t.Fatalf("finishLoadLocked = %q, want %q", next, b)
	}
	if c.loadedURL != a || c.inflightURL != b || !c.loading {
		t.Fatalf("after finish: loaded=%q inflight=%q loading=%v", c.loadedURL, c.inflightURL, c.loading)
	}
	// Finish b with nothing pending.
	if next := c.finishLoadLocked(); next != "" {
		t.Fatalf("finish without pending = %q, want empty", next)
	}
	// Same target as the loaded page is deduped while autoplay is
	// pending or the navigation is fresh; after settling it loads again.
	c.pendingAutoplay = true
	if got := c.requestLoadLocked(b); got != "" {
		t.Fatalf("loaded duplicate = %q, want deduped", got)
	}
	c.pendingAutoplay = false
	c.lastNavAt = time.Now().Add(-10 * time.Second)
	if got := c.requestLoadLocked(b); got != b {
		t.Fatalf("settled duplicate = %q, want load", got)
	}
}

func TestAutoplayRetryTargetsNewTrackOnly(t *testing.T) {
	c := New()
	now := time.Now()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.last = State{VideoID: "aaaaaaaaaaa", Playing: true, DurationSec: 100}
	c.lastNavAt = now
	c.armAutoplayLocked()

	// Old track ticks (e.g. during the pause-before-load settle) must
	// never be retried: restarting it wedges the pending load.
	old := State{VideoID: "aaaaaaaaaaa", Playing: false, DurationSec: 100}
	if c.autoplayRetryLocked(old, now) {
		t.Fatal("assurance must not retry the old track")
	}
	// New track arrived but is paused at 0: retry once, then throttle.
	newTrack := State{VideoID: "bbbbbbbbbbb", Playing: false, DurationSec: 120}
	if !c.autoplayRetryLocked(newTrack, now) {
		t.Fatal("assurance should retry the new paused track")
	}
	if c.autoplayRetryLocked(newTrack, now.Add(time.Second)) {
		t.Fatal("assurance retry must throttle to 2s")
	}
	if !c.autoplayRetryLocked(newTrack, now.Add(3*time.Second)) {
		t.Fatal("assurance should retry again after throttle window")
	}
	// Sustained playback disarms.
	playing := State{VideoID: "bbbbbbbbbbb", Playing: true, PositionSec: 1.2, DurationSec: 120}
	if c.autoplayRetryLocked(playing, now.Add(4*time.Second)) {
		t.Fatal("sustained playback must not retry")
	}
	if c.pendingAutoplay {
		t.Fatal("pendingAutoplay must clear once playback sustains")
	}
	if c.autoplayRetryLocked(newTrack, now.Add(10*time.Second)) {
		t.Fatal("disarmed assurance must stay quiet")
	}
}

func TestRecreateWindowPreparesFreshState(t *testing.T) {
	c := New()
	c.mu.Lock()
	c.navigated = true
	c.loading = true
	c.inflightURL = "https://music.youtube.com/watch?v=aaaaaaaaaaa"
	c.loadedURL = "https://music.youtube.com/watch?v=bbbbbbbbbbb"
	c.pendingTarget = "https://music.youtube.com/watch?v=ccccccccccc"
	c.lastMsgAt = time.Now()
	c.wedgeStrikes = 3
	c.mu.Unlock()

	target := "https://music.youtube.com/watch?v=ccccccccccc&list=PLtest123"
	c.recreateWindow(target) // no app/window in tests: state prep only

	c.mu.Lock()
	defer c.mu.Unlock()
	if c.desiredURL != target {
		t.Fatalf("desiredURL = %q, want %q", c.desiredURL, target)
	}
	if c.navigated || c.loading || c.inflightURL != "" || c.loadedURL != "" || c.pendingTarget != "" {
		t.Fatalf("stale navigation state after recreate: navigated=%v loading=%v inflight=%q loaded=%q pending=%q",
			c.navigated, c.loading, c.inflightURL, c.loadedURL, c.pendingTarget)
	}
	if c.wedgeStrikes != 0 {
		t.Fatalf("wedgeStrikes = %d, want reset", c.wedgeStrikes)
	}
	if !c.pendingAutoplay {
		t.Fatal("recreated window must autoplay its first page")
	}
	if !c.lastMsgAt.IsZero() {
		t.Fatal("lastMsgAt must reset so the watchdog does not nudge during bootstrap")
	}
}
