---
title: About ivy
description: Who makes ivy, its license, the libraries that it is built on, and the program that uses it first.
sidebar:
  order: 1
---

ivy is an open source Go module, under the MIT license, at
[github.com/xo/ivy](https://github.com/xo/ivy). The maintainers of the
`xo` projects make it.

ivy is built on two other Go modules of the same projects:

- [okage](https://github.com/xo/okage), a 2D library in Go: paths, text,
  images, fonts, XML, HTML and CSS, and a PDF writer. ivy draws every page
  with it.
- [magic](https://github.com/xo/magic), a port of libmagic to Go, which
  finds the type of a file from its bytes.

[iv](https://github.com/kenshaw/iv), an image viewer for the terminal, is
the first program that uses ivy. It shows the pages of a document in the
terminal.

## The code that ivy ports

ivy ports or copies code from projects under permissive licenses, such as
WeasyPrint for the layout of HTML and CSS, hayro for PDF, and Apache POI for
the binary files of Visio and Publisher. Each port keeps the license of its
source in its folder. ivy holds no code under the GPL, the LGPL or the AGPL.

## This site

The site is at [github.com/xo/ivy-site](https://github.com/xo/ivy-site). Its
example programs are tests: a test runs each one with the ivy of its
`go.mod` and compares the output with the output on the page.

ivy has no logo yet. An artist will make one.
