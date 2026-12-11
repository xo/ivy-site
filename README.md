# ivy-site

The site of [ivy](https://github.com/xo/ivy), at
[ivy.xoxo.sh](https://ivy.xoxo.sh). ivy is a Go module that draws the
pages of Word, Excel, PowerPoint, PDF, EPUB, LaTeX and other documents as
images, and writes them as PDF, in pure Go. The site shows how to use the API
with programs that a test runs, and shows the quality of ivy with a gallery
of pages beside the pages of Microsoft Office, LibreOffice and other
programs.

The site is static. Astro and Starlight build it, its pages are Markdown
files in `src/content/docs/`, and Sveltia CMS at `/admin/` edits them. GitHub
Pages serves it.

## Run it

You need Node.js 22.23.4 or later, pnpm 12.23.0, and Go 1.27.4 or later.

```sh
pnpm install
pnpm run dev
```

Run an example in its folder, such as
`cd examples/render-pages && go run . ../testdata/math.docx`.

## For agents

The site gives every page as Markdown for coding agents: `/llms.txt`,
`/llms-full.txt`, and the address of a page with `.md`. An agent that works on
this repository reads [AGENTS.md](AGENTS.md) first.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Report a fault of ivy itself in
[the discussions of ivy](https://github.com/xo/ivy/discussions).

## License

MIT. See [LICENSE](LICENSE). The sample files of `examples/testdata/` and
the pages of the gallery keep the licenses of their sources, which
`examples/testdata/NOTICE` and the gallery name.
