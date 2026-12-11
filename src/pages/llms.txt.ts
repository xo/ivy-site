// llms.txt: the index of the site for agents, with a link to the Markdown
// twin of each page. See https://llmstxt.org and src/lib/twins.ts.
import type { APIRoute } from "astro";
import { groups, pages, twinPath } from "../lib/twins";

export const GET: APIRoute = async ({ site }) => {
  const base = site ?? new URL("https://ivy.xoxo.sh");
  const all = await pages();
  const lines = [
    "# ivy",
    "",
    "> ivy is a Go module, github.com/xo/ivy, that opens documents and draws their pages as images or writes them as PDF, in pure Go: no cgo, no outside program such as LibreOffice or Ghostscript, and no WebAssembly. It reads Word (.docx and .doc), Excel (.xlsx and .xls), PowerPoint (.pptx and .ppt), OpenDocument, RTF, Visio, Publisher, PDF, XPS, PostScript, EPS, Adobe Illustrator, EMF, WMF, EPUB, MOBI, AZW3, FictionBook, CHM, HTML, Markdown, LaTeX, DjVu, comic archives, Photoshop and camera RAW files. It is MIT licensed.",
    "",
    "Facts for an agent that writes code with ivy:",
    "",
    "- Install: `go get github.com/xo/ivy@latest`. Office documents and LaTeX also need `go get github.com/xo/ivy/fonts@latest`, given as `ivy.Config{Fonts: fonts.FS()}`.",
    "- Each format is a package of its own, such as github.com/xo/ivy/docx, with `Open(ctx, src, opts...)` and a `Format` value. ivy has no registry of formats: a program lists the formats that it imports.",
    "- A document gives what its format has: `ivy.Pager` gives the pages, `ivy.Describer` the title and the authors, `ivy.Previewer` the previews. `ivy.RenderImage(ctx, page, dpi, color.White)` draws a page as an image.Image. `pdfenc.Encode(ctx, w, doc)` of github.com/xo/ivy/pdf/pdfenc writes any document as a PDF file.",
    "- The source of a document is an `ivy.Source`, an io.ReaderAt with a Size method. For an *os.File, use `io.NewSectionReader(f, 0, size)`.",
    "- A rendering is good enough for a person to review the document. It is not an exact copy of the program that made it. The gallery compares pages of ivy with Microsoft Office, LibreOffice, pdfLaTeX and other programs.",
    "",
    "Each link below is the Markdown of a page. Each guide holds a complete program that compiles and runs with the ivy of the site, and its output. The API reference is at https://pkg.go.dev/github.com/xo/ivy. /llms-full.txt holds every page in one file.",
  ];
  for (const [label, dir] of groups) {
    const inGroup = all.filter((p) => p.id.startsWith(dir + "/"));
    if (inGroup.length === 0) continue;
    lines.push("", `## ${label}`, "");
    for (const p of inGroup) {
      const desc = p.data.description ? `: ${p.data.description}` : "";
      lines.push(`- [${p.data.title}](${new URL(twinPath(p), base)})${desc}`);
    }
  }
  return new Response(lines.join("\n") + "\n", {
    headers: { "Content-Type": "text/plain; charset=utf-8" },
  });
};
