package imageprepare

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/require"
)

// grain draws soft light under film grain, which weighs about as much as a
// real photo does.
func grain(width, height int) *image.NRGBA {
	random := rand.New(rand.NewPCG(1, 2))
	picture := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			light := 128 + 80*math.Sin(float64(x)/90)*math.Cos(float64(y)/70) + 24*random.Float64()
			picture.SetNRGBA(x, y, color.NRGBA{R: uint8(light), G: uint8(light * .9), B: uint8(light * .7), A: 255})
		}
	}
	return picture
}

func jpegFile(t *testing.T, picture image.Image) []byte {
	t.Helper()
	var file bytes.Buffer
	require.NoError(t, jpeg.Encode(&file, picture, &jpeg.Options{Quality: 95}))
	return file.Bytes()
}

func pngFile(t *testing.T, picture image.Image) []byte {
	t.Helper()
	var file bytes.Buffer
	require.NoError(t, png.Encode(&file, picture))
	return file.Bytes()
}

// A phone photo is heavier than most networks allow. Its copy uses the room
// there is, and stays a JPEG although the network takes PNG too.
func TestAHeavyPhotoBecomesAJPEGNearTheLimit(t *testing.T) {
	photo := jpegFile(t, grain(1600, 1200))
	limit := int64(len(photo) / 3)

	copied, err := Prepare(t.Context(), photo, Limits{MaxImageSizeBytes: limit, AllowedMIMEs: []string{"image/png", "image/webp", "image/jpeg"}})

	require.NoError(t, err)
	require.Equal(t, "image/jpeg", copied.MIME)
	require.LessOrEqual(t, int64(len(copied.Content)), limit)
	require.Greater(t, int64(len(copied.Content)), limit/3)
	require.Greater(t, copied.Width, 800)
	require.InDelta(t, 4.0/3, float64(copied.Width)/float64(copied.Height), .01)
}

// The pixels of a picture reach its edge: no transparent or white line is left.
func TestASmallerPhotoFillsItsCanvas(t *testing.T) {
	photo := jpegFile(t, grain(1613, 1210))

	copied, err := Prepare(t.Context(), photo, Limits{MaxPixels: 500_000, AllowedMIMEs: []string{"image/png"}})

	require.NoError(t, err)
	require.LessOrEqual(t, copied.Width*copied.Height, 500_000)
	decoded, err := png.Decode(bytes.NewReader(copied.Content))
	require.NoError(t, err)
	require.True(t, isOpaque(decoded))
}

func TestScreenshotsStayPNGWhileTheyAreLight(t *testing.T) {
	flat := image.NewNRGBA(image.Rect(0, 0, 900, 600))
	for index := range flat.Pix {
		flat.Pix[index] = 255
	}
	light, err := Prepare(t.Context(), pngFile(t, flat), Limits{MaxWidth: 600, MaxImageSizeBytes: 200_000})
	require.NoError(t, err)
	require.Equal(t, "image/png", light.MIME)
	require.Equal(t, 600, light.Width)

	heavy, err := Prepare(t.Context(), pngFile(t, grain(900, 600)), Limits{MaxImageSizeBytes: 300_000})
	require.NoError(t, err)
	require.Equal(t, "image/jpeg", heavy.MIME)
	require.Equal(t, 900, heavy.Width, "a lossless original says nothing about the weight of a JPEG")
}

// A network that only takes JPEG gets a white ground, in the small previews too.
func TestTransparencyBecomesWhiteInAJPEG(t *testing.T) {
	copied, err := Prepare(t.Context(), pngFile(t, image.NewNRGBA(image.Rect(0, 0, 500, 500))), Limits{AllowedMIMEs: []string{"image/jpeg"}})
	require.NoError(t, err)

	for _, file := range [][]byte{copied.Content, copied.Thumbnails[0].Data, copied.Thumbnails[1].Data} {
		decoded, err := jpeg.Decode(bytes.NewReader(file))
		require.NoError(t, err)
		red, green, blue, _ := decoded.At(20, 20).RGBA()
		require.Greater(t, min(red, green, blue), uint32(0xf000))
	}
}

// Shrinking stops at the smallest size the network takes, and tries that size.
func TestTheSmallestAllowedSizeIsTriedBeforeGivingUp(t *testing.T) {
	photo := jpegFile(t, grain(800, 600))
	smallest, err := Prepare(t.Context(), photo, Limits{MaxWidth: 400})
	require.NoError(t, err)

	fits, err := Prepare(t.Context(), photo, Limits{MinWidth: 400, MaxImageSizeBytes: int64(len(smallest.Content))})
	require.NoError(t, err)
	require.GreaterOrEqual(t, fits.Width, 400)

	_, err = Prepare(t.Context(), photo, Limits{MinWidth: 700, MaxImageSizeBytes: 4_000})
	require.ErrorIs(t, err, ErrCannotFit)
}
