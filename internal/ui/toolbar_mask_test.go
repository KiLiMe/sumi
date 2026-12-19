package ui

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"runtime"
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/headless"
)

//go:generate env SUMI_WRITE_TOOLBAR=1 go test -run ^TestToolbarMasks$ -count=1 .

func TestToolbarMasks(t *testing.T) {
	// Compare against the same software renderer that produced the atlas.
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("reference toolbar masks use Linux amd64")
	}
	t.Setenv("VIVA_SOFTWARE_RENDERING", "1")
	w, h := 0, 0
	for _, s := range toolbarScales {
		w = max(w, iconPixels(s))
		h += iconPixels(s)
	}
	masks := image.NewGray(image.Rect(0, 0, w*len(toolbarItems), h))
	top := 0
	for _, scale := range toolbarScales {
		n := iconPixels(scale)
		// A 20-point pitch keeps each origin on a device pixel at quarter scales.
		cfg := app.Config{Width: 20 * len(toolbarItems), Height: 20, ClearColor: app.Color{Alpha: 1}}
		cfg.Paint = func(c *gfx.Canvas, _ gfx.Size) {
			for i, item := range toolbarItems {
				c.DrawIcon(item.icon, gfx.Rect{X: float32(i * 20), Width: 18, Height: 18}, gfx.RGB(255, 255, 255))
			}
		}
		s, err := headless.Open(cfg, nil, headless.Options{Scale: float64(scale)})
		if err != nil {
			t.Fatal(err)
		}
		img, err := s.Image()
		s.Close()
		if err != nil {
			t.Fatal(err)
		}
		for i := range toolbarItems {
			for y := 0; y < n; y++ {
				for x := 0; x < n; x++ {
					masks.Pix[masks.PixOffset(i*n+x, top+y)] = img.RGBAAt(int(float32(i*20)*scale)+x, y).R
				}
			}
		}
		top += n
	}
	if os.Getenv("SUMI_WRITE_TOOLBAR") == "1" {
		f, err := os.Create("toolbar_masks.png")
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(f, masks)
		if closeErr := f.Close(); closeErr != nil {
			t.Fatal(closeErr)
		}
		if err != nil {
			t.Fatal(err)
		}
	} else if current := toolbarMasks(); current == nil || current.Rect != masks.Rect || !bytes.Equal(current.Pix, masks.Pix) {
		t.Fatal("toolbar masks differ from vector icons; run go generate ./internal/ui on Linux amd64")
	}
}

func TestToolbarCache(t *testing.T) {
	var cache toolbarCache
	for _, scale := range toolbarScales {
		for i, item := range toolbarItems {
			color := fluentLight().Foreground
			first := cache.icon(i, scale, color).Bitmap
			if first == nil || first.Width != iconPixels(scale) || first.Height != first.Width || first.ID == 0 {
				t.Fatalf("%s at %g: invalid bitmap", item.id, scale)
			}
			if again := cache.icon(i, scale, color).Bitmap; again != first {
				t.Fatal("unchanged button lost its cached pixels")
			}
			for _, tint := range []gfx.Color{fluentLight().MutedForeground, fluentDark().Foreground} {
				next := cache.icon(i, scale, tint).Bitmap
				if next == nil || next.ID == first.ID || bytes.Equal(first.Pix, next.Pix) {
					t.Fatalf("%s at %g: stale tint", item.id, scale)
				}
			}
		}
	}
	if icon := cache.icon(0, 1.33, fluentLight().Foreground); icon.Bitmap != nil || !icon.HasContent() {
		t.Fatal("unexpected vector fallback")
	}
}
