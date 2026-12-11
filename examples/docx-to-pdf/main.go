// Command docx-to-pdf writes the pages of a Word document as a PDF file. The
// text stays text, so a reader of the PDF file can search and copy it.
//
//	go run . math.docx math.pdf
package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/xo/ivy"
	"github.com/xo/ivy/docx"
	"github.com/xo/ivy/fonts"
	"github.com/xo/ivy/pdf/pdfenc"
)

func main() {
	if len(os.Args) != 3 {
		log.Fatal("usage: docx-to-pdf <in.docx> <out.pdf>")
	}
	if err := run(context.Background(), os.Args[1], os.Args[2]); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, in, out string) error {
	f, err := os.Open(in)
	if err != nil {
		return err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return err
	}
	cfg := ivy.Config{Fonts: fonts.FS()}
	doc, err := docx.Open(ctx, io.NewSectionReader(f, 0, fi.Size()), docx.WithConfig(cfg))
	if err != nil {
		return err
	}
	defer doc.Close()
	n, err := doc.PageCount(ctx)
	if err != nil {
		return err
	}
	w, err := os.Create(out)
	if err != nil {
		return err
	}
	// Encode draws every page before it writes, so a document that fails
	// leaves an empty file.
	if err := pdfenc.Encode(ctx, w, doc); err != nil {
		w.Close()
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	fmt.Printf("wrote %s, pages: %d\n", out, n)
	return nil
}
