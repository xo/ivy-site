# D5. The gallery comes from the review of ivy

Status: Proposed.

The site shows the quality of ivy with a gallery: pages that ivy drew, each
beside the page of a program of reference, with the numbers of the review
of ivy. The models that were asked on 2026-12-11 agreed that side by side
pages with their provenance convince a reader more than a percentage.

## How it works

- `gallery/pages.json` picks the pages: the document of the review, the
  number of the page, a title and a caption. A page with `"og": true` goes in
  the image of the links to the site (D8).
- `cmd/gallery` reads the `report.json` of a run of the review of ivy, in
  the test module of ivy. It copies the page of ivy, the page of reference
  and their difference into `public/gallery/<slug>/`, and writes the facts
  into `src/data/gallery.json`.
- The site commits the images and the facts. The review gives ivy the fonts
  of the system, Office fonts included, and needs Microsoft Office on a
  Windows machine for its references, so CI cannot make them again.
- Each page names its source and its license, and links to the file. The
  test files come from projects such as Apache POI, LibreOffice and pdf.js.

The gallery of v0.6.1 comes from the run r11 of 2026-12-09, at the commit
759786f, the commit of the tag. A new release of ivy needs a new run and
`go run ./cmd/gallery` with the flags of that run.

## Why Proposed

A maintainer has not chosen the pages, and has not said whether the gallery
must show a page with a known fault too. PLAN.md holds the questions.
