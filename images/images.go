// Package images makes the small copies of the images that people add.
package images

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"

	_ "image/gif" // Decodes GIF images, through the image package.

	_ "golang.org/x/image/bmp"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const (
	// thumbnailSide is the longest side of a small copy, in pixels. The largest place
	// that shows one is half as wide, for the screens with two pixels per point.
	thumbnailSide = 800
	// maxPixels keeps a small file from filling the memory once decoded. Phones take
	// photos of 50 million pixels.
	maxPixels = 60_000_000
	// maxSide does the same for the copy: shrinking a very narrow image takes memory
	// for its longest side.
	maxSide = 20_000
	// jpegQuality hides the losses at the size of a small copy.
	jpegQuality = 82
)

var (
	// ErrUnreadable means that the file is damaged, or isn't an image.
	ErrUnreadable = errors.New("images: the file can't be read as an image")
	// ErrTooManyPixels means that the image has more than maxPixels, or a side
	// longer than maxSide.
	ErrTooManyPixels = errors.New("images: the image has too many pixels")
)

// decoding lets two images be decoded at once: each can take hundreds of megabytes.
var decoding = make(chan struct{}, 2)

// Thumbnail returns a small copy of the image, and the extension of its format: "jpg",
// or "png" when the image is transparent in places. A JPEG photo is turned upright. An
// animated GIF gives its first frame, and an animated WebP can't be read.
func Thumbnail(ctx context.Context, file io.ReadSeeker) (contents []byte, extension string, err error) {
	select {
	case decoding <- struct{}{}:
		defer func() { <-decoding }()
	case <-ctx.Done():
		return nil, "", ctx.Err()
	}

	size, format, err := image.DecodeConfig(file)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %w", ErrUnreadable, err)
	}
	if size.Width <= 0 || size.Height <= 0 {
		return nil, "", ErrUnreadable
	}
	if max(size.Width, size.Height) > maxSide || size.Width*size.Height > maxPixels {
		return nil, "", ErrTooManyPixels
	}
	turn := upright
	if format == "jpeg" {
		if _, err := file.Seek(0, io.SeekStart); err != nil {
			return nil, "", err
		}
		turn = orientationOf(file)
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return nil, "", err
	}
	full, _, err := image.Decode(file)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %w", ErrUnreadable, err)
	}

	small := turn.apply(shrink(full))

	var encoded bytes.Buffer
	if small.Opaque() {
		err = jpeg.Encode(&encoded, small, &jpeg.Options{Quality: jpegQuality})
		extension = "jpg"
	} else {
		err = png.Encode(&encoded, small)
		extension = "png"
	}

	return encoded.Bytes(), extension, err
}

// shrink returns a copy whose sides have thumbnailSide pixels at most.
func shrink(full image.Image) *image.NRGBA {
	width, height := full.Bounds().Dx(), full.Bounds().Dy()
	if longest := max(width, height); longest > thumbnailSide {
		width, height = max(1, width*thumbnailSide/longest), max(1, height*thumbnailSide/longest)
	}
	small := image.NewNRGBA(image.Rect(0, 0, width, height))
	draw.CatmullRom.Scale(small, small.Bounds(), full, full.Bounds(), draw.Src, nil)

	return small
}
