package imageprepare

import (
	"bytes"
	"crypto/sha256"

	"github.com/disintegration/imaging"
	"github.com/openpost/backend/internal/imagethumbnail"
)

const ThumbnailSizeSM = 150
const ThumbnailSizeMD = 400

type Thumbnail struct {
	Size string
	MIME string
	Data []byte
}

// Prepared is produced only by the bounded worker. Its private receipt binds
// admitted pixels and thumbnails to the exact bytes saved by the upload owner.
type Prepared struct {
	Content    []byte
	MIME       string
	Width      int
	Height     int
	Thumbnails []Thumbnail
	receipt    [32]byte
}

func (p *Prepared) Matches(content []byte, mime string) bool {
	return p != nil && p.MIME == mime && p.receipt == sha256.Sum256(content) && fitDimensionsSafe(p.Width, p.Height)
}

func completePreparation(copied *fitted) (*Prepared, error) {
	size := copied.canvas.Bounds().Size()
	if !fitDimensionsSafe(size.X, size.Y) {
		return nil, ErrCannotFit
	}
	result := &Prepared{Content: copied.content, MIME: copied.mime, Width: size.X, Height: size.Y}
	thumbnailFormat, thumbnailMIME := imaging.JPEG, mimeJPEG
	if !isOpaque(copied.canvas) {
		thumbnailFormat, thumbnailMIME = imaging.PNG, mimePNG
	}
	for _, variant := range []struct {
		name string
		size int
	}{{"sm", ThumbnailSizeSM}, {"md", ThumbnailSizeMD}} {
		thumbnail := imagethumbnail.Square(copied.canvas, variant.size)
		var encoded bytes.Buffer
		if err := imaging.Encode(&encoded, thumbnail, thumbnailFormat); err != nil {
			return nil, err
		}
		result.Thumbnails = append(result.Thumbnails, Thumbnail{Size: variant.name, MIME: thumbnailMIME, Data: encoded.Bytes()})
	}
	return result, nil
}
