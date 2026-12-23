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

	want := []struct {
		time float64
		text string
	}{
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
		if lines[i].Text != want[i].text || abs(lines[i].TimeSec-want[i].time) > 1e-9 {
			t.Errorf("line %d = %+v, want %+v", i, lines[i], want[i])
		}
		if lines[i].EndSec <= lines[i].TimeSec {
			t.Errorf("line %d has invalid end: %+v", i, lines[i])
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

func TestParseLRCWordTimings(t *testing.T) {
	lines := ParseLRC("[00:10.00]<00:10.00>Hello <00:11.00>world\n[00:14.00]next line\n[00:18.00]end\n")
	if len(lines) != 3 {
		t.Fatalf("got %d lines", len(lines))
	}
	first := lines[0]
	if first.WordsEstimated {
		t.Error("enhanced LRC words must not be marked estimated")
	}
	if first.Text != "Hello world" {
		t.Errorf("text = %q", first.Text)
	}
	if len(first.Words) != 2 {
		t.Fatalf("words = %+v", first.Words)
	}
	if first.Words[0].StartSec != 10 || first.Words[1].StartSec != 11 {
		t.Errorf("word starts = %+v", first.Words)
	}
	if first.Words[0].EndSec != 11 || first.Words[1].EndSec != first.EndSec {
		t.Errorf("word ends = %+v", first.Words)
	}
	if !lines[1].WordsEstimated || len(lines[1].Words) == 0 {
		t.Errorf("line without word timestamps should be estimated: %+v", lines[1])
	}
}

func TestParseLRCSingerAndBacking(t *testing.T) {
	lines := ParseLRC("[00:01.00][v2]Together\n[00:03.00](ooh ooh)\n[00:05.00]Lead\n")
	if lines[0].Singer != 2 {
		t.Errorf("singer = %d, want 2", lines[0].Singer)
	}
	if !lines[1].Backing {
		t.Error("parenthesised line should be backing")
	}
	if lines[2].Backing || lines[2].Singer != 0 {
		t.Errorf("lead line misclassified: %+v", lines[2])
	}
}

func TestEstimatedWordsRebuildText(t *testing.T) {
	lines := ParseLRC("[00:00.00]one two three\n[00:06.00]next\n")
	if !lines[0].WordsEstimated {
		t.Fatal("expected estimated words")
	}
	joined := ""
	for _, w := range lines[0].Words {
		joined += w.Text
	}
	if joined != "one two three" {
		t.Errorf("joined words = %q", joined)
	}
	prev := lines[0].TimeSec
	for _, w := range lines[0].Words {
		if w.StartSec < prev || w.EndSec <= w.StartSec {
			t.Errorf("invalid word timing: %+v", w)
		}
		prev = w.StartSec
	}
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
