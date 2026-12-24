package imagethumbnail_test

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/disintegration/imaging"
	"github.com/openpost/backend/internal/imagethumbnail"
	"github.com/stretchr/testify/require"
)

// photo draws soft light, hard edges and fine lines, stored as a camera does.
func photo(width, height int) *image.YCbCr {
	img := image.NewYCbCr(image.Rect(0, 0, width, height), image.YCbCrSubsampleRatio420)
	for y := range height {
		for x := range width {
			light := 128 + 90*math.Sin(float64(x)/170)*math.Cos(float64(y)/230)
			if (x/220+y/220)%3 == 0 {
				light = 235 - light/3
			}
			if x%40 < 6 {
				light *= 0.6
			}
			img.Y[img.YOffset(x, y)] = uint8(light)
			img.Cb[img.COffset(x, y)] = uint8(110 + x*40/width)
			img.Cr[img.COffset(x, y)] = uint8(120 + y*40/height)
		}
	}
	return img
}

func TestSquareOfAPhotoLooksLikeTheFullFilter(t *testing.T) {
	source := photo(2400, 1800)
	want := imaging.Resize(imaging.CropCenter(source, 1800, 1800), 150, 150, imaging.Lanczos)

	got := imagethumbnail.Square(source, 150)

	require.Equal(t, want.Bounds(), got.Bounds())
	var difference float64
	for index := range want.Pix {
		difference += math.Abs(float64(want.Pix[index]) - float64(got.Pix[index]))
	}
	require.Less(t, difference/float64(len(want.Pix)), 2.0)
}

func TestSquareCropsTheMiddleOfAnyShape(t *testing.T) {
	source := image.NewNRGBA(image.Rect(0, 0, 900, 1))
	for x := range 900 {
		source.Set(x, 0, color.NRGBA{R: 255, A: 255})
	}
	source.Set(449, 0, color.NRGBA{B: 255, A: 255})
	source.Set(450, 0, color.NRGBA{B: 255, A: 255})

	got := imagethumbnail.Square(source, 40)

	require.Equal(t, image.Rect(0, 0, 40, 40), got.Bounds())
	require.Equal(t, color.NRGBA{B: 255, A: 255}, got.NRGBAAt(20, 20))
	require.True(t, imagethumbnail.Square(source, 0).Bounds().Empty())
}

func BenchmarkSquareOfAPhoto(b *testing.B) {
	source := photo(4032, 3024)
	for b.Loop() {
		imagethumbnail.Square(imagethumbnail.Square(source, 400), 150)
	}
}
