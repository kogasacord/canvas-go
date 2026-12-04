package utils

import (
	"image"
	imagecolor "image/color"
	"image/gif"
	"testing"
)

func TestResizeGIFToMinUpscalesSmallGIF(t *testing.T) {
	palette := imagecolor.Palette{
		imagecolor.RGBA{255, 0, 0, 255},
		imagecolor.RGBA{0, 255, 0, 255},
	}
	frame := image.NewPaletted(image.Rect(0, 0, 160, 120), palette)
	for i := range frame.Pix {
		frame.Pix[i] = uint8(i % len(palette))
	}
	src := &gif.GIF{
		Image:     []*image.Paletted{frame},
		Delay:     []int{7},
		Disposal:  []byte{gif.DisposalNone},
		LoopCount: 3,
	}
	src.Config.Width = 160
	src.Config.Height = 120

	resized := ResizeGIFToMin(src, MinGIFSize, MinGIFSize)
	if resized.Config.Width != 400 || resized.Config.Height != 300 {
		t.Fatalf("got %dx%d, want 400x300", resized.Config.Width, resized.Config.Height)
	}
	if got := resized.Image[0].Bounds(); got.Dx() != 400 || got.Dy() != 300 {
		t.Fatalf("frame bounds %v, want 400x300", got)
	}
	if resized.Delay[0] != 7 || resized.Disposal[0] != gif.DisposalNone || resized.LoopCount != 3 {
		t.Fatal("gif metadata was not preserved")
	}
}

func TestResizeGIFToMinKeepsLargeGIF(t *testing.T) {
	frame := image.NewPaletted(image.Rect(0, 0, 300, 300), imagecolor.Palette{imagecolor.RGBA{0, 0, 0, 255}})
	src := &gif.GIF{Image: []*image.Paletted{frame}}
	src.Config.Width = 300
	src.Config.Height = 300

	if got := ResizeGIFToMin(src, MinGIFSize, MinGIFSize); got != src {
		t.Fatal("large gif should not be resized")
	}
}

func TestResizeGIFToMinKeepsAspectRatio(t *testing.T) {
	frame := image.NewPaletted(image.Rect(0, 0, 400, 200), imagecolor.Palette{imagecolor.RGBA{0, 0, 0, 255}})
	src := &gif.GIF{Image: []*image.Paletted{frame}}
	src.Config.Width = 400
	src.Config.Height = 200

	resized := ResizeGIFToMin(src, MinGIFSize, MinGIFSize)
	if resized.Config.Width != 600 || resized.Config.Height != 300 {
		t.Fatalf("got %dx%d, want 600x300", resized.Config.Width, resized.Config.Height)
	}
}

func TestGIFMinScale(t *testing.T) {
	frame := image.NewPaletted(image.Rect(0, 0, 160, 120), imagecolor.Palette{imagecolor.RGBA{0, 0, 0, 255}})
	src := &gif.GIF{Image: []*image.Paletted{frame}}
	src.Config.Width = 160
	src.Config.Height = 120

	width, height, scale, ok := GIFMinScale(src, MinGIFSize, MinGIFSize)
	if !ok || width != 400 || height != 300 || scale != 2.5 {
		t.Fatalf("got %dx%d scale %v ok %v, want 400x300 scale 2.5 true", width, height, scale, ok)
	}

	src.Config.Width = 400
	src.Config.Height = 300
	width, height, _, ok = GIFMinScale(src, MinGIFSize, MinGIFSize)
	if ok || width != 400 || height != 300 {
		t.Fatalf("large gif got %dx%d ok %v", width, height, ok)
	}
}

func TestColorCounterMatchesAddColorsFromGIF(t *testing.T) {
	palette := imagecolor.Palette{
		imagecolor.RGBA{255, 0, 0, 255},
		imagecolor.RGBA{0, 255, 0, 255},
		imagecolor.RGBA{255, 0, 0, 255},
	}
	first := image.NewPaletted(image.Rect(0, 0, 3, 2), palette)
	copy(first.Pix, []uint8{0, 1, 2, 1, 0, 2})
	second := image.NewPaletted(image.Rect(0, 0, 2, 2), palette)
	copy(second.Pix, []uint8{2, 0, 1, 1})
	g := &gif.GIF{Image: []*image.Paletted{first, second}}

	fromGIF := NewOctreeQuantizer()
	fromGIF.AddColorsFromGIF(g)

	fromCounter := NewOctreeQuantizer()
	counter := NewColorCounter()
	for _, frame := range g.Image {
		counter.AddPaletted(frame)
	}
	counter.AddTo(fromCounter)

	got := fromCounter.MakePalette(2)
	want := fromGIF.MakePalette(2)
	if len(got) != len(want) {
		t.Fatalf("palette len %d, want %d", len(got), len(want))
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("palette[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestAddScaledPalettedMatchesResize(t *testing.T) {
	palette := imagecolor.Palette{
		imagecolor.RGBA{255, 0, 0, 255},
		imagecolor.RGBA{0, 255, 0, 255},
		imagecolor.RGBA{255, 0, 0, 255},
	}
	frame := image.NewPaletted(image.Rect(0, 0, 3, 2), palette)
	copy(frame.Pix, []uint8{0, 1, 2, 1, 0, 2})
	g := &gif.GIF{Image: []*image.Paletted{frame}}
	g.Config.Width = 3
	g.Config.Height = 2

	_, _, scale, ok := GIFMinScale(g, 10, 10)
	if !ok {
		t.Fatal("expected a resize")
	}

	resized := ResizeGIFToMin(g, 10, 10)
	reference := NewOctreeQuantizer()
	reference.AddColorsFromGIF(resized)

	scaled := NewOctreeQuantizer()
	counter := NewColorCounter()
	counter.AddScaledPaletted(frame, scale)
	counter.AddTo(scaled)

	got := scaled.MakePalette(2)
	want := reference.MakePalette(2)
	if len(got) != len(want) {
		t.Fatalf("palette len %d, want %d", len(got), len(want))
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("palette[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestResizePalettedNearestKeepsPalette(t *testing.T) {
	palette := imagecolor.Palette{
		imagecolor.RGBA{255, 0, 0, 255},
		imagecolor.RGBA{0, 255, 0, 255},
	}
	src := image.NewPaletted(image.Rect(1, 1, 3, 3), palette)
	src.SetColorIndex(1, 1, 0)
	src.SetColorIndex(2, 1, 1)
	src.SetColorIndex(1, 2, 1)
	src.SetColorIndex(2, 2, 1)

	got := ResizePalettedFrame(src, 2)
	wantBounds := image.Rect(2, 2, 6, 6)
	if got.Bounds() != wantBounds {
		t.Fatalf("bounds %v, want %v", got.Bounds(), wantBounds)
	}
	if len(got.Palette) != len(src.Palette) || got.Palette[0] != src.Palette[0] {
		t.Fatal("palette not preserved")
	}
	if got.ColorIndexAt(2, 2) != 0 || got.ColorIndexAt(3, 2) != 0 {
		t.Fatal("top-left pixels should use the first source pixel")
	}
	if got.ColorIndexAt(4, 4) != 1 || got.ColorIndexAt(5, 5) != 1 {
		t.Fatal("bottom-right pixels should use the last source pixel")
	}
}
