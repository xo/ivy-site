---
title: Read the title and the authors of a document
description: Read the title, the authors, the producer and the number of pages of an EPUB, PDF or Office file in Go with ivy.
sidebar:
  order: 5
---

A document that says what it is is an `ivy.Describer`. Its `Describe`
method gives an `ivy.Info`: the title, the authors, the subject, the
language, the dates, the producer, the publisher and an identifier such as
an ISBN. A field is empty when the file does not say it.

::program{name="metadata"}

## How it works

- Each format gives the capabilities that it has. The program checks each
  one with a type assertion, such as `doc.(ivy.Describer)`.
- `PageCount` of an ebook lays out the whole book, so it takes longer than
  the count of a PDF file, which the file holds.
