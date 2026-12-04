package utils

import (
	"image"
	imagecolor "image/color"
	"image/gif"
	"reflect"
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

func TestAddColorsFromGIFMatchesPixelWalk(t *testing.T) {
	firstPalette := imagecolor.Palette{
		imagecolor.RGBA{255, 0, 0, 255},
		imagecolor.RGBA{0, 255, 0, 255},
		imagecolor.RGBA{255, 0, 0, 255}, // same color, another index
		imagecolor.RGBA{0, 0, 0, 0},
	}
	secondPalette := imagecolor.Palette{
		imagecolor.RGBA{0, 0, 255, 255},
		imagecolor.RGBA{255, 255, 0, 255},
	}

	first := image.NewPaletted(image.Rect(0, 0, 4, 2), firstPalette)
	copy(first.Pix, []uint8{0, 1, 0, 2, 3, 1, 2, 0})
	second := image.NewPaletted(image.Rect(1, 0, 4, 2), secondPalette)
	for y := second.Rect.Min.Y; y < second.Rect.Max.Y; y++ {
		for x := second.Rect.Min.X; x < second.Rect.Max.X; x++ {
			second.SetColorIndex(x, y, uint8((x+y)%len(secondPalette)))
		}
	}

	g := &gif.GIF{Image: []*image.Paletted{first, second}}
	fromGIF := NewOctreeQuantizer()
	fromGIF.AddColorsFromGIF(g)

	reference := NewOctreeQuantizer()
	totalPixels := 0
	for _, frame := range g.Image {
		bounds := frame.Bounds()
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				r, gr, b, a := frame.At(x, y).RGBA()
				reference.AddColor(NewColor(int(r>>8), int(gr>>8), int(b>>8), int(a>>8)))
				totalPixels++
			}
		}
	}

	if got := fromGIF.Root.GetNodesPixelCount(); got != totalPixels {
		t.Fatalf("pixel count %d, want %d", got, totalPixels)
	}

	got := fromGIF.MakePalette(2)
	want := reference.MakePalette(2)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("palette %+v, want %+v", got, want)
	}
}

func TestPaletteCacheMatchesTreeWalk(t *testing.T) {
	q := NewOctreeQuantizer()
	for r := 0; r < 256; r += 51 {
		for g := 0; g < 256; g += 51 {
			for b := 0; b < 256; b += 51 {
				q.AddColor(NewColor(r, g, b, 255))
			}
		}
	}
	q.MakePalette(32)

	for r := 0; r < 256; r += 17 {
		for g := 0; g < 256; g += 23 {
			for b := 0; b < 256; b += 29 {
				c := NewColor(r, g, b, 255)
				want := q.Root.GetPaletteIndex(c, 0)
				for i := 0; i < 3; i++ {
					if got := q.GetPaletteIndex(c); got != want {
						t.Fatalf("cached index for %+v = %d, want %d", c, got, want)
					}
				}
			}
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
