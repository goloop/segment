package segment

import (
	"fmt"
	"image"
	"math"
)

type Polygon struct {
	Outer []image.Point
	Holes [][]image.Point
}
type Region struct {
	Polygons      []Polygon
	Pixels        int
	Simplified    bool
	ChangedPixels int
}
type edge struct{ from, to, dir int }

// Trace preserves pixel coverage using cell-edge coordinates. A seed selects
// its 8-connected foreground component; a seed on background is an error.
func Trace(mask Mask, seed *image.Point, epsilon float64) (Region, error) {
	w, h := mask.Width, mask.Height
	if mask.Validate() != nil || math.IsNaN(epsilon) || math.IsInf(epsilon, 0) || epsilon < 0 {
		return Region{}, ErrInvalid
	}
	selected := make([]byte, w*h)
	count := 0
	if seed != nil {
		if !seed.In(image.Rect(0, 0, w, h)) {
			return Region{}, ErrInvalid
		}
		idx := seed.Y*w + seed.X
		if mask.Pixels[idx] == 0 {
			return Region{}, ErrNoRegion
		}
		queue := []int{idx}
		selected[idx] = 1
		for i := 0; i < len(queue); i++ {
			v := queue[i]
			x, y := v%w, v/w
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					nx, ny := x+dx, y+dy
					if nx >= 0 && nx < w && ny >= 0 && ny < h {
						next := ny*w + nx
						if selected[next] == 0 && mask.Pixels[next] != 0 {
							selected[next] = 1
							queue = append(queue, next)
						}
					}
				}
			}
		}
		count = len(queue)
	} else {
		for i, v := range mask.Pixels {
			if v != 0 {
				selected[i] = 1
				count++
			}
		}
	}
	if count == 0 {
		return Region{}, ErrNoRegion
	}
	// A grid vertex starts at most two boundary edges, so the outgoing edges
	// fit a fixed pair (index plus one, zero for none) with no slice per vertex.
	edges := []edge{}
	adj := map[int][2]int32{}
	stride := w + 1
	add := func(x1, y1, x2, y2, d int) {
		e := edge{y1*stride + x1, y2*stride + x2, d}
		pair := adj[e.from]
		if pair[0] == 0 {
			pair[0] = int32(len(edges) + 1)
		} else {
			pair[1] = int32(len(edges) + 1)
		}
		adj[e.from] = pair
		edges = append(edges, e)
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if selected[y*w+x] == 0 {
				continue
			}
			if y == 0 || selected[(y-1)*w+x] == 0 {
				add(x, y, x+1, y, 0)
			}
			if x == w-1 || selected[y*w+x+1] == 0 {
				add(x+1, y, x+1, y+1, 1)
			}
			if y == h-1 || selected[(y+1)*w+x] == 0 {
				add(x+1, y+1, x, y+1, 2)
			}
			if x == 0 || selected[y*w+x-1] == 0 {
				add(x, y+1, x, y, 3)
			}
		}
	}
	used := make([]bool, len(edges))
	rings := [][]image.Point{}
	owners := []int{}
	for first := range edges {
		if used[first] {
			continue
		}
		ring := []image.Point{}
		current := first
		for steps := 0; steps <= len(edges); steps++ {
			if used[current] {
				return Region{}, fmt.Errorf("segment: repeated contour edge")
			}
			e := edges[current]
			used[current] = true
			ring = append(ring, image.Pt(e.from%stride, e.from/stride))
			if e.to == edges[first].from {
				break
			}
			next, priority := -1, 5
			for _, slot := range adj[e.to] {
				candidate := int(slot) - 1
				if candidate < 0 || used[candidate] {
					continue
				}
				turn := (edges[candidate].dir - e.dir + 4) % 4
				rank := [4]int{1, 0, 3, 2}[turn]
				if rank < priority {
					next, priority = candidate, rank
				}
			}
			if next < 0 {
				return Region{}, fmt.Errorf("segment: open contour")
			}
			current = next
		}
		rings = append(rings, collinear(ring))
		owners = append(owners, owner(edges[first], stride, w))
	}
	out := Region{Pixels: count}
	holes, holeOwners, outerOwners := [][]image.Point{}, []int{}, []int{}
	for i, ring := range rings {
		if area(ring) > 0 {
			out.Polygons = append(out.Polygons, Polygon{Outer: ring, Holes: [][]image.Point{}})
			outerOwners = append(outerOwners, owners[i])
		} else {
			holes = append(holes, ring)
			holeOwners = append(holeOwners, owners[i])
		}
	}
	if len(holes) > 0 {
		// The walk keeps to one pixel at a corner shared by two diagonal
		// pixels, so every ring bounds a single 4-connected body and each
		// body has exactly one outer ring. Labelling the bodies therefore
		// assigns each hole in linear time, with no geometric search.
		labels := make([]int32, w*h)
		queue := []int{}
		for i, start := range outerOwners {
			label := int32(i + 1)
			labels[start] = label
			queue = append(queue[:0], start)
			for len(queue) > 0 {
				v := queue[len(queue)-1]
				queue = queue[:len(queue)-1]
				x := v % w
				if x > 0 && selected[v-1] != 0 && labels[v-1] == 0 {
					labels[v-1] = label
					queue = append(queue, v-1)
				}
				if x < w-1 && selected[v+1] != 0 && labels[v+1] == 0 {
					labels[v+1] = label
					queue = append(queue, v+1)
				}
				if v >= w && selected[v-w] != 0 && labels[v-w] == 0 {
					labels[v-w] = label
					queue = append(queue, v-w)
				}
				if v+w < len(selected) && selected[v+w] != 0 && labels[v+w] == 0 {
					labels[v+w] = label
					queue = append(queue, v+w)
				}
			}
		}
		for i, hole := range holes {
			best := int(labels[holeOwners[i]]) - 1
			if best < 0 {
				return Region{}, fmt.Errorf("segment: hole without outer ring")
			}
			out.Polygons[best].Holes = append(out.Polygons[best].Holes, hole)
		}
	}
	exact := out
	exact.Polygons = append([]Polygon(nil), out.Polygons...)
	if epsilon > 0 {
		for i, p := range out.Polygons {
			outer := simplify(p.Outer, epsilon)
			if len(outer) < 3 || crosses(outer) {
				continue
			}
			candidate := Polygon{Outer: outer, Holes: [][]image.Point{}}
			valid := true
			for _, hole := range p.Holes {
				r := simplify(hole, epsilon)
				if len(r) < 3 || crosses(r) {
					valid = false
					break
				}
				for _, point := range r {
					if !contains(outer, point) {
						valid = false
						break
					}
				}
				candidate.Holes = append(candidate.Holes, r)
			}
			if valid {
				out.Polygons[i] = candidate
			}
		}
	}
	if epsilon > 0 {
		reconstructed := Rasterize(out, w, h)
		changed := 0
		for i, v := range reconstructed.Pixels {
			if (v != 0) != (selected[i] != 0) {
				changed++
			}
		}
		if float64(changed) > float64(count)*.005 {
			out = exact
		} else {
			out.Simplified = true
			out.ChangedPixels = changed
		}
	}
	return out, nil
}

// owner returns the index of the foreground pixel that a boundary edge
// belongs to.
func owner(e edge, stride, w int) int {
	x, y := e.from%stride, e.from/stride
	switch e.dir {
	case 1:
		x--
	case 2:
		x, y = x-1, y-1
	case 3:
		y--
	}
	return y*w + x
}
func collinear(p []image.Point) []image.Point {
	out := make([]image.Point, 0, len(p))
	for i, b := range p {
		a, c := p[(i+len(p)-1)%len(p)], p[(i+1)%len(p)]
		if (b.X-a.X)*(c.Y-b.Y) != (b.Y-a.Y)*(c.X-b.X) {
			out = append(out, b)
		}
	}
	return out
}
func area(p []image.Point) float64 {
	sum := 0
	for i, a := range p {
		b := p[(i+1)%len(p)]
		sum += a.X*b.Y - b.X*a.Y
	}
	return float64(sum) / 2
}
func contains(r []image.Point, p image.Point) bool {
	inside := false
	for i, a := range r {
		b := r[(i+1)%len(r)]
		if (p.Y-a.Y)*(b.X-a.X) == (p.X-a.X)*(b.Y-a.Y) && p.X >= min(a.X, b.X) && p.X <= max(a.X, b.X) && p.Y >= min(a.Y, b.Y) && p.Y <= max(a.Y, b.Y) {
			return true
		}
		if (a.Y > p.Y) != (b.Y > p.Y) && float64(p.X) < float64(b.X-a.X)*float64(p.Y-a.Y)/float64(b.Y-a.Y)+float64(a.X) {
			inside = !inside
		}
	}
	return inside
}
func distance(p, a, b image.Point) float64 {
	dx, dy := float64(b.X-a.X), float64(b.Y-a.Y)
	t := 0.0
	if dx*dx+dy*dy > 0 {
		t = math.Max(0, math.Min(1, (float64(p.X-a.X)*dx+float64(p.Y-a.Y)*dy)/(dx*dx+dy*dy)))
	}
	return math.Hypot(float64(p.X-a.X)-t*dx, float64(p.Y-a.Y)-t*dy)
}
func rdp(p []image.Point, e float64) []image.Point {
	if len(p) < 3 {
		return append([]image.Point(nil), p...)
	}
	best, d := 0, e
	for i := 1; i < len(p)-1; i++ {
		if v := distance(p[i], p[0], p[len(p)-1]); v > d {
			best, d = i, v
		}
	}
	if best == 0 {
		return []image.Point{p[0], p[len(p)-1]}
	}
	a, b := rdp(p[:best+1], e), rdp(p[best:], e)
	return append(a[:len(a)-1], b...)
}
func simplify(p []image.Point, e float64) []image.Point {
	far := 1
	d := 0.0
	for i := 1; i < len(p); i++ {
		v := math.Hypot(float64(p[i].X-p[0].X), float64(p[i].Y-p[0].Y))
		if v > d {
			far, d = i, v
		}
	}
	a := rdp(p[:far+1], e)
	b := rdp(append(append([]image.Point{}, p[far:]...), p[0]), e)
	return append(a[:len(a)-1], b[:len(b)-1]...)
}
func crosses(p []image.Point) bool {
	if len(p) > 5000 {
		return true
	}
	orient := func(a, b, c image.Point) int { return (b.X-a.X)*(c.Y-a.Y) - (b.Y-a.Y)*(c.X-a.X) }
	for i, a := range p {
		b := p[(i+1)%len(p)]
		for j := i + 2; j < len(p); j++ {
			if i == 0 && j == len(p)-1 {
				continue
			}
			c, d := p[j], p[(j+1)%len(p)]
			u, v, x, y := orient(a, b, c), orient(a, b, d), orient(c, d, a), orient(c, d, b)
			if ((u > 0 && v < 0) || (u < 0 && v > 0)) && ((x > 0 && y < 0) || (x < 0 && y > 0)) {
				return true
			}
		}
	}
	return false
}
func (r Region) Area() float64 {
	sum := 0.0
	for _, p := range r.Polygons {
		sum += math.Abs(area(p.Outer))
		for _, h := range p.Holes {
			sum -= math.Abs(area(h))
		}
	}
	return sum
}

// Combine applies region-selection operations to masks on the same raster.
func Combine(a, b Mask, operation string) (Mask, error) {
	if a.Validate() != nil || b.Validate() != nil || a.Width != b.Width || a.Height != b.Height {
		return Mask{}, ErrInvalid
	}
	out := Mask{Width: a.Width, Height: a.Height, Pixels: make([]byte, len(a.Pixels))}
	for i, v := range a.Pixels {
		on := false
		switch operation {
		case "union":
			on = v != 0 || b.Pixels[i] != 0
		case "intersect":
			on = v != 0 && b.Pixels[i] != 0
		case "subtract":
			on = v != 0 && b.Pixels[i] == 0
		default:
			return Mask{}, ErrInvalid
		}
		if on {
			out.Pixels[i] = 1
		}
	}
	return out, nil
}
