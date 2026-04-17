# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
# Build the CLI tool
go build ./cmd/ocr/

# Run all tests
go test ./...

# Run a single test
go test -run TestExtract_BlankImage .

# Run tests with verbose output
go test -v ./...

# Run tests with race detector
go test -race ./...

# Lint (requires golangci-lint)
golangci-lint run
```

## Architecture

This is a pure-Go OCR library with no external system dependencies (no Tesseract, no CGo). It exposes a single `Client` type with an `Extract` method that accepts any `io.Reader` yielding a JPEG, PNG, or GIF.

The recognition pipeline is a strict linear sequence:

1. **`image.go`** — reads the raw bytes from the reader into memory.
2. **`internal/preprocess`** — converts to grayscale and binarizes using Otsu's method (auto-threshold). Output: `*image.Gray` where ink = 0, background = 255.
3. **`internal/segment`** — finds text lines via horizontal projection profiles, then characters within each line via vertical projection profiles. Returns `[]LineRegion` each containing `[]CharRegion` (tight bounding boxes).
4. **`internal/normalize`** — crops tight ink bounds, centers in a padded square, scales to 32×32 via bilinear interpolation. **Both templates and segmented chars go through this identical path** — this is critical for matching accuracy.
5. **`internal/templates`** — renders each character in `Charset` using the embedded Go Regular font at 48pt, then normalizes them. Called once at `New()`.
6. **`internal/recognize`** — converts a normalized char image to a `[]float64` pixel array and finds the minimum Sum of Squared Differences (SSD) against all templates. Returns the matched rune and a confidence in [0, 1].

Space detection happens in `ocr.go`: a gap wider than one character width between adjacent `CharRegion`s inserts a space.

### Key constraint

The engine only recognizes characters in `templates.Charset` (`a-z`, `A-Z`, `0-9`, and `.,!?;:'"- `). Unknown characters are returned as `'?'`.

### Adding new characters

Add the rune to `templates.Charset` — template generation is automatic. No other changes are needed.
