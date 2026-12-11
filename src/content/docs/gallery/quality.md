---
title: How the quality is measured
description: How the review of ivy compares each page with Microsoft Office, LibreOffice, pdfLaTeX and other programs, and what its numbers mean.
sidebar:
  order: 2
---

ivy aims for a page that a person can use to review the document. It does
not aim for a copy of the program that made the document, pixel for pixel.
A review checks how close it comes.

## The review

The repository of ivy holds a review that runs before each release. On
2026-12-09 it compared 1,492 documents with ivy v0.6.1. For each document,
it draws the first three pages and the last page with ivy, and the same
pages with a program of reference:

| Documents | Reference |
| --- | --- |
| Word, Excel, PowerPoint, RTF, Visio and Publisher | Microsoft Office, which exports a PDF file that MuPDF draws. LibreOffice when the file has no export of Office |
| OpenDocument and CSV | LibreOffice, which exports a PDF file that MuPDF draws |
| PDF and Illustrator | the PDF file, drawn by MuPDF |
| HTML | WeasyPrint, whose layout ivy ports |
| EPUB, MOBI, the other ebooks, text and Markdown | calibre |
| LaTeX | pdfLaTeX |
| XPS | Windows, when the file has an export |
| PostScript and EPS | Ghostscript |
| EMF and WMF | GDI+ of Windows, when the file has an export, or Inkscape |
| DjVu | DjVuLibre |
| Photoshop and camera RAW | ImageMagick |

## The numbers

The difference is a number from 0 to 255. The review turns the two pages to
grey, blurs each one over a box of 5 by 5 pixels, so that a shift of a pixel
or two counts little, and takes the mean difference of the grey levels. 0 is
the same page, and 255 is a white page against a black one. The report of
the review shows a page under 2 in green and a page under 5 in amber. Every
page of the gallery is under 2.5.

The review also reads the words of each page, and counts the words of the
reference that are at the same place on the page of ivy. A page with all its
words in place and a small difference is a page that a person can read as
the original.

The review also compares the edges and the colors of the two pages, and
gives each page a class:

| Class | What it means |
| --- | --- |
| pass | the page has no fault |
| reflow | the words are on other lines or other pages, and nothing else differs |
| style | the colors of filled areas differ |
| missing | the page lacks content of the reference |
| extra | the page has content that the reference does not have |
| mixed | the page has more than one fault |

A class is a hint for the person who reviews the page, not a verdict. Each
page of the gallery gives its class, and the two pages side by side show
what the class found.

## What the review does not show

- A gallery shows good pages. The review also lists the pages that are far
  from their reference, and the
  [backlog of ivy](https://github.com/xo/ivy/blob/main/docs/BACKLOG.md)
  lists the known faults.
- The review gives ivy the fonts of the system, Office fonts included. A
  program that gives ivy only `fonts.FS()` gets fonts with the same metrics
  and other shapes.
- ivy computes no formula of a spreadsheet, runs no macro and plays no
  media. It shows what the file holds.
