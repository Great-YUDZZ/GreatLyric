package ytm

import (
	"strings"
	"testing"
)

func TestSetPlayingJSIsIdempotentAndGenerationGuarded(t *testing.T) {
	pause := setPlayingJS(false, 42)
	for _, want := range []string{
		"var want=false;",
		"var generation=42;",
		"window.__greatlyricAutoplayGeneration=generation;",
		"clearInterval(window.__greatlyricAutoplayTimer)",
		"v.pause();",
	} {
		if !strings.Contains(pause, want) {
			t.Fatalf("pause JS missing %q:\n%s", want, pause)
		}
	}
	pauseBranch := pause[strings.Index(pause, "} else {"):]
	if strings.Contains(pauseBranch, "v.play()") {
		t.Fatalf("pause branch must not call play():\n%s", pause)
	}

	play := setPlayingJS(true, 7)
	for _, want := range []string{"var want=true;", "v.play()", "window.__greatlyricAutoplayGeneration!==generation"} {
		if !strings.Contains(play, want) {
			t.Fatalf("play JS missing %q:\n%s", want, play)
		}
	}
}

func TestAutoplayJSStopsWhenGenerationChanges(t *testing.T) {
	js := autoplayJS(9)
	for _, want := range []string{
		"window.__greatlyricAutoplayGeneration = generation;",
		"if (window.__greatlyricAutoplayGeneration !== generation) { clearInterval(timer); return; }",
	} {
		if !strings.Contains(js, want) {
			t.Fatalf("autoplay JS missing guard %q:\n%s", want, js)
		}
	}
	// The generation must be published before the interval starts; assigning
	// it after setInterval would let one tick run with the previous value.
	if strings.Index(js, "window.__greatlyricAutoplayGeneration = generation;") >
		strings.Index(js, "var timer = setInterval") {
		t.Fatalf("generation must be published before setInterval:\n%s", js)
	}
}

func TestControlPlayPauseUsesExplicitPlay(t *testing.T) {
	// Legacy compatibility path must not fall back to a blind toggle click.
	js := controlJS("playpause")
	if !strings.Contains(js, "var want=true;") || !strings.Contains(js, "v.play()") {
		t.Fatalf("unexpected playpause JS:\n%s", js)
	}
}
