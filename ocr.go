// Package ocr provides optical character recognition using template matching.
// It is a pure Go implementation with no external system dependencies.
//
// Basic usage:
//
//	import "github.com/kbob77/go-ocr"
//
//	client := ocr.New()
//	result, err := client.Extract(ctx, imageFile)
//	fmt.Println(result.Text)
package ocr

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/kbob77/go-ocr/internal/models"
	"github.com/kbob77/go-ocr/internal/preprocess"
	"github.com/kbob77/go-ocr/internal/recognize"
	"github.com/kbob77/go-ocr/internal/segment"
	"github.com/kbob77/go-ocr/internal/templates"
)

// Re-export result types so callers only need to import this package.
type OCRResult = models.OCRResult
type Block = models.Block
type BoundingBox = models.BoundingBox

// Client performs OCR on images.
type Client struct {
	tmpls    []templates.Template
	minCharW int
	minCharH int
}

// New creates a new OCR client and pre-generates the character template set.
func New(opts ...Option) *Client {
	c := &Client{
		minCharW: 3,
		minCharH: 5,
	}
	for _, opt := range opts {
		opt(c)
	}
	c.tmpls = templates.Generate()
	return c
}

// Extract reads an image from r and returns the recognized text and per-character blocks.
// Supported image formats: JPEG, PNG, GIF.
func (c *Client) Extract(_ context.Context, r io.Reader) (*OCRResult, error) {
	raw, err := readImage(r)
	if err != nil {
		return nil, fmt.Errorf("ocr: reading image: %w", err)
	}

	binary, err := preprocess.Binarize(raw)
	if err != nil {
		return nil, fmt.Errorf("ocr: binarizing image: %w", err)
	}

	lines := segment.FindLines(binary)

	var blocks []Block
	var sb strings.Builder

	for lineIdx, line := range lines {
		if lineIdx > 0 {
			sb.WriteRune('\n')
		}
		for i, char := range line.Chars {
			// skip regions too small to be real characters (noise)
			if char.Bounds.Dx() < c.minCharW || char.Bounds.Dy() < c.minCharH {
				continue
			}

			charImg := binary.SubImage(char.Bounds)
			ch, conf := recognize.Match(charImg, c.tmpls)

			// insert a space when the gap between two characters is wider than one char
			if i > 0 {
				prev := line.Chars[i-1]
				gap := char.Bounds.Min.X - prev.Bounds.Max.X
				if gap > char.Bounds.Dx() {
					sb.WriteRune(' ')
				}
			}

			sb.WriteRune(ch)
			blocks = append(blocks, Block{
				Text: string(ch),
				BoundingBox: BoundingBox{
					X:      char.Bounds.Min.X,
					Y:      char.Bounds.Min.Y,
					Width:  char.Bounds.Dx(),
					Height: char.Bounds.Dy(),
				},
				Confidence: conf,
			})
		}
	}

	return &OCRResult{
		Text:   strings.TrimSpace(sb.String()),
		Blocks: blocks,
	}, nil
}
