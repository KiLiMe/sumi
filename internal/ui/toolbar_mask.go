package ui

import (
	"bytes"
	_ "embed"
	"image"
	"image/png"
	"sync"
	"sync/atomic"

	"github.com/vivaui/viva/gfx"
)

// Keep exact pixel sizes. Other scales use Viva's original vector paths.
var toolbarScales = [...]float32{1, 1.25, 1.5, 1.75, 2}

func iconPixels(scale float32) int { return int(18*scale + 0.5) }

//go:embed toolbar_masks.png
var toolbarPNG []byte

var toolbarMasks = sync.OnceValue(func() *image.Gray {
	img, _ := png.Decode(bytes.NewReader(toolbarPNG))
	gray, _ := img.(*image.Gray)
	return gray
})

var toolbarBitmapID atomic.Uint64

type toolbarCache struct {
	scale float32
	icons []toolbarGlyph
}

type toolbarGlyph struct {
	color gfx.Color
	icon  gfx.Icon
}

// Cache only the current tint per button. A new bitmap owns its pixels so
// retained frames can safely outlive a theme, scale or enabled-state change.
func (c *toolbarCache) icon(index int, scale float32, color gfx.Color) gfx.Icon {
	if c.icons == nil || c.scale != scale {
		c.scale = scale
		c.icons = make([]toolbarGlyph, len(toolbarItems))
	}
	slot := &c.icons[index]
	if slot.color == color && slot.icon.HasContent() {
		return slot.icon
	}
	slot.color = color
	slot.icon = toolbarItems[index].icon
	top := 0
	for _, s := range toolbarScales {
		n := iconPixels(s)
		if s != scale {
			top += n
			continue
		}
		masks := toolbarMasks()
		if masks == nil || (index+1)*n > masks.Rect.Dx() || top+n > masks.Rect.Dy() {
			break
		}
		bitmap := &gfx.Bitmap{
			Width: n, Height: n, Stride: n * 4, Pix: make([]byte, n*n*4),
			ID: 1<<62 | toolbarBitmapID.Add(1),
		}
		for y := 0; y < n; y++ {
			start := masks.PixOffset(index*n, top+y)
			for x, a := range masks.Pix[start : start+n] {
				p := bitmap.Pix[(y*n+x)*4:][:4]
				p[0] = byte(float32(a)*color.Blue + 0.5)
				p[1] = byte(float32(a)*color.Green + 0.5)
				p[2] = byte(float32(a)*color.Red + 0.5)
				p[3] = a
			}
		}
		slot.icon = gfx.Icon{ViewBox: 18, Bitmap: bitmap}
		break
	}
	return slot.icon
}
