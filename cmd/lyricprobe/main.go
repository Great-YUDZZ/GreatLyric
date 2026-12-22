// Command lyricprobe is a small manual test harness for the lyrics package.
// It looks up a song on LRCLIB and prints the active line around a position.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Great-YUDZZ/GreatLyric/internal/lyrics"
)

func main() {
	title := flag.String("title", "", "track title")
	artist := flag.String("artist", "", "artist")
	album := flag.String("album", "", "album")
	duration := flag.Float64("duration", 0, "track duration in seconds")
	pos := flag.Float64("pos", 30, "playback position in seconds")
	offset := flag.Float64("offset", 0, "lyric offset in seconds")
	cacheDir := flag.String("cache", "", "cache directory (default: user cache dir)")
	flag.Parse()

	if *title == "" || *artist == "" {
		fmt.Fprintln(os.Stderr, "usage: lyricprobe -title T -artist A [-duration S] [-pos S] [-offset S]")
		os.Exit(2)
	}
	if *cacheDir == "" {
		base, err := os.UserCacheDir()
		if err != nil {
			base = os.TempDir()
		}
		*cacheDir = filepath.Join(base, "greatlyric", "lyrics")
	}

	client := lyrics.NewClient(lyrics.NewCache(*cacheDir))
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	start := time.Now()
	res, err := client.Lookup(ctx, lyrics.Track{
		Title: *title, Artist: *artist, Album: *album, DurationSec: *duration,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "lookup failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("status=%s source=%s elapsed=%s lines=%d\n", res.Status, res.Source, time.Since(start).Round(time.Millisecond), len(res.Synced))

	if res.Status != lyrics.StatusSynced {
		if res.Status == lyrics.StatusPlainOnly {
			fmt.Printf("plain lyrics available (%d bytes)\n", len(res.Plain))
		}
		return
	}
	idx := lyrics.FindActiveLineWithOffset(res.Synced, *pos, *offset)
	fmt.Printf("position=%.1fs offset=%.1fs active=%d\n", *pos, *offset, idx)
	for i := idx - 2; i <= idx+3; i++ {
		if i < 0 || i >= len(res.Synced) {
			continue
		}
		mark := " "
		if i == idx {
			mark = ">"
		}
		fmt.Printf("%s [%7.2f] %s\n", mark, res.Synced[i].TimeSec, res.Synced[i].Text)
	}
}
