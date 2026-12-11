# Rules for agents working on ivy-site

This repository is the site of [ivy](https://github.com/xo/ivy), a Go module
that draws the pages of documents as images and writes them as PDF. It is a
static site built with Astro and Starlight, in the shape of
`chromedp/chromedp-site`. Its pages are Markdown files in this repository,
and people edit them on the site with Sveltia CMS. Its examples are Go
programs in `examples/`, and its gallery shows pages that ivy drew beside
the pages of the programs of reference. This file holds the rules that an
agent can break without noticing. The reasons are in the documents listed
below.

## Standing rules

These hold in every `xo` repository, for every coding agent (D1).

1. Stage changes for review. Commit and push only when a maintainer says so.
2. Load the `simple-english` skill before you write any text that a person
   reads: a page of the site, a document, a code comment, an error message or
   a commit message. Follow it for that text.
3. Load the `go-pedantry` skill before you write or review Go code. Follow it
   where it does not conflict with a rule in this file. A rule here wins.

`CLAUDE.md` holds one line that imports this file, so that Claude Code and
every other agent read the same rules. Edit this file, not that one.

## Which document to read

| Task                                                                   | Document                                             |
| ---------------------------------------------------------------------- | ---------------------------------------------------- |
| Writing or changing a page, adding an example, or changing the gallery | [docs/CONTENT.md](docs/CONTENT.md)                   |
| Building and publishing the site                                       | [docs/DEPLOY.md](docs/DEPLOY.md)                     |
| The plan of the pages, and the questions open for the maintainers      | [docs/PLAN.md](docs/PLAN.md)                         |
| Planned work, and how to cite it                                       | [docs/BACKLOG.md](docs/BACKLOG.md)                   |
| Why something is the way it is                                         | [docs/decisions/README.md](docs/decisions/README.md) |
| Setting up, checking a change, and the agent skills                    | [CONTRIBUTING.md](CONTRIBUTING.md)                   |
| What the repository is, for a person                                   | [README.md](README.md)                               |

A document that is not in this table does not exist. If you find one, either
add a row for it or delete it.

## Hard rules

1. Do not edit generated files. `public/admin/` is made by
   `scripts/prepare.mjs` from `cms/`. `src/data/generated/formats.json` is
   made by `cmd/formats` and `src/data/generated/highlight.json` by
   `highlight/`, at each build, and neither is committed.
   `public/gallery/`, `public/og.png` and `src/data/gallery.json` are made by
   `cmd/gallery` from a run of the review of ivy (D5). `public/examples/`
   and each `expected.txt` are made by `go test ./examples -update` (D7).
   Change the source, then make the file again.

2. A page is a `.md` file, never `.mdx`, so that the web editor can open it.
   Anything that is more than Markdown is a directive: `::program`,
   `::compare`, `::cards` or `::formats`. A directive is in
   `src/lib/directives.mjs` and has an editor form in `cms/editor.js`. Add or
   change both in the same change. D4 says why.

3. A page never holds a copy of the code of an example. `::program` reads
   the files of `examples/`, and the Markdown twin of the page shows the same
   files (D9).

4. Every program that the site shows must run with the ivy of `go.mod`. An
   example prints what its `expected.txt` holds, and `go test ./examples`
   checks it. Check a name of the API with `go doc` before you write it in a
   page, and compile a snippet before you show it.

5. An example gives ivy only `fonts.FS()`, never the fonts of the system,
   and prints nothing that changes between computers: no time, no temporary
   path.

6. A claim of a page must be true of the ivy of `go.mod`. Check it in the
   code or the decisions of ivy before you write it. Never write
   "zero dependencies", "perfect" or a claim about another project that the
   page does not show and date (D8).

7. A field of a page is in two places: the schema in `src/content.config.ts`
   and the editor fields in `cms/fields/page.yml` or `cms/collections/`.
   Change both in the same change. A new folder of pages also needs a group
   in the sidebar in `astro.config.mjs`, a file in `cms/collections/`, and a
   group in `src/lib/twins.ts`.

8. The pages load nothing from another host: no font, no script, no style,
   no image and no analytics. `scripts/precommit.sh` checks the built pages.
   The web editor at `/admin/` is the one exception. D6 says why.

9. The repository root holds four documents: `README.md`, `AGENTS.md`,
   `CLAUDE.md` and `CONTRIBUTING.md`. Every other document goes under
   `docs/`. See D1.

10. Backlog identifiers are append only. Never reuse a `W` number and never
    renumber one. See the rules at the top of `docs/BACKLOG.md`.

11. The site uses pnpm only. Never run npm or npx in it, and never commit
    `package-lock.json`. Versions are exact (`saveExact` in
    `pnpm-workspace.yaml`), and `pnpm-lock.yaml` is committed.

12. A sample file of `examples/testdata/` and a page of the gallery come from
    a project under a license that allows it, and `examples/testdata/NOTICE`
    or the page names the source and the license. Never add a file under the
    GPL, the LGPL or the AGPL.

## Writing

The pages and the documents are written in plain English. Short sentences,
active voice, no semicolons, and no em dashes. State the fact rather than its
importance. Use the words of ivy: a "document" is an open file, a "format" is
a package that opens one kind of file, a "page" is what a document draws,
and a "preview" is an image that the file carries.

Do not name a maintainer in a page, a document or a comment. Write "the
maintainers" for a decision that was made, with its date, and "a maintainer"
for a rule or for something still to decide.

## The local check

```bash
bash scripts/precommit.sh
```

It runs gofmt, `go vet`, `go test` with the test of the examples, the same
for the module `highlight/`, the tests of `src/lib/`, prettier,
`astro check`, the build, and a check of the built pages, and prints one
verdict on its last line.

`go.mod` sits next to `node_modules`, which can hold Go files. Name the Go
packages, `./cmd/...`, `./internal/...` and `./examples/...`, and never
`./...`. `highlight/` is a module of its own. Run `go` commands for it with
`go -C highlight`. Run every `go` command with `GOWORK=off`, so that a
`go.work` above the folder does not replace the ivy of `go.mod`.

## Sibling repositories

| Repository   | What it holds                                                           |
| ------------ | ----------------------------------------------------------------------- |
| `xo/ivy`     | the module that the site documents. `go.mod` pins its release           |
| `xo/okage`   | the 2D library that ivy draws with                                      |
| `xo/magic`   | the detection of the type of a file, which the example `thumbnail` uses |
| `xo/transit` | the Go grammar and the style `onedark` that color the Go code (D11)     |

Do not change a sibling repository from here. If ivy must change for a page,
add an item to `docs/BACKLOG.md` here and tell a maintainer.
