package styles

import (
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"log"
	"time"

	"canvas/lib/utils"

	"github.com/disintegration/gift"
	"golang.org/x/image/font"
)

func ModifyClassicGif(
	src *gif.GIF, 
	font *font.Face, 
	small_font *font.Face, 
	text string, 
	author string, 
	gradient *image.Image,
) *gif.GIF {
	start := time.Now();
	_, resizeHeight, scale, needsResize := utils.GIFMinScale(src, utils.MinGIFSize, utils.MinGIFSize);

	newGif := &gif.GIF{};

	resizer := gift.New(gift.Resize(0, resizeHeight, gift.LinearResampling));
	width := int(float32(resizeHeight) * 1.77778);
	screenResolution := image.Rect(0, 0, width, resizeHeight);

    gifQuantizer := utils.NewOctreeQuantizer();
	if needsResize {
		counter := utils.NewColorCounter();
		for _, frame := range src.Image {
			counter.AddScaledPaletted(frame, scale);
		}
		counter.AddTo(gifQuantizer);
	} else {
		gifQuantizer.AddColorsFromGIF(src);
	}
	paletteColors := gifQuantizer.MakePalette(255);
	colorPalette := utils.ConvertToColorPalette(paletteColors);

	transparentColor := color.RGBA{0, 0, 0, 0};
	colorPalette = append(colorPalette, transparentColor);
	paletteColors = append(paletteColors, utils.NewColor(0, 0, 0, 0));
	transparentIndex := len(colorPalette) - 1;

	gradientAssumedSize := image.Rect(0, 0, 1280, 720);
	tempEmptyImage := image.NewRGBA(gradientAssumedSize);
	overlayCanvas := composeClassicImage(tempEmptyImage, *gradient, *font, *small_font, gradientAssumedSize, text, author, 400, 9);

	resizedOverlayImage := image.NewRGBA(screenResolution);
	resizer.Draw(resizedOverlayImage, overlayCanvas.Image());
	// ^^ maintains transparency!

	reusedImage := image.NewPaletted(screenResolution, colorPalette);
	dither := utils.NewSierraDither(screenResolution);
	mainImg := image.NewRGBA(screenResolution);
	for i := 0; i < len(src.Image); i++ {
		img := src.Image[i];
		if needsResize {
			img = utils.ResizePalettedFrame(img, scale);
		}
		delay := src.Delay[i];
		disposal := src.Disposal[i];

		regularImage := image.NewPaletted(screenResolution, colorPalette);
		dither.Reset();

		clear(mainImg.Pix);
		drawPalettedSrc(mainImg, img);
		draw.Draw(mainImg, screenResolution, resizedOverlayImage, image.Pt(0, 0), draw.Over);
		// alpha-blends correctly ^^
		
		for y := screenResolution.Min.Y; y < screenResolution.Max.Y; y++ {
			dither.BeginRow(y)
			paletteOffset := y * reusedImage.Stride
			for x := screenResolution.Min.X; x < screenResolution.Max.X; x++ {
				rgbaIndex := y*mainImg.Stride + x*4
				r := mainImg.Pix[rgbaIndex+0]
				g := mainImg.Pix[rgbaIndex+1]
				b := mainImg.Pix[rgbaIndex+2]
				a := mainImg.Pix[rgbaIndex+3]

				var paletteIndex int
				if a < 254 {
					paletteIndex = transparentIndex;
				} else {
					color := utils.NewColor(int(r), int(g), int(b), int(a));
					corrected := dither.Correct(x, y, color);
					paletteIndex = gifQuantizer.GetPaletteIndex(corrected);
					dither.Diffuse(x, y, corrected, paletteColors[paletteIndex]);
				}

				pixel := paletteOffset + x
				reusedImage.Pix[pixel] = uint8(paletteIndex)
				regularImage.Pix[pixel] = uint8(paletteIndex)
			}
		}

		if disposal == gif.DisposalPrevious {
			newGif.Image = append(newGif.Image, reusedImage);
		} else {
			newGif.Image = append(newGif.Image, regularImage);
		}
		newGif.Delay = append(newGif.Delay, delay);
		newGif.Disposal = append(newGif.Disposal, disposal);
	}

	newGif.LoopCount = src.LoopCount;
	newGif.Config.Height = resizeHeight;
	newGif.Config.Width = width;
	newGif.Config.ColorModel = src.Config.ColorModel;
	newGif.BackgroundIndex = src.BackgroundIndex;

	elapsed := time.Since(start);
	log.Printf("classicgif v1 took %s\n", elapsed);

	return newGif;
}

// drawPalettedSrc copies a paletted image into an RGBA one
// palette is precomputed so it's just a lookup per pixel
func drawPalettedSrc(dst *image.RGBA, src *image.Paletted) {
	bounds := dst.Bounds().Intersect(src.Bounds())
	if bounds.Empty() {
		return
	}

	var palette [256][4]uint8
	for i := 0; i < len(src.Palette) && i < len(palette); i++ {
		r, g, b, a := src.Palette[i].RGBA()
		palette[i] = [4]uint8{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(a >> 8)}
	}

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		sourceRow := src.Pix[src.PixOffset(bounds.Min.X, y):]
		destinationRow := dst.Pix[dst.PixOffset(bounds.Min.X, y):]
		for x := 0; x < bounds.Dx(); x++ {
			clr := palette[sourceRow[x]]
			i := x * 4
			destinationRow[i+0] = clr[0]
			destinationRow[i+1] = clr[1]
			destinationRow[i+2] = clr[2]
			destinationRow[i+3] = clr[3]
		}
	}
}

