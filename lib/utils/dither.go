package utils

import "image"

const sierraScale int32 = 48

var sierraKernel = []struct {
	dx     int
	dy     int
	weight int32
}{
	{1, 0, 7},
	{2, 0, 5},
	{-2, 1, 3},
	{-1, 1, 5},
	{0, 1, 7},
	{1, 1, 5},
	{2, 1, 3},
	{-1, 2, 1},
	{0, 2, 3},
	{1, 2, 5},
	{2, 2, 3},
	{3, 2, 1},
}

type SierraDither struct {
	w    int
	h    int
	minX int
	minY int
	rows [3][]int32
}

func NewSierraDither(rect image.Rectangle) *SierraDither {
	w := rect.Dx()
	h := rect.Dy()
	return &SierraDither{
		w:    w,
		h:    h,
		minX: rect.Min.X,
		minY: rect.Min.Y,
		rows: [3][]int32{
			make([]int32, w*3),
			make([]int32, w*3),
			make([]int32, w*3),
		},
	}
}

func (d *SierraDither) Reset() {
	for i := range d.rows {
		d.clearRow(i)
	}
}

func (d *SierraDither) BeginRow(y int) {
	d.clearRow((y - d.minY + 2) % 3)
}

func (d *SierraDither) clearRow(slot int) {
	clear(d.rows[slot])
}

func (d *SierraDither) Correct(x, y int, clr Color) Color {
	rx := x - d.minX
	ry := y - d.minY
	if rx < 0 || rx >= d.w || ry < 0 || ry >= d.h {
		return clr
	}
	row := d.rows[ry%3]
	i := rx * 3
	return Color{
		Red:   clampByte(clr.Red + int(row[i]/sierraScale)),
		Green: clampByte(clr.Green + int(row[i+1]/sierraScale)),
		Blue:  clampByte(clr.Blue + int(row[i+2]/sierraScale)),
		Alpha: clr.Alpha,
	}
}

func (d *SierraDither) Diffuse(x, y int, source, quantized Color) {
	redError := int32(source.Red - quantized.Red)
	greenError := int32(source.Green - quantized.Green)
	blueError := int32(source.Blue - quantized.Blue)

	baseX := x - d.minX
	baseY := y - d.minY

	// interior pixels are all in bounds. skip the checks.
	if baseX >= 2 && baseX+3 < d.w && baseY+2 < d.h {
		red1, red3, red5, red7 := redError, redError*3, redError*5, redError*7
		green1 := greenError
		green3, green5, green7 := greenError*3, greenError*5, greenError*7
		blue1 := blueError
		blue3, blue5, blue7 := blueError*3, blueError*5, blueError*7

		slot := baseY % 3
		row0 := d.rows[slot]
		row1 := d.rows[(slot+1)%3]
		row2 := d.rows[(slot+2)%3]
		i := baseX * 3

		// current row: 7, 5.
		row0[i+3] += red7
		row0[i+4] += green7
		row0[i+5] += blue7
		row0[i+6] += red5
		row0[i+7] += green5
		row0[i+8] += blue5

		// next row: 3, 5, 7, 5, 3.
		row1[i-6] += red3
		row1[i-5] += green3
		row1[i-4] += blue3
		row1[i-3] += red5
		row1[i-2] += green5
		row1[i-1] += blue5
		row1[i] += red7
		row1[i+1] += green7
		row1[i+2] += blue7
		row1[i+3] += red5
		row1[i+4] += green5
		row1[i+5] += blue5
		row1[i+6] += red3
		row1[i+7] += green3
		row1[i+8] += blue3

		// row after next: 1, 3, 5, 3, 1.
		row2[i-3] += red1
		row2[i-2] += green1
		row2[i-1] += blue1
		row2[i] += red3
		row2[i+1] += green3
		row2[i+2] += blue3
		row2[i+3] += red5
		row2[i+4] += green5
		row2[i+5] += blue5
		row2[i+6] += red3
		row2[i+7] += green3
		row2[i+8] += blue3
		row2[i+9] += red1
		row2[i+10] += green1
		row2[i+11] += blue1
		return
	}

	for _, step := range sierraKernel {
		nx := baseX + step.dx
		ny := baseY + step.dy
		if nx < 0 || nx >= d.w || ny < 0 || ny >= d.h {
			continue
		}
		row := d.rows[ny%3]
		i := nx * 3
		row[i] += redError * step.weight
		row[i+1] += greenError * step.weight
		row[i+2] += blueError * step.weight
	}
}

func clampByte(v int) int {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return v
}
