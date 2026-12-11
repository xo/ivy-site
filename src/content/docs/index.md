---
title: ivy, documents to images in pure Go
description: Render Word, Excel, PowerPoint, PDF, EPUB, LaTeX, Visio and more formats to images and PDF in pure Go, without cgo, LibreOffice or Ghostscript.
tableOfContents: false
prev: false
next:
  link: /start/install/
  label: Install
hero:
  title: Documents to images, in pure Go
  tagline: ivy opens Word, Excel, PowerPoint, PDF, EPUB, LaTeX, Visio and more formats, and draws their pages as images or writes them as PDF. A program that imports it needs Go and nothing else. No cgo, no LibreOffice, no Ghostscript.
  actions:
    - text: Write your first program
      link: /start/first-program/
      icon: right-arrow
      variant: primary
    - text: See the gallery
      link: /gallery/
      variant: secondary
    - text: ivy on GitHub
      link: https://github.com/xo/ivy
      icon: external
      variant: minimal
---

ivy is a Go module, `github.com/xo/ivy`, under the MIT license. Each format
is a package of its own, so a program links only the formats that it uses. A
server can make the thumbnails and the previews of the files that people
upload, and convert them to PNG or PDF, from one static Go binary, with no
office suite in its container.

Every page below was drawn by ivy. The [gallery](/gallery/) shows each one
beside the page of Microsoft Office, LibreOffice, pdfLaTeX or another program
of reference, with the difference that the review of ivy measured.

::cards

## Draw the pages of a document

This is the heart of [your first program](/start/first-program/): open a
file with the package of its format, then draw each page.

```go
doc, err := docx.Open(ctx, src, docx.WithConfig(ivy.Config{Fonts: fonts.FS()}))
if err != nil {
	return err
}
defer doc.Close()
for page, err := range ivy.Pages(ctx, doc) {
	if err != nil {
		return err
	}
	img, err := ivy.RenderImage(ctx, page, 96, color.White)
	// ...
}
```

## The formats

- Office: Word (.docx, .doc and Word 6), Excel (.xlsx and .xls), PowerPoint
  (.pptx and .ppt), OpenDocument, RTF, CSV, Visio (.vsdx and .vsd) and
  Publisher.
- Pages: PDF, XPS, PostScript, EPS, Adobe Illustrator, EMF and WMF.
- Ebooks and text: EPUB, MOBI, AZW3, FictionBook, CHM, HTML, Markdown, plain
  text, DjVu and comic book archives.
- LaTeX and plain TeX, with a TeX engine in Go.
- Images with layers: Photoshop, OpenRaster and Krita. The previews of
  camera RAW files and of Pages, Keynote and Numbers.

[The formats](/concepts/formats/) lists each package with its extensions.

## What ivy does, and what it does not

ivy draws a page well enough for a person to review the document. It does
not copy the program that made the document pixel for pixel, and it does
not edit documents. A spreadsheet shows the values that its file holds, and
ivy computes no formula. [The FAQ](/project/faq/) answers the other common
questions.

## For coding agents

[/llms.txt](/llms.txt) lists every page as Markdown, and
[/llms-full.txt](/llms-full.txt) holds the whole site in one file. Add `.md`
to the address of a page to get its Markdown, such as
[/start/install.md](/start/install.md). See
[For coding agents](/project/agents/).
