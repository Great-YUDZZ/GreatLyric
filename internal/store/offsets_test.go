package store

import (
	"path/filepath"
	"testing"
)

func TestOffsetsPersist(t *testing.T) {
	path := filepath.Join(t.TempDir(), "offsets.json")
	o := NewOffsets(path)
	if got := o.Get("Song", "Artist"); got != 0 {
		t.Fatalf("initial offset = %d, want 0", got)
	}
	if err := o.Set("Song", "Artist", 250); err != nil {
		t.Fatal(err)
	}

	reloaded := NewOffsets(path)
	if got := reloaded.Get("song", "artist"); got != 250 {
		t.Fatalf("reloaded offset = %d, want 250", got)
	}

	// Zero removes the entry.
	if err := reloaded.Set("Song", "Artist", 0); err != nil {
		t.Fatal(err)
	}
	if got := NewOffsets(path).Get("Song", "Artist"); got != 0 {
		t.Fatalf("offset after removal = %d, want 0", got)
	}
}

func TestOffsetsMissingFile(t *testing.T) {
	o := NewOffsets(filepath.Join(t.TempDir(), "nope", "offsets.json"))
	if got := o.Get("A", "B"); got != 0 {
		t.Fatalf("got %d, want 0", got)
	}
	if err := o.Set("A", "B", -150); err != nil {
		t.Fatal(err)
	}
	if got := o.Get("A", "B"); got != -150 {
		t.Fatalf("got %d, want -150", got)
	}
}
