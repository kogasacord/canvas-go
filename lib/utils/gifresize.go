package utils

import (
	"image"
	"image/gif"
	"math"
)

const MinGIFSize = 300

// GIFMinScale returns the target size and uniform scale needed to make a gif
// at least minWidth x minHeight. param ok is false when it's already big enough.
func GIFMinScale(src *gif.GIF, minWidth, minHeight int) (width, height int, scale float64, ok bool) {
	if src == nil || len(src.Image) == 0 || minWidth <= 0 || minHeight <= 0 {
		return 0, 0, 0, false
	}

	width, height = src.Config.Width, src.Config.Height
	if width <= 0 || height <= 0 {
		bounds := src.Image[0].Bounds()
		width, height = bounds.Dx(), bounds.Dy()
	}
	if width <= 0 || height <= 0 {
		return 0, 0, 0, false
	}
	if width >= minWidth && height >= minHeight {
		return width, height, 0, false
	}

	scale = math.Max(float64(minWidth)/float64(width), float64(minHeight)/float64(height))
	return int(math.Ceil(float64(width) * scale)), int(math.Ceil(float64(height) * scale)), scale, true
}

// ResizeGIFToMin upscales a gif until both sides are at least minWidth/minHeight.
// aspect ratio stays the same.
func ResizeGIFToMin(src *gif.GIF, minWidth, minHeight int) *gif.GIF {
	if src == nil || len(src.Image) == 0 {
		return src
	}
	newWidth, newHeight, scale, ok := GIFMinScale(src, minWidth, minHeight)
	if !ok {
		return src
	}

	resized := *src
	resized.Config.Width = newWidth
	resized.Config.Height = newHeight
	resized.Image = make([]*image.Paletted, len(src.Image))
	resized.Delay = append([]int(nil), src.Delay...)
	resized.Disposal = append([]byte(nil), src.Disposal...)

	for i, frame := range src.Image {
		resized.Image[i] = ResizePalettedFrame(frame, scale)
	}

	return &resized
}

// scaledFrameBounds returns a frame's bounds after scaling.
func scaledFrameBounds(srcBounds image.Rectangle, scale float64) image.Rectangle {
	newBounds := image.Rect(
		int(math.Floor(float64(srcBounds.Min.X)*scale)),
		int(math.Floor(float64(srcBounds.Min.Y)*scale)),
		int(math.Ceil(float64(srcBounds.Max.X)*scale)),
		int(math.Ceil(float64(srcBounds.Max.Y)*scale)),
	)
	if newBounds.Empty() {
		newBounds.Max.X = newBounds.Min.X + 1
		newBounds.Max.Y = newBounds.Min.Y + 1
	}
	return newBounds
}

// ResizePalettedFrame scales one frame
func ResizePalettedFrame(src *image.Paletted, scale float64) *image.Paletted {
	srcBounds := src.Bounds()
	if srcBounds.Empty() {
		return image.NewPaletted(srcBounds, src.Palette)
	}

	newBounds := scaledFrameBounds(srcBounds, scale)

	oldWidth := srcBounds.Dx()
	oldHeight := srcBounds.Dy()
	newWidth := newBounds.Dx()
	newHeight := newBounds.Dy()

	dst := image.NewPaletted(newBounds, src.Palette)
	for y := 0; y < newHeight; y++ {
		sourceY := y * oldHeight / newHeight
		sourceRow := src.Pix[src.PixOffset(srcBounds.Min.X, srcBounds.Min.Y+sourceY):]
		destinationRow := dst.Pix[dst.PixOffset(newBounds.Min.X, newBounds.Min.Y+y):]
		for x := 0; x < newWidth; x++ {
			destinationRow[x] = sourceRow[x*oldWidth/newWidth]
		}
	}

	return dst
}
