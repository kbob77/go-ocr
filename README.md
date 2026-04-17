# go-ocr

A pure-Go OCR library with no external dependencies. No Tesseract, no CGo — just Go.

## Installation

```bash
go get github.com/kbob77/go-ocr
```

## Library Usage

```go
import ocr "github.com/kbob77/go-ocr"

client := ocr.New()
result, err := client.Extract(ctx, imageFile)
if err != nil {
    log.Fatal(err)
}
fmt.Println(result.Text)
```

`Extract` accepts any `io.Reader` yielding a JPEG, PNG, or GIF image.

### Result

```go
type OCRResult struct {
    Text   string  // full extracted text, lines joined with \n
    Blocks []Block // one Block per recognized character
}

type Block struct {
    Text        string
    BoundingBox BoundingBox // X, Y, Width, Height in pixels
    Confidence  float64     // 0.0–1.0, where 1.0 is a perfect match
}
```

### Options

```go
// Ignore detected regions smaller than the given pixel dimensions (noise filter).
// Defaults: width=3, height=5.
client := ocr.New(ocr.WithMinCharSize(4, 6))
```

## CLI Usage

```bash
go install github.com/kbob77/go-ocr/cmd/ocr@latest
ocr image.png
```

## How It Works

The recognition pipeline:

1. **Preprocess** — convert to grayscale, binarize with Otsu's method
2. **Segment** — detect text lines and character bounding boxes via projection profiles
3. **Normalize** — crop ink bounds, center in a padded square, scale to 32×32
4. **Match** — compare against pre-rendered character templates using Sum of Squared Differences (SSD)

Characters are rendered from the embedded Go Regular font, so the engine works best on clean, printed text rendered in a similar style.

## Supported Characters

```
a-z  A-Z  0-9  . , ! ? ; : ' " -
```

## Limitations

- Template matching against a fixed font — handwriting and non-standard fonts will produce poor results
- No support for rotated or skewed text
- Single-column layout assumed; complex layouts may segment incorrectly
