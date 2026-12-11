// robots.txt: every crawler can read every page of the site, the search
// engines and the crawlers of the answer engines and the models alike (D8).
// The sitemap is the one that Starlight writes.
import type { APIRoute } from "astro";

export const GET: APIRoute = ({ site }) => {
  const base = site ?? new URL("https://ivy.xoxo.sh");
  const text = [
    "User-agent: *",
    "Allow: /",
    "",
    `Sitemap: ${new URL("/sitemap-index.xml", base)}`,
    "",
  ].join("\n");
  return new Response(text, { headers: { "Content-Type": "text/plain; charset=utf-8" } });
};
