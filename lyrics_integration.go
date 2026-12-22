package main

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Great-YUDZZ/GreatLyric/internal/lyrics"
	"github.com/Great-YUDZZ/GreatLyric/internal/store"
)

var (
	lyricClient *lyrics.Client
	offsets     *store.Offsets

	lyricMu    sync.Mutex
	lyricKey   string
	lyricRes   lyrics.Result
	lastLineAt string
)

func initLyrics() {
	lyricClient = lyrics.NewClient(lyrics.NewCache(filepath.Join(appCacheDir(), "lyrics")))
	offsets = store.NewOffsets(filepath.Join(appDataDir(), "offsets.json"))
}

// ensureLyrics fetches lyrics when the song changes. The key is checked again
// after the await so a slow response for an old song never overwrites a new one.
func ensureLyrics(st playerState) {
	if st.Title == "" || st.Artist == "" {
		return
	}
	key := strings.ToLower(st.Title) + "|" + strings.ToLower(st.Artist)

	lyricMu.Lock()
	if key == lyricKey {
		lyricMu.Unlock()
		return
	}
	lyricKey = key
	lyricRes = lyrics.Result{}
	lastLineAt = ""
	lyricMu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	res, err := lyricClient.Lookup(ctx, lyrics.Track{
		Title: st.Title, Artist: st.Artist, Album: st.Album, DurationSec: st.DurationSec,
	})
	if err != nil {
		log.Printf("LYRICS ERROR | %q: %v", st.Title, err)
		return
	}

	lyricMu.Lock()
	defer lyricMu.Unlock()
	if lyricKey != key {
		log.Printf("LYRICS DROP | stale result for %q ignored", st.Title)
		return
	}
	lyricRes = res
	log.Printf("LYRICS | %q by %q | status=%s lines=%d source=%s", st.Title, st.Artist, res.Status, len(res.Synced), res.Source)
}

// printActiveLine prints the active lyric line once per change.
func printActiveLine(st playerState) {
	lyricMu.Lock()
	defer lyricMu.Unlock()
	if !lyricRes.HasSynced() {
		return
	}
	offsetSec := float64(offsets.Get(st.Title, st.Artist)) / 1000
	idx := lyrics.FindActiveLineWithOffset(lyricRes.Synced, st.PositionSec, offsetSec)
	if idx < 0 {
		return
	}
	line := lyricRes.Synced[idx]
	if line.Text == lastLineAt {
		return
	}
	lastLineAt = line.Text
	log.Printf("ACTIVE | [%7.2f] %s", line.TimeSec, line.Text)
}

func appDataDir() string {
	if dir := os.Getenv("XDG_DATA_HOME"); dir != "" {
		return filepath.Join(dir, "greatlyric")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "greatlyric")
}

func appCacheDir() string {
	if dir := os.Getenv("XDG_CACHE_HOME"); dir != "" {
		return filepath.Join(dir, "greatlyric")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".cache", "greatlyric")
}
