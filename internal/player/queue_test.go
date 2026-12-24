package player

import (
	"path/filepath"
	"testing"

	"github.com/Great-YUDZZ/GreatLyric/internal/ytm"
)

func queueContents() ytm.PlaylistContents {
	return ytm.PlaylistContents{
		ID: "PLtest123",
		Items: []ytm.PlaylistItem{
			{VideoID: "aaaaaaaaaaa", Title: "A", Artist: "X", DurationSec: 100},
			{VideoID: "bbbbbbbbbbb", Title: "B", Artist: "X", DurationSec: 110},
			{VideoID: "ccccccccccc", Title: "C", Artist: "X", DurationSec: 120},
			{VideoID: "ddddddddddd", Title: "D", Artist: "X", DurationSec: 130},
		},
	}
}

func newQueueService() *Service {
	s := &Service{queueIndex: -1, ytm: ytm.New()}
	s.playlistContents = map[string]ytm.PlaylistContents{"PLtest123": queueContents()}
	s.mu.Lock()
	s.startQueueLocked(queueContents())
	s.mu.Unlock()
	return s
}

func idsOf(entries []QueueEntry) []string {
	ids := make([]string, len(entries))
	for i, e := range entries {
		ids[i] = e.ID
	}
	return ids
}

func TestQueueBuildAndRemoveRules(t *testing.T) {
	s := newQueueService()
	snap := s.GetQueue()
	if !snap.Active || snap.CurrentIndex != -1 || len(snap.Entries) != 4 || snap.Edited {
		t.Fatalf("unexpected snapshot: %+v", snap)
	}

	// Nothing is playing yet, so everything is upcoming and removable.
	if err := s.RemoveQueueItem(snap.Entries[1].ID); err != nil {
		t.Fatal(err)
	}
	if got := s.GetQueue(); len(got.Entries) != 3 || !got.Edited {
		t.Fatalf("after remove: %+v", got)
	}

	// Mark the first entry as playing: it becomes protected.
	s.mu.Lock()
	s.queueIndex = 0
	s.mu.Unlock()
	current := s.GetQueue().Entries[0]
	if err := s.RemoveQueueItem(current.ID); err == nil {
		t.Fatal("removing the playing entry must fail")
	}
}

func TestQueueReorderUpcomingOnly(t *testing.T) {
	s := newQueueService()
	s.mu.Lock()
	s.queueIndex = 0 // A is playing; B, C, D are upcoming.
	s.mu.Unlock()

	up := s.GetQueue().Entries[1:]
	reversed := []string{up[2].ID, up[1].ID, up[0].ID}
	if err := s.ReorderQueue(reversed); err != nil {
		t.Fatal(err)
	}
	snap := s.GetQueue()
	if snap.Entries[0].Title != "A" || snap.Entries[1].Title != "D" || snap.Entries[3].Title != "B" {
		t.Fatalf("unexpected order after reorder: %+v", snap.Entries)
	}
	if !snap.Edited {
		t.Fatal("reordered queue should report edited")
	}

	// A non-permutation must be rejected without changes.
	bogus := append([]string{}, reversed...)
	bogus[0] = "nope"
	if err := s.ReorderQueue(bogus); err == nil {
		t.Fatal("bogus reorder must fail")
	}
	if err := s.ReorderQueue(reversed[:2]); err == nil {
		t.Fatal("short reorder must fail")
	}
}

func TestQueueResetRestoresOrderAndRemovals(t *testing.T) {
	s := newQueueService()
	snap := s.GetQueue()
	if err := s.RemoveQueueItem(snap.Entries[3].ID); err != nil {
		t.Fatal(err)
	}
	if err := s.ResetQueue(); err != nil {
		t.Fatal(err)
	}
	got := s.GetQueue()
	if len(got.Entries) != 4 || got.Edited || got.Entries[3].Title != "D" {
		t.Fatalf("after reset: %+v", got)
	}
}

func TestQueueTrackChangeRedirectsAfterNaturalEnd(t *testing.T) {
	s := newQueueService()
	s.mu.Lock()
	s.queueIndex = 0 // A playing
	// Edited order: A, C, B, D (C should follow A).
	entries := s.queueEntries
	s.queueEntries = []QueueEntry{entries[0], entries[2], entries[1], entries[3]}
	s.mu.Unlock()

	// A ends; YouTube auto-plays its original next (B). We must redirect to C.
	// The ytm controller has no window in tests, so PlayVideo fails and the
	// queue falls back to syncing with the arrived track (B).
	prev := ytm.State{VideoID: "aaaaaaaaaaa", DurationSec: 100, PositionSec: 99.5}
	st := ytm.State{VideoID: "bbbbbbbbbbb"}
	s.onTrackChanged(prev, st)
	snap := s.GetQueue()
	if snap.CurrentIndex != 2 || snap.Entries[snap.CurrentIndex].Title != "B" {
		t.Fatalf("expected sync to arrived B at index 2, got %+v", snap)
	}
}

func TestQueueTrackChangeConfirmsExpectedAndDeactivatesOutside(t *testing.T) {
	s := newQueueService()
	s.mu.Lock()
	s.queueIndex = 0
	s.expectedEntryID = s.queueEntries[2].ID // we asked for C
	s.mu.Unlock()

	s.onTrackChanged(ytm.State{VideoID: "aaaaaaaaaaa"}, ytm.State{VideoID: "ccccccccccc"})
	snap := s.GetQueue()
	if snap.CurrentIndex != 2 || snap.Entries[snap.CurrentIndex].Title != "C" {
		t.Fatalf("expected confirmed C, got %+v", snap)
	}
	s.mu.Lock()
	if s.expectedEntryID != "" {
		t.Fatal("expected entry must be consumed")
	}
	s.mu.Unlock()

	// A song outside the queue deactivates it.
	s.onTrackChanged(ytm.State{VideoID: "ccccccccccc"}, ytm.State{VideoID: "zzzzzzzzzzz"})
	snap = s.GetQueue()
	if snap.Active || len(snap.Entries) != 0 {
		t.Fatalf("expected deactivated queue, got %+v", snap)
	}
}

func TestMergePlaylistContentsKeepsCompleteFields(t *testing.T) {
	old := queueContents()
	next := queueContents()
	for i := range next.Items {
		next.Items[i].Artist = ""
		next.Items[i].DurationSec = 0
	}
	merged := mergePlaylistContents(old, next)
	for i, item := range merged.Items {
		if item.Artist == "" || item.DurationSec == 0 {
			t.Fatalf("item %d lost fields after merge: %+v", i, item)
		}
	}
	// Different-length scans are not merged.
	short := queueContents()
	short.Items = short.Items[:2]
	if got := mergePlaylistContents(old, short); len(got.Items) != 2 {
		t.Fatalf("short scan must pass through, got %d items", len(got.Items))
	}
}

func TestPlaylistCacheRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "playlist-contents-cache.json")
	s := New(Deps{PlaylistCachePath: path})
	s.OnPlaylistContents(queueContents())

	reloaded := New(Deps{PlaylistCachePath: path})
	pc := reloaded.GetPlaylistContents("PLtest123")
	if pc == nil || len(pc.Items) != 4 || pc.Items[0].Title != "A" {
		t.Fatalf("cache did not round-trip: %+v", pc)
	}
	if !contentsComplete(*pc) {
		t.Fatal("cached contents with durations must be complete")
	}

	// Durations missing everywhere counts as incomplete.
	thin := queueContents()
	for i := range thin.Items {
		thin.Items[i].DurationSec = 0
	}
	if contentsComplete(thin) {
		t.Fatal("durationless contents must be incomplete")
	}
}

func TestQueueAdjacentFailsWithoutWindow(t *testing.T) {
	s := newQueueService()
	s.mu.Lock()
	s.queueIndex = 0
	s.mu.Unlock()
	// ytm.New() has no window, so navigation is refused and the position
	// must be rolled back.
	if s.playAdjacentInQueue(1) {
		t.Fatal("adjacent navigation must report failure without a window")
	}
	snap := s.GetQueue()
	if snap.CurrentIndex != 0 {
		t.Fatalf("position must roll back to 0, got %+v", snap)
	}
	_ = idsOf(snap.Entries)
}
