---
title: The formats
description: Every format package of ivy, with its extensions, and how a program builds its own registry of formats.
sidebar:
  order: 2
---

Each format of ivy is a package of its own. A program imports the formats
that it opens, and Go builds only those. ivy holds no registry of formats.

## Build a registry

Each package exports a `Format` value with its name, its mime types, its
extensions and a function that opens it. A program builds its registry from
the values of the packages that it imports:

```go
formats := []ivy.Format{docx.Format, xlsx.Format, pptx.Format, pdf.Format, epub.Format}
byExt := make(map[string]ivy.Format)
for _, f := range formats {
	for _, ext := range f.Exts {
		byExt[ext] = f
	}
}
```

To find the type of a file from its bytes, use
[magic](https://github.com/xo/magic) and look up the mime type in `Mimes`.
[Make thumbnails](/guides/thumbnails/) shows a complete program.

## The packages

::formats

Two more packages are not formats. `github.com/xo/ivy/pdf/pdfenc` writes the
pages of a document of any format as a PDF file, and `github.com/xo/ivy/icc`
converts the colors of an image to sRGB with an ICC profile.
