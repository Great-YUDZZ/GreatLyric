// Package theme derives a one-hue palette from the active visual source:
// the desktop wallpaper on the home screen and the album cover on the lyrics
// screen.
package theme

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"html"
	"image"
	"image/jpeg"
	"math"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	_ "image/png"

	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

// Palette is the hue information the frontend needs to tint its glass panels.
type Palette struct {
	Hue        float64 `json:"hue"`
	Saturation float64 `json:"saturation"`
	Luminance  float64 `json:"luminance"`
	Source     string  `json:"source"`
	Background string  `json:"background,omitempty"`
}

const (
	HueFallback = 265.0
	SatFallback = 0.28
)

// Dominant returns the weighted dominant hue and saturation of an image.
// Near-gray, near-black and near-white pixels are ignored. ok is false when
// nothing colorful was found.
func Dominant(img image.Image) (hue, sat float64, ok bool) {
	small := resize(img, 64)
	b := small.Bounds()
	var x, y, weightSum, satSum float64
	for py := b.Min.Y; py < b.Max.Y; py++ {
		for px := b.Min.X; px < b.Max.X; px++ {
			r, g, bl, a := small.At(px, py).RGBA()
			if a == 0 {
				continue
			}
			h, s, l := rgbToHSL(float64(r>>8)/255, float64(g>>8)/255, float64(bl>>8)/255)
			if s < 0.12 || l < 0.10 || l > 0.92 {
				continue
			}
			// Prefer colorful, mid-lightness pixels.
			weight := s * (1 - math.Abs(l-0.5)*1.2)
			if weight <= 0 {
				weight = 0.01
			}
			rad := h * math.Pi / 180
			x += math.Cos(rad) * weight
			y += math.Sin(rad) * weight
			weightSum += weight
			satSum += s * weight
		}
	}
	if weightSum == 0 {
		return 0, 0, false
	}
	hue = math.Atan2(y, x) * 180 / math.Pi
	if hue < 0 {
		hue += 360
	}
	return hue, satSum / weightSum, true
}

// PaletteFromImage combines the dominant colour with a background data URL.
func PaletteFromImage(img image.Image, source string, maxWidth int) Palette {
	hue, sat, ok := Dominant(img)
	if !ok {
		hue, sat = HueFallback, SatFallback
	}
	return Palette{
		Hue:        math.Round(hue*10) / 10,
		Saturation: math.Round(clamp(sat, 0.3, 0.6)*1000) / 1000,
		Luminance:  math.Round(meanLuminance(img)*1000) / 1000,
		Source:     source,
		Background: EncodeBackground(img, maxWidth),
	}
}

// meanLuminance is the perceived brightness of an image, used to decide
// whether text should be dark or light.
func meanLuminance(img image.Image) float64 {
	small := resize(img, 32)
	b := small.Bounds()
	var sum float64
	var n int
	for py := b.Min.Y; py < b.Max.Y; py++ {
		for px := b.Min.X; px < b.Max.X; px++ {
			r, g, bl, _ := small.At(px, py).RGBA()
			sum += (0.2126*float64(r>>8) + 0.7152*float64(g>>8) + 0.0722*float64(bl>>8)) / 255
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return sum / float64(n)
}

// EncodeBackground downscales an image and returns it as a JPEG data URL.
func EncodeBackground(img image.Image, maxWidth int) string {
	small := resize(img, maxWidth)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, small, &jpeg.Options{Quality: 74}); err != nil {
		return ""
	}
	return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

func resize(img image.Image, maxWidth int) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return img
	}
	if w > maxWidth {
		h = int(math.Round(float64(h) * float64(maxWidth) / float64(w)))
		w = maxWidth
	}
	if h < 1 {
		h = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	xdraw.ApproxBiLinear.Scale(dst, dst.Bounds(), img, b, xdraw.Src, nil)
	return dst
}

func rgbToHSL(r, g, b float64) (h, s, l float64) {
	max := math.Max(r, math.Max(g, b))
	min := math.Min(r, math.Min(g, b))
	l = (max + min) / 2
	if max == min {
		return 0, 0, l
	}
	d := max - min
	if l > 0.5 {
		s = d / (2 - max - min)
	} else {
		s = d / (max + min)
	}
	switch max {
	case r:
		h = (g - b) / d
		if g < b {
			h += 6
		}
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	return h * 60, s, l
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// Engine resolves and caches themes for the wallpaper and album covers.
type Engine struct {
	HTTP *http.Client

	mu             sync.Mutex
	wallpaperPath  string
	wallpaperTried bool
	wallpaper      Palette
}

func NewEngine() *Engine {
	return &Engine{HTTP: &http.Client{Timeout: 15 * time.Second}}
}

// WallpaperPath asks GNOME for the current background. Empty when unavailable.
func WallpaperPath() string {
	for _, key := range []string{"picture-uri-dark", "picture-uri"} {
		out, err := exec.Command("gsettings", "get", "org.gnome.desktop.background", key).Output()
		if err != nil {
			continue
		}
		raw := strings.Trim(strings.TrimSpace(string(out)), "'")
		if raw == "" {
			continue
		}
		if strings.HasPrefix(raw, "file://") {
			if u, err := url.Parse(raw); err == nil {
				raw = u.Path
			}
		}
		if decoded, err := url.PathUnescape(raw); err == nil {
			raw = decoded
		}
		if st, err := os.Stat(raw); err == nil && !st.IsDir() {
			// GNOME may point at an XML slideshow descriptor.
			if strings.HasSuffix(strings.ToLower(raw), ".xml") {
				if first := firstImageFromXML(raw); first != "" {
					return first
				}
				continue
			}
			return raw
		}
	}
	return ""
}

// firstImageFromXML returns the first existing <filename> entry of a GNOME
// wallpaper slideshow descriptor.
func firstImageFromXML(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	re := regexp.MustCompile(`(?s)<filename>(.*?)</filename>`)
	for _, m := range re.FindAllStringSubmatch(string(data), -1) {
		candidate := strings.TrimSpace(html.UnescapeString(m[1]))
		if !filepath.IsAbs(candidate) {
			candidate = filepath.Join(filepath.Dir(path), candidate)
		}
		if st, err := os.Stat(candidate); err == nil && !st.IsDir() {
			return candidate
		}
	}
	return ""
}

// Wallpaper returns the cached wallpaper palette.
func (e *Engine) Wallpaper() Palette {
	p, _ := e.WallpaperCurrent()
	return p
}

// WallpaperCurrent re-reads the GNOME setting and recomputes only when the
// wallpaper path changed. changed reports whether a new palette was produced.
func (e *Engine) WallpaperCurrent() (Palette, bool) {
	path := WallpaperPath()
	e.mu.Lock()
	if e.wallpaperTried && path == e.wallpaperPath {
		p := e.wallpaper
		e.mu.Unlock()
		return p, false
	}
	e.wallpaperTried = true
	e.wallpaperPath = path
	e.mu.Unlock()

	p := Palette{Hue: HueFallback, Saturation: SatFallback, Luminance: 0.5, Source: "fallback"}
	if path != "" {
		if img, err := LoadFile(path); err == nil {
			p = PaletteFromImage(img, "wallpaper", 1280)
		}
	}
	e.mu.Lock()
	e.wallpaper = p
	e.mu.Unlock()
	return p, true
}

// Cover fetches album art and returns its palette.
func (e *Engine) Cover(ctx context.Context, coverURL string) (Palette, error) {
	if strings.TrimSpace(coverURL) == "" {
		return Palette{}, fmt.Errorf("empty cover url")
	}
	img, err := FetchImage(ctx, e.HTTP, coverURL)
	if err != nil {
		return Palette{}, err
	}
	return PaletteFromImage(img, "cover", 960), nil
}

// LoadFile decodes an image file (PNG, JPEG or WebP).
func LoadFile(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	return img, err
}

// FetchImage downloads and decodes an image with a size limit.
func FetchImage(ctx context.Context, client *http.Client, rawURL string) (image.Image, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "GreatLyric/0.1.0 (https://github.com/Great-YUDZZ/GreatLyric)")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, fmt.Errorf("image: %s", resp.Status)
	}
	img, _, err := image.Decode(&limitedReader{r: resp.Body, left: 8 << 20})
	return img, err
}

type limitedReader struct {
	r    interface{ Read([]byte) (int, error) }
	left int64
}

func (l *limitedReader) Read(p []byte) (int, error) {
	if l.left <= 0 {
		return 0, fmt.Errorf("image too large")
	}
	if int64(len(p)) > l.left {
		p = p[:l.left]
	}
	n, err := l.r.Read(p)
	l.left -= int64(n)
	return n, err
}
