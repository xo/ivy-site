---
title: Install
description: Add the ivy module, and the modules of the fonts and the art borders, to a Go program.
sidebar:
  order: 1
---

ivy is a Go module. It needs Go 1.27.4 or later, and nothing else: no C
compiler, no shared library and no outside program.

## Go

Get Go from [go.dev/dl](https://go.dev/dl/), then check the version:

```sh
go version
```

## The module

In the folder of your program, add ivy:

```sh
go get github.com/xo/ivy@latest
```

The module holds the root package `ivy` and one package for each format,
such as `github.com/xo/ivy/docx` and `github.com/xo/ivy/pdf`. A program
imports the formats that it opens, and Go builds only the packages that a
program imports.

## The fonts

If a program draws Office documents, ebooks or LaTeX, add the module of the
fonts:

```sh
go get github.com/xo/ivy/fonts@latest
```

`fonts.FS()` holds fonts with the metrics of the fonts of Office, such as
Carlito for Calibri and Liberation Sans for Arial, so the lines and the pages
break as they do in Office. It also holds the Noto fonts of 18 scripts, a
font for Chinese, Japanese and Korean, and Latin Modern for LaTeX. The module
adds about 20 MB to a program. [Fonts](/concepts/fonts/) says more.

A PDF, XPS or PostScript file embeds its fonts, so a program that opens only
those formats does not need the module.

## The art borders

If a program draws Word documents with art borders, such as a row of apples
around a page, add the module of the art borders:

```sh
go get github.com/xo/ivy/artborders@latest
```

It adds about 1.2 MB to a program. Without it, ivy draws an art border as a
line.

## Next

Write [your first program](/start/first-program/).
