package lyrics

import "testing"

func TestFindActiveLine(t *testing.T) {
	lines := []Line{{TimeSec: 10, Text: "a"}, {TimeSec: 20, Text: "b"}, {TimeSec: 30, Text: "c"}}
	tests := []struct {
		pos  float64
		want int
	}{
		{0, -1},
		{9.99, -1},
		{10, 0},
		{19.99, 0},
		{20, 1},
		{25, 1},
		{30, 2},
		{1000, 2},
	}
	for _, tt := range tests {
		if got := FindActiveLine(lines, tt.pos); got != tt.want {
			t.Errorf("FindActiveLine(pos=%v) = %d, want %d", tt.pos, got, tt.want)
		}
	}
}

func TestFindActiveLineEmpty(t *testing.T) {
	if got := FindActiveLine(nil, 10); got != -1 {
		t.Fatalf("got %d, want -1", got)
	}
}

func TestFindActiveLineWithOffset(t *testing.T) {
	lines := []Line{{TimeSec: 10, Text: "a"}, {TimeSec: 20, Text: "b"}}
	if got := FindActiveLineWithOffset(lines, 18, 2); got != 1 {
		t.Errorf("positive offset: got %d, want 1", got)
	}
	if got := FindActiveLineWithOffset(lines, 22, -2); got != 1 {
		t.Errorf("negative offset: got %d, want 1", got)
	}
}

// TestLineSwitchLatency simulates player events every 500 ms (the Fase 0 rate)
// and checks that a line becomes active at most 500 ms after its timestamp.
func TestLineSwitchLatency(t *testing.T) {
	lines := []Line{{TimeSec: 10.2, Text: "a"}, {TimeSec: 20.7, Text: "b"}, {TimeSec: 31.1, Text: "c"}, {TimeSec: 45.9, Text: "d"}}
	const tick = 0.5
	for _, line := range lines {
		activatedAt := -1.0
		for pos := 0.0; pos < line.TimeSec+tick; pos += tick {
			idx := FindActiveLine(lines, pos)
			if idx >= 0 && lines[idx].TimeSec == line.TimeSec {
				activatedAt = pos
				break
			}
		}
		if activatedAt < 0 || activatedAt-line.TimeSec > tick+1e-9 {
			t.Errorf("line at %.1fs activated at %.1fs (delay %.1fs), want <= %.1fs",
				line.TimeSec, activatedAt, activatedAt-line.TimeSec, tick)
		}
	}
}

func TestFindState(t *testing.T) {
	lines := []Line{
		{TimeSec: 10, EndSec: 15, Text: "a b", Words: []Word{
			{Text: "a ", StartSec: 10, EndSec: 12},
			{Text: "b", StartSec: 12, EndSec: 15},
		}},
		{TimeSec: 15, EndSec: 20, Text: "c"},
	}

	before := FindState(lines, 5)
	if before.Index != -1 {
		t.Errorf("before first line: %+v", before)
	}

	mid := FindState(lines, 13)
	if mid.Index != 0 || mid.WordIndex != 1 {
		t.Errorf("mid word: %+v", mid)
	}
	if mid.WordProgress < 0.3 || mid.WordProgress > 0.4 {
		t.Errorf("word progress = %.2f, want about 0.33", mid.WordProgress)
	}
	if mid.LineProgress < 0.5 {
		t.Errorf("line progress = %.2f", mid.LineProgress)
	}

	plain := FindState(lines, 17)
	if plain.Index != 1 || plain.WordIndex != 0 || plain.WordProgress != 0 {
		t.Errorf("line without words: %+v", plain)
	}

	end := FindState(lines, 100)
	if end.Index != 1 || end.LineProgress != 1 {
		t.Errorf("after last line: %+v", end)
	}
}
