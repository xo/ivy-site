// Command render-pages draws each page of a Word document as a PNG file, at
// 96 dots for each inch.
//
//	go run . math.docx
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
	"github.com/xo/ivy/docx"
	"github.com/xo/ivy/fonts"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: render-pages <file.docx>")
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
	// The fonts module has fonts with the metrics of the fonts of Office, so
	// that the lines and the pages break as they do in Word.
	cfg := ivy.Config{Fonts: fonts.FS()}
	doc, err := docx.Open(ctx, io.NewSectionReader(f, 0, fi.Size()), docx.WithConfig(cfg))
	if err != nil {
		return err
	}
	defer doc.Close()
	n := 0
	for page, err := range ivy.Pages(ctx, doc) {
		if err != nil {
			return err
		}
		img, err := ivy.RenderImage(ctx, page, 96, color.White)
		if err != nil {
			return err
		}
		n++
		out := fmt.Sprintf("page-%03d.png", n)
		if err := writePNG(out, img); err != nil {
			return err
		}
		b := img.Bounds()
		fmt.Printf("%s: %d x %d pixels\n", out, b.Dx(), b.Dy())
	}
	fmt.Printf("pages: %d\n", n)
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
