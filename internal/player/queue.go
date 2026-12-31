package player

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"time"

	"github.com/Great-YUDZZ/GreatLyric/internal/ytm"
)

// QueueEntry is one playable item in the editable session queue. The ID is a
// stable handle for UI operations (remove, reorder, play now) and stays unique
// even when the same video appears twice in a playlist.
type QueueEntry struct {
	ID          string  `json:"id"`
	VideoID     string  `json:"videoId"`
	Title       string  `json:"title"`
	Artist      string  `json:"artist"`
	DurationSec float64 `json:"durationSec"`
}

// Repeat modes for the session queue, cycled by CycleRepeat.
const (
	RepeatOff = 0
	RepeatAll = 1
	RepeatOne = 2
)

// QueueSnapshot is the full queue state sent to the UI. Entries keep their
// playback order; CurrentIndex points at the entry that is playing (or -1).
// Entries before it already played this session; entries after it are the
// upcoming songs.
type QueueSnapshot struct {
	PlaylistID   string       `json:"playlistId"`
	Active       bool         `json:"active"`
	CurrentIndex int          `json:"currentIndex"`
	Edited       bool         `json:"edited"`
	Repeat       int          `json:"repeat"`
	Entries      []QueueEntry `json:"entries"`
}

// playlistCacheTTL bounds how long a cached playlist scan is trusted for
// direct playback before opening the playlist again to rescan it.
const playlistCacheTTL = 7 * 24 * time.Hour

type cachedPlaylist struct {
	Contents ytm.PlaylistContents `json:"contents"`
	CachedAt time.Time            `json:"cachedAt"`
}

// contentsComplete reports whether a scan carries durations for at least half
// its items. Incomplete scans (titles only) are shown in the UI right away
// but do not count as a usable cache entry for direct playback.
func contentsComplete(pc ytm.PlaylistContents) bool {
	if len(pc.Items) == 0 {
		return false
	}
	withDuration := 0
	for _, item := range pc.Items {
		if item.DurationSec > 0 {
			withDuration++
		}
	}
	return withDuration*2 >= len(pc.Items)
}

// loadPlaylistCacheLocked seeds playlistContents from the disk cache so
// playlists open instantly after a restart. Caller holds mu (or is.New).
func (s *Service) loadPlaylistCacheLocked() {
	if s.playlistCachePath == "" {
		return
	}
	data, err := os.ReadFile(s.playlistCachePath)
	if err != nil {
		return
	}
	var saved map[string]cachedPlaylist
	if json.Unmarshal(data, &saved) != nil {
		log.Printf("queue: playlist cache corrupt, starting empty")
		return
	}
	if s.playlistContents == nil {
		s.playlistContents = map[string]ytm.PlaylistContents{}
	}
	if s.cacheTimes == nil {
		s.cacheTimes = map[string]time.Time{}
	}
	for id, cp := range saved {
		s.playlistContents[id] = cp.Contents
		s.cacheTimes[id] = cp.CachedAt
	}
	log.Printf("queue: loaded %d cached playlists from disk", len(saved))
}

// savePlaylistCacheLocked persists all cached playlist contents. Caller holds mu.
func (s *Service) savePlaylistCacheLocked() {
	if s.playlistCachePath == "" {
		return
	}
	saved := make(map[string]cachedPlaylist, len(s.playlistContents))
	for id, pc := range s.playlistContents {
		saved[id] = cachedPlaylist{Contents: pc, CachedAt: s.cacheTimes[id]}
	}
	data, err := json.MarshalIndent(saved, "", "  ")
	if err != nil {
		log.Printf("queue: playlist cache marshal: %v", err)
		return
	}
	if err := os.MkdirAll(filepath.Dir(s.playlistCachePath), 0o755); err != nil {
		log.Printf("queue: playlist cache dir: %v", err)
		return
	}
	tmp := s.playlistCachePath + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		log.Printf("queue: playlist cache write: %v", err)
		return
	}
	if err := os.Rename(tmp, s.playlistCachePath); err != nil {
		log.Printf("queue: playlist cache rename: %v", err)
	}
}

// mergePlaylistContents keeps artist/duration values from an earlier, more
// complete scan when a later scan of the same playlist arrives with empty
// fields. Scans repeat while pages settle, and a thinner scan must never
// downgrade what the UI already shows.
func mergePlaylistContents(old, next ytm.PlaylistContents) ytm.PlaylistContents {
	if old.ID == "" || old.ID != next.ID || len(old.Items) != len(next.Items) {
		return next
	}
	items := make([]ytm.PlaylistItem, len(next.Items))
	copy(items, next.Items)
	for i := range items {
		if items[i].VideoID != old.Items[i].VideoID {
			continue
		}
		if items[i].Artist == "" {
			items[i].Artist = old.Items[i].Artist
		}
		if items[i].DurationSec == 0 {
			items[i].DurationSec = old.Items[i].DurationSec
		}
	}
	next.Items = items
	return next
}

// startQueueLocked (re)builds the queue from a scanned playlist. Caller holds mu.
func (s *Service) startQueueLocked(pc ytm.PlaylistContents) {
	entries := make([]QueueEntry, 0, len(pc.Items))
	for _, item := range pc.Items {
		s.queueSeq++
		entries = append(entries, QueueEntry{
			ID:          fmt.Sprintf("q%d", s.queueSeq),
			VideoID:     item.VideoID,
			Title:       item.Title,
			Artist:      item.Artist,
			DurationSec: item.DurationSec,
		})
	}
	s.queueEntries = entries
	s.queuePlaylistID = pc.ID
	s.queueActive = true
	s.queueIndex = -1
	s.expectedEntryID = ""
}

// queueSnapshotLocked copies the current queue for the UI. Caller holds mu.
func (s *Service) queueSnapshotLocked() QueueSnapshot {
	entries := make([]QueueEntry, len(s.queueEntries))
	copy(entries, s.queueEntries)
	idx := -1
	if s.queueActive {
		idx = s.queueIndex
	}
	return QueueSnapshot{
		PlaylistID:   s.queuePlaylistID,
		Active:       s.queueActive,
		CurrentIndex: idx,
		Edited:       s.queueEditedLocked(),
		Repeat:       s.repeatMode,
		Entries:      entries,
	}
}

// queueEditedLocked reports whether the session order differs from the
// scanned playlist (reordered or items removed). Caller holds mu.
func (s *Service) queueEditedLocked() bool {
	pc, ok := s.playlistContents[s.queuePlaylistID]
	if !ok {
		return false
	}
	if len(s.queueEntries) != len(pc.Items) {
		return true
	}
	for i, e := range s.queueEntries {
		if e.VideoID != pc.Items[i].VideoID {
			return true
		}
	}
	return false
}

func (s *Service) emitQueue(snap QueueSnapshot) {
	s.emit("queue:changed", snap)
}

// GetQueue returns the current session queue.
func (s *Service) GetQueue() QueueSnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.queueSnapshotLocked()
}

// CycleRepeat rotates the repeat mode off -> playlist -> one -> off and
// returns the new mode. It applies to the session queue: RepeatAll wraps
// to the first entry at the end (manual skip included), RepeatOne
// replays the current entry when it ends naturally.
func (s *Service) CycleRepeat() int {
	s.mu.Lock()
	s.repeatMode = (s.repeatMode + 1) % 3
	mode := s.repeatMode
	snap := s.queueSnapshotLocked()
	s.mu.Unlock()
	log.Printf("queue: repeat mode = %d", mode)
	s.emitQueue(snap)
	return mode
}

// findQueueEntryLocked returns the index of an entry ID, or -1. Caller holds mu.
func (s *Service) findQueueEntryLocked(id string) int {
	for i, e := range s.queueEntries {
		if e.ID == id {
			return i
		}
	}
	return -1
}

// findQueueByVideoLocked finds an entry by video ID, preferring the first
// occurrence after `after`. Caller holds mu.
func (s *Service) findQueueByVideoLocked(videoID string, after int) int {
	for i := after + 1; i < len(s.queueEntries); i++ {
		if s.queueEntries[i].VideoID == videoID {
			return i
		}
	}
	for i := 0; i <= after && i < len(s.queueEntries); i++ {
		if s.queueEntries[i].VideoID == videoID {
			return i
		}
	}
	return -1
}

// upcomingStartLocked is the index where upcoming (not yet played) entries
// begin: right after the current entry, or the whole list when nothing from
// the queue is playing yet. Caller holds mu.
func (s *Service) upcomingStartLocked() int {
	if s.queueIndex >= 0 {
		return s.queueIndex + 1
	}
	return 0
}

// playQueueEntryLocked marks an entry as the expected next track. Caller
// holds mu and must navigate after unlocking.
func (s *Service) playQueueEntryLocked(index int) QueueEntry {
	entry := s.queueEntries[index]
	s.queueIndex = index
	s.expectedEntryID = entry.ID
	return entry
}

// navigateToEntry plays an entry in the hidden window and reverts the
// optimistic queue position when navigation is refused.
func (s *Service) navigateToEntry(entry QueueEntry, playlistID string, prevIndex int, prevExpected string) error {
	if s.ytm == nil {
		return fmt.Errorf("pemutar YouTube Music belum siap")
	}
	if err := s.ytm.PlayVideo(entry.VideoID, playlistID); err != nil {
		s.mu.Lock()
		if s.expectedEntryID == entry.ID {
			s.expectedEntryID = prevExpected
			s.queueIndex = prevIndex
			if s.queueIndex >= len(s.queueEntries) {
				s.queueIndex = len(s.queueEntries) - 1
			}
		}
		s.mu.Unlock()
		return err
	}
	return nil
}

// PlayQueueItem plays one upcoming entry right now.
func (s *Service) PlayQueueItem(entryID string) error {
	s.mu.Lock()
	if !s.queueActive {
		s.mu.Unlock()
		return fmt.Errorf("antrean belum aktif")
	}
	idx := s.findQueueEntryLocked(entryID)
	if idx < 0 {
		s.mu.Unlock()
		return fmt.Errorf("lagu tidak ditemukan di antrean")
	}
	prevIndex, prevExpected := s.queueIndex, s.expectedEntryID
	entry := s.playQueueEntryLocked(idx)
	playlistID := s.queuePlaylistID
	s.mu.Unlock()

	if err := s.navigateToEntry(entry, playlistID, prevIndex, prevExpected); err != nil {
		return err
	}
	s.mu.Lock()
	snap := s.queueSnapshotLocked()
	s.mu.Unlock()
	s.emitQueue(snap)
	return nil
}

// RemoveQueueItem drops an upcoming entry from this session's queue. The
// original YouTube playlist is never modified. The playing entry and entries
// that already played cannot be removed.
func (s *Service) RemoveQueueItem(entryID string) error {
	s.mu.Lock()
	if !s.queueActive {
		s.mu.Unlock()
		return fmt.Errorf("antrean belum aktif")
	}
	idx := s.findQueueEntryLocked(entryID)
	if idx < 0 {
		s.mu.Unlock()
		return fmt.Errorf("lagu tidak ditemukan di antrean")
	}
	if idx < s.upcomingStartLocked() {
		s.mu.Unlock()
		return fmt.Errorf("lagu yang sedang atau sudah diputar tidak bisa dihapus dari antrean")
	}
	s.queueEntries = append(s.queueEntries[:idx], s.queueEntries[idx+1:]...)
	snap := s.queueSnapshotLocked()
	s.mu.Unlock()
	s.emitQueue(snap)
	return nil
}

// ReorderQueue replaces the order of the upcoming entries. entryIDs must be
// exactly the upcoming entry IDs in their new order; the already played part
// and the current entry keep their positions.
func (s *Service) ReorderQueue(entryIDs []string) error {
	s.mu.Lock()
	if !s.queueActive {
		s.mu.Unlock()
		return fmt.Errorf("antrean belum aktif")
	}
	start := s.upcomingStartLocked()
	upcoming := s.queueEntries[start:]
	if len(entryIDs) != len(upcoming) {
		s.mu.Unlock()
		return fmt.Errorf("daftar antrean tidak cocok, urutan tidak diubah")
	}
	byID := make(map[string]QueueEntry, len(upcoming))
	for _, e := range upcoming {
		byID[e.ID] = e
	}
	reordered := make([]QueueEntry, 0, len(upcoming))
	for _, id := range entryIDs {
		e, ok := byID[id]
		if !ok {
			s.mu.Unlock()
			return fmt.Errorf("daftar antrean tidak cocok, urutan tidak diubah")
		}
		reordered = append(reordered, e)
		delete(byID, id)
	}
	if len(byID) != 0 {
		s.mu.Unlock()
		return fmt.Errorf("daftar antrean tidak cocok, urutan tidak diubah")
	}
	s.queueEntries = append(s.queueEntries[:start], reordered...)
	snap := s.queueSnapshotLocked()
	s.mu.Unlock()
	log.Printf("queue: reordered, %d upcoming", len(reordered))
	s.emitQueue(snap)
	return nil
}

// shuffleQueueSegmentLocked randomly permutes entries[start:] in place,
// keeping earlier entries (the playing and already-played ones) fixed.
// It retries a few times so the visible order actually changes. Caller holds mu.
func (s *Service) shuffleQueueSegmentLocked(start int) {
	if start < 0 {
		start = 0
	}
	if start >= len(s.queueEntries) {
		return
	}
	segment := s.queueEntries[start:]
	if len(segment) < 2 {
		return
	}
	original := make([]string, len(segment))
	for i, e := range segment {
		original[i] = e.ID
	}
	changed := func() bool {
		for i, e := range segment {
			if e.ID != original[i] {
				return true
			}
		}
		return false
	}
	for attempt := 0; attempt < 10; attempt++ {
		rand.Shuffle(len(segment), func(i, j int) {
			segment[i], segment[j] = segment[j], segment[i]
		})
		if changed() {
			break
		}
	}
}

// ShuffleQueue randomizes the upcoming entries of the active queue. The
// currently playing song (and everything before it) keeps its position;
// playback then follows the new random order. ResetQueue restores the
// playlist order.
func (s *Service) ShuffleQueue() error {
	s.mu.Lock()
	if !s.queueActive || len(s.queueEntries) == 0 {
		s.mu.Unlock()
		return fmt.Errorf("antrean belum aktif")
	}
	start := s.upcomingStartLocked()
	if len(s.queueEntries)-start < 2 {
		s.mu.Unlock()
		return fmt.Errorf("lagu berikutnya belum cukup untuk diacak")
	}
	s.shuffleQueueSegmentLocked(start)
	snap := s.queueSnapshotLocked()
	s.mu.Unlock()
	log.Printf("queue: shuffled %d upcoming entries", len(snap.Entries)-start)
	s.emitQueue(snap)
	return nil
}

// PlayPlaylistShuffled starts a playlist from a random first track and
// plays the remaining tracks in a shuffled session order. With complete
// (or partial but identified) cached contents it plays immediately;
// otherwise the shuffled first play happens as soon as the scan seeds the
// queue (see OnPlaylistContents).
func (s *Service) PlayPlaylistShuffled(id string) error {
	s.mu.Lock()
	if s.queueActive && s.queuePlaylistID == id && len(s.queueEntries) > 0 {
		s.shuffleQueueSegmentLocked(0)
	} else if pc, ok := s.playlistContents[id]; ok && len(pc.Items) > 0 {
		s.startQueueLocked(pc)
		s.shuffleQueueSegmentLocked(0)
	} else {
		s.queuePlaylistID = id
		s.queueActive = true
		s.queueEntries = nil
		s.queueIndex = -1
		s.expectedEntryID = ""
		s.queueShufflePending = true
		snap := s.queueSnapshotLocked()
		s.mu.Unlock()
		s.emitQueue(snap)
		return s.ytm.PlayPlaylist(id)
	}
	s.queueShufflePending = false
	var first *QueueEntry
	for i := range s.queueEntries {
		if s.queueEntries[i].VideoID != "" {
			e := s.queueEntries[i]
			first = &e
			break
		}
	}
	snap := s.queueSnapshotLocked()
	s.mu.Unlock()
	log.Printf("queue: shuffle-play playlist %q from %d entries", id, len(snap.Entries))
	s.emitQueue(snap)
	s.schedulePlaylistEnrichment(id)
	if first != nil {
		return s.PlayQueueItem(first.ID)
	}
	return s.ytm.PlayPlaylistDirect(id)
}

// ResetQueue restores the playlist's original scanned order, undoing removes
// and reordering from this session.
func (s *Service) ResetQueue() error {
	s.mu.Lock()
	pc, ok := s.playlistContents[s.queuePlaylistID]
	if !s.queueActive || !ok {
		s.mu.Unlock()
		return fmt.Errorf("urutan asli playlist tidak tersedia")
	}
	currentID := ""
	if s.queueIndex >= 0 && s.queueIndex < len(s.queueEntries) {
		currentID = s.queueEntries[s.queueIndex].VideoID
	}
	s.queueShufflePending = false
	s.startQueueLocked(pc)
	if currentID != "" {
		s.queueIndex = s.findQueueByVideoLocked(currentID, -1)
	}
	snap := s.queueSnapshotLocked()
	s.mu.Unlock()
	log.Printf("queue: reset to playlist order")
	s.emitQueue(snap)
	return nil
}

// RefreshPlaylist forces a rescan of a playlist from YouTube Music,
// bypassing the disk cache. When the scan completes, playback starts from the
// playlist (the same flow as opening an uncached playlist).
func (s *Service) RefreshPlaylist(id string) error {
	s.mu.Lock()
	s.queueShufflePending = false
	s.queuePlaylistID = id
	s.queueActive = true
	s.queueEntries = nil
	s.queueIndex = -1
	s.expectedEntryID = ""
	snap := s.queueSnapshotLocked()
	s.mu.Unlock()
	s.emitQueue(snap)
	return s.ytm.PlayPlaylist(id)
}

// playAdjacentInQueue navigates to the entry before or after the current one
// in the edited order. It reports false when the queue cannot drive playback.
//
// Fast path: when the session order is still the playlist's original order,
// the adjacent entry is exactly YouTube Music's own next/previous, so the
// player's buttons switch tracks in-page with no page load at all — the
// reliable path (full loads while media plays intermittently wedge the
// hidden webview, which is why skip sometimes worked and sometimes froze
// playback). Edited/shuffled orders cannot use the buttons (YouTube would
// advance in its own order), so they fall back to a paused load via
// navigateToEntry. A failed button navigation is reconciled by
// onTrackChanged reverting the optimistic index to the sounding track.
func (s *Service) playAdjacentInQueue(delta int) bool {
	s.mu.Lock()
	if !s.queueActive || s.queueIndex < 0 {
		s.mu.Unlock()
		return false
	}
	target := s.queueIndex + delta
	wrapped := false
	if (target < 0 || target >= len(s.queueEntries)) && s.repeatMode == RepeatAll && len(s.queueEntries) > 0 {
		if delta > 0 {
			target = 0
		} else {
			target = len(s.queueEntries) - 1
		}
		wrapped = true
	}
	if target < 0 || target >= len(s.queueEntries) {
		s.mu.Unlock()
		return false
	}
	prevIndex, prevExpected := s.queueIndex, s.expectedEntryID
	entry := s.playQueueEntryLocked(target)
	playlistID := s.queuePlaylistID
	// A wrapped jump is not YouTube's own next/previous, so it cannot
	// use the button fast path.
	useButton := !wrapped && !s.queueEditedLocked()
	s.mu.Unlock()

	if useButton {
		if s.ytm == nil || !s.ytm.Ready() {
			s.mu.Lock()
			if s.expectedEntryID == entry.ID {
				s.expectedEntryID = prevExpected
				s.queueIndex = prevIndex
			}
			s.mu.Unlock()
			return false
		}
		if delta > 0 {
			s.ytm.Next()
		} else {
			s.ytm.Previous()
		}
		s.mu.Lock()
		snap := s.queueSnapshotLocked()
		s.mu.Unlock()
		s.emitQueue(snap)
		return true
	}

	if err := s.navigateToEntry(entry, playlistID, prevIndex, prevExpected); err != nil {
		log.Printf("queue: navigate next/prev failed: %v", err)
		return false
	}
	s.mu.Lock()
	snap := s.queueSnapshotLocked()
	s.mu.Unlock()
	s.emitQueue(snap)
	return true
}

// onTrackChanged reconciles the queue after the player moved to a new video:
// confirm our own navigation, enforce the edited order when a track ends
// naturally, sync when the user skips inside YouTube, and deactivate when
// playback leaves the queue entirely.
func (s *Service) onTrackChanged(prev, st ytm.State) {
	if st.VideoID != "" && prev.VideoID == st.VideoID {
		// Same track still sounding. If we expected a navigation to a
		// different entry and the old track is audibly continuing well
		// past its start, the navigation silently failed (button click
		// missed, load wedged): revert the optimistic queue position
		// to the track that is actually playing instead of leaving
		// the panel pointing at a song that is not sounding.
		s.mu.Lock()
		if s.queueActive && s.expectedEntryID != "" && st.Playing && st.PositionSec > 3 {
			if idx := s.findQueueEntryLocked(s.expectedEntryID); idx >= 0 && s.queueEntries[idx].VideoID != st.VideoID {
				expectedVideo := s.queueEntries[idx].VideoID
				s.expectedEntryID = ""
				if actual := s.findQueueByVideoLocked(st.VideoID, -1); actual >= 0 {
					s.queueIndex = actual
				}
				snap := s.queueSnapshotLocked()
				s.mu.Unlock()
				log.Printf("queue: navigation to %q never landed, resynced to sounding %q", expectedVideo, st.VideoID)
				s.emitQueue(snap)
				return
			}
		}
		s.mu.Unlock()
		return
	}
	if st.VideoID == "" {
		return
	}

	s.mu.Lock()
	if !s.queueActive {
		s.mu.Unlock()
		return
	}

	// Our own navigation landed where we asked.
	if s.expectedEntryID != "" {
		if idx := s.findQueueEntryLocked(s.expectedEntryID); idx >= 0 && s.queueEntries[idx].VideoID == st.VideoID {
			s.queueIndex = idx
			s.expectedEntryID = ""
			snap := s.queueSnapshotLocked()
			s.mu.Unlock()
			s.emitQueue(snap)
			return
		}
		s.expectedEntryID = ""
	}

	ended := prev.DurationSec > 0 && prev.PositionSec >= prev.DurationSec-2.5

	idx := s.findQueueByVideoLocked(st.VideoID, s.queueIndex)
	if idx < 0 {
		// YouTube advanced outside the queue. If the previous track
		// ended naturally and a repeat mode is on, loop instead of
		// deactivating: repeat-one replays the ended entry, repeat-all
		// wraps to the first entry.
		if ended && s.repeatMode != RepeatOff && len(s.queueEntries) > 0 && s.queueIndex >= 0 && s.queueIndex < len(s.queueEntries) {
			var target QueueEntry
			if s.repeatMode == RepeatOne {
				target = s.queueEntries[s.queueIndex]
			} else {
				target = s.queueEntries[0]
				s.queueIndex = 0
			}
			s.expectedEntryID = target.ID
			playlistID := s.queuePlaylistID
			mode := s.repeatMode
			s.mu.Unlock()
			log.Printf("queue: repeat mode %d at queue end, looping to %q (ytm played %q)", mode, target.VideoID, st.VideoID)
			if s.ytm == nil || s.ytm.PlayVideo(target.VideoID, playlistID) != nil {
				s.mu.Lock()
				s.expectedEntryID = ""
				s.queueActive = false
				s.queueIndex = -1
				s.queuePlaylistID = ""
				s.queueEntries = nil
				snap := s.queueSnapshotLocked()
				s.mu.Unlock()
				s.emitQueue(snap)
				return
			}
			s.mu.Lock()
			snap := s.queueSnapshotLocked()
			s.mu.Unlock()
			s.emitQueue(snap)
			return
		}
		// Playback left the queue (for example a search in the YT window).
		s.queueActive = false
		s.queueIndex = -1
		s.queuePlaylistID = ""
		s.queueEntries = nil
		snap := s.queueSnapshotLocked()
		s.mu.Unlock()
		log.Printf("queue: playback left the queue, deactivated")
		s.emitQueue(snap)
		return
	}

	// Repeat-one: a track that ended naturally replays itself, even
	// though YouTube already advanced to its own next item.
	if ended && s.repeatMode == RepeatOne && s.queueIndex >= 0 && s.queueIndex < len(s.queueEntries) {
		currentEntry := s.queueEntries[s.queueIndex]
		s.expectedEntryID = currentEntry.ID
		playlistID := s.queuePlaylistID
		s.mu.Unlock()
		log.Printf("queue: repeat-one replaying %q, ytm played %q", currentEntry.VideoID, st.VideoID)
		if s.ytm == nil || s.ytm.PlayVideo(currentEntry.VideoID, playlistID) != nil {
			s.mu.Lock()
			s.expectedEntryID = ""
			if current := s.findQueueByVideoLocked(st.VideoID, -1); current >= 0 {
				s.queueIndex = current
			}
			snap := s.queueSnapshotLocked()
			s.mu.Unlock()
			s.emitQueue(snap)
			return
		}
		s.mu.Lock()
		snap := s.queueSnapshotLocked()
		s.mu.Unlock()
		s.emitQueue(snap)
		return
	}

	// A track that ended naturally should be followed by our edited next
	// entry. YouTube auto-plays its own next item, so redirect when needed.
	if ended && s.queueIndex >= 0 && s.queueIndex+1 < len(s.queueEntries) {
		nextEntry := s.queueEntries[s.queueIndex+1]
		if nextEntry.VideoID != st.VideoID {
			target := s.queueIndex + 1
			s.queueIndex = target
			s.expectedEntryID = nextEntry.ID
			playlistID := s.queuePlaylistID
			s.mu.Unlock()
			log.Printf("queue: redirect auto-advance to %q, ytm played %q", nextEntry.VideoID, st.VideoID)
			if s.ytm == nil || s.ytm.PlayVideo(nextEntry.VideoID, playlistID) != nil {
				s.mu.Lock()
				s.expectedEntryID = ""
				if current := s.findQueueByVideoLocked(st.VideoID, -1); current >= 0 {
					s.queueIndex = current
				}
				snap := s.queueSnapshotLocked()
				s.mu.Unlock()
				s.emitQueue(snap)
				return
			}
			s.mu.Lock()
			snap := s.queueSnapshotLocked()
			s.mu.Unlock()
			s.emitQueue(snap)
			return
		}
	}

	// YouTube advanced in the same order we expect, or the user skipped
	// manually: adopt the arrived entry as current.
	s.queueIndex = idx
	snap := s.queueSnapshotLocked()
	s.mu.Unlock()
	s.emitQueue(snap)
}
