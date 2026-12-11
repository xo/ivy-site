# Content

Every page of the site is a Markdown file in `src/content/docs/`. The folder
of a page is its group in the sidebar, and its file name is its address:
`src/content/docs/guides/docx-to-pdf.md` is `/guides/docx-to-pdf/`.

## The groups

| Folder                      | Group of the sidebar | Editor collection                 |
| --------------------------- | -------------------- | --------------------------------- |
| `src/content/docs/index.md` | the home page        | `cms/collections/00-home.yml`     |
| `start/`                    | Get started          | `cms/collections/10-start.yml`    |
| `guides/`                   | Guides               | `cms/collections/20-guides.yml`   |
| `concepts/`                 | Concepts             | `cms/collections/30-concepts.yml` |
| `gallery/`                  | Gallery              | `cms/collections/40-gallery.yml`  |
| `project/`                  | Project              | `cms/collections/90-project.yml`  |

To add a group, add four things in one change: the folder, a group in the
`sidebar` of `astro.config.mjs`, a file in `cms/collections/`, and the group
in `groups` of `src/lib/twins.ts`, which orders `llms.txt`.

## The frontmatter

```md
---
title: Convert DOCX to PDF in Go
description: Convert a Word document to a PDF file in pure Go with ivy and pdfenc, without LibreOffice.
sidebar:
  order: 1
---
```

`title` is required. `description` is the text that search engines, link
previews and `llms.txt` show, so it names the task in the words that people
search for (D8). `sidebar.order` sets the place of the page in its group,
from 1. Starlight's schema in `src/content.config.ts` checks the
frontmatter. A new field goes in `src/content.config.ts` and in
`cms/fields/page.yml` in the same change.

## Write a page

- Follow the `simple-english` skill. One task or one topic for each page.
- Start with what the reader gets, then the steps.
- A guide has the program, then a section "How it works". The program comes
  from `examples/`, never from a copy in the page.
- Show a command in a code block with its language, such as `sh` or `go`.
  Leave out the `$` prompt, so that the copy button copies a command that
  runs.
- Name only functions that the version of ivy in `go.mod` has. Check a name
  with `GOWORK=off go doc github.com/xo/ivy <Name>` before you write it. A
  short snippet of Go in a page is not compiled, so compile it in a scratch
  file first.
- Check every claim about ivy in its code or its decisions. A number, such
  as the size of the fonts module, needs a source.
- Link to another page by its address, such as `/concepts/fonts/`. The build
  stops on a link to a page or a heading that does not exist. A link to a
  file of `public/`, to a twin or to `/llms.txt` passes.

## Go code

A code block of Go, and the files that `::program` shows, have the colors of
the style `onedark` of transit (D11). The build colors them, so write the
block as usual, with the language `go`. An optional title names the file:

````md
```go title="main.go"
package main
```
````

The other code blocks keep the colors of Expressive Code.

## Directives

A page holds Markdown, Starlight's asides, and these directives, each on a
line of its own (D4):

| Directive                                      | What it shows                                                                                           |
| ---------------------------------------------- | ------------------------------------------------------------------------------------------------------- |
| `::program{name="render-pages"}`               | `main.go` of `examples/render-pages/`, the command that runs it, its `expected.txt` and its images (D7) |
| `::compare{name="word-office-math"}`           | a page of the gallery beside its reference, with its facts, by its slug in `gallery/pages.json` (D5)    |
| `::cards`                                      | the small images of the pages of the gallery, which link to the gallery                                 |
| `::formats`                                    | the table of the format packages of the ivy of `go.mod`                                                 |
| `:::note`, `:::tip`, `:::caution`, `:::danger` | Starlight's asides, ended by `:::`                                                                      |

The build stops on a directive that is wrong, such as an example that does
not exist. The editor has a form for each directive, under its Insert menu.

## The twins

Each page has a Markdown twin at its address with `.md`, and `/llms.txt`
lists them (D9). The twin replaces each directive with Markdown, so write the
text around a directive so that it reads well as plain Markdown.

## Add an example

1. Make `examples/<name>/` with `main.go` and `args.txt`, the arguments of
   `go run .` in that folder. Read the sample files of `../testdata/`, and
   write the output files in the folder of the example.
2. Run it with `go run .` in its folder.
3. Run `GOWORK=off go test -count=1 ./examples -update` in the root. It
   writes `expected.txt`, and copies up to four of the PNG images that the
   program wrote into `public/examples/<name>/`.
4. Write the page with `::program{name="<name>"}`.

A new sample file goes in `examples/testdata/`, with its source and its
license in `examples/testdata/NOTICE`.

## Change the gallery

The gallery comes from a run of the review of ivy, in the test module of
the ivy repository (D5).

1. Edit `gallery/pages.json`: the document of the corpus of the review, the
   number of the page from 1, a title and a caption. The review keeps only
   the first three pages and the last page of a document.
2. Run `go run ./cmd/gallery -list -review <run>` to list the documents of
   a run with their differences.
3. Run `go run ./cmd/gallery -review <run> -ivy <version> -commit <commit>`
   with the folder of the run, the version of ivy and its commit. It writes
   `public/gallery/`, `src/data/gallery.json` and `public/og.png`.
4. Look at each pair of pages, and make sure that the caption says what the
   pages show.
