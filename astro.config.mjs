// @ts-check
import { defineConfig } from "astro/config";
import { satteri } from "@astrojs/markdown-satteri";
import starlight from "@astrojs/starlight";
import starlightLinksValidator from "starlight-links-validator";
import { directives } from "./src/lib/directives.mjs";

// SITE_URL is the address that the build is published at, https://ivy.xoxo.sh
// by default (D10). A build for another host sets it.
const site = process.env.SITE_URL ?? "https://ivy.xoxo.sh";

export default defineConfig({
  site,
  trailingSlash: "ignore",
  output: "static",
  build: { format: "directory" },
  markdown: { processor: satteri({ mdastPlugins: [directives()] }) },
  integrations: [
    starlight({
      title: "ivy",
      description:
        "Render Word, Excel, PowerPoint, PDF, EPUB, LaTeX and more formats to images and PDF in pure Go, without cgo, LibreOffice or Ghostscript.",
      favicon: "/favicon.svg",
      social: [{ icon: "github", label: "GitHub", href: "https://github.com/xo/ivy" }],
      editLink: { baseUrl: "https://github.com/xo/ivy-site/edit/main/" },
      customCss: ["./src/styles/site.css"],
      // The Go code has the colors of the style onedark of transit (D11).
      // The other code blocks take the same theme of Shiki, so that every
      // code block looks the same.
      expressiveCode: { themes: ["one-dark-pro"] },
      components: { Head: "./src/components/Head.astro" },
      // The image of the links to the site, from the gallery (D8).
      head: [
        { tag: "meta", attrs: { property: "og:image", content: new URL("/og.png", site).href } },
        { tag: "meta", attrs: { property: "og:image:width", content: "1200" } },
        { tag: "meta", attrs: { property: "og:image:height", content: "630" } },
        {
          tag: "meta",
          attrs: {
            property: "og:image:alt",
            content:
              "A Word document, a PowerPoint slide and the cover of an EPUB book, drawn by ivy",
          },
        },
        { tag: "meta", attrs: { name: "twitter:card", content: "summary_large_image" } },
      ],
      // A link to a page that does not exist stops the build. A link to a file
      // of public/ passes. The editor at /admin/ is a directory of public/ that
      // scripts/prepare.mjs makes, and the twins and llms.txt are endpoints of
      // src/pages/, so they are named here.
      plugins: [
        starlightLinksValidator({
          exclude: ({ link }) =>
            link === "/admin" ||
            link === "/admin/" ||
            link === "/llms.txt" ||
            link === "/llms-full.txt" ||
            link.endsWith(".md"),
        }),
      ],
      sidebar: [
        { label: "Get started", items: [{ autogenerate: { directory: "start" } }] },
        { label: "Guides", items: [{ autogenerate: { directory: "guides" } }] },
        { label: "Concepts", items: [{ autogenerate: { directory: "concepts" } }] },
        { label: "Gallery", items: [{ autogenerate: { directory: "gallery" } }] },
        { label: "Project", items: [{ autogenerate: { directory: "project" } }] },
        { label: "API reference", link: "https://pkg.go.dev/github.com/xo/ivy" },
      ],
    }),
  ],
});
