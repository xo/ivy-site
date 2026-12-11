---
title: Render PDF pages to PNG in Go
description: Render the pages of a PDF file to PNG images in pure Go, without cgo, MuPDF or Poppler, on all the CPUs at once.
sidebar:
  order: 2
---

The package `github.com/xo/ivy/pdf` opens PDF files, and Adobe Illustrator
files that are compatible with PDF. It draws their pages with their fonts,
images, shadings and transparency, in Go.

This program draws the first three pages of a paper at 150 dots for each
inch. `ivy.RenderPages` draws several pages at the same time, one on each
CPU, and gives them back in order.

::program{name="pdf-to-png"}

## How it works

- A PDF file embeds its fonts, so the program needs no fonts module.
- `ivy.RenderPages` takes the numbers of the pages, from 0, and yields an
  image or an error for each one, in the order of the numbers. When the
  loop stops early, it stops its goroutines.
- A page of a PDF file has its size in points, 72 to the inch. A Letter page
  at 150 dots for each inch is 1275 by 1650 pixels.

## A file with a password

If a password protects the file, give it in the configuration:

```go
doc, err := pdf.Open(ctx, src, pdf.WithConfig(ivy.Config{Password: "secret"}))
if errors.Is(err, ivy.ErrPassword) {
	// the password is missing or wrong
}
```
