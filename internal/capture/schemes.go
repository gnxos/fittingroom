package capture

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
)

var reLightShot = regexp.MustCompile(`-(desktop|mobile)-light`)

// dropTwinScheme keeps one picture when an app looks the same in light and dark: the app has one look.
// The picture left is named by how it really looks (dark or light), not by the setting we asked for.
func dropTwinScheme(dir string) {
	lights, _ := filepath.Glob(filepath.Join(dir, "*-light*.png"))
	for _, light := range lights {
		dark := reLightShot.ReplaceAllString(light, "-$1-dark")
		if dark == light || !sameLook(light, dark) {
			continue
		}
		os.Remove(dark)
		if isDark(light) {
			os.Rename(light, dark)
		}
	}
}

func load(path string) image.Image {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil
	}
	return img
}

// sameLook is true when fewer than 0.3% of the pixels differ noticeably: animations and cursors move a few.
func sameLook(a, b string) bool {
	x, y := load(a), load(b)
	if x == nil || y == nil || x.Bounds() != y.Bounds() {
		return false
	}
	r, diff, total := x.Bounds(), 0, 0
	for py := r.Min.Y; py < r.Max.Y; py += 2 {
		for px := r.Min.X; px < r.Max.X; px += 2 {
			total++
			r1, g1, b1, _ := x.At(px, py).RGBA()
			r2, g2, b2, _ := y.At(px, py).RGBA()
			if abs(r1, r2) > 3000 || abs(g1, g2) > 3000 || abs(b1, b2) > 3000 {
				diff++
			}
		}
	}
	return total > 0 && float64(diff)/float64(total) < 0.003
}

func abs(a, b uint32) uint32 {
	if a > b {
		return a - b
	}
	return b - a
}

// isDark is true when the picture's average brightness is below half.
func isDark(path string) bool {
	img := load(path)
	if img == nil {
		return false
	}
	r, sum, n := img.Bounds(), 0.0, 0
	for y := r.Min.Y; y < r.Max.Y; y += 4 {
		for x := r.Min.X; x < r.Max.X; x += 4 {
			rr, gg, bb, _ := img.At(x, y).RGBA()
			sum += (0.2126*float64(rr) + 0.7152*float64(gg) + 0.0722*float64(bb)) / 65535
			n++
		}
	}
	return n > 0 && sum/float64(n) < 0.5
}
