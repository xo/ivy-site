# D4. A page is Markdown, and anything more is a directive

Status: Decided.

On 2026-12-11 the maintainers asked for this site in the shape of
`chromedp/chromedp-site`, where a page is a `.md` file. A page imports no
component, because the editor cannot open MDX. Anything that is more than
Markdown is a leaf directive on a line of its own: `::program`,
`::compare`, `::cards` and `::formats`.

`src/lib/directives.mjs` turns each directive into the content of the page,
and into the Markdown of the twin of the page (D9). The editor has a form for
each directive in `cms/editor.js`. A new directive needs both in one change.
`TestEveryPageIsMarkdown` fails on a page that is not `.md`.
