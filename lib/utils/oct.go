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
}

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
    if level >= MaxDepth {
        node.Color.Red += color.Red
        node.Color.Green += color.Green
        node.Color.Blue += color.Blue
        // node.Color.Alpha += color.Alpha
        node.PixelCount++
        return
    }
    index := node.GetColorIndexForLevel(color, level)
	// the deref happens here!
    if node.Children[index] == nil {
        node.Children[index] = NewOctreeNode(level, parent)
    }
    node.Children[index].AddColor(color, level+1, parent)
}

func (node *OctreeNode) GetPaletteIndex(color Color, level int) int {
    if node.IsLeaf() {
        return node.PaletteIndex
    }
    index := node.GetColorIndexForLevel(color, level)
    if node.Children[index] != nil {
        return node.Children[index].GetPaletteIndex(color, level+1)
    }
    for _, child := range node.Children {
        if child != nil {
            return child.GetPaletteIndex(color, level+1)
        }
    }
    return 0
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
    return palette
}

func (quantizer *OctreeQuantizer) GetPaletteIndex(color Color) int {
    return quantizer.Root.GetPaletteIndex(color, 0)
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

// extremely inefficient.
func (q *OctreeQuantizer) AddColorsFromGIF(g *gif.GIF) {
    for _, frame := range g.Image {
        bounds := frame.Bounds()
        for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
            for x := bounds.Min.X; x < bounds.Max.X; x++ {
                r, g, b, a := frame.At(x, y).RGBA()
                color := NewColor(int(r>>8), int(g>>8), int(b>>8), int(a>>8))
                q.AddColor(color) // called every pixel in every frame!
            }
        }
    }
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

