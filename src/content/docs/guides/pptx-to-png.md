---
title: Convert PowerPoint slides to PNG in Go
description: Render each slide of a PowerPoint .pptx file to a PNG image in pure Go, without LibreOffice. A complete program with the slides that it draws.
sidebar:
  order: 3
---

The package `github.com/xo/ivy/pptx` gives one page for each slide that is
not hidden, with its layout, its master, its theme, its pictures, its charts
and its SmartArt. The package `msppt` does the same for the binary `.ppt`
files of PowerPoint 97 to 2003.

This program draws each slide 1280 pixels wide.

::program{name="pptx-to-png"}

## How it works

- `slide.Size` gives the size of the slide in points, 72 to the inch. The
  program computes the resolution that gives 1280 pixels: `1280 * 72 / w`.
- The theme of a slide names its fonts, such as Calibri. The fonts module
  draws them with fonts of the same metrics.
