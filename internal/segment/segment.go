// Package segment detects text lines and individual character regions
// within a binarized image using projection profiles.
package segment

import (
	"image"
	"sort"
)

// CharRegion is the bounding box of a detected character.
type CharRegion struct {
	Bounds image.Rectangle
}

// LineRegion groups character regions that appear on the same text line.
type LineRegion struct {
	Bounds image.Rectangle
	Chars  []CharRegion
}

// FindLines detects text lines and the characters within each line.
// The input must be a binarized grayscale image where ink pixels have value < 128
// and background pixels have value >= 128.
func FindLines(img *image.Gray) []LineRegion {
	bounds := img.Bounds()
	lineRanges := findRowRanges(img)

	var lines []LineRegion
	for _, lr := range lineRanges {
		strip := img.SubImage(image.Rect(
			bounds.Min.X, lr[0],
			bounds.Max.X, lr[1],
		)).(*image.Gray)

		chars := findCharRegions(strip)
		if len(chars) == 0 {
			continue
		}

		lines = append(lines, LineRegion{
			Bounds: image.Rect(bounds.Min.X, lr[0], bounds.Max.X, lr[1]),
			Chars:  chars,
		})
	}
	return lines
}

// findRowRanges returns [startY, endY] pairs for each contiguous run of dark rows.
func findRowRanges(img *image.Gray) [][2]int {
	bounds := img.Bounds()
	proj := make([]int, bounds.Dy())
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if isDark(img, x, y) {
				proj[y-bounds.Min.Y]++
			}
		}
	}
	return extractRanges(proj, bounds.Min.Y)
}

// findCharRegions finds character bounding boxes within a line strip
// using a column projection profile.
func findCharRegions(img *image.Gray) []CharRegion {
	bounds := img.Bounds()
	proj := make([]int, bounds.Dx())
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			if isDark(img, x, y) {
				proj[x-bounds.Min.X]++
			}
		}
	}

	colRanges := extractRanges(proj, bounds.Min.X)

	chars := make([]CharRegion, 0, len(colRanges))
	for _, cr := range colRanges {
		// tighten vertical bounds to actual ink pixels
		minY, maxY := bounds.Max.Y, bounds.Min.Y
		for x := cr[0]; x < cr[1]; x++ {
			for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
				if isDark(img, x, y) {
					if y < minY {
						minY = y
					}
					if y > maxY {
						maxY = y
					}
				}
			}
		}
		if maxY < minY {
			continue
		}
		chars = append(chars, CharRegion{
			Bounds: image.Rect(cr[0], minY, cr[1], maxY+1),
		})
	}

	sort.Slice(chars, func(i, j int) bool {
		return chars[i].Bounds.Min.X < chars[j].Bounds.Min.X
	})
	return chars
}

func isDark(img *image.Gray, x, y int) bool {
	return img.GrayAt(x, y).Y < 128
}

// extractRanges finds contiguous non-zero runs in a projection profile.
// origin is added to each index to translate back to image coordinates.
func extractRanges(proj []int, origin int) [][2]int {
	var ranges [][2]int
	inRun := false
	start := 0
	for i, v := range proj {
		if v > 0 && !inRun {
			start = i + origin
			inRun = true
		} else if v == 0 && inRun {
			ranges = append(ranges, [2]int{start, i + origin})
			inRun = false
		}
	}
	if inRun {
		ranges = append(ranges, [2]int{start, len(proj) + origin})
	}
	return ranges
}
