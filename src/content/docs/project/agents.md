---
title: For coding agents
description: The Markdown of each page, llms.txt and llms-full.txt, and the facts that an agent needs to write code with ivy.
sidebar:
  order: 3
---

The site gives every page as Markdown, for coding agents and other programs
that read it.

| Address | What it holds |
| --- | --- |
| [/llms.txt](/llms.txt) | a list of every page, with a link to its Markdown |
| [/llms-full.txt](/llms-full.txt) | every page as Markdown, in one file |
| the address of a page with `.md`, such as [/start/install.md](/start/install.md) | the Markdown of that page |

Each page links to its Markdown in its head, with
`<link rel="alternate" type="text/markdown">`.

## The examples are tested programs

The Markdown of a guide holds the complete program and its expected output.
The program is in the
[examples](https://github.com/xo/ivy-site/tree/main/examples) folder of the
repository of the site, and a test runs it and compares its output with the
expected output. So a guide works with the version of ivy in the
[go.mod](https://github.com/xo/ivy-site/blob/main/go.mod) of the site.

## Rules that help

- Import the package of each format that the program opens, such as
  `github.com/xo/ivy/docx`. The root package `ivy` opens no format.
- Give `ivy.Config{Fonts: fonts.FS()}` for Office documents, ebooks and
  LaTeX. Without it, the text falls back to the Go fonts.
- A source is an `io.ReaderAt` with `Size`. Wrap an `*os.File` with
  `io.NewSectionReader(f, 0, size)`.
- `Close` of a document does not close the source. Close both.
- Check a capability with a type assertion, such as `doc.(ivy.Pager)`. Not
  every format has pages.
- Test errors with `errors.Is` against the errors of the package `ivy`, such
  as `ivy.ErrPassword`.
- Page numbers start at 0. Sizes are in points, 72 to the inch.
