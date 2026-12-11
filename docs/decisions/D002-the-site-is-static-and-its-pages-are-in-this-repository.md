# D2. The site is static, and its pages are in this repository

Status: Decided.

On 2026-12-11 the maintainers asked for this site in the shape of
`chromedp/chromedp-site`. So the site is static files, built from this
repository, and people edit its pages with Sveltia CMS, which commits to
GitHub.

## What this means

- Every page is a file in `src/content/docs/`. A change to a page is a commit.
- The editor runs in the browser at `/admin/`. It reads and writes this
  repository through the API of GitHub, and a save is a commit to `main`.
  It needs no server of its own. `scripts/prepare.mjs` makes it from `cms/`.
- The build makes plain files. Any static host serves them. D10 is about the
  address.

## Why

A static site has nothing to run or patch, and it costs nothing to host. A
page in the repository is reviewed like code, and an agent can change it like
code.
