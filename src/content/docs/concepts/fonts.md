---
title: Fonts
description: How ivy finds the fonts of a document, the fonts module with the metrics of the fonts of Office, the fonts of the system and the fonts of TeX.
sidebar:
  order: 3
---

A PDF, XPS or PostScript file embeds its fonts. A Word document, a slide, a
sheet or an ebook usually names its fonts and does not embed them. ivy then
looks for each font in this order:

1. The fonts that the document embeds.
2. The fonts of `Config.Fonts`, such as `fonts.FS()`.
3. The fonts of the system, if `Config.SystemFonts` is true.

Without `SystemFonts`, ivy reads no font of the system, and a page looks the
same on each machine.

## The fonts module

The module `github.com/xo/ivy/fonts` holds these fonts:

| Fonts | What they replace | License |
| --- | --- | --- |
| Liberation Sans, Serif and Mono | Arial, Times New Roman and Courier New, with the same metrics | SIL Open Font License |
| Carlito and Caladea | Calibri and Cambria, with the same metrics | SIL Open Font License |
| Droid Sans Fallback | the characters of Chinese, Japanese and Korean | Apache License 2.0 |
| Noto, in 18 scripts | the characters of scripts such as Arabic, Devanagari and Thai | SIL Open Font License |

Because the metrics are the same, the lines and the pages of an Office
document break as they do in Office. The module adds about 20 MB to a
program.

## LaTeX

`fonts.TeX()` gives Latin Modern, the fonts of TeX, under the GUST Font
License. Give it as `Config.TeX`, with `Config.Fonts`:

```go
cfg := ivy.Config{TeX: fonts.TeX(), Fonts: fonts.FS()}
```

A program that gives the tree of a TeX distribution, such as
`os.DirFS("/usr/share/texmf-dist/tex")`, can set more classes and packages.

## The art borders of Word

The module `github.com/xo/ivy/artborders` holds the pictures of the 165 art
borders of Word, from ECMA-376. Give `artborders.FS()` as
`Config.ArtBorders`.
