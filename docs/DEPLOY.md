# Deploy

The site is the folder `dist/` that `pnpm run build` makes. It is plain files,
and any static host serves it.

## The build

```bash
pnpm install --frozen-lockfile
pnpm run build
```

`pnpm run build` runs `scripts/prepare.mjs`, which makes `public/admin/`,
the table of the formats (`cmd/formats`) and the colors of the Go code
(D11), then `astro build`. So the build needs Go 1.27.4 or later, and the
modules of `go.mod`. These variables change it:

| Variable       | What it sets                                                                                                               | Default                                  |
| -------------- | -------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------- |
| `SITE_URL`     | the address of the site, for the sitemap, the canonical links, `robots.txt`, the twins, `llms.txt` and the structured data | `https://ivy.xoxo.sh`                    |
| `CMS_AUTH_URL` | the service that signs an editor in to GitHub (W2)                                                                         | none, so an editor signs in with a token |

## GitHub Pages

`.github/workflows/site.yml` runs `scripts/precommit.sh`, with the test of
the examples, for every push and pull request. On `main`, it then publishes
`dist/` to GitHub Pages, when the variable `PAGES_ENABLED` of the repository
is `true`.

The site is at `https://ivy.xoxo.sh` only (D10):

- `public/CNAME` holds `ivy.xoxo.sh`, the custom domain of GitHub Pages.
- The source of Pages in the settings of the repository is "GitHub
  Actions".
- The DNS record of `ivy.xoxo.sh` is a CNAME to `xo.github.io`.
- "Enforce HTTPS" in the settings of Pages sends `http` to `https`. A
  maintainer turns it on when the certificate of the domain is ready.

## The editor

The editor is at `/admin/`. A save is a commit to `main`, which starts the
workflow, so the site shows the change a few minutes later.

An editor signs in with a GitHub token that can write to `xo/ivy-site`: a
fine-grained token with "Contents: read and write" for that repository.
"Sign In with GitHub" needs the service of W2.
