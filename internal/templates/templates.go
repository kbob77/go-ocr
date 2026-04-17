// Package templates generates reference character images used for template matching.
// Characters are rendered using the Go Regular vector font, then normalized
// to Width×Height using the same transformation applied to segmented characters.
package templates

import (
	"image"
	"image/color"
	"image/draw"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"github.com/kbob77/go-ocr/internal/normalize"
)

// Width and Height are the pixel dimensions of each character template.
const (
	Width  = 32
	Height = 32
)

// Charset is every character the engine can recognize.
const Charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789.,!?;:'\"-"

// Template holds a normalized reference image for one character.
type Template struct {
	Char   rune
	Pixels []float64 // [0.0=black .. 1.0=white], row-major, Width×Height values
}

var face font.Face

func init() {
	f, err := opentype.Parse(goregular.TTF)
	if err != nil {
		panic("go-ocr/templates: failed to parse embedded font: " + err.Error())
	}
	// render at 48pt so the ink region is large enough for normalize to work well
	face, err = opentype.NewFace(f, &opentype.FaceOptions{
		Size:    48,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		panic("go-ocr/templates: failed to create font face: " + err.Error())
	}
}

// Generate creates a template for every character in Charset.
func Generate() []Template {
	tmpls := make([]Template, 0, len([]rune(Charset)))
	for _, ch := range Charset {
		tmpls = append(tmpls, renderChar(ch))
	}
	return tmpls
}

// renderChar draws a character on a large canvas, then normalizes it to
// Width×Height using the same tight-crop + center + resize pipeline that
// recognize uses on segmented characters.
func renderChar(ch rune) Template {
	const canvasSize = 128
	img := image.NewGray(image.Rect(0, 0, canvasSize, canvasSize))
	draw.Draw(img, img.Bounds(), &image.Uniform{color.White}, image.Point{}, draw.Src)

	d := &font.Drawer{
		Dst:  img,
		Src:  image.Black,
		Face: face,
		Dot:  fixed.P(canvasSize/8, canvasSize*3/4),
	}
	d.DrawString(string(ch))

	// normalize identically to how segmented characters are normalized
	normalized := normalize.ToSize(img, Width, Height)

	pixels := make([]float64, Width*Height)
	for row := 0; row < Height; row++ {
		for col := 0; col < Width; col++ {
			pixels[row*Width+col] = float64(normalized.GrayAt(col, row).Y) / 255.0
		}
	}
	return Template{Char: ch, Pixels: pixels}
}
