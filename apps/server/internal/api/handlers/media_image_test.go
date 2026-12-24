package handlers

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func testPNG(t *testing.T, width, height int) []byte {
	t.Helper()
	picture := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			picture.SetNRGBA(x, y, color.NRGBA{R: uint8(x), G: uint8(y), A: 0xff})
		}
	}
	var encoded bytes.Buffer
	require.NoError(t, png.Encode(&encoded, picture))
	return encoded.Bytes()
}

func TestMeasureMediaImage(t *testing.T) {
	measured, err := measureMediaImage(context.Background(), "image/png", testPNG(t, 90, 60))
	require.NoError(t, err)
	require.Equal(t, []int{90, 60}, []int{measured.width, measured.height})
	require.Equal(t, image.Pt(ThumbnailSizeSM, ThumbnailSizeSM), measured.sm.Bounds().Size())
	require.Equal(t, image.Pt(ThumbnailSizeMD, ThumbnailSizeMD), measured.md.Bounds().Size())

	other, err := measureMediaImage(context.Background(), "video/mp4", []byte("clip"))
	require.NoError(t, err)
	require.Equal(t, mediaImage{}, other)
}

// Large pictures wait for each other instead of filling the memory together,
// and an upload that is given up leaves the line.
func TestMediaImagesWaitForMemory(t *testing.T) {
	require.NoError(t, imageDecoding.Acquire(context.Background(), mediaUploadMaxImagePixels))
	picture := testPNG(t, 30, 30)
	abandoned, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, err := measureMediaImage(abandoned, "image/png", picture)
	require.ErrorIs(t, err, context.DeadlineExceeded)

	imageDecoding.Release(mediaUploadMaxImagePixels)
	_, err = measureMediaImage(context.Background(), "image/png", picture)
	require.NoError(t, err)
}
