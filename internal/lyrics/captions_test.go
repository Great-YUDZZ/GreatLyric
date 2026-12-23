package lyrics

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIsInstrumental(t *testing.T) {
	yes := []string{"♪", "[Instrumental]", "\n♪\n♫\n", "Instrumental", "♬ Interlude ♬"}
	for _, s := range yes {
		if !IsInstrumentalText(s) {
			t.Errorf("IsInstrumentalText(%q) = false, want true", s)
		}
	}
	no := []string{"", "hello", "♪\nhello", "[Chorus]"}
	for _, s := range no {
		if IsInstrumentalText(s) {
			t.Errorf("IsInstrumentalText(%q) = true, want false", s)
		}
	}
	if IsInstrumentalLines(nil) {
		t.Error("empty lines must not be instrumental")
	}
	if !IsInstrumentalLines([]Line{{Text: "♪"}, {Text: "[Instrumental]"}}) {
		t.Error("expected instrumental lines")
	}
	if IsInstrumentalLines([]Line{{Text: "♪"}, {Text: "real lyric"}}) {
		t.Error("mixed lines must not be instrumental")
	}
}

func TestCaptionsProvider(t *testing.T) {
	body := `{"events":[
      {"tStartMs":1000,"segs":[{"utf8":"Hello "},{"utf8":"world"}]},
      {"tStartMs":1000,"segs":[{"utf8":"Hello "},{"utf8":"world"}]},
      {"tStartMs":3000,"segs":[{"utf8":"second line"}]}
    ]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("fmt") != "json3" {
			t.Errorf("fmt = %q, want json3", r.URL.Query().Get("fmt"))
		}
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	p := &CaptionsProvider{
		URL:  func(ctx context.Context) (string, error) { return srv.URL + "/api/timedtext?lang=en", nil },
		HTTP: srv.Client(),
	}
	res, err := p.Fetch(context.Background(), Track{Title: "x", Artist: "y"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != StatusSynced || len(res.Synced) != 2 {
		t.Fatalf("unexpected result: %+v", res)
	}
	if res.Synced[0].Text != "Hello world" || res.Synced[0].TimeSec != 1 {
		t.Fatalf("unexpected first line: %+v", res.Synced[0])
	}
}

func TestCaptionsProviderNoURL(t *testing.T) {
	p := &CaptionsProvider{URL: func(ctx context.Context) (string, error) { return "", nil }}
	res, err := p.Fetch(context.Background(), Track{Title: "x", Artist: "y"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != StatusNotFound {
		t.Fatalf("status = %q, want not found", res.Status)
	}
}
