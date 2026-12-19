package capture

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func solid(t *testing.T, path string, c color.Color) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 40, 40))
	for y := 0; y < 40; y++ {
		for x := 0; x < 40; x++ {
			img.Set(x, y, c)
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

func TestAppWithOneDarkLookKeepsOnePictureNamedDark(t *testing.T) {
	d := t.TempDir()
	solid(t, filepath.Join(d, "home-desktop-light.png"), color.Black)
	solid(t, filepath.Join(d, "home-desktop-dark.png"), color.Black)
	dropTwinScheme(d)
	if exists(filepath.Join(d, "home-desktop-light.png")) || !exists(filepath.Join(d, "home-desktop-dark.png")) {
		t.Fatal("a dark-only app should be left with a dark picture only")
	}
}

func TestAppWithOneLightLookKeepsOnePictureNamedLight(t *testing.T) {
	d := t.TempDir()
	solid(t, filepath.Join(d, "home-mobile-light-1.png"), color.White)
	solid(t, filepath.Join(d, "home-mobile-dark-1.png"), color.White)
	dropTwinScheme(d)
	if !exists(filepath.Join(d, "home-mobile-light-1.png")) || exists(filepath.Join(d, "home-mobile-dark-1.png")) {
		t.Fatal("a light-only app should be left with a light picture only")
	}
}

func TestAppWithBothLooksKeepsBoth(t *testing.T) {
	d := t.TempDir()
	solid(t, filepath.Join(d, "home-desktop-light.png"), color.White)
	solid(t, filepath.Join(d, "home-desktop-dark.png"), color.Black)
	dropTwinScheme(d)
	if !exists(filepath.Join(d, "home-desktop-light.png")) || !exists(filepath.Join(d, "home-desktop-dark.png")) {
		t.Fatal("an app with two looks keeps both pictures")
	}
}
