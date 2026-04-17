package ocr_test

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"strings"
	"testing"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	ocr "github.com/kbob77/go-ocr"
)

var testFace font.Face

func init() {
	f, err := opentype.Parse(goregular.TTF)
	if err != nil {
		panic(err)
	}
	testFace, err = opentype.NewFace(f, &opentype.FaceOptions{
		Size:    20,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		panic(err)
	}
}

// renderText draws text using the same font as the template engine.
func renderText(text string) []byte {
	img := image.NewGray(image.Rect(0, 0, 300, 50))
	draw.Draw(img, img.Bounds(), &image.Uniform{color.White}, image.Point{}, draw.Src)

	d := &font.Drawer{
		Dst:  img,
		Src:  image.Black,
		Face: testFace,
		Dot:  fixed.P(10, 35),
	}
	d.DrawString(text)

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

func TestExtract_BlankImage(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 100, 50))
	draw.Draw(img, img.Bounds(), &image.Uniform{color.White}, image.Point{}, draw.Src)

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}

	result, err := ocr.New().Extract(context.Background(), &buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Text != "" {
		t.Fatalf("expected empty text from blank image, got %q", result.Text)
	}
}

func TestExtract_RenderedText(t *testing.T) {
	tests := []string{"Hello", "OCR", "abc"}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			imgBytes := renderText(input)
			result, err := ocr.New().Extract(context.Background(), bytes.NewReader(imgBytes))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			t.Logf("input:      %q", input)
			t.Logf("output:     %q", result.Text)
			t.Logf("blocks:     %d", len(result.Blocks))

			if len(result.Blocks) != len([]rune(input)) {
				t.Errorf("expected %d blocks, got %d", len([]rune(input)), len(result.Blocks))
			}

			// count correct characters
			correct := 0
			out := []rune(result.Text)
			for i, ch := range []rune(input) {
				if i < len(out) && out[i] == ch {
					correct++
				}
			}
			pct := float64(correct) / float64(len([]rune(input))) * 100
			t.Logf("accuracy:   %.0f%% (%d/%d correct)", pct, correct, len([]rune(input)))

			if strings.EqualFold(result.Text, input) {
				t.Logf("case-insensitive match: PASS")
			}
		})
	}
}
