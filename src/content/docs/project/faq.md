---
title: Questions and answers
description: Common questions about ivy, such as whether it needs cgo or LibreOffice, whether it runs in WebAssembly, and whether it edits documents.
sidebar:
  order: 2
---

## Does ivy need cgo, LibreOffice or Ghostscript?

No. ivy is Go only. It does not use cgo, does not link a library of C, C++
or Rust, does not run WebAssembly, and does not run an outside program. A
program that imports it builds with `CGO_ENABLED=0`.

## Which platforms does it run on?

Every platform that Go builds for. The CI of ivy tests it on Linux, macOS
and Windows, and builds it for FreeBSD, for 32-bit targets such as
linux/386 and linux/arm, and for `js/wasm` and `wasip1/wasm`.

## Does it render a document exactly as Word or Acrobat does?

No. ivy aims for a page that a person can use to review the document. The
[gallery](/gallery/) shows how close it comes, and
[how the quality is measured](/gallery/quality/) explains the numbers.

## Does ivy edit or write documents?

ivy reads documents. It writes one format, PDF, with
`github.com/xo/ivy/pdf/pdfenc`, from the pages of a document of any format.

## Does it compute the formulas of a spreadsheet?

No. A spreadsheet shows the values that its file holds, which Excel or
LibreOffice computed when they saved it.

## Is it safe to open a file from a stranger?

ivy reads each file as input from a stranger. Each decoder takes its limits
from the configuration and has a fuzz test. ivy is not a sandbox. Bound the
memory and the time of the program too, as
[open files from strangers](/guides/untrusted-files/) says.

## How large is a program that uses ivy?

A program grows with the formats that it imports. The fonts module adds
about 20 MB, and the art borders module about 1.2 MB.

## How do I report a page that ivy draws badly?

Start a discussion at
[github.com/xo/ivy/discussions](https://github.com/xo/ivy/discussions), with
the file if its license allows it, or with a file that shows the same fault.
