package lyrics

import (
	"os"
	"testing"
)

func TestParseLRC(t *testing.T) {
	data, err := os.ReadFile("testdata/sample.lrc")
	if err != nil {
		t.Fatal(err)
	}
	lines := ParseLRC(string(data))

	want := []Line{
		{12.34, "First line"},
		{15, "Repeated chorus"},
		{20, "No fraction"},
		{25.5, "One digit fraction"},
		{30.123, "Three digits"},
		{40, "Word level"},
		{45, "Repeated chorus"},
	}
	if len(lines) != len(want) {
		t.Fatalf("got %d lines, want %d: %+v", len(lines), len(want), lines)
	}
	for i := range want {
		if lines[i].Text != want[i].Text || abs(lines[i].TimeSec-want[i].TimeSec) > 1e-9 {
			t.Errorf("line %d = %+v, want %+v", i, lines[i], want[i])
		}
	}
}

func TestParseLRCIgnoresMetadataAndEmptyText(t *testing.T) {
	lines := ParseLRC("[ar:Artist]\n[offset:500]\n[00:01.00]\n[00:02.00]Hi\n")
	if len(lines) != 1 || lines[0].Text != "Hi" || lines[0].TimeSec != 2 {
		t.Fatalf("unexpected lines: %+v", lines)
	}
}

func TestParseLRCEmptyInput(t *testing.T) {
	if lines := ParseLRC(""); len(lines) != 0 {
		t.Fatalf("expected no lines, got %+v", lines)
	}
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
