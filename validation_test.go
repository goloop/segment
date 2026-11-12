package segment

import (
	"image"
	"math"
	"testing"
)

func TestInvalidRasterInputs(t *testing.T) {
	for _, m := range []Mask{{}, {Width: -1, Height: 3}, {Width: int(^uint(0) >> 1), Height: int(^uint(0) >> 1)}, {Width: 16384, Height: 16384}, {Width: 3, Height: 3, Pixels: []byte{1}}} {
		if m.Validate() == nil {
			t.Fatal("invalid raster accepted", m.Width, m.Height)
		}
		if _, err := Trace(m, nil, 0); err == nil {
			t.Fatal("invalid trace accepted")
		}
		if _, err := Clip(m, image.Rect(0, 0, 1, 1)); err == nil {
			t.Fatal("invalid clip accepted")
		}
		if _, err := Combine(m, m, "union"); err == nil {
			t.Fatal("invalid combination accepted")
		}
	}
	if got := Rasterize(Region{}, -1, 1); len(got.Pixels) != 0 {
		t.Fatal("invalid dimensions allocated")
	}
	m := Mask{Width: 1, Height: 1, Pixels: []byte{1}}
	if _, err := Trace(m, nil, math.Inf(1)); err == nil {
		t.Fatal("infinite tolerance accepted")
	}
	p := Prompt{Points: []Point{{X: float32(math.Inf(1)), Y: 0}}}
	if p.Validate(image.Rect(0, 0, 1, 1)) == nil {
		t.Fatal("non-finite point accepted")
	}
}
