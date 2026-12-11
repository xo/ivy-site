---
title: Documents, pages and capabilities
description: The types of ivy. A Document is an open file, and it has the capabilities of its format, Pager, Describer and Previewer.
sidebar:
  order: 1
---

ivy has a small set of types in its root package, `github.com/xo/ivy`. Each
format package returns a document that satisfies them.

## The source

A format reads an `ivy.Source`: an `io.ReaderAt` with a `Size` method.
`*bytes.Reader`, `*strings.Reader` and `*io.SectionReader` satisfy it. For an
`*os.File`, use `io.NewSectionReader(f, 0, size)`. The program owns the
source. A document reads it until `Close`, from more than one goroutine.

## The document

`Open` of a format returns a document. Its type is the type of the format,
such as `*docx.Document`, and it also satisfies the capabilities that the
format has:

| Interface | What it gives |
| --- | --- |
| `ivy.Pager` | `PageCount` and `Page`: the pages |
| `ivy.Describer` | `Describe`: the title, the authors, the dates and the producer |
| `ivy.Previewer` | `Previews`: the images that the file carries, such as a thumbnail |

A program checks a capability with a type assertion:

```go
if p, ok := doc.(ivy.Pager); ok {
	n, err := p.PageCount(ctx)
	// ...
}
```

A document is safe for concurrent use. `Close` releases its caches, and it
does not close the source.

## The page

An `ivy.Page` has a size in points, 72 to the inch, after its rotation, and
a `Render` method that draws it onto an `okage.Pixmap` with any transform.
The functions of the package draw a page for the common cases:

| Function | What it does |
| --- | --- |
| `ivy.RenderImage` | draws one page at a resolution over a background, and returns an `image.Image` |
| `ivy.RenderPages` | draws several pages on all the CPUs, and yields them in order |
| `ivy.Pages` | yields the pages of a document in order |
| `ivy.BestPreview` | decodes the preview of a document closest to a size |

`Render` with a transform draws a part of a page, for a viewer that zooms.
[okage](https://github.com/xo/okage) is the 2D library of ivy, in Go.

## The configuration

`ivy.Config` is the configuration that every format shares. A program gives
it with the option `WithConfig` of the format. The zero `Config` is valid.

| Field | What it sets |
| --- | --- |
| `Fonts` | the fonts after the fonts that the document embeds, such as `fonts.FS()` |
| `SystemFonts` | lets a format use the fonts of the system too |
| `TeX` | the classes and the packages that a LaTeX document reads |
| `ArtBorders` | the pictures of the art borders of Word, such as `artborders.FS()` |
| `Paper` | the page of a document without pages of its own, such as an ebook. The default is US Letter |
| `Password`, `PasswordFunc` | the password of a protected file |
| `Limits` | the bounds of the work on one document |
| `Logger` | the log of the format |

The [API reference](https://pkg.go.dev/github.com/xo/ivy) documents every
type and function.
