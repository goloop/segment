package segment

import (
	"image"
	"math/rand"
	"testing"
)

func TestExactTraceProperty(t *testing.T) {
	rng := rand.New(rand.NewSource(731))
	for n := 0; n < 400; n++ {
		w, h := 16+rng.Intn(49), 16+rng.Intn(49)
		m := Mask{Width: w, Height: h, Pixels: make([]byte, w*h)}
		for i := range m.Pixels {
			if rng.Intn(4) == 0 {
				m.Pixels[i] = 1
			}
		}
		r, err := Trace(m, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		out := Rasterize(r, w, h)
		pixels := 0
		for i, v := range m.Pixels {
			pixels += int(v)
			if out.Pixels[i] != v {
				t.Fatalf("raster mismatch case %d pixel %d", n, i)
			}
		}
		if r.Pixels != pixels || r.Area() != float64(pixels) {
			t.Fatalf("area mismatch case %d", n)
		}
	}
}
func TestSelectionAndHoles(t *testing.T) {
	m := Mask{Width: 20, Height: 20, Pixels: make([]byte, 400)}
	for y := 2; y < 18; y++ {
		for x := 2; x < 18; x++ {
			if x < 7 || x >= 13 || y < 7 || y >= 13 {
				m.Pixels[y*20+x] = 1
			}
		}
	}
	seed := image.Pt(4, 4)
	r, err := Trace(m, &seed, 0)
	if err != nil || len(r.Polygons) != 1 || len(r.Polygons[0].Holes) != 1 || r.Pixels != 220 {
		t.Fatalf("hole: %+v %v", r, err)
	}
	seed = image.Pt(10, 10)
	if _, err = Trace(m, &seed, 0); err != ErrNoRegion {
		t.Fatal("background selected another region", err)
	}
}
func TestBooleanSelectionAndHardBox(t *testing.T) {
	a := Mask{Width: 4, Height: 4, Pixels: make([]byte, 16)}
	b := a
	b.Pixels = make([]byte, 16)
	a.Pixels[0], a.Pixels[1] = 1, 1
	b.Pixels[1], b.Pixels[2] = 1, 1
	for op, want := range map[string]int{"union": 3, "intersect": 1, "subtract": 1} {
		m, err := Combine(a, b, op)
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, v := range m.Pixels {
			n += int(v)
		}
		if n != want {
			t.Fatal(op, n)
		}
	}
	c, err := Clip(a, image.Rect(1, 0, 4, 4))
	if err != nil || c.Pixels[0] != 0 || c.Pixels[1] != 1 {
		t.Fatal("hard box", err)
	}
	lasso := Region{Polygons: []Polygon{{Outer: []image.Point{{0, 0}, {4, 0}, {4, 4}, {0, 4}}}}}
	m := Rasterize(lasso, 4, 4)
	for _, v := range m.Pixels {
		if v != 1 {
			t.Fatal("lasso raster")
		}
	}
}
func TestPromptValidation(t *testing.T) {
	b := image.Rect(0, 0, 20, 20)
	for _, p := range []Prompt{{}, {Points: []Point{{X: -1, Y: 1, Foreground: true}}}, {Box: &image.Rectangle{Min: image.Pt(9, 9), Max: image.Pt(2, 2)}}} {
		if p.Validate(b) == nil {
			t.Fatal("invalid prompt accepted")
		}
	}
}
func BenchmarkTrace512(b *testing.B) {
	m := Mask{Width: 512, Height: 512, Pixels: make([]byte, 512*512)}
	for y := 20; y < 490; y++ {
		for x := 20; x < 490; x++ {
			m.Pixels[y*512+x] = 1
		}
	}
	seed := image.Pt(30, 30)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = Trace(m, &seed, 1.5)
	}
}

func TestSimplificationCannotLoseCoverage(t *testing.T) {
	rng := rand.New(rand.NewSource(886))
	for n := 0; n < 100; n++ {
		m := Mask{Width: 32, Height: 32, Pixels: make([]byte, 1024)}
		count := 0
		for i := range m.Pixels {
			if rng.Intn(3) != 0 {
				m.Pixels[i] = 1
				count++
			}
		}
		region, err := Trace(m, nil, 1.5)
		if err != nil {
			t.Fatal(err)
		}
		r := Rasterize(region, 32, 32)
		changed := 0
		for i, v := range m.Pixels {
			if v != r.Pixels[i] {
				changed++
			}
		}
		if float64(changed) > float64(count)*.005 {
			t.Fatalf("coverage changed: %d/%d", changed, count)
		}
	}
}
