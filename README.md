# segment

Image segmentation contracts and binary raster operations for Go. The module
uses the standard library only. It contains no model, runtime, geography or UI.
The API is under development and has no published release.

An `Engine` encodes an image into an immutable `EncodedImage`. A `Prompt` uses
foreground/background points and an optional box in zero-origin image pixels.
Model adapters implement these interfaces in separate modules.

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

Run `GOWORK=off CGO_ENABLED=0 go test ./...`. No native dependencies are needed.

MIT - see [LICENSE](LICENSE).
