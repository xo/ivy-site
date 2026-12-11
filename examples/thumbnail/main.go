// Command thumbnail makes a thumbnail of a file of any format that it
// imports. It finds the type of each file from its bytes with magic, opens it
// with the format of that type, and draws its first page, 256 pixels on its
// longest side. A file without pages, such as a camera RAW file, gives the
// preview that it holds.
//
//	go run . math.docx sales.xlsx slides.pptx paper.pdf alice.epub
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
	"path/filepath"
	"strings"

	"github.com/xo/ivy"
	"github.com/xo/ivy/camera"
	"github.com/xo/ivy/docx"
	"github.com/xo/ivy/epub"
	"github.com/xo/ivy/fonts"
	"github.com/xo/ivy/mobi"
	"github.com/xo/ivy/msdoc"
	"github.com/xo/ivy/msppt"
	"github.com/xo/ivy/msxls"
	"github.com/xo/ivy/odf"
	"github.com/xo/ivy/pdf"
	"github.com/xo/ivy/pptx"
	"github.com/xo/ivy/psd"
	"github.com/xo/ivy/rtf"
	"github.com/xo/ivy/xlsx"
	"github.com/xo/magic"
)

// size is the longest side of a thumbnail, in pixels.
const size = 256

// formats are the formats of the program. ivy holds no registry, so a program
// links only the formats that it lists.
var formats = []ivy.Format{
	camera.Format, docx.Format, epub.Format, mobi.Format, msdoc.Format,
	msppt.Format, msxls.Format, odf.Format, pdf.Format, pptx.Format,
	psd.Format, rtf.Format, xlsx.Format,
}

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: thumbnail <file>...")
	}
	ctx := context.Background()
	cfg := ivy.Config{Fonts: fonts.FS()}
	for _, name := range os.Args[1:] {
		if err := thumbnail(ctx, cfg, name); err != nil {
			log.Fatalf("%s: %v", name, err)
		}
	}
}

func thumbnail(ctx context.Context, cfg ivy.Config, name string) error {
	f, err := os.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return err
	}
	src := io.NewSectionReader(f, 0, fi.Size())
	res, err := magic.DetectReaderAt(ctx, src, fi.Size())
	if err != nil {
		return err
	}
	format, ok := lookup(res.MIME, filepath.Ext(name))
	if !ok {
		return fmt.Errorf("no format for %s", res.MIME)
	}
	doc, err := format.Open(ctx, src, cfg)
	if err != nil {
		return err
	}
	defer doc.Close()
	img, err := draw(ctx, doc)
	if err != nil {
		return err
	}
	out := strings.TrimSuffix(filepath.Base(name), filepath.Ext(name)) + ".png"
	if err := writePNG(out, img); err != nil {
		return err
	}
	b := img.Bounds()
	fmt.Printf("%s (%s, %s): %s, %d x %d pixels\n", filepath.Base(name), format.Name, res.MIME, out, b.Dx(), b.Dy())
	return nil
}

// lookup returns the format of the mime type mime, or of the extension ext
// when no format has the mime type. magic names some types of Office by the
// zip archive or the compound file that holds them.
func lookup(mime, ext string) (ivy.Format, bool) {
	for _, f := range formats {
		for _, m := range f.Mimes {
			if m == mime {
				return f, true
			}
		}
	}
	ext = strings.ToLower(strings.TrimPrefix(ext, "."))
	for _, f := range formats {
		for _, e := range f.Exts {
			if e == ext {
				return f, true
			}
		}
	}
	return ivy.Format{}, false
}

// draw draws the first page of doc, size pixels on its longest side, or
// returns its preview when it has no pages.
func draw(ctx context.Context, doc ivy.Document) (image.Image, error) {
	pager, ok := doc.(ivy.Pager)
	if !ok {
		return ivy.BestPreview(ctx, doc, image.Pt(size, size))
	}
	page, err := pager.Page(ctx, 0)
	if err != nil {
		return nil, err
	}
	w, h := page.Size()
	return ivy.RenderImage(ctx, page, size*72/max(w, h), color.White)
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
