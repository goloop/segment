// Package segment models image segmentation independently of geography and UI.
package segment

import (
	"context"
	"errors"
	"image"
)

type Point struct {
	X, Y       float32
	Foreground bool
}
type Prompt struct {
	Points   []Point
	Box      *image.Rectangle
	Multiple bool
}
type Mask struct {
	Width, Height int
	Pixels        []byte
	Score         float32
}

var ErrNoRegion = errors.New("segment: no foreground region at the selected point")
var ErrInvalid = errors.New("segment: invalid image or prompt")

// Engine prepares an immutable image embedding. Image ownership avoids one
// request replacing another request's image in a shared mutable predictor.
type Engine interface {
	Encode(context.Context, image.Image) (EncodedImage, error)
	Close() error
}
type EncodedImage interface {
	Segment(context.Context, Prompt) ([]Mask, error)
	Bounds() image.Rectangle
}

// MaxPixels bounds allocation and integer arithmetic in raster operations.
const MaxPixels = 16 * 1024 * 1024

// Validate checks dimensions and storage before a raster is read or allocated.
func (m Mask) Validate() error {
	if !validSize(m.Width, m.Height) || len(m.Pixels) != m.Width*m.Height {
		return ErrInvalid
	}
	return nil
}

func validSize(w, h int) bool {
	return w > 0 && h > 0 && w <= 16384 && h <= 16384 && w <= MaxPixels/h
}

func (p Prompt) Validate(bounds image.Rectangle) error {
	if bounds.Min != (image.Point{}) || !validSize(bounds.Dx(), bounds.Dy()) {
		return ErrInvalid
	}
	if len(p.Points) == 0 && p.Box == nil {
		return ErrInvalid
	}
	if len(p.Points) > 64 {
		return ErrInvalid
	}
	for _, v := range p.Points {
		if !(v.X >= 0 && v.Y >= 0 && v.X < float32(bounds.Dx()) && v.Y < float32(bounds.Dy())) {
			return ErrInvalid
		}
	}
	if p.Box != nil && (p.Box.Empty() || !p.Box.In(bounds)) {
		return ErrInvalid
	}
	return nil
}
