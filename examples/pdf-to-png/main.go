// Command pdf-to-png draws the first pages of a PDF file as PNG images, at
// 150 dots for each inch. It draws several pages at the same time, on all
// the CPUs.
//
//	go run . paper.pdf
package main

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"log"
	"os"

	"github.com/xo/ivy"
	"github.com/xo/ivy/pdf"
)

// maxPages is the number of pages to draw.
const maxPages = 3

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: pdf-to-png <file.pdf>")
	}
	if err := run(context.Background(), os.Args[1]); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, name string) error {
	f, err := os.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return err
	}
	// A PDF file embeds its fonts, so it needs no fonts module.
	doc, err := pdf.Open(ctx, io.NewSectionReader(f, 0, fi.Size()))
	if err != nil {
		return err
	}
	defer doc.Close()
	count, err := doc.PageCount(ctx)
	if err != nil {
		return err
	}
	var pages []int
	for i := range min(count, maxPages) {
		pages = append(pages, i)
	}
	fmt.Printf("%s has %d pages\n", name, count)
	// RenderPages yields the images in the order of pages.
	i := 0
	for img, err := range ivy.RenderPages(ctx, doc, pages, 150, color.White) {
		if err != nil {
			return err
		}
		out := fmt.Sprintf("page-%03d.png", pages[i]+1)
		if err := writePNG(out, img); err != nil {
			return err
		}
		b := img.Bounds()
		fmt.Printf("%s: %d x %d pixels\n", out, b.Dx(), b.Dy())
		i++
	}
	return nil
}

// writePNG writes img to the file name as a PNG image.
func writePNG(name string, img image.Image) error {
	out, err := os.Create(name)
	if err != nil {
		return err
	}
	if err := png.Encode(out, img); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
