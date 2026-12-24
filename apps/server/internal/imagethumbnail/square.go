package imagethumbnail

import (
	"image"

	"github.com/disintegration/imaging"
)

// Square creates a centered square preview without changing the source image.
func Square(source image.Image, size int) *image.NRGBA {
	if size <= 0 {
		return &image.NRGBA{}
	}
	side := min(source.Bounds().Dx(), source.Bounds().Dy())
	if side <= 0 {
		return &image.NRGBA{}
	}
	// Crop before enlarging, including sources with a one-pixel short side.
	// Resizing a full strip first can allocate hundreds of megabytes.
	square := imaging.CropCenter(source, side, side)
	// The final filter reads every pixel of a photo several times. Averaging
	// down to twice the size first reads each once and looks the same.
	if side > 4*size {
		square = imaging.Resize(square, 2*size, 2*size, imaging.Box)
	}
	return imaging.Resize(square, size, size, imaging.Lanczos)
}
