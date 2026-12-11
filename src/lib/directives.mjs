// The directives of the pages, and their text for the Markdown twins of the
// pages. A page is Markdown with these leaf directives, each on a line of its
// own (D4):
//
//   ::program{name="render-pages"}
//   ::compare{name="word-office-math"}
//   ::cards
//   ::formats
//
// ::program shows the example examples/<name>/: its main.go, the command that
// runs it, its expected output and the images that it draws. ::compare
// shows a page of the gallery side by side with its reference, and ::cards
// the small images of the pages, from src/data/gallery.json, which
// cmd/gallery writes (D5).
// ::formats shows the formats of ivy, from src/data/generated/formats.json,
// which cmd/formats writes at each build. A wrong directive stops the build.
// The functions of this file give the HTML of the site and the Markdown of
// the twins (src/pages/[...slug].md.ts), so both show the same facts. See
// docs/CONTENT.md.

import { existsSync, readdirSync, readFileSync } from "node:fs";
import { codeHTML } from "./highlight.mjs";
import { pathToFileURL } from "node:url";

// The root of the repository. The build and the tests run there. Vite bundles
// this file for the endpoints of src/pages/, so a path relative to the file
// does not work.
const root = pathToFileURL(process.cwd() + "/");
const nameRE = /^[a-z0-9][a-z0-9-]*$/;

/** The address of the repository on GitHub, for the links to the files. */
export const repoURL = "https://github.com/xo/ivy-site";

/** escape returns s with the characters that HTML reads replaced. */
export function escape(s) {
  return String(s)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

/** checkName throws when name is not the name of an example or of a page of the gallery. */
function checkName(directive, name, where) {
  if (!nameRE.test(name ?? "")) {
    throw new Error(`${where}: ::${directive} needs name="<name>", with a-z, 0-9 and -`);
  }
}

/** read returns the text of a file of the repository. */
function read(path) {
  return readFileSync(new URL(path, root), "utf8");
}

/** fence returns a fenced code block. */
function fence(lang, title, text) {
  const meta = title === "" ? "" : ` title="${title}"`;
  return "````" + lang + meta + "\n" + text.replace(/\n+$/, "") + "\n````";
}

/** exampleImages returns the names of the images of an example in public/examples/<name>/. */
function exampleImages(name) {
  const dir = new URL(`public/examples/${name}/`, root);
  if (!existsSync(dir)) return [];
  return readdirSync(dir)
    .filter((f) => f.endsWith(".png"))
    .sort();
}

/**
 * programMarkdown returns the example examples/<name>/ as Markdown: its
 * main.go, the command that runs it in its folder, its expected output and
 * the links to the images that it draws. The site and the twins use the same
 * text. The code is read from the files, so a page never holds a copy.
 */
export function programMarkdown(name, where = "a page") {
  checkName("program", name, where);
  const dir = `examples/${name}/`;
  for (const f of ["main.go", "args.txt", "expected.txt"]) {
    if (!existsSync(new URL(dir + f, root))) {
      throw new Error(`${where}: ${dir}${f} does not exist`);
    }
  }
  const args = read(dir + "args.txt").trim();
  const out = [
    fence("go", "main.go", read(dir + "main.go")),
    `The program is [examples/${name}](${repoURL}/tree/main/examples/${name}). ` +
      `In its folder, next to the folder of the [sample files](${repoURL}/tree/main/examples/testdata), this command runs it:`,
    fence("sh", "", `go run . ${args}`),
    "It prints:",
    fence("text", "Output", read(dir + "expected.txt")),
  ];
  const imgs = exampleImages(name);
  if (imgs.length > 0) {
    out.push(
      "The images that it draws: " +
        imgs.map((f) => `[${f}](/examples/${name}/${f})`).join(", ") +
        "."
    );
  }
  return out.join("\n\n");
}

/**
 * programSite returns an example for a page of the site: main.go with the
 * colors of transit, the rest as Markdown, and the images that it draws. The
 * twins use programMarkdown, which has the same text.
 */
export function programSite(name, where = "a page") {
  const text = programMarkdown(name, where).replace(
    /^````go title="([^"]+)"\n([\s\S]*?)\n````$/gm,
    (block, title, code) => {
      const html = codeHTML(code, title);
      return html ? `\n${html}\n` : block;
    }
  );
  const imgs = exampleImages(name);
  if (imgs.length === 0) return text;
  const shots = imgs
    .map(
      (f) =>
        `<a href="/examples/${name}/${f}"><img src="/examples/${name}/${f}" alt="${escape(f)}, drawn by the example ${escape(name)}" loading="lazy" /></a>`
    )
    .join("");
  return (
    text.replace(/\n\nThe images that it draws: [^\n]*$/, "") +
    `\n\nThe images that it draws:\n\n<div class="ivy-shots not-content">${shots}</div>`
  );
}

/** gallery reads src/data/gallery.json, which cmd/gallery writes (D5). */
export function gallery(where = "a page") {
  const file = new URL("src/data/gallery.json", root);
  if (!existsSync(file)) {
    throw new Error(`${where}: src/data/gallery.json does not exist. Run go run ./cmd/gallery`);
  }
  return JSON.parse(readFileSync(file, "utf8"));
}

/** galleryPage returns the page of the gallery with the slug name. */
function galleryPage(name, where) {
  checkName("compare", name, where);
  const p = gallery(where).pages.find((p) => p.slug === name);
  if (!p) throw new Error(`${where}: src/data/gallery.json has no page "${name}"`);
  return p;
}

/** referenceText returns the program of the reference of a page, and the program that drew it. */
function referenceText(p) {
  return p.reference === p.renderer ? p.reference : `${p.reference}, drawn by ${p.renderer}`;
}

/** facts returns the facts of a page of the gallery, as sentences. */
function facts(p, g) {
  const out = [
    `Page ${p.page} of ${p.pages} of \`${p.document}\` (${p.license}, [source](${p.url})).`,
    `Reference: ${referenceText(p)}.`,
    `Difference: ${p.difference.toFixed(2)} out of 255, lower is closer. ` +
      `Class: ${p.class}, with a ${p.confidence} confidence.`,
  ];
  if (p.reference_words > 0) {
    out.push(
      `Words: ${p.matched_words} of the ${p.reference_words} words of the reference are at the same place on the page of ivy.`
    );
  }
  out.push(`Drawn by ivy ${g.ivy} at ${g.dpi} dots per inch.`);
  return out;
}

/** compareMarkdown returns a page of the gallery as Markdown, for the twins. */
export function compareMarkdown(name, where) {
  const g = gallery(where);
  const p = galleryPage(name, where);
  const base = `/gallery/${p.slug}/`;
  return [
    p.caption,
    "",
    `![The page that ivy draws](${base}ivy.png) ![The page of reference](${base}reference.png)`,
    "",
    ...facts(p, g).map((f) => `- ${f}`),
    `- The difference of the two pages: ${base}difference.png`,
  ].join("\n");
}

/** compareHTML returns a page of the gallery side by side with its reference. */
export function compareHTML(name, where) {
  const g = gallery(where);
  const p = galleryPage(name, where);
  const base = `/gallery/${p.slug}/`;
  const img = (file, alt) =>
    `<a href="${base}${file}.png"><img src="${base}${file}.png" width="${p.width}" height="${p.height}" alt="${escape(alt)}" loading="lazy" /></a>`;
  const li = facts(p, g)
    .map((f) => `<li>${inline(f)}</li>`)
    .join("");
  return (
    `<figure class="ivy-compare not-content" id="${p.slug}">` +
    `<div class="ivy-compare__pair">` +
    `<div><span class="ivy-compare__label">ivy ${escape(g.ivy)}</span>${img("ivy", `${p.title}, drawn by ivy`)}</div>` +
    `<div><span class="ivy-compare__label">${escape(p.reference)}</span>${img("reference", `${p.title}, drawn by ${referenceText(p)}`)}</div>` +
    `</div>` +
    `<figcaption>${escape(p.caption)}` +
    `<ul>${li}<li><a href="${base}difference.png">The difference of the two pages</a></li></ul>` +
    `</figcaption></figure>`
  );
}

/** inline turns the code and the links of a sentence of facts into HTML. */
function inline(s) {
  return escape(s)
    .replace(/`([^`]+)`/g, "<code>$1</code>")
    .replace(/\[([^\]]+)\]\(([^)]+)\)/g, '<a href="$2">$1</a>');
}

/** cardsHTML returns the grid of the small images of the pages of the gallery. */
export function cardsHTML(where) {
  const g = gallery(where);
  const cards = g.pages
    .map(
      (p) =>
        `<a class="ivy-card" href="/gallery/#${p.slug}">` +
        `<img src="/gallery/${p.slug}/ivy.jpg" alt="${escape(p.title)}, drawn by ivy" loading="lazy" />` +
        `<span>${escape(p.title)}</span></a>`
    )
    .join("");
  return `<div class="ivy-cards not-content">${cards}</div>`;
}

/** cardsMarkdown returns the list of the pages of the gallery, for the twins. */
export function cardsMarkdown(where) {
  const g = gallery(where);
  return g.pages.map((p) => `- [${p.title}](/gallery/${p.slug}/ivy.png): ${p.caption}`).join("\n");
}

/** formats reads src/data/generated/formats.json, which cmd/formats writes. */
export function formats(where = "a page") {
  const file = new URL("src/data/generated/formats.json", root);
  if (!existsSync(file)) {
    throw new Error(
      `${where}: src/data/generated/formats.json does not exist. Run go run ./cmd/formats`
    );
  }
  return JSON.parse(readFileSync(file, "utf8"));
}

/** formatsMarkdown returns the table of the formats of ivy. */
export function formatsMarkdown(where) {
  const f = formats(where);
  const rows = f.formats.map(
    (x) =>
      `| [\`${x.package}\`](https://pkg.go.dev/${x.package}) | ${x.summary} | ${x.exts.map((e) => "." + e).join(" ")} |`
  );
  return [
    `The ${f.formats.length} format packages of ivy ${f.version}. Each one exports a \`Format\` value with these extensions and its mime types.`,
    "",
    "| Package | What it opens | Extensions |",
    "| --- | --- | --- |",
    ...rows,
  ].join("\n");
}

// The pattern of a directive on a line of its own.
const directiveRE = /^::(program|compare|cards|formats)(?:\[([^\]]*)\])?(?:\{([^}]*)\})?[ \t]*$/gm;

/**
 * expand returns the Markdown of a page with each directive replaced by its
 * Markdown, for the twins of the pages and for llms-full.txt.
 */
export function expand(markdown, where) {
  return markdown.replace(directiveRE, (_, directive, _caption = "", attrs = "") => {
    const name = /name="([^"]*)"/.exec(attrs)?.[1] ?? "";
    switch (directive) {
      case "program":
        return programMarkdown(name, where);
      case "compare":
        return compareMarkdown(name, where);
      case "cards":
        return cardsMarkdown(where);
      default:
        return formatsMarkdown(where);
    }
  });
}

/**
 * The Satteri plugin of the directives.
 *
 * @returns {NonNullable<import("@astrojs/markdown-satteri").SatteriProcessorOptions["mdastPlugins"]>[number]}
 */
export function directives() {
  return {
    name: "ivy-directives",
    leafDirective(node, ctx) {
      const where = ctx.fileURL ? decodeURIComponent(new URL(ctx.fileURL).pathname) : "a page";
      const name = node.attributes?.name ?? "";
      switch (node.name) {
        case "program":
          return { raw: programSite(name, where), mdxExpressions: false };
        case "compare":
          return { raw: compareHTML(name, where), mdxExpressions: false };
        case "cards":
          return { raw: cardsHTML(where), mdxExpressions: false };
        case "formats":
          return { raw: formatsMarkdown(where), mdxExpressions: false };
      }
    },
    // A code block of Go gets the colors of transit (D11). The other code
    // blocks, and a Go text that highlight.json does not hold, stay with
    // Expressive Code.
    code(node) {
      if (node.lang !== "go") return;
      const title = /title="([^"]*)"/.exec(node.meta ?? "")?.[1] ?? "";
      const html = codeHTML(node.value, title);
      if (html) return { raw: html, mdxExpressions: false };
    },
  };
}
