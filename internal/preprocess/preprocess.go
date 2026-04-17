// Package preprocess converts raw image bytes into a clean binary image
// (black ink on white background) ready for segmentation.
package preprocess

import (
	"bytes"
	"image"
	"image/color"
	"math"
)

// Binarize decodes an image and converts it to a binary (black/white) grayscale
// image using Otsu's method to automatically find the best threshold.
// Dark pixels (ink) will have value 0; background pixels will have value 255.
func Binarize(imgBytes []byte) (*image.Gray, error) {
	img, _, err := image.Decode(bytes.NewReader(imgBytes))
	if err != nil {
		return nil, err
	}
	gray := toGrayscale(img)
	threshold := otsuThreshold(gray)
	return applyThreshold(gray, threshold), nil
}

func toGrayscale(img image.Image) *image.Gray {
	bounds := img.Bounds()
	gray := image.NewGray(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			gray.Set(x, y, color.GrayModel.Convert(img.At(x, y)))
		}
	}
	return gray
}

// otsuThreshold computes the optimal binarization threshold using Otsu's method.
// It finds the threshold that maximizes the variance between the foreground
// and background pixel classes.
func otsuThreshold(img *image.Gray) uint8 {
	bounds := img.Bounds()
	var hist [256]int
	total := 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			hist[img.GrayAt(x, y).Y]++
			total++
		}
	}

	sumT := 0.0
	for i, h := range hist {
		sumT += float64(i) * float64(h)
	}

	var sumB, wB float64
	bestThresh := uint8(0)
	bestVar := 0.0

	for t := 0; t < 256; t++ {
		wB += float64(hist[t])
		wF := float64(total) - wB
		if wB == 0 || wF == 0 {
			continue
		}
		sumB += float64(t) * float64(hist[t])
		mB := sumB / wB
		mF := (sumT - sumB) / wF
		between := wB * wF * math.Pow(mB-mF, 2)
		if between > bestVar {
			bestVar = between
			bestThresh = uint8(t)
		}
	}
	return bestThresh
}

func applyThreshold(img *image.Gray, threshold uint8) *image.Gray {
	bounds := img.Bounds()
	out := image.NewGray(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if img.GrayAt(x, y).Y <= threshold {
				out.SetGray(x, y, color.Gray{Y: 0})   // ink
			} else {
				out.SetGray(x, y, color.Gray{Y: 255}) // background
			}
		}
	}
	return out
}
