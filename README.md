[![deps.dev](https://img.shields.io/badge/deps.dev-insights-4c8dbc)](https://deps.dev/go/github.com%2Fgoloop%2Fsegment) [![Go Reference](https://img.shields.io/badge/godoc-reference-blue)](https://pkg.go.dev/github.com/goloop/segment) [![License](https://img.shields.io/badge/license-MIT-brightgreen)](https://github.com/goloop/segment/blob/v0/LICENSE) [![Stay with Ukraine](https://img.shields.io/static/v1?label=Stay%20with&message=Ukraine%20♥&color=ffD700&labelColor=0057B8&style=flat)](https://u24.gov.ua/)

# segment

Image segmentation contracts and binary raster operations for Go. The module
uses the standard library only. It contains no model, runtime, geography or UI.

An `Engine` encodes an image into an immutable `EncodedImage`. A `Prompt` uses
foreground/background points and an optional box in zero-origin image pixels.
Model adapters implement these interfaces in separate modules.

## Installation

Requires Go 1.24 or later.

```sh
go get github.com/goloop/segment
```

## Extract a contour

```go
seed := image.Pt(20, 30)
region, err := segment.Trace(mask, &seed, 0)
if err != nil {
    return err
}
// region.Polygons preserves every polygon and its holes.
```

`Trace` selects the eight-connected foreground component containing the seed.
A background seed returns `ErrNoRegion`; it never selects another component.
A nil seed selects all foreground. Pixel values other than zero are foreground.
Diagonal connections can produce multiple polygons. Rings omit the repeated
closing vertex and use pixel edges in `[0,width] x [0,height]`. Raster sampling
uses pixel centers, so exact tracing followed by `Rasterize` preserves coverage.
`Region.Pixels` counts the selected component, and `Region.Area` measures rings
in square pixels, never hectares.

A zero epsilon returns exact contours. A positive finite epsilon requests
simplification with a maximum changed-pixel budget of 0.5% of the selected
foreground; it falls back to the exact result when that budget is exceeded.
This coverage check is not a general polygon-validity proof. Use exact contours
when downstream topology or area must be preserved. It is not intended as an
accelerator for contour extraction.

`Combine` supports `union`, `intersect` and `subtract` on equally sized masks.
`Clip` is a hard rectangular constraint; a model box prompt is only a hint.
`Rasterize` supports polygon selections, including lasso shapes and holes. It
returns an empty mask for invalid dimensions or vertices outside the raster.
Raster operations reject dimensions above 16384 per side or 16777216 pixels.

### Rasterization cost

For a ring with `n` edges spanning `h` rows, building the edge table takes
`O(n + h)` time. Visiting active edges takes time proportional to the number
of crossings. Each row with `k` crossings also needs up to `O(k log(k+1))`
time to sort them, plus one write per pixel in the spans between pairs.
Two rectangles of equal height have the same number of crossings, but the
wider one takes more writes.

`Rasterize` allocates two full-size rasters and merges each polygon over
its outer bounding box. Overlapping boxes can visit the same pixels several
times. To measure the effects of width and a jagged outline separately, run
`go test -run '^$' -bench 'FillRingWidth|RasterizeJagged' -benchmem`.

Run `GOWORK=off CGO_ENABLED=0 go test ./...`. No native dependencies are needed.

MIT - see [LICENSE](LICENSE).
