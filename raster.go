package segment

import (
	"image"
	"math"
	"sort"
)

// Rasterize samples polygon interiors at pixel centres. Cell-edge rings from
// Trace with zero simplification reconstruct exactly the source raster.
// It allocates two w-by-h rasters, fills each ring and merges each polygon
// over the bounding box of its outer ring.
func Rasterize(region Region, w, h int) Mask {
	if !validSize(w, h) {
		return Mask{}
	}
	for _, p := range region.Polygons {
		for _, ring := range append([][]image.Point{p.Outer}, p.Holes...) {
			for _, point := range ring {
				if point.X < 0 || point.X > w || point.Y < 0 || point.Y > h {
					return Mask{}
				}
			}
		}
	}
	out := Mask{Width: w, Height: h, Pixels: make([]byte, w*h)}
	// One scratch raster serves every polygon. Only the rows and columns the
	// outer ring spans can be set, so only they are merged and cleared.
	tmp := make([]byte, w*h)
	for _, p := range region.Polygons {
		if len(p.Outer) < 3 {
			continue
		}
		box := image.Rectangle{Min: image.Pt(w, h)}
		for _, point := range p.Outer {
			box.Min.X, box.Min.Y = min(box.Min.X, point.X), min(box.Min.Y, point.Y)
			box.Max.X, box.Max.Y = max(box.Max.X, point.X), max(box.Max.Y, point.Y)
		}
		fillRing(tmp, w, h, p.Outer, 1)
		for _, hole := range p.Holes {
			fillRing(tmp, w, h, hole, 0)
		}
		for y := box.Min.Y; y < box.Max.Y; y++ {
			row := tmp[y*w+box.Min.X : y*w+box.Max.X]
			for i, v := range row {
				if v != 0 {
					out.Pixels[y*w+box.Min.X+i] = 1
					row[i] = 0
				}
			}
		}
	}
	return out
}

// fillRing sets the pixels inside a ring. Building the edge table takes
// O(n + rows) for n edges and the rows spanned by the ring. On a row with
// k crossings the active edges yield k coordinates. Sorting them costs
// O(k log(k+1)), and filling the spans costs one write per covered pixel.
func fillRing(out []byte, w, h int, ring []image.Point, value byte) {
	n := len(ring)
	if n < 3 {
		return
	}
	lo, hi := h, 0
	for _, p := range ring {
		lo = min(lo, p.Y)
		hi = max(hi, p.Y)
	}
	top, bottom := max(0, lo), min(h, hi)
	if top >= bottom {
		return
	}
	// An edge crosses the centres of the rows from the smaller of its two
	// ordinates up to, not including, the larger. head and next chain the
	// edges that start in the same row.
	head := make([]int32, bottom-top)
	for i := range head {
		head[i] = -1
	}
	next := make([]int32, n)
	for i, a := range ring {
		b := ring[(i+1)%n]
		first, last := min(a.Y, b.Y), max(a.Y, b.Y)
		if first == last || last <= top || first >= bottom {
			continue
		}
		first = max(first, top)
		next[i], head[first-top] = head[first-top], int32(i)
	}
	var active []int32
	xs := make([]float64, 0, 16)
	for y := top; y < bottom; y++ {
		kept := active[:0]
		for _, i := range active {
			if max(ring[i].Y, ring[(int(i)+1)%n].Y) > y {
				kept = append(kept, i)
			}
		}
		active = kept
		for i := head[y-top]; i >= 0; i = next[i] {
			active = append(active, i)
		}
		xs = xs[:0]
		yy := float64(y) + .5
		for _, i := range active {
			a, b := ring[i], ring[(int(i)+1)%n]
			xs = append(xs, float64(a.X)+(yy-float64(a.Y))*float64(b.X-a.X)/float64(b.Y-a.Y))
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

// Clip is a hard selection constraint; a model's box prompt is only a hint.
func Clip(mask Mask, box image.Rectangle) (Mask, error) {
	if mask.Validate() != nil || box.Empty() {
		return Mask{}, ErrInvalid
	}
	out := Mask{Width: mask.Width, Height: mask.Height, Pixels: make([]byte, len(mask.Pixels)), Score: mask.Score}
	b := box.Intersect(image.Rect(0, 0, mask.Width, mask.Height))
	for y := b.Min.Y; y < b.Max.Y; y++ {
		copy(out.Pixels[y*mask.Width+b.Min.X:y*mask.Width+b.Max.X], mask.Pixels[y*mask.Width+b.Min.X:y*mask.Width+b.Max.X])
	}
	return out, nil
}
