---
title: Make thumbnails of documents of any format
description: Make a thumbnail of a Word, Excel, PowerPoint, PDF or EPUB file in Go, with the type of the file from its bytes and the first page drawn by ivy.
sidebar:
  order: 4
---

A server that stores the files of its users can show a thumbnail of each
one. This program finds the type of each file from its bytes with
[magic](https://github.com/xo/magic), a port of libmagic to Go, opens it with
the format of that type, and draws its first page, 256 pixels on its longest
side.

::program{name="thumbnail"}

## How it works

- ivy holds no registry of formats. Each package exports a `Format` value
  with its name, its mime types, its extensions and a function that opens
  it. The program lists the formats that it imports, so it links only those.
- `magic.DetectReaderAt` reads the start of the file and gives its mime type.
  The program finds the format of that type, or of the extension of the
  file.
- A document without pages, such as a camera RAW file, gives the previews
  that its file holds. `ivy.BestPreview` picks the one closest to the size
  that the program asks for.

[The formats](/concepts/formats/) lists every package with its extensions.
