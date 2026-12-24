package imageprepare

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/HugoSmits86/nativewebp"
	"github.com/disintegration/imaging"

	// Register the bounded WebP decoder used after DecodeConfig admission.
	_ "golang.org/x/image/webp"
)

type Limits struct {
	AllowedMIMEs      []string `json:"allowed_mimes,omitempty"`
	MaxSizeBytes      int64    `json:"max_size_bytes,omitempty"`
	MaxImageSizeBytes int64    `json:"max_image_size_bytes,omitempty"`
	MinWidth          int      `json:"min_width,omitempty"`
	MinHeight         int      `json:"min_height,omitempty"`
	MaxWidth          int      `json:"max_width,omitempty"`
	MaxHeight         int      `json:"max_height,omitempty"`
	MaxPixels         int64    `json:"max_pixels,omitempty"`
	MaxShortSide      int      `json:"max_short_side,omitempty"`
	AspectRatios      []string `json:"aspect_ratios,omitempty"`
}

var ErrCannotFit = errors.New("image cannot be fitted within the destination limits")
var ErrAnimated = errors.New("animated images cannot be fitted without losing frames")

// fitted is a finished copy together with its pixels.
type fitted struct {
	content []byte
	mime    string
	canvas  image.Image
}

const (
	mimeJPEG = "image/jpeg"
	mimePNG  = "image/png"
	mimeWebP = "image/webp"
)

const maxFitAttempts = 7

// fit creates a padded, downscaled derivative. It never crops or modifies the
// source. Decoding and canvas allocations are bounded before they occur.
func fit(ctx context.Context, input []byte, limits Limits) (*fitted, error) {
	source, format, err := decodeFitImage(ctx, input)
	if err != nil {
		return nil, err
	}
	w, h := source.Bounds().Dx(), source.Bounds().Dy()
	width, height := fitCanvas(w, h, limits)
	if !fitDimensionsSafe(width, height) || width < limits.MinWidth || height < limits.MinHeight {
		return nil, ErrCannotFit
	}
	maxBytes := int64(32 * 1024 * 1024)
	for _, n := range []int64{limits.MaxSizeBytes, limits.MaxImageSizeBytes} {
		if n > 0 && n < maxBytes {
			maxBytes = n
		}
	}
	opaque := isOpaque(source)
	// What the copy weighs if it keeps the bytes for each pixel of its source.
	expected := float64(len(input)) * float64(width) * float64(height) / (float64(w) * float64(h))
	formats := fitFormats(format, opaque, expected > 2*float64(maxBytes), limits.AllowedMIMEs)
	if len(formats) == 0 {
		return nil, ErrCannotFit
	}
	least := math.Max(float64(limits.MinWidth)/float64(width), float64(limits.MinHeight)/float64(height))
	factor := 1.0
	if formats[0] == mimeJPEG && format != "png" {
		// A photo's own weight tells how much smaller its copy has to be.
		factor = math.Max(least, math.Min(1, math.Sqrt(float64(maxBytes)/expected)))
	}
	for range maxFitAttempts {
		canvas := drawFitted(source, scaledSide(width, factor), scaledSide(height, factor))
		copied, needed, err := encodeFitted(ctx, canvas, formats, maxBytes)
		if err != nil || copied != nil {
			return copied, err
		}
		if factor <= least {
			break
		}
		// Smaller pictures need more bytes for each pixel, so aim a little lower.
		shrink := math.Min(.8, .95*math.Sqrt(float64(maxBytes)/float64(needed)))
		factor = math.Max(least, factor*shrink)
	}
	return nil, ErrCannotFit
}

func scaledSide(side int, factor float64) int {
	return max(1, min(side, int(math.Ceil(float64(side)*factor-1e-6))))
}

func decodeFitImage(ctx context.Context, input []byte) (image.Image, string, error) {
	config, format, err := image.DecodeConfig(bytes.NewReader(input))
	if err != nil || !slices.Contains([]string{"png", "jpeg", "webp"}, format) || !fitDimensionsSafe(config.Width, config.Height) {
		return nil, "", ErrCannotFit
	}
	if animated(input, format) {
		return nil, "", ErrAnimated
	}
	if err := ctx.Err(); err != nil {
		return nil, "", err
	}
	source, err := imaging.Decode(bytes.NewReader(input), imaging.AutoOrientation(true))
	if err != nil {
		return nil, "", ErrCannotFit
	}
	return source, format, nil
}

func isOpaque(source image.Image) bool {
	known, ok := source.(interface{ Opaque() bool })
	return ok && known.Opaque()
}

// fitFormats lists the formats worth trying, the best first. A photo becomes a
// JPEG: without loss it would weigh many times more and take seconds to write.
// The same goes for any other picture without transparency that is far too heavy.
func fitFormats(source string, opaque, heavy bool, allowed []string) []string {
	accepted := func(mimes ...string) []string {
		return slices.DeleteFunc(mimes, func(mime string) bool {
			return len(allowed) > 0 && !slices.Contains(allowed, mime)
		})
	}
	if opaque && (source != "png" || heavy) {
		if jpegOnly := accepted(mimeJPEG); len(jpegOnly) > 0 {
			return jpegOnly
		}
	}
	if opaque {
		return accepted(mimePNG, mimeJPEG, mimeWebP)
	}
	return accepted(mimePNG, mimeWebP, mimeJPEG)
}

// drawFitted puts the whole picture in the middle of a canvas of this size.
func drawFitted(source image.Image, width, height int) *image.NRGBA {
	w, h := source.Bounds().Dx(), source.Bounds().Dy()
	scale := math.Min(1, math.Min(float64(width)/float64(w), float64(height)/float64(h)))
	rw, rh := scaledSide(w, scale), scaledSide(h, scale)
	if width-rw <= 1 && height-rh <= 1 {
		// Rounding must not leave an empty line at the edge.
		rw, rh = width, height
	}
	resized := imaging.Resize(source, rw, rh, imaging.Lanczos)
	if rw == width && rh == height {
		return resized
	}
	return imaging.PasteCenter(imaging.New(width, height, color.NRGBA{}), resized)
}

// encodeFitted returns the first copy within maxBytes, or how many bytes the
// smallest one needed.
func encodeFitted(ctx context.Context, canvas *image.NRGBA, formats []string, maxBytes int64) (*fitted, int64, error) {
	needed := int64(0)
	for _, mime := range formats {
		if mime == mimeWebP && needed > 2*maxBytes {
			// Lossless WebP saves about a third of a PNG, never half of it.
			continue
		}
		pixels := canvas
		if mime == mimeJPEG {
			pixels = onWhite(canvas)
		}
		content, bytesNeeded, err := encodeFittedImage(ctx, pixels, mime, maxBytes)
		if err != nil {
			return nil, 0, err
		}
		if content != nil {
			return &fitted{content: content, mime: mime, canvas: pixels}, 0, nil
		}
		if needed == 0 || bytesNeeded < needed {
			needed = bytesNeeded
		}
	}
	return nil, needed, nil
}

// onWhite fills what is transparent, because a JPEG cannot leave it out.
func onWhite(canvas *image.NRGBA) *image.NRGBA {
	if canvas.Opaque() {
		return canvas
	}
	size := canvas.Bounds().Size()
	return imaging.Overlay(imaging.New(size.X, size.Y, color.White), canvas, image.Point{}, 1)
}

func encodeFittedImage(ctx context.Context, canvas *image.NRGBA, mime string, maxBytes int64) ([]byte, int64, error) {
	if err := ctx.Err(); err != nil {
		return nil, 0, err
	}
	if mime == mimeJPEG {
		return encodeFittedJPEG(ctx, canvas, maxBytes)
	}
	var output bytes.Buffer
	var err error
	if mime == mimePNG {
		err = png.Encode(&output, canvas)
	} else {
		err = nativewebp.Encode(&output, canvas, &nativewebp.Options{CompressionLevel: nativewebp.DefaultCompression})
	}
	if err != nil || int64(output.Len()) > maxBytes {
		return nil, int64(output.Len()), err
	}
	return output.Bytes(), 0, nil
}

// encodeFittedJPEG lowers the quality step by step, down to where it would show.
func encodeFittedJPEG(ctx context.Context, canvas *image.NRGBA, maxBytes int64) ([]byte, int64, error) {
	// Opaque pixels look the same in both layouts, and the encoder is several
	// times faster with this one.
	opaque := &image.RGBA{Pix: canvas.Pix, Stride: canvas.Stride, Rect: canvas.Rect}
	best := int64(0)
	for _, step := range []struct {
		quality int
		// share is the least part of the best quality's bytes this one needs.
		share float64
	}{{94, 1}, {86, .5}, {78, .38}} {
		if err := ctx.Err(); err != nil {
			return nil, 0, err
		}
		if float64(best)*step.share > float64(maxBytes) {
			continue
		}
		var output bytes.Buffer
		if err := jpeg.Encode(&output, opaque, &jpeg.Options{Quality: step.quality}); err != nil {
			return nil, 0, err
		}
		if int64(output.Len()) <= maxBytes {
			return output.Bytes(), 0, nil
		}
		if best == 0 {
			best = int64(output.Len())
		}
	}
	// A smaller copy should fit at the middle quality.
	return nil, best * 6 / 10, nil
}

func fitDimensionsSafe(w, h int) bool {
	return w > 0 && h > 0 && int64(w)*int64(h) <= 32*1024*1024
}

func fitCanvas(w, h int, limits Limits) (int, int) {
	best := nearestFitRatio(w, h, limits.AspectRatios)
	width := math.Max(float64(w), float64(h)*best)
	width = math.Max(width, math.Max(float64(limits.MinWidth), float64(limits.MinHeight)*best))
	height := width / best
	scale := 1.0
	if limits.MaxWidth > 0 {
		scale = math.Min(scale, float64(limits.MaxWidth)/width)
	}
	if limits.MaxHeight > 0 {
		scale = math.Min(scale, float64(limits.MaxHeight)/height)
	}
	if limits.MaxPixels > 0 {
		scale = math.Min(scale, math.Sqrt(float64(limits.MaxPixels)/(width*height)))
	}
	if limits.MaxShortSide > 0 {
		scale = math.Min(scale, float64(limits.MaxShortSide)/math.Min(width, height))
	}
	if math.IsInf(width, 0) || math.IsInf(height, 0) || width*height > float64(math.MaxInt32) {
		return 0, 0
	}
	cw, ch := max(1, int(math.Floor(width*scale))), max(1, int(math.Floor(height*scale)))
	// Rounding a short side up to one pixel must not exceed the area budget.
	if limits.MaxPixels > 0 && int64(cw) > limits.MaxPixels/int64(ch) {
		if cw >= ch {
			cw = max(1, int(limits.MaxPixels/int64(ch)))
		} else {
			ch = max(1, int(limits.MaxPixels/int64(cw)))
		}
	}
	return cw, ch
}

func animated(input []byte, format string) bool {
	if format == "png" {
		for pos := 8; pos+12 <= len(input); {
			length := uint64(binary.BigEndian.Uint32(input[pos:]))
			if length+12 > uint64(len(input)-pos) {
				return true
			}
			kind := string(input[pos+4 : pos+8])
			if kind == "acTL" {
				return true
			}
			if kind == "IEND" {
				break
			}
			pos += int(length) + 12
		}
	}
	if format == "webp" {
		for pos := 12; pos+8 <= len(input); {
			length := uint64(binary.LittleEndian.Uint32(input[pos+4:]))
			if length+8 > uint64(len(input)-pos) {
				return true
			}
			kind := string(input[pos : pos+4])
			if kind == "ANIM" || kind == "ANMF" || kind == "VP8X" && length > 0 && input[pos+8]&2 != 0 {
				return true
			}
			pos += int(length) + 8 + int(length%2)
		}
	}
	return false
}

func nearestFitRatio(w, h int, ratios []string) float64 {
	ratio := float64(w) / float64(h)
	best, distance := ratio, math.Inf(1)
	for _, raw := range ratios {
		a, b, ok := strings.Cut(raw, ":")
		if !ok {
			continue
		}
		x, e1 := strconv.ParseFloat(a, 64)
		y, e2 := strconv.ParseFloat(b, 64)
		r := x / y
		if e1 != nil || e2 != nil || r <= 0 || math.IsInf(r, 0) || math.IsNaN(r) {
			continue
		}
		if d := math.Abs(math.Log(r / ratio)); d < distance {
			best, distance = r, d
		}
	}
	return best
}
