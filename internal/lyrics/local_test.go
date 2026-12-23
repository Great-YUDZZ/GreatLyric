package lyrics

import (
	"context"
	"path/filepath"
	"testing"
)

func TestLocalProviderRoundTrip(t *testing.T) {
	p := &LocalProvider{Dir: filepath.Join(t.TempDir(), "lyrics-local")}
	track := Track{Title: "Song", Artist: "Artist", DurationSec: 200}

	res, err := p.Fetch(context.Background(), track)
	if err != nil || res.Status != StatusNotFound {
		t.Fatalf("expected not found, got %+v err=%v", res, err)
	}

	content := "[00:01.00]first line\n[00:05.00]second line\n[00:09.00]last line\n"
	if err := p.Save(track, content); err != nil {
		t.Fatal(err)
	}
	if !p.Has(track) {
		t.Fatal("expected a saved file")
	}

	res, err = p.Fetch(context.Background(), track)
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != StatusSynced || len(res.Synced) != 3 || res.Source != "local" {
		t.Fatalf("unexpected result: %+v", res)
	}

	if err := p.Delete(track); err != nil {
		t.Fatal(err)
	}
	if p.Has(track) {
		t.Fatal("expected the file to be gone")
	}
	// Deleting twice must not fail.
	if err := p.Delete(track); err != nil {
		t.Fatal(err)
	}
}

func TestLocalProviderInstrumental(t *testing.T) {
	p := &LocalProvider{Dir: t.TempDir()}
	track := Track{Title: "Song", Artist: "Artist", DurationSec: 200}
	if err := p.Save(track, "[00:01.00]♪\n[00:05.00][Instrumental]\n"); err != nil {
		t.Fatal(err)
	}
	res, err := p.Fetch(context.Background(), track)
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != StatusInstrumental {
		t.Fatalf("status = %q, want instrumental", res.Status)
	}
}
