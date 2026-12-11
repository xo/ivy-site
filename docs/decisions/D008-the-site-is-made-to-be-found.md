# D8. The site is made to be found

Status: Proposed.

On 2026-12-11 the flagship models of OpenAI and Google were asked what makes
a site of a Go library easy to find, for search engines and for the answer
engines of the models. They agreed on these points, and the site does each
one:

- Pages for the tasks that people search for, with the words that they
  use, such as "Convert DOCX to PDF in Go" and "Render PDF pages to PNG in
  Go". Each one holds a complete program that runs.
- A description of each page in its frontmatter, for the search results and
  the previews of links.
- A sitemap, which Starlight writes, and `robots.txt`, which names it and
  lets every crawler read every page, the crawlers of the models included.
- Structured data of schema.org in JSON-LD: `SoftwareSourceCode` on the home
  page, and `TechArticle` with breadcrumbs on the other pages.
  `src/lib/seo.ts` writes it.
- An image for the previews of links, `public/og.png`, made by
  `cmd/gallery` from pages of the gallery, not a logo.
- The facts that set ivy apart, at the top of the home page: pure Go, with
  no cgo, LibreOffice or Ghostscript.
- No claim that the site does not show, such as "perfect", and no claim of
  "zero dependencies", because ivy has dependencies in Go.

The work after the launch, such as Google Search Console and the posts that
announce the site, is in BACKLOG.md.

## The topics of xo/ivy

On 2026-12-11 the same models chose the topics of `xo/ivy` on GitHub, from
the number of repositories of each topic on that day. They mixed large
topics for browsing, topics of a middle size where ivy can rank, and topics
of the exact task. They left out every topic that claims what ivy does not
do, such as a viewer, an editor or a generator of PDF from scratch. The
repository has these 20 topics: go, golang, golang-library, no-cgo, wasm,
pdf, docx, xlsx, pptx, epub, office, opendocument, rendering,
document-rendering, document-conversion, docx-to-pdf, pdf-to-image,
pdf-renderer, thumbnails and thumbnail-generator. Its description is
"Pure Go rendering of Word, Excel, PowerPoint, PDF, EPUB and more to images
and PDF, for previews and thumbnails. No cgo." Its homepage is the site (D10).
