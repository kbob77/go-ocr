// Package recognize matches a segmented character image against known templates
// to identify which character it most likely is.
package recognize

import (
	"image"
	"math"

	"github.com/kbob77/go-ocr/internal/normalize"
	"github.com/kbob77/go-ocr/internal/templates"
)

// Match normalizes charImg and finds the closest template using Sum of Squared
// Differences (SSD). Returns the matched rune and a confidence score in [0, 1]
// where 1.0 is a perfect match.
func Match(charImg image.Image, tmpls []templates.Template) (rune, float64) {
	normalized := normalize.ToSize(charImg, templates.Width, templates.Height)
	pixels := toPixels(normalized)

	bestChar := rune('?')
	bestSSD := math.MaxFloat64

	for _, t := range tmpls {
		s := ssd(pixels, t.Pixels)
		if s < bestSSD {
			bestSSD = s
			bestChar = t.Char
		}
	}

	maxSSD := float64(templates.Width * templates.Height)
	confidence := 1.0 - (bestSSD / maxSSD)
	if confidence < 0 {
		confidence = 0
	}

	return bestChar, confidence
}

// toPixels converts a Gray image to a normalized float64 slice, row-major.
func toPixels(img *image.Gray) []float64 {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	pixels := make([]float64, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			pixels[y*w+x] = float64(img.GrayAt(b.Min.X+x, b.Min.Y+y).Y) / 255.0
		}
	}
	return pixels
}

// ssd computes the Sum of Squared Differences between two pixel arrays.
func ssd(a, b []float64) float64 {
	sum := 0.0
	for i := range a {
		d := a[i] - b[i]
		sum += d * d
	}
	return sum
}
