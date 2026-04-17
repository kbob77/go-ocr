// Package normalize provides image normalization shared between template
// generation and character recognition so both use an identical transformation.
package normalize

import (
	"image"
	"image/color"
	"image/draw"

	xdraw "golang.org/x/image/draw"
)

// ToSize finds the tight ink bounding box in src, centers it in a padded
// square canvas (preserving aspect ratio), then scales it to w×h pixels.
// All comparisons in the engine go through this function to ensure
// templates and segmented characters are normalized identically.
func ToSize(src image.Image, w, h int) *image.Gray {
	square := toSquare(src)
	return resize(square, w, h)
}

// toSquare finds the tight ink bounding box and centers it in a padded
// square, preserving aspect ratio.
func toSquare(src image.Image) *image.Gray {
	bounds := src.Bounds()

	minX, minY := bounds.Max.X, bounds.Max.Y
	maxX, maxY := bounds.Min.X-1, bounds.Min.Y-1

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			c := color.GrayModel.Convert(src.At(x, y)).(color.Gray)
			if c.Y < 128 {
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}

	// no ink found
	if maxX < minX || maxY < minY {
		return image.NewGray(image.Rect(0, 0, 1, 1))
	}

	inkW := maxX - minX + 1
	inkH := maxY - minY + 1

	side := inkW
	if inkH > side {
		side = inkH
	}
	padding := side / 5
	if padding < 2 {
		padding = 2
	}
	side += padding * 2

	square := image.NewGray(image.Rect(0, 0, side, side))
	draw.Draw(square, square.Bounds(), &image.Uniform{color.White}, image.Point{}, draw.Src)

	offsetX := (side - inkW) / 2
	offsetY := (side - inkH) / 2

	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			c := color.GrayModel.Convert(src.At(x, y)).(color.Gray)
			square.SetGray(offsetX+(x-minX), offsetY+(y-minY), c)
		}
	}

	return square
}

// resize scales src to w×h using bilinear interpolation.
func resize(src image.Image, w, h int) *image.Gray {
	dst := image.NewGray(image.Rect(0, 0, w, h))
	xdraw.BiLinear.Scale(dst, dst.Bounds(), src, src.Bounds(), xdraw.Over, nil)
	return dst
}
