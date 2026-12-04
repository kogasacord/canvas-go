package main

import (
	"flag"
	"fmt"
	"image/gif"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"sort"
	"strings"
	"time"

	"canvas/lib/styles"
	"canvas/lib/utils"

	"github.com/fogleman/gg"
)

var sink *gif.GIF

type benchFunc func(*gif.GIF) *gif.GIF

func main() {
	dirFlag := flag.String("dir", "./images/sample-gifs", "directory containing sample GIFs")
	iterationsFlag := flag.Int("iterations", 1, "iterations per style per GIF")
	styleFlag := flag.String("style", "all", "style to run: all, classic, minimalist")
	textFlag := flag.String("text", "bless up", "overlay text")
	authorFlag := flag.String("author", "- tempt", "overlay author")
	fontDirFlag := flag.String("fonts", "./fonts", "font directory")
	gradientFlag := flag.String("gradient", "./images/quote/qgradient.png", "gradient image")
	cpuFlag := flag.String("cpuprofile", "", "write CPU profile to file")
	memFlag := flag.String("memprofile", "", "write heap profile to file")
	outDirFlag := flag.String("out", "", "directory to write encoded GIFs")
	flag.Parse()

	if *iterationsFlag < 1 {
		log.Fatal("iterations must be at least 1")
	}

	if *outDirFlag != "" {
		if err := os.MkdirAll(*outDirFlag, 0o755); err != nil {
			log.Fatal(err)
		}
	}

	if *cpuFlag != "" {
		f, err := os.Create(*cpuFlag)
		if err != nil {
			log.Fatal(err)
		}
		defer f.Close()
		if err := pprof.StartCPUProfile(f); err != nil {
			log.Fatal(err)
		}
		defer pprof.StopCPUProfile()
	}

	bigClassic, err := gg.LoadFontFace(filepath.Join(*fontDirFlag, "Mirador-SemiBold.ttf"), 50)
	if err != nil {
		log.Fatal(err)
	}
	smallClassic, err := gg.LoadFontFace(filepath.Join(*fontDirFlag, "Mirador-BookItalic.ttf"), 30)
	if err != nil {
		log.Fatal(err)
	}
	minimalistFont, err := gg.LoadFontFace(filepath.Join(*fontDirFlag, "Lora-Italic.ttf"), 25)
	if err != nil {
		log.Fatal(err)
	}
	gradient := utils.OpenImage(*gradientFlag)

	entries, err := os.ReadDir(*dirFlag)
	if err != nil {
		log.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if strings.ToLower(filepath.Ext(entry.Name())) == ".gif" {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	if len(names) == 0 {
		log.Fatalf("no GIFs found in %s", *dirFlag)
	}

	var selected []string
	switch *styleFlag {
	case "all":
		selected = []string{"classic", "minimalist"}
	case "classic", "minimalist":
		selected = []string{*styleFlag}
	default:
		log.Fatalf("unknown style %q", *styleFlag)
	}

	funcs := map[string]benchFunc{
		"classic": func(src *gif.GIF) *gif.GIF {
			return styles.ModifyClassicGif(src, &bigClassic, &smallClassic, *textFlag, *authorFlag, &gradient)
		},
		"minimalist": func(src *gif.GIF) *gif.GIF {
			return styles.ModifyMinimalistGif(src, &minimalistFont, *textFlag)
		},
	}

	fmt.Printf("%-11s %-24s %6s %10s %10s %10s %12s %12s\n", "style", "gif", "frames", "size", "resized", "avg", "per-frame", "alloc/op")

	for _, name := range names {
		path := filepath.Join(*dirFlag, name)
		meta := utils.OpenGIF(path)
		frameCount := len(meta.Image)
		if frameCount == 0 {
			frameCount = 1
		}
		size := fmt.Sprintf("%dx%d", meta.Config.Width, meta.Config.Height)
		resizedWidth, resizedHeight, _, _ := utils.GIFMinScale(meta, utils.MinGIFSize, utils.MinGIFSize)
		resizedSize := fmt.Sprintf("%dx%d", resizedWidth, resizedHeight)

		for _, styleName := range selected {
			fn := funcs[styleName]
			var elapsed time.Duration
			var allocated uint64

			for i := 0; i < *iterationsFlag; i++ {
				src := utils.OpenGIF(path)

				runtime.GC()
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				start := time.Now()
				out := fn(src)
				elapsed += time.Since(start)
				runtime.ReadMemStats(&after)
				allocated += after.TotalAlloc - before.TotalAlloc

				sink = out

				if i == 0 && *outDirFlag != "" {
					outName := fmt.Sprintf("%s-%s", styleName, strings.TrimSuffix(name, filepath.Ext(name)))
					outPath := filepath.Join(*outDirFlag, outName+".gif")
					f, err := os.Create(outPath)
					if err != nil {
						log.Fatal(err)
					}
					if err := gif.EncodeAll(f, out); err != nil {
						log.Fatal(err)
					}
					if err := f.Close(); err != nil {
						log.Fatal(err)
					}
				}
			}

			avg := elapsed / time.Duration(*iterationsFlag)
			perFrame := avg / time.Duration(frameCount)
			fmt.Printf("%-11s %-24s %6d %10s %10s %10s %12s %12s\n",
				styleName,
				name,
				len(meta.Image),
				size,
				resizedSize,
				avg.Round(time.Microsecond),
				perFrame.Round(time.Microsecond),
				formatBytes(allocated/uint64(*iterationsFlag)),
			)
		}
	}

	if *memFlag != "" {
		runtime.GC()
		f, err := os.Create(*memFlag)
		if err != nil {
			log.Fatal(err)
		}
		defer f.Close()
		if err := pprof.WriteHeapProfile(f); err != nil {
			log.Fatal(err)
		}
	}
}

func formatBytes(b uint64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := uint64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}
