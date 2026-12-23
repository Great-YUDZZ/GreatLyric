package lyrics

import (
	"context"
	"os"
	"path/filepath"
)

// LocalProvider reads user-supplied LRC files, one per track.
type LocalProvider struct {
	Dir string
}

func (p *LocalProvider) ID() string { return "local" }

func (p *LocalProvider) path(track Track) string {
	return filepath.Join(p.Dir, CacheKey(track)+".lrc")
}

func (p *LocalProvider) Fetch(ctx context.Context, track Track) (Result, error) {
	data, err := os.ReadFile(p.path(track))
	if err != nil {
		return Result{Status: StatusNotFound}, nil
	}
	lines := ParseLRC(string(data))
	if len(lines) == 0 {
		return Result{Status: StatusNotFound}, nil
	}
	if IsInstrumentalLines(lines) {
		return Result{Status: StatusInstrumental, Source: "local"}, nil
	}
	return Result{Status: StatusSynced, Synced: lines, Source: "local"}, nil
}

// Save stores an LRC file for a track.
func (p *LocalProvider) Save(track Track, content string) error {
	if err := os.MkdirAll(p.Dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(p.path(track), []byte(content), 0o644)
}

// Delete removes the stored LRC for a track.
func (p *LocalProvider) Delete(track Track) error {
	err := os.Remove(p.path(track))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

// Has reports whether a local LRC exists for the track.
func (p *LocalProvider) Has(track Track) bool {
	_, err := os.Stat(p.path(track))
	return err == nil
}
