package lyrics

import (
	"context"
	"errors"
	"testing"
)

type fakeProvider struct {
	id    string
	res   Result
	err   error
	calls *int
}

func (f fakeProvider) ID() string { return f.id }
func (f fakeProvider) Fetch(ctx context.Context, track Track) (Result, error) {
	if f.calls != nil {
		*f.calls++
	}
	return f.res, f.err
}

func TestFetcherFallsBackToNextProvider(t *testing.T) {
	var callsA, callsB int
	f := NewFetcher(NewCache(t.TempDir()),
		fakeProvider{id: "a", res: Result{Status: StatusNotFound}, calls: &callsA},
		fakeProvider{id: "b", res: Result{Status: StatusSynced, Synced: []Line{{TimeSec: 1, Text: "hi"}}}, calls: &callsB},
	)
	track := Track{Title: "x", Artist: "y", DurationSec: 10}

	res, err := f.Lookup(context.Background(), track)
	if err != nil || res.Status != StatusSynced || res.Provider != "b" {
		t.Fatalf("unexpected result: %+v err=%v", res, err)
	}
	// Second lookup must come from the cache.
	if _, err := f.Lookup(context.Background(), track); err != nil {
		t.Fatal(err)
	}
	if callsA != 1 || callsB != 1 {
		t.Fatalf("providers called again: a=%d b=%d", callsA, callsB)
	}
}

func TestFetcherSyncedBeatsEarlierPlain(t *testing.T) {
	f := NewFetcher(nil,
		fakeProvider{id: "plain", res: Result{Status: StatusPlainOnly, Plain: "text"}},
		fakeProvider{id: "synced", res: Result{Status: StatusSynced, Synced: []Line{{TimeSec: 1, Text: "hi"}}}},
	)
	res, err := f.Lookup(context.Background(), Track{Title: "x", Artist: "y"})
	if err != nil || res.Status != StatusSynced || res.Provider != "synced" {
		t.Fatalf("unexpected result: %+v err=%v", res, err)
	}
}

func TestFetcherKeepsPlainWhenNothingIsSynced(t *testing.T) {
	f := NewFetcher(nil,
		fakeProvider{id: "plain", res: Result{Status: StatusPlainOnly, Plain: "text"}},
		fakeProvider{id: "none", res: Result{Status: StatusNotFound}},
	)
	res, _ := f.Lookup(context.Background(), Track{Title: "x", Artist: "y"})
	if res.Status != StatusPlainOnly || res.Plain != "text" {
		t.Fatalf("unexpected result: %+v", res)
	}
}

func TestFetcherSkipsErrorsAndReportsInstrumental(t *testing.T) {
	f := NewFetcher(nil,
		fakeProvider{id: "broken", err: errors.New("boom")},
		fakeProvider{id: "inst", res: Result{Status: StatusInstrumental}},
	)
	res, err := f.Lookup(context.Background(), Track{Title: "x", Artist: "y"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != StatusInstrumental || res.Provider != "inst" {
		t.Fatalf("unexpected result: %+v", res)
	}
}

func TestFetcherNotFound(t *testing.T) {
	f := NewFetcher(nil, fakeProvider{id: "none", res: Result{Status: StatusNotFound}})
	res, err := f.Lookup(context.Background(), Track{Title: "x", Artist: "y"})
	if err != nil || res.Status != StatusNotFound {
		t.Fatalf("unexpected result: %+v err=%v", res, err)
	}
}
