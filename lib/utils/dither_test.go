package utils

import (
	"image"
	"testing"
)

func TestSierraKernelWeightSum(t *testing.T) {
	var sum int32
	for _, step := range sierraKernel {
		sum += step.weight
	}
	if sum != sierraScale {
		t.Fatalf("kernel weights sum to %d, want %d", sum, sierraScale)
	}
}

func TestSierraDitherEdges(t *testing.T) {
	d := NewSierraDither(image.Rect(0, 0, 2, 2))
	d.Reset()
	for y := 0; y < 2; y++ {
		d.BeginRow(y)
		for x := 0; x < 2; x++ {
			clr := d.Correct(x, y, NewColor(128, 128, 128, 255))
			d.Diffuse(x, y, clr, NewColor(0, 0, 0, 255))
		}
	}

	d.Reset()
	d.BeginRow(0)
	clr := NewColor(128, 128, 128, 255)
	d.Diffuse(0, 0, clr, NewColor(0, 0, 0, 255))
	got := d.Correct(1, 0, clr)
	if got.Red <= 128 || got.Green <= 128 || got.Blue <= 128 {
		t.Fatalf("expected positive error at next pixel, got %+v", got)
	}
}
