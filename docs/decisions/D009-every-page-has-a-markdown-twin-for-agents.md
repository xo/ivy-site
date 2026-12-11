# D9. Every page has a Markdown twin for agents

Status: Proposed.

Coding agents read the site as well as people. For each page,
`src/pages/[...slug].md.ts` serves its Markdown at its address with `.md`,
with each directive replaced by Markdown: the files of an example and its
output, and the facts of each page of the gallery with the links to its
images. `/llms.txt` lists the twins, in the form of https://llmstxt.org,
with the facts that an agent needs to write code with ivy, and
`/llms-full.txt` holds every twin in one file. Each page links to its twin in
its head.

The twins come from the same files as the pages, through
`src/lib/directives.mjs`, so the two never differ. This is the design of
`chromedp/chromedp-site`.
