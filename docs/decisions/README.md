# Decisions

Every decision of this project is a file in this folder, one for each
decision, named by its number and its title. This table is the index. Find
the number here, then open the file.

Each file opens with its status. "Decided" means a maintainer chose it.
"Proposed" means an agent suggested it and no maintainer has confirmed it.
"Open" means nobody has chosen yet. A decision that changes an earlier one
says so in its status, as "Amends D1", and the earlier one says it back, as
"Amended by D3". Read the status before the decision.

A new decision gets the next number and a file of its own, named
`D<nnn>-<title>.md` with the number in three digits. Add its row here.
`TestTheDecisionIndexIsComplete` fails when a decision has no row or a row is
wrong.

| #                                                                          | Decision                                                     | Status   |
| -------------------------------------------------------------------------- | ------------------------------------------------------------ | -------- |
| [D1](D001-every-xo-repository-is-set-up-for-coding-agents-the-same-way.md) | Every xo repository is set up for coding agents the same way | Decided  |
| [D2](D002-the-site-is-static-and-its-pages-are-in-this-repository.md)      | The site is static, and its pages are in this repository     | Decided  |
| [D3](D003-astro-and-starlight-build-the-site.md)                           | Astro and Starlight build the site                           | Decided  |
| [D4](D004-a-page-is-markdown-and-anything-more-is-a-directive.md)          | A page is Markdown, and anything more is a directive         | Decided  |
| [D5](D005-the-gallery-comes-from-the-review-of-ivy.md)                     | The gallery comes from the review of ivy                     | Proposed |
| [D6](D006-the-pages-load-nothing-from-another-host.md)                     | The pages load nothing from another host                     | Proposed |
| [D7](D007-the-examples-are-programs-that-a-test-runs.md)                   | The examples are programs that a test runs                   | Proposed |
| [D8](D008-the-site-is-made-to-be-found.md)                                 | The site is made to be found                                 | Proposed |
| [D9](D009-every-page-has-a-markdown-twin-for-agents.md)                    | Every page has a Markdown twin for agents                    | Proposed |
| [D10](D010-the-site-is-at-https-ivy-xoxo-sh-on-github-pages.md)            | The site is at https://ivy.xoxo.sh on GitHub Pages           | Decided  |
| [D11](D011-the-go-code-has-the-colors-of-transit.md)                       | The Go code has the colors of transit                        | Decided  |
| [D12](D012-the-logo-comes-later.md)                                        | The logo comes later                                         | Decided  |
