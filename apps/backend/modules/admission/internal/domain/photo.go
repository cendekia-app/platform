package domain

import (
	"bytes"
	"image"
	_ "image/jpeg" // the two formats a photo may have
	_ "image/png"
)

const (
	// MaxPhoto is the size of the largest photo in bytes.
	MaxPhoto  = 2 << 20
	maxPixels = 40_000_000
)

// CheckPhoto refuses everything but a JPEG or PNG of a sensible size (0039/FR-005). It reads the header of the content
// and never trusts a name or a declared type.
func CheckPhoto(data []byte) error {
	if len(data) == 0 || len(data) > MaxPhoto {
		return ErrPhoto
	}
	header, format, err := image.DecodeConfig(bytes.NewReader(data))
	// Another package may have registered more formats with image.
	if format != "jpeg" && format != "png" {
		return ErrPhoto
	}
	if err != nil || header.Width < 1 || header.Height < 1 || header.Width > maxPixels/header.Height {
		return ErrPhoto
	}
	return nil
}
