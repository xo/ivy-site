// Command metadata prints what a document says about itself: its title, its
// authors, the program that made it, and its number of pages.
//
//	go run . alice.epub paper.pdf
package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/xo/ivy"
	"github.com/xo/ivy/epub"
	"github.com/xo/ivy/fonts"
	"github.com/xo/ivy/pdf"
)

// formats are the formats of the program, by extension.
var formats = map[string]ivy.Format{}

func init() {
	for _, f := range []ivy.Format{epub.Format, pdf.Format} {
		for _, ext := range f.Exts {
			formats[ext] = f
		}
	}
}

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: metadata <file>...")
	}
	ctx := context.Background()
	cfg := ivy.Config{Fonts: fonts.FS()}
	for _, name := range os.Args[1:] {
		if err := describe(ctx, cfg, name); err != nil {
			log.Fatalf("%s: %v", name, err)
		}
	}
}

func describe(ctx context.Context, cfg ivy.Config, name string) error {
	format, ok := formats[strings.TrimPrefix(filepath.Ext(name), ".")]
	if !ok {
		return fmt.Errorf("no format for %s", filepath.Ext(name))
	}
	f, err := os.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return err
	}
	doc, err := format.Open(ctx, io.NewSectionReader(f, 0, fi.Size()), cfg)
	if err != nil {
		return err
	}
	defer doc.Close()
	fmt.Println(filepath.Base(name))
	// A format gives the capabilities that it has. Check each one.
	if d, ok := doc.(ivy.Describer); ok {
		info, err := d.Describe(ctx)
		if err != nil {
			return err
		}
		fmt.Printf("  title:    %s\n", info.Title)
		fmt.Printf("  authors:  %s\n", strings.Join(info.Authors, ", "))
		fmt.Printf("  producer: %s\n", info.Producer)
	}
	if p, ok := doc.(ivy.Pager); ok {
		n, err := p.PageCount(ctx)
		if err != nil {
			return err
		}
		fmt.Printf("  pages:    %d\n", n)
	}
	return nil
}
