// Package kitty provides Kitty terminal graphics protocol functionality.
package kitty

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
)

// maxDimension is the largest width or height of an image to decode, which is
// also the largest that Kitty accepts. The size comes from the sender, so it
// cannot be trusted.
const maxDimension = 10000

// ErrImageTooLarge is returned when an image is too wide or too high to decode.
var ErrImageTooLarge = errors.New("image too large")

// Decoder is a decoder for the Kitty graphics protocol. It supports decoding
// images in the 24-bit [RGB], 32-bit [RGBA], and [PNG] formats. It can also
// decompress data using zlib.
// The default format is 32-bit [RGBA].
type Decoder struct {
	// Uses zlib decompression.
	Decompress bool

	// Can be one of [RGB], [RGBA], or [PNG].
	Format int

	// Width of the image in pixels. This can be omitted if the image is [PNG]
	// formatted.
	Width int

	// Height of the image in pixels. This can be omitted if the image is [PNG]
	// formatted.
	Height int
}

// Decode decodes the image data from r in the specified format.
func (d *Decoder) Decode(r io.Reader) (image.Image, error) {
	if d.Decompress {
		zr, err := zlib.NewReader(r)
		if err != nil {
			return nil, fmt.Errorf("failed to create zlib reader: %w", err)
		}

		defer zr.Close() //nolint:errcheck
		r = zr
	}

	if d.Format == 0 {
		d.Format = RGBA
	}

	switch d.Format {
	case RGBA, RGB:
		return d.decodeRGBA(r, d.Format == RGBA)

	case PNG:
		return decodePNG(r)

	default:
		return nil, fmt.Errorf("unsupported format: %d", d.Format)
	}
}

// decodePNG checks the size of a PNG before decoding it, as [png.Decode]
// allocates the whole image for it.
func decodePNG(r io.Reader) (image.Image, error) {
	// The size is at the end of the signature and the start of the header, which
	// always comes first. Decode reports what is wrong if they are not there.
	start := make([]byte, 24)
	n, err := io.ReadFull(r, start)
	if err == nil {
		width, height := binary.BigEndian.Uint32(start[16:]), binary.BigEndian.Uint32(start[20:])
		if width > maxDimension || height > maxDimension {
			return nil, ErrImageTooLarge
		}
	}
	return png.Decode(io.MultiReader(bytes.NewReader(start[:n]), r)) //nolint:wrapcheck
}

// decodeRGBA decodes the image data in 32-bit RGBA or 24-bit RGB formats.
func (d *Decoder) decodeRGBA(r io.Reader, alpha bool) (image.Image, error) {
	// An image with a negative size is empty.
	width, height := max(0, d.Width), max(0, d.Height)
	if width > maxDimension || height > maxDimension {
		return nil, ErrImageTooLarge
	}

	pixelSize := 3
	if alpha {
		pixelSize = 4
	}

	// Read the pixels before allocating the image, as there can be fewer of
	// them than its size says.
	var pixels bytes.Buffer
	if _, err := io.CopyN(&pixels, r, int64(width)*int64(height)*int64(pixelSize)); err != nil {
		return nil, fmt.Errorf("failed to read pixel data: %w", err)
	}

	m := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; pixels.Len() > 0; y++ {
		for x := range width {
			p := pixels.Next(pixelSize)
			if alpha {
				// The data is not premultiplied, unlike [image.RGBA].
				m.Set(x, y, color.NRGBA{p[0], p[1], p[2], p[3]})
			} else {
				m.SetRGBA(x, y, color.RGBA{p[0], p[1], p[2], 0xff})
			}
		}
	}

	return m, nil
}
