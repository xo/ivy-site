# ivy-site backlog

This file records the planned work for the site. Each item names the files
it touches, so that the work can start without finding the context again.

## How to refer to an item

Every item has an identifier of the form `W` followed by a number. Three
rules govern it:

1. Identifiers are append only. A new item takes the next unused number.
2. An identifier is never reused.
3. An identifier is never renumbered.

An item that is finished or abandoned keeps its heading and gains a status
in that heading, as in `## W1. The logo: Done`, with a line that says when
and how.

## W1. The logo

An artist will make the logo of ivy (D12). When it exists, replace
`public/favicon.svg`, add the logo to the title of the site with `logo` in
`astro.config.mjs`, add it to the hero of `src/content/docs/index.md`, look
again at the accent color in `src/styles/site.css`, and add it to the
`README.md` of `xo/ivy`.

## W2. A service to sign editors in with GitHub

Sveltia CMS signs an editor in with a token. "Sign In with GitHub" needs an
OAuth service, such as Sveltia CMS Authenticator on Cloudflare Workers. Its
address goes in `CMS_AUTH_URL` of the workflow. Files:
`.github/workflows/site.yml`, `docs/DEPLOY.md`.

## W3. The launch

The work that the models named on 2026-12-11 for after the site is live
(D8):

1. Verify the site in Google Search Console and Bing Webmaster Tools, and
   send them the sitemap.
2. Link the site from the `README.md` of ivy.
3. Make the package comments of ivy on pkg.go.dev link to the site, and add
   runnable examples (`Example` functions) to the packages of ivy.
4. Propose ivy to awesome-go, in the group of document processing.
5. Announce the site: a post about how ivy draws documents in pure Go, then
   r/golang, the Gophers Slack, Go Weekly and Show HN.

A maintainer does each post. An agent posts nothing outside `xo`.

## W4. A page that compares ivy with other libraries

The models asked for a page that compares ivy with the other ways to draw
documents from Go, such as a call to LibreOffice, Ghostscript or MuPDF, or a
library that uses cgo. Each claim about another project needs a source and a
date. Files: `src/content/docs/project/`.

## W5. The version of Office in the gallery

The report of the review of ivy names the version of each program of
reference, except Microsoft Office. When the review records it, show it in
the facts of each page of the gallery. Files: `cmd/gallery/main.go`,
`src/lib/directives.mjs`.

## W6. More guides

Guides for other common tasks: an Excel sheet to PDF, an EPUB book to images, the previews of camera RAW files, and ivy in a web
server that makes thumbnails. Each one needs an example in `examples/`.

## W7. A browser test of the built site

A test that builds the site, serves `dist/`, and opens each page in a
browser. It checks that each image of the gallery loads, that the page
loads nothing from another host, and that it logs no error. Files: `test/`,
a module of its own, and `.github/workflows/site.yml`.
