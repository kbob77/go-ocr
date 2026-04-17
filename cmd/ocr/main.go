// Command ocr extracts text from an image file.
//
// Usage:
//
//	ocr <image-file>
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	ocr "github.com/kbob77/go-ocr"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: ocr <image-file>")
		os.Exit(1)
	}

	f, err := os.Open(os.Args[1])
	if err != nil {
		log.Fatalf("opening file: %v", err)
	}
	defer f.Close()

	result, err := ocr.New().Extract(context.Background(), f)
	if err != nil {
		log.Fatalf("extracting text: %v", err)
	}

	fmt.Println(result.Text)
}
