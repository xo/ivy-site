// The structured data of the pages, as JSON-LD of schema.org (D8). The home
// page describes ivy as a SoftwareSourceCode. The other pages are a TechArticle
// with the breadcrumbs from the home page. The facts come from the pages and from
// go.mod, so they hold no claim that the site does not show.
import { readFileSync } from "node:fs";

/** ivyVersion returns the version of ivy in go.mod. */
function ivyVersion(): string {
  const mod = readFileSync(new URL(process.cwd() + "/go.mod", "file://"), "utf8");
  return /github\.com\/xo\/ivy v(\S+)/.exec(mod)?.[1] ?? "";
}

interface Page {
  site: URL;
  path: string;
  title: string;
  description: string;
}

/** structuredData returns the JSON-LD of a page. */
export function structuredData(p: Page): object {
  const url = new URL(p.path, p.site).href;
  if (p.path === "/" || p.path === "") {
    return {
      "@context": "https://schema.org",
      "@type": "SoftwareSourceCode",
      name: "ivy",
      description: p.description,
      url,
      codeRepository: "https://github.com/xo/ivy",
      programmingLanguage: { "@type": "ComputerLanguage", name: "Go" },
      runtimePlatform: "Go",
      license: "https://opensource.org/license/mit",
      version: ivyVersion(),
      image: new URL("/og.png", p.site).href,
      sameAs: ["https://pkg.go.dev/github.com/xo/ivy", "https://github.com/xo/ivy"],
    };
  }
  const crumbs = [
    { name: "ivy", item: new URL("/", p.site).href },
    { name: p.title, item: url },
  ];
  return {
    "@context": "https://schema.org",
    "@graph": [
      {
        "@type": "TechArticle",
        headline: p.title,
        description: p.description,
        url,
        about: {
          "@type": "SoftwareSourceCode",
          name: "ivy",
          codeRepository: "https://github.com/xo/ivy",
        },
        image: new URL("/og.png", p.site).href,
      },
      {
        "@type": "BreadcrumbList",
        itemListElement: crumbs.map((c, i) => ({
          "@type": "ListItem",
          position: i + 1,
          name: c.name,
          item: c.item,
        })),
      },
    ],
  };
}
