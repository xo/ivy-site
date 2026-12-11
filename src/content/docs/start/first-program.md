---
title: Your first program
description: A complete Go program that draws each page of a Word document as a PNG image with ivy.
sidebar:
  order: 2
---

This program opens a Word document and draws each of its pages as a PNG
file, at 96 dots for each inch.

::program{name="render-pages"}

## How it works

1. `os.Open` opens the file, and `io.NewSectionReader` gives the
   `ivy.Source` that a format reads: an `io.ReaderAt` with a size. A
   `*bytes.Reader` is a source too, for a file that is already in memory.
2. `docx.Open` opens the document. `docx.WithConfig` gives it the
   configuration, here the fonts of the fonts module.
3. `ivy.Pages` yields the pages in order. For a flow of text, such as an
   ebook, a document lays out only as far as the page that it gives.
4. `ivy.RenderImage` draws a page at a resolution over a background color,
   and returns an `image.Image`. A page of Letter size at 96 dots for each
   inch is 816 by 1056 pixels.
5. `doc.Close` releases the caches of the document. It does not close the
   file, so the program closes the file with its own `defer`.

Each format has the same shape. To open a PDF file, import
`github.com/xo/ivy/pdf` and call `pdf.Open`. [Documents](/concepts/documents/)
explains the types, and the [guides](/guides/docx-to-pdf/) show other tasks.
