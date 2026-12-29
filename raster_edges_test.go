package segment

import (
	"bytes"
	"image"
	"math"
	"math/rand"
	"sort"
	"strconv"
	"testing"
)

// jagged is a mask two pixels wide whose right column is set on every other
// row: one outline with about two vertices for each row.
func jagged(h int) Mask {
	m := Mask{Width: 2, Height: h, Pixels: make([]byte, 2*h)}
	for y := 0; y < h; y++ {
		m.Pixels[2*y] = 1
		if y%2 == 0 {
			m.Pixels[2*y+1] = 1
		}
	}
	return m
}

func BenchmarkRasterizeJagged4096(b *testing.B) {
	mask := jagged(4096)
	region, err := Trace(mask, nil, 0)
	if err != nil || len(region.Polygons) != 1 {
		b.Fatal(len(region.Polygons), err)
	}
	b.ReportAllocs()
	for b.Loop() {
		Rasterize(region, 2, 4096)
	}
}

// Every rectangle has 512 crossings. Only the number of pixel writes varies.
func BenchmarkFillRingWidth(b *testing.B) {
	const w, h = 8192, 256
	dst := make([]byte, w*h)
	for _, width := range []int{2, 64, 1024, w} {
		ring := []image.Point{{0, 0}, {width, 0}, {width, h}, {0, h}}
		b.Run(strconv.Itoa(width), func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(width * h))
			for b.Loop() {
				fillRing(dst, w, h, ring, 1)
			}
		})
	}
}

// refFillRing is the plain form of fillRing: every edge is tried on every
// row. It is slow on tall outlines and plainly right, which makes it the
// measure for the one in use.
func refFillRing(out []byte, w, h int, ring []image.Point, value byte) {
	if len(ring) < 3 {
		return
	}
	lo, hi := h, 0
	for _, p := range ring {
		lo = min(lo, p.Y)
		hi = max(hi, p.Y)
	}
	xs := make([]float64, 0, len(ring))
	for y := max(0, lo); y < min(h, hi); y++ {
		xs = xs[:0]
		yy := float64(y) + .5
		for i, a := range ring {
			b := ring[(i+1)%len(ring)]
			if (float64(a.Y) > yy) != (float64(b.Y) > yy) {
				xs = append(xs, float64(a.X)+(yy-float64(a.Y))*float64(b.X-a.X)/float64(b.Y-a.Y))
			}
		}
		sort.Float64s(xs)
		for i := 0; i+1 < len(xs); i += 2 {
			left, right := max(0, int(math.Ceil(xs[i]-.5))), min(w, int(math.Ceil(xs[i+1]-.5)))
			for x := left; x < right; x++ {
				out[y*w+x] = value
			}
		}
	}
}

// The edge table changes how fast a ring is filled and nothing else.
func TestFillRingMatchesReference(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for round := 0; round < 3000; round++ {
		w, h := 1+rng.Intn(24), 1+rng.Intn(24)
		ring := make([]image.Point, rng.Intn(14))
		for i := range ring {
			// Some vertices fall outside the raster on purpose.
			ring[i] = image.Pt(rng.Intn(w+5)-2, rng.Intn(h+5)-2)
		}
		got, want := make([]byte, w*h), make([]byte, w*h)
		for i := range got {
			got[i] = byte(rng.Intn(2))
		}
		copy(want, got)
		value := byte(rng.Intn(2))
		fillRing(got, w, h, ring, value)
		refFillRing(want, w, h, ring, value)
		if !bytes.Equal(got, want) {
			t.Fatalf("round %d: %dx%d ring %v", round, w, h, ring)
		}
	}
	// Outlines traced from random masks come back as the masks they were.
	for round := 0; round < 300; round++ {
		w, h := 1+rng.Intn(20), 1+rng.Intn(20)
		mask := Mask{Width: w, Height: h, Pixels: make([]byte, w*h)}
		for i := range mask.Pixels {
			if rng.Intn(3) > 0 {
				mask.Pixels[i] = 1
			}
		}
		region, err := Trace(mask, nil, 0)
		if err != nil {
			continue // nothing set in this one
		}
		if back := Rasterize(region, w, h); !bytes.Equal(back.Pixels, mask.Pixels) {
			t.Fatalf("round %d: %dx%d mask is not restored", round, w, h)
		}
	}
	tall := jagged(513)
	region, err := Trace(tall, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	if back := Rasterize(region, 2, 513); !bytes.Equal(back.Pixels, tall.Pixels) {
		t.Fatal("the jagged outline is not restored")
	}
}
