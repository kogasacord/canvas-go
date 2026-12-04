package utils

import (
	"image"
	"image/color"
	"image/gif"
)

type Color struct {
    Red, Green, Blue, Alpha int
}

func (clr Color) Subtract(nextColor Color) Color {
	return Color {
		Red: clr.Red - nextColor.Red,
		Green: clr.Green - nextColor.Green,
		Blue: clr.Blue - nextColor.Blue,
		Alpha: clr.Alpha - nextColor.Alpha,
	}
}
func (clr *Color) AddMutate(nextColor Color) *Color {
	clr.Red += nextColor.Red;
	clr.Green += nextColor.Green;
	clr.Blue += nextColor.Blue;
	clr.Alpha += nextColor.Alpha;

	return clr;
}
func (clr Color) Add(nextColor Color) Color {
	return Color {
		Red: clr.Red + nextColor.Red,
		Green: clr.Green + nextColor.Green,
		Blue: clr.Blue + nextColor.Blue,
		Alpha: clr.Alpha + nextColor.Alpha,
	}
}
func (clr Color) MultiplyByNum(num int) Color {
	return Color {
		Red: clr.Red * num,
		Green: clr.Green * num,
		Blue: clr.Blue * num,
		Alpha: clr.Alpha * num,
	}
}
func (clr Color) DivideByNum(num int) Color {
	return Color {
		Red: clr.Red / num,
		Green: clr.Green / num,
		Blue: clr.Blue / num,
		Alpha: clr.Alpha / num,
	}
}


type OctreeNode struct {
    Color        Color
    PixelCount   int
    PaletteIndex int
    Children     [8]*OctreeNode
}

const MaxDepth = 8

type OctreeQuantizer struct {
	// this is probably to get what level the octree node is on.
    Levels map[int][]*OctreeNode
    Root   *OctreeNode

	// caching to make dithering faster
	// to take advantage of the limited palette
	paletteCache []paletteCacheEntry
}

type paletteCacheEntry struct {
	key   uint32
	value int32
}

const paletteCacheBits = 16
const paletteCacheSize = 1 << paletteCacheBits

func NewColor(red, green, blue, alpha int) Color {
    return Color{Red: red, Green: green, Blue: blue, Alpha: alpha}
}

func NewOctreeNode(level int, parent *OctreeQuantizer) *OctreeNode {
    node := &OctreeNode{
        Color: Color{0, 0, 0, 0},
    }
    if level < MaxDepth-1 {
        parent.AddLevelNode(level, node)
    }
    return node
}

func (node *OctreeNode) IsLeaf() bool {
    return node.PixelCount > 0
}

func (node *OctreeNode) GetLeafNodes() []*OctreeNode {
    if node.IsLeaf() {
        return []*OctreeNode{node}
    }
    var leafNodes []*OctreeNode
    for _, child := range node.Children {
        if child != nil {
            if child.IsLeaf() {
                leafNodes = append(leafNodes, child)
            } else {
                leafNodes = append(leafNodes, child.GetLeafNodes()...)
            }
        }
    }
    return leafNodes
}

func (node *OctreeNode) GetNodesPixelCount() int {
    sumCount := node.PixelCount
    for _, child := range node.Children {
        if child != nil {
            sumCount += child.GetNodesPixelCount()
        }
    }
    return sumCount
}

func (node *OctreeNode) AddColor(color Color, level int, parent *OctreeQuantizer) {
    node.AddColorCount(color, 1, level, parent)
}

// AddColorCount adds the same color `count` times.
func (node *OctreeNode) AddColorCount(color Color, count int, level int, parent *OctreeQuantizer) {
    for level < MaxDepth {
        index := node.GetColorIndexForLevel(color, level)
        child := node.Children[index]
        if child == nil {
            child = NewOctreeNode(level, parent)
            node.Children[index] = child
        }
        node = child
        level++
    }
    node.Color.Red += color.Red * count
    node.Color.Green += color.Green * count
    node.Color.Blue += color.Blue * count
    // node.Color.Alpha += color.Alpha * count
    node.PixelCount += count
}

func (node *OctreeNode) GetPaletteIndex(color Color, level int) int {
    for {
        if node.IsLeaf() {
            return node.PaletteIndex
        }
        index := node.GetColorIndexForLevel(color, level)
        child := node.Children[index]
        if child == nil {
            // no exact child? just use the first one.
            for _, candidate := range node.Children {
                if candidate != nil {
                    child = candidate
                    break
                }
            }
            if child == nil {
                return 0
            }
        }
        node = child
        level++
    }
}

func (node *OctreeNode) RemoveLeaves() int {
    result := 0
    for i := range node.Children {
        if node.Children[i] != nil {
            node.Color.Red += node.Children[i].Color.Red
            node.Color.Green += node.Children[i].Color.Green
            node.Color.Blue += node.Children[i].Color.Blue
            // node.Color.Alpha += node.Children[i].Color.Alpha
            node.PixelCount += node.Children[i].PixelCount
            result++
        }
		node.Children[i] = nil;
    }
    if result == 0 {
        return 0
    }
    return result - 1
}

func (node *OctreeNode) GetColorIndexForLevel(color Color, level int) int {
    index := 0
    mask := 0x80 >> level

    if color.Red&mask != 0 {
        index |= 4
    }
    if color.Green&mask != 0 {
        index |= 2
    }
    if color.Blue&mask != 0 {
        index |= 1
    }
    return index
}

func (node *OctreeNode) GetColor() Color {
    if node.PixelCount == 0 {
        return Color{0, 0, 0, 0}
    }
    return Color{
        Red:   node.Color.Red / node.PixelCount,
        Green: node.Color.Green / node.PixelCount,
        Blue:  node.Color.Blue / node.PixelCount,
        Alpha: 255,
    }
}

func NewOctreeQuantizer() *OctreeQuantizer {
    quantizer := &OctreeQuantizer{
        Levels: make(map[int][]*OctreeNode),
        Root:   &OctreeNode{Color: Color{0, 0, 0, 0}},
    }
    quantizer.AddLevelNode(-1, quantizer.Root)
    return quantizer
}

func (quantizer *OctreeQuantizer) GetLeaves() []*OctreeNode {
    return quantizer.Root.GetLeafNodes()
}

func (quantizer *OctreeQuantizer) AddLevelNode(level int, node *OctreeNode) {
    quantizer.Levels[level] = append(quantizer.Levels[level], node)
}

func (quantizer *OctreeQuantizer) AddColor(color Color) {
    quantizer.Root.AddColor(color, 0, quantizer)
}

func (quantizer *OctreeQuantizer) MakePalette(colorCount int) []Color {
    var palette []Color
    paletteIndex := 0
    leafCount := len(quantizer.GetLeaves())
    for level := MaxDepth - 1; level >= -1; level-- {
        if nodes, exists := quantizer.Levels[level]; exists {
            for _, node := range nodes {
                leafCount -= node.RemoveLeaves()
                if leafCount <= colorCount {
                    break
                }
            }
            if leafCount <= colorCount {
                break
            }
            quantizer.Levels[level] = nil
        }
    }
	leaves := quantizer.GetLeaves();
    for _, node := range leaves {
        if paletteIndex >= colorCount {
            break
        }
        if node.IsLeaf() {
            palette = append(palette, node.GetColor())
            node.PaletteIndex = paletteIndex
            paletteIndex++
        }
    }

    // reset cache for new palettes
    quantizer.paletteCache = make([]paletteCacheEntry, paletteCacheSize)
    return palette
}

func (quantizer *OctreeQuantizer) AddColorCount(color Color, count int) {
    quantizer.Root.AddColorCount(color, count, 0, quantizer)
}

func (quantizer *OctreeQuantizer) GetPaletteIndex(color Color) int {
    if quantizer.paletteCache == nil {
        return quantizer.Root.GetPaletteIndex(color, 0)
    }

    key := uint32(color.Red)<<16 | uint32(color.Green)<<8 | uint32(color.Blue)
    slot := (key * 2654435761) >> (32 - paletteCacheBits)
    entry := &quantizer.paletteCache[slot]
    if entry.key == key && entry.value != 0 {
        return int(entry.value - 1)
    }

    index := quantizer.Root.GetPaletteIndex(color, 0)
    entry.key = key
    entry.value = int32(index + 1)
    return index
}

// very slow on tight loops, do not use this in animated gifs.
func (quantizer *OctreeQuantizer) ConvertRGBAToPalettedImage(img *image.RGBA, palette color.Palette) image.PalettedImage  {
	paletted_image := image.NewPaletted(img.Rect, palette);
	bounds := img.Bounds();

	transparentIndex := 0
	for i, c := range palette {
		if _, _, _, a := c.RGBA(); a == 0 {
			transparentIndex = i
			break
		}
	}

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			i := img.PixOffset(x, y)
			r := img.Pix[i+0]
			g := img.Pix[i+1]
			b := img.Pix[i+2]
			a := img.Pix[i+3]
			if a == 0 {
				paletted_image.SetColorIndex(x, y, uint8(transparentIndex));
				continue;
			}

			clr := NewColor(int(r), int(g), int(b), int(a));
			index := quantizer.GetPaletteIndex(clr);
			paletted_image.SetColorIndex(x, y, uint8(index));
		}
	}

	return paletted_image;
}

type colorCount struct {
    color Color
    count int
}

// ColorCounter counts colors across frames, one frame at a time.
// AddScaledPaletted can count a resized frame without allocating it.
type ColorCounter struct {
    ordered     []colorCount
    seen        map[uint32]int
    indexCounts [256]int
    firstOrder  [256]uint8
    weightX     []int
}

func NewColorCounter() *ColorCounter {
    return &ColorCounter{
        ordered: make([]colorCount, 0, 256),
        seen:    make(map[uint32]int, 256),
    }
}

// AddPaletted counts the colors in one frame.
func (c *ColorCounter) AddPaletted(frame *image.Paletted) {
    c.AddScaledPaletted(frame, 1)
}

// AddScaledPaletted counts a frame as if it was resized by scale.
// it does the same counting as resizing first, without allocating the frame.
func (c *ColorCounter) AddScaledPaletted(frame *image.Paletted, scale float64) {
    bounds := frame.Bounds()
    if bounds.Empty() {
        return
    }

    newBounds := scaledFrameBounds(bounds, scale)
    oldWidth, oldHeight := bounds.Dx(), bounds.Dy()
    newWidth, newHeight := newBounds.Dx(), newBounds.Dy()

    // how many resized pixels each source column/row turns into.
    if cap(c.weightX) < oldWidth {
        c.weightX = make([]int, oldWidth)
    } else {
        c.weightX = c.weightX[:oldWidth]
    }
    for x := 0; x < oldWidth; x++ {
        c.weightX[x] = ceilDiv((x+1)*newWidth, oldWidth) - ceilDiv(x*newWidth, oldWidth)
    }

    orderLen := 0
    for y := 0; y < oldHeight; y++ {
        weightY := ceilDiv((y+1)*newHeight, oldHeight) - ceilDiv(y*newHeight, oldHeight)
        start := frame.PixOffset(bounds.Min.X, bounds.Min.Y+y)
        row := frame.Pix[start : start+oldWidth]
        for x, index := range row {
            weight := c.weightX[x] * weightY
            if weight == 0 {
                continue
            }
            if c.indexCounts[index] == 0 {
                c.firstOrder[orderLen] = index
                orderLen++
            }
            c.indexCounts[index] += weight
        }
    }

    for i := 0; i < orderLen; i++ {
        index := c.firstOrder[i]
        count := c.indexCounts[index]
        c.indexCounts[index] = 0

        if int(index) >= len(frame.Palette) {
            continue
        }
        r, g, b, _ := frame.Palette[index].RGBA()
        red, green, blue := int(r>>8), int(g>>8), int(b>>8)
        key := uint32(red)<<16 | uint32(green)<<8 | uint32(blue)
        if position, ok := c.seen[key]; ok {
            c.ordered[position].count += count
        } else {
            c.seen[key] = len(c.ordered)
            c.ordered = append(c.ordered, colorCount{
                color: NewColor(red, green, blue, 255),
                count: count,
            })
        }
    }
}

func ceilDiv(a, b int) int {
    return (a + b - 1) / b
}

// AddTo adds the counted colors to the quantizer.
func (c *ColorCounter) AddTo(q *OctreeQuantizer) {
    for _, entry := range c.ordered {
        q.AddColorCount(entry.color, entry.count)
    }
}

// AddColorsFromGIF counts colors first then adds each one once
func (q *OctreeQuantizer) AddColorsFromGIF(g *gif.GIF) {
    counter := NewColorCounter()
    for _, frame := range g.Image {
        counter.AddPaletted(frame)
    }
    counter.AddTo(q)
}

func (q *OctreeQuantizer) AddColorsFromImage(img image.Image) {
        bounds := img.Bounds();
        for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
            for x := bounds.Min.X; x < bounds.Max.X; x++ {
                r, g, b, a := img.At(x, y).RGBA()
                color := NewColor(int(r>>8), int(g>>8), int(b>>8), int(a>>8))
                q.AddColor(color) // called every pixel in every frame!
            }
        }
}


func (q *OctreeQuantizer) AddSelectedColors(palette []Color) {
	for _, color := range palette {
		q.AddColor(color);
	}
}

func ConvertToColor(color color.Color) Color {
	r, g, b, a := color.RGBA();
	return NewColor(int(r>>8), int(g>>8), int(b>>8), int(a>>8));
}

func ConvertToColorPalette(palette []Color) color.Palette {
    var colorPalette color.Palette
    for _, c := range palette {
        colorPalette = append(colorPalette, color.RGBA{
            R: uint8(c.Red),
            G: uint8(c.Green),
            B: uint8(c.Blue),
            A: uint8(c.Alpha),
        })
    }
    return colorPalette
}

