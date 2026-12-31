package player

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/Great-YUDZZ/GreatLyric/internal/google"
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

func TestShuffleQueueUpcomingOnly(t *testing.T) {
	s := newQueueService()
	s.mu.Lock()
	s.queueIndex = 0 // A is playing; B, C, D are upcoming.
	s.mu.Unlock()
	before := s.GetQueue()
	if err := s.ShuffleQueue(); err != nil {
		t.Fatal(err)
	}
	got := s.GetQueue()
	if got.Entries[0].Title != "A" {
		t.Fatalf("playing entry must stay first, got %+v", got.Entries)
	}
	seen := map[string]bool{}
	for _, e := range got.Entries[1:] {
		seen[e.Title] = true
	}
	if len(seen) != 3 || !seen["B"] || !seen["C"] || !seen["D"] {
		t.Fatalf("upcoming must stay the same tracks, got %+v", got.Entries)
	}
	if !got.Edited {
		t.Fatal("shuffled queue should report edited")
	}
	changed := got.Entries[1].ID != before.Entries[1].ID || got.Entries[2].ID != before.Entries[2].ID || got.Entries[3].ID != before.Entries[3].ID
	if !changed {
		t.Fatal("shuffle must change the upcoming order")
	}
}

func TestPlayPlaylistShuffledPermutesQueue(t *testing.T) {
	s := New(Deps{PlaylistCachePath: filepath.Join(t.TempDir(), "cache.json")})
	s.ytm = ytm.New() // no window: navigation fails after the queue is built
	s.mu.Lock()
	s.playlistContents = map[string]ytm.PlaylistContents{"PLtest123": queueContents()}
	s.mu.Unlock()
	// The error is expected (no hidden window in tests); what matters is
	// that the session queue now holds every track in a shuffled order.
	_ = s.PlayPlaylistShuffled("PLtest123")
	got := s.GetQueue()
	if len(got.Entries) != 4 {
		t.Fatalf("expected 4 entries, got %+v", got)
	}
	seen := map[string]bool{}
	for _, e := range got.Entries {
		seen[e.Title] = true
	}
	if len(seen) != 4 || !seen["A"] || !seen["B"] || !seen["C"] || !seen["D"] {
		t.Fatalf("shuffled queue must contain every track, got %+v", got.Entries)
	}
	if !got.Edited {
		t.Fatal("shuffled playlist queue should report edited")
	}
}

func TestMergeEnrichedPlaylistContents(t *testing.T) {
	old := queueContents()
	for i := range old.Items {
		old.Items[i].Artist = ""
		old.Items[i].DurationSec = 0
	}
	enriched := []google.PlaylistItemDetail{
		{VideoID: "aaaaaaaaaaa", Title: "A", Artist: "X", DurationSec: 100},
		{VideoID: "bbbbbbbbbbb", Title: "B", Artist: "Y", DurationSec: 0},
	}
	merged := mergeEnrichedPlaylistContents(old, enriched)
	if len(merged.Items) != 2 || merged.Items[0].DurationSec != 100 || merged.Items[0].Artist != "X" {
		t.Fatalf("unexpected merge: %+v", merged.Items)
	}
	if merged.Items[1].Artist != "Y" {
		t.Fatalf("artist from API must win: %+v", merged.Items[1])
	}
}

func TestPlaylistEnrichmentFillsDurations(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/playlistItems":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{
					{"snippet": map[string]any{"title": "A", "videoOwnerChannelTitle": "X", "resourceId": map[string]string{"videoId": "aaaaaaaaaaa"}}},
					{"snippet": map[string]any{"title": "B", "videoOwnerChannelTitle": "X", "resourceId": map[string]string{"videoId": "bbbbbbbbbbb"}}},
				},
			})
		case "/videos":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{
					{"id": "aaaaaaaaaaa", "snippet": map[string]any{"title": "A", "channelTitle": "X"}, "contentDetails": map[string]string{"duration": "PT1M40S"}},
					{"id": "bbbbbbbbbbb", "snippet": map[string]any{"title": "B", "channelTitle": "X"}, "contentDetails": map[string]string{"duration": "PT1M50S"}},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	s := New(Deps{
		PlaylistCachePath: filepath.Join(t.TempDir(), "cache.json"),
		Google:            &google.Manager{HTTPClient: srv.Client(), APIBaseURL: srv.URL},
	})
	thin := queueContents()
	thin.Items = thin.Items[:2]
	for i := range thin.Items {
		thin.Items[i].Artist = ""
		thin.Items[i].DurationSec = 0
	}
	s.OnPlaylistContents(thin)

	deadline := time.Now().Add(3 * time.Second)
	for {
		pc := s.GetPlaylistContents("PLtest123")
		if pc != nil && contentsComplete(*pc) {
			if pc.Items[0].DurationSec != 100 || pc.Items[0].Artist != "X" || pc.Items[1].DurationSec != 110 {
				t.Fatalf("enriched contents wrong: %+v", pc.Items)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("enrichment did not complete, last contents: %+v", pc)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestThinScanDoesNotOverwriteCompleteContents(t *testing.T) {
	s := New(Deps{PlaylistCachePath: filepath.Join(t.TempDir(), "cache.json")})
	s.OnPlaylistContents(queueContents())

	// A short, durationless scan (e.g. an up-next panel) for the same ID
	// must not replace the complete contents.
	thin := ytm.PlaylistContents{ID: "PLtest123", Items: []ytm.PlaylistItem{
		{VideoID: "aaaaaaaaaaa", Title: "A"},
	}}
	s.OnPlaylistContents(thin)

	pc := s.GetPlaylistContents("PLtest123")
	if pc == nil || len(pc.Items) != 4 || !contentsComplete(*pc) {
		t.Fatalf("complete contents were overwritten by thin scan: %+v", pc)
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

func TestQueueResyncsWhenNavigationNeverLands(t *testing.T) {
	s := newQueueService()
	s.mu.Lock()
	s.queueIndex = 1 // optimistic: next was pressed, expecting B
	s.expectedEntryID = s.queueEntries[1].ID
	s.mu.Unlock()

	// The old track A is still audibly playing well past its start:
	// the navigation silently failed, so the queue must resync to A.
	st := ytm.State{VideoID: "aaaaaaaaaaa", Playing: true, PositionSec: 42}
	s.onTrackChanged(st, st)
	snap := s.GetQueue()
	if snap.CurrentIndex != 0 {
		t.Fatalf("expected resync to sounding A at index 0, got %+v", snap)
	}
	s.mu.Lock()
	if s.expectedEntryID != "" {
		t.Fatal("expected entry must be cleared after resync")
	}
	s.mu.Unlock()

	// While the old track is still at its very start, do not revert:
	// a button navigation may still be landing.
	s.mu.Lock()
	s.queueIndex = 1
	s.expectedEntryID = s.queueEntries[1].ID
	s.mu.Unlock()
	early := ytm.State{VideoID: "aaaaaaaaaaa", Playing: true, PositionSec: 1}
	s.onTrackChanged(early, early)
	if got := s.GetQueue(); got.CurrentIndex != 1 {
		t.Fatalf("early ticks must not revert, got index %d", got.CurrentIndex)
	}
}

func TestCycleRepeatRotatesModes(t *testing.T) {
	s := newQueueService()
	if got := s.CycleRepeat(); got != RepeatAll || s.GetQueue().Repeat != RepeatAll {
		t.Fatalf("first cycle = %d, snapshot repeat = %d, want %d", got, s.GetQueue().Repeat, RepeatAll)
	}
	if got := s.CycleRepeat(); got != RepeatOne || s.GetQueue().Repeat != RepeatOne {
		t.Fatalf("second cycle = %d, snapshot repeat = %d, want %d", got, s.GetQueue().Repeat, RepeatOne)
	}
	if got := s.CycleRepeat(); got != RepeatOff || s.GetQueue().Repeat != RepeatOff {
		t.Fatalf("third cycle = %d, snapshot repeat = %d, want %d", got, s.GetQueue().Repeat, RepeatOff)
	}
}

func TestRepeatOneRedirectsAfterNaturalEnd(t *testing.T) {
	s := newQueueService()
	s.mu.Lock()
	s.queueIndex = 0 // A playing
	s.repeatMode = RepeatOne
	s.mu.Unlock()

	// A ends; YouTube auto-plays B. Repeat-one must try to replay A
	// (no window in tests, so PlayVideo fails and the queue falls back
	// to syncing with the arrived track B).
	prev := ytm.State{VideoID: "aaaaaaaaaaa", DurationSec: 100, PositionSec: 99.5}
	st := ytm.State{VideoID: "bbbbbbbbbbb"}
	s.onTrackChanged(prev, st)
	snap := s.GetQueue()
	if snap.CurrentIndex != 1 || snap.Entries[snap.CurrentIndex].Title != "B" {
		t.Fatalf("expected fallback sync to arrived B at index 1, got %+v", snap)
	}
}

func TestRepeatAllAtQueueEndOutsideTrack(t *testing.T) {
	s := newQueueService()
	s.mu.Lock()
	s.queueIndex = 3 // D, last entry
	s.repeatMode = RepeatAll
	s.mu.Unlock()

	// D ends; YouTube moves outside the queue. Repeat-all tries to wrap
	// to the first entry (fails without a window, queue deactivates in
	// the fallback instead of staying active pointing at D).
	prev := ytm.State{VideoID: "ddddddddddd", DurationSec: 130, PositionSec: 129.5}
	st := ytm.State{VideoID: "zzzzzzzzzzz"}
	s.onTrackChanged(prev, st)
	if snap := s.GetQueue(); snap.Active {
		t.Fatalf("expected deactivated queue after failed wrap, got %+v", snap)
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
