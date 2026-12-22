package lyrics

import "testing"

func TestFindActiveLine(t *testing.T) {
	lines := []Line{{10, "a"}, {20, "b"}, {30, "c"}}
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
	lines := []Line{{10, "a"}, {20, "b"}}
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
	lines := []Line{{10.2, "a"}, {20.7, "b"}, {31.1, "c"}, {45.9, "d"}}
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
