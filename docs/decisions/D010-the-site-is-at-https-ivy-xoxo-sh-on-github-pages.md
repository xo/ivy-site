# D10. The site is at https://ivy.xoxo.sh on GitHub Pages

Status: Decided.

On 2026-12-11 the maintainers decided that the site is at
`https://ivy.xoxo.sh`, from the repository `github.com/xo/ivy-site`, on
GitHub Pages.

- `public/CNAME` holds `ivy.xoxo.sh`, the custom domain of GitHub Pages.
- `.github/workflows/site.yml` builds the site and publishes `dist/` to
  GitHub Pages from `main`, when the variable `PAGES_ENABLED` of the
  repository is `true`.
- A build uses `https://ivy.xoxo.sh` for the sitemap, the canonical links,
  `robots.txt`, the twins, `llms.txt` and the structured data. The variable
  `SITE_URL` changes it, for a build for another host.
- The homepage of `xo/ivy` and of `xo/ivy-site` on GitHub is the address of
  the site.
