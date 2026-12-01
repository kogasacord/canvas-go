package utils

import (
	"image"
	imagecolor "image/color"
	"testing"
)

func TestMakePaletteSmallTarget(t *testing.T) {
	q := NewOctreeQuantizer()
	for r := 0; r < 256; r += 85 {
		for g := 0; g < 256; g += 85 {
			for b := 0; b < 256; b += 85 {
				q.AddColor(NewColor(r, g, b, 255))
			}
		}
	}
	palette := q.MakePalette(4)
	if len(palette) == 0 {
		t.Fatal("expected a non-empty palette")
	}
	if len(palette) > 4 {
		t.Fatalf("palette too large: %d", len(palette))
	}
}

func TestMakePaletteMapping(t *testing.T) {
	colors := []Color{
		NewColor(255, 0, 0, 255),
		NewColor(0, 255, 0, 255),
		NewColor(0, 0, 255, 255),
		NewColor(255, 255, 0, 255),
	}
	q := NewOctreeQuantizer()
	for _, c := range colors {
		q.AddColor(c)
	}
	palette := q.MakePalette(len(colors))
	if len(palette) != len(colors) {
		t.Fatalf("got %d colors, want %d", len(palette), len(colors))
	}
	for _, c := range colors {
		idx := q.GetPaletteIndex(c)
		if idx < 0 || idx >= len(palette) {
			t.Fatalf("palette index %d out of range for %d colors", idx, len(palette))
		}
	}
}

func TestGetNodesPixelCount(t *testing.T) {
	q := NewOctreeQuantizer()
	q.AddColor(NewColor(255, 255, 255, 255))
	q.AddColor(NewColor(0, 0, 0, 255))
	if got := q.Root.GetNodesPixelCount(); got != 2 {
		t.Fatalf("got pixel count %d, want 2", got)
	}
}

func TestRemoveLeavesEmpty(t *testing.T) {
	q := NewOctreeQuantizer()
	node := NewOctreeNode(0, q)
	if got := node.RemoveLeaves(); got != 0 {
		t.Fatalf("got %d, want 0", got)
	}
}

func TestConvertToColor(t *testing.T) {
	got := ConvertToColor(imagecolor.RGBA{128, 64, 32, 255})
	if got.Red != 128 || got.Green != 64 || got.Blue != 32 || got.Alpha != 255 {
		t.Fatalf("got %+v", got)
	}
}

func TestConvertRGBAToPalettedImage(t *testing.T) {
	q := NewOctreeQuantizer()
	clr := NewColor(200, 100, 50, 255)
	q.AddColor(clr)
	palette := q.MakePalette(16)
	p := ConvertToColorPalette(palette)
	p = append(p, imagecolor.RGBA{0, 0, 0, 0})

	img := image.NewRGBA(image.Rect(10, 20, 12, 22))
	img.SetRGBA(10, 20, imagecolor.RGBA{200, 100, 50, 255})
	img.SetRGBA(11, 20, imagecolor.RGBA{0, 0, 0, 0})

	got := q.ConvertRGBAToPalettedImage(img, p)
	if got.Bounds() != img.Bounds() {
		t.Fatalf("bounds %v, want %v", got.Bounds(), img.Bounds())
	}
	indexed := got.(*image.Paletted)
	if idx := indexed.ColorIndexAt(10, 20); int(idx) >= len(p) {
		t.Fatalf("color index %d out of range", idx)
	}
	if idx := indexed.ColorIndexAt(11, 20); idx != uint8(len(p)-1) {
		t.Fatalf("transparent index %d, want %d", idx, len(p)-1)
	}
}
