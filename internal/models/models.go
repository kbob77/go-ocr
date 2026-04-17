package models

// OCRResult holds the text and structured data extracted from an image.
type OCRResult struct {
	// Text is the full extracted text, concatenated across all blocks.
	Text string
	// Blocks contains individual detected text regions with position and confidence.
	Blocks []Block
}

// Block is a detected text region within the image.
type Block struct {
	Text        string
	BoundingBox BoundingBox
	Confidence  float64
}

// BoundingBox describes the position and size of a block within the image.
type BoundingBox struct {
	X      int
	Y      int
	Width  int
	Height int
}
