// Command pptx-to-png draws each slide of a PowerPoint file as a PNG image,
// 1280 pixels wide.
//
//	go run . slides.pptx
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
	"github.com/xo/ivy/fonts"
	"github.com/xo/ivy/pptx"
)

// width is the width of each image, in pixels.
const width = 1280

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: pptx-to-png <file.pptx>")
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
	cfg := ivy.Config{Fonts: fonts.FS()}
	doc, err := pptx.Open(ctx, io.NewSectionReader(f, 0, fi.Size()), pptx.WithConfig(cfg))
	if err != nil {
		return err
	}
	defer doc.Close()
	n := 0
	for slide, err := range ivy.Pages(ctx, doc) {
		if err != nil {
			return err
		}
		// Size is in points, 72 to the inch. The dots for each inch that
		// give the width in pixels follow from it.
		w, _ := slide.Size()
		img, err := ivy.RenderImage(ctx, slide, width*72/w, color.White)
		if err != nil {
			return err
		}
		n++
		out := fmt.Sprintf("slide-%02d.png", n)
		if err := writePNG(out, img); err != nil {
			return err
		}
		b := img.Bounds()
		fmt.Printf("%s: %d x %d pixels\n", out, b.Dx(), b.Dy())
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
