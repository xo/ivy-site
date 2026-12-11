---
title: Convert DOCX to PDF in Go
description: Convert a Word document to a PDF file in pure Go with ivy and pdfenc, without LibreOffice. A complete program with its output.
sidebar:
  order: 1
---

The package `github.com/xo/ivy/pdf/pdfenc` writes the pages of a document
of any format as one PDF file. The text stays text, so a reader of the PDF
file can search it and copy it. The links and the outline of the document
stay, and its title and authors become the information of the PDF file.

This program converts a Word document. The same code converts an Excel
sheet, a slide deck or an ebook: open it with the package of its format,
then call `pdfenc.Encode`.

::program{name="docx-to-pdf"}

## How it works

- `pdfenc.Encode` takes any document that has pages, an `ivy.Pager`.
- It draws every page before it writes a byte. If a page fails, the writer
  gets nothing, and the program removes or keeps the empty file.
- If a page draws only in part, `Encode` still writes the file, and returns
  an `*ivy.PartialError` that names each such page.

## The fonts

A Word document names its fonts and seldom embeds them. With
`ivy.Config{Fonts: fonts.FS()}`, ivy draws Calibri, Cambria, Arial, Times New
Roman and Courier New with fonts that have the same metrics, so the lines
and the pages break as they do in Word. [Fonts](/concepts/fonts/) says
more.
