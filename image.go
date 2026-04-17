package ocr

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"io"

	// Register image format decoders.
	_ "image/gif"
	_ "image/jpeg"
)

// readImage reads all bytes from r, validates it is a supported image format,
// and returns the image re-encoded as PNG for consistent downstream processing.
func readImage(r io.Reader) ([]byte, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("unsupported or invalid image format: %w", err)
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, fmt.Errorf("normalizing image to PNG: %w", err)
	}

	return buf.Bytes(), nil
}
