package theme

import (
	"image"
	"image/color"
	"math"
	"strings"
	"testing"
)

func fill(img *image.RGBA, c color.RGBA) {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			img.SetRGBA(x, y, c)
		}
	}
}

func TestDominantViolet(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	fill(img, color.RGBA{120, 60, 200, 255})
	hue, sat, ok := Dominant(img)
	if !ok {
		t.Fatal("expected a dominant colour")
	}
	if math.Abs(hue-265.7) > 5 {
		t.Errorf("hue = %.1f, want about 266", hue)
	}
	if sat < 0.3 {
		t.Errorf("saturation = %.2f, want > 0.3", sat)
	}
}

func TestDominantIgnoresGray(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 50, 50))
	fill(img, color.RGBA{128, 128, 128, 255})
	if _, _, ok := Dominant(img); ok {
		t.Fatal("gray image should have no dominant colour")
	}
}

func TestDominantIgnoresBlackAndWhite(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 50, 50))
	fill(img, color.RGBA{0, 0, 0, 255})
	if _, _, ok := Dominant(img); ok {
		t.Fatal("black image should have no dominant colour")
	}
}

func TestPaletteFallback(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))
	fill(img, color.RGBA{128, 128, 128, 255})
	p := PaletteFromImage(img, "cover", 64)
	if p.Hue != HueFallback || p.Source != "cover" {
		t.Fatalf("unexpected palette: %+v", p)
	}
	if !strings.HasPrefix(p.Background, "data:image/jpeg;base64,") {
		t.Fatalf("background is not a jpeg data URL: %.40q", p.Background)
	}
}

func TestEncodeBackgroundDownscales(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 400, 200))
	fill(img, color.RGBA{20, 100, 180, 255})
	got := EncodeBackground(img, 100)
	if !strings.HasPrefix(got, "data:image/jpeg;base64,") {
		t.Fatalf("unexpected encoding: %.40q", got)
	}
}

func TestPaletteLuminance(t *testing.T) {
	bright := image.NewRGBA(image.Rect(0, 0, 20, 20))
	fill(bright, color.RGBA{240, 240, 240, 255})
	if p := PaletteFromImage(bright, "wallpaper", 8); p.Luminance < 0.8 {
		t.Errorf("bright image luminance = %.2f, want > 0.8", p.Luminance)
	}

	dark := image.NewRGBA(image.Rect(0, 0, 20, 20))
	fill(dark, color.RGBA{10, 10, 20, 255})
	if p := PaletteFromImage(dark, "cover", 8); p.Luminance > 0.2 {
		t.Errorf("dark image luminance = %.2f, want < 0.2", p.Luminance)
	}
}
