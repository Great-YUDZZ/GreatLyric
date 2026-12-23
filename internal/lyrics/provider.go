package lyrics

import (
	"context"
	"log"
)

// Provider is one lyrics source.
type Provider interface {
	ID() string
	Fetch(ctx context.Context, track Track) (Result, error)
}

// Fetcher tries providers in priority order and caches the outcome.
type Fetcher struct {
	cache     *Cache
	providers []Provider
}

func NewFetcher(cache *Cache, providers ...Provider) *Fetcher {
	return &Fetcher{cache: cache, providers: providers}
}

// ProviderIDs returns the configured order.
func (f *Fetcher) ProviderIDs() []string {
	out := make([]string, 0, len(f.providers))
	for _, p := range f.providers {
		out = append(out, p.ID())
	}
	return out
}

// Lookup returns synced lyrics from the first provider that has them,
// otherwise the first plain result. Instrumental-only sources are reported as
// such. Errors from one provider do not stop the others.
func (f *Fetcher) Lookup(ctx context.Context, track Track) (Result, error) {
	if f.cache != nil {
		if r, ok := f.cache.Get(track); ok {
			return r, nil
		}
	}

	var plain *Result
	var instrumental *Result
	for _, p := range f.providers {
		res, err := p.Fetch(ctx, track)
		if err != nil {
			log.Printf("lyrics: provider %s: %v", p.ID(), err)
			continue
		}
		res.Provider = p.ID()
		switch {
		case res.Status == StatusSynced && len(res.Synced) > 0:
			f.put(track, res)
			return res, nil
		case res.Status == StatusPlainOnly && plain == nil:
			plain = &res
		case res.Status == StatusInstrumental && instrumental == nil:
			instrumental = &res
		}
	}

	if plain != nil {
		f.put(track, *plain)
		return *plain, nil
	}
	if instrumental != nil {
		f.put(track, *instrumental)
		return *instrumental, nil
	}
	out := Result{Status: StatusNotFound}
	f.put(track, out)
	return out, nil
}

func (f *Fetcher) put(track Track, res Result) {
	if f.cache == nil {
		return
	}
	if err := f.cache.Put(track, res); err != nil {
		log.Printf("lyrics: cache write: %v", err)
	}
}
