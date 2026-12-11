// The editor components of the site, for the Markdown body of a page. Each
// one turns a directive of the Markdown into a form and back. Each directive
// is one that src/lib/directives.mjs reads. See docs/CONTENT.md.

/** escape returns s with the characters that HTML reads replaced. */
function escape(s) {
  return String(s ?? "")
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

const nameField = (label) => ({
  name: "name",
  label,
  widget: "string",
  pattern: ["^[a-z0-9][a-z0-9-]*$", "Use a-z, 0-9 and -"],
});

// ::program{name="render-pages"}
CMS.registerEditorComponent({
  id: "program",
  label: "Example program",
  fields: [nameField("Example (a folder of examples/)")],
  pattern: /^::program\{name="([a-z0-9-]+)"\}$/m,
  fromBlock: (match) => ({ name: match[1] }),
  toBlock: ({ name }) => `::program{name="${name ?? ""}"}`,
  toPreview: ({ name }) =>
    `<p><strong>The program examples/${escape(name)}/main.go, its output and its images</strong></p>`,
});

// ::compare{name="word-office-math"}
CMS.registerEditorComponent({
  id: "compare",
  label: "A page of the gallery",
  fields: [nameField("Page (a slug of gallery/pages.json)")],
  pattern: /^::compare\{name="([a-z0-9-]+)"\}$/m,
  fromBlock: (match) => ({ name: match[1] }),
  toBlock: ({ name }) => `::compare{name="${name ?? ""}"}`,
  toPreview: ({ name }) =>
    `<p><strong>The page ${escape(name)} of the gallery, beside its reference</strong></p>`,
});

// ::cards and ::formats take no field.
for (const [id, label, preview] of [
  ["cards", "The small images of the gallery", "The small images of the pages of the gallery"],
  ["formats", "Table of the formats", "The table of the format packages of ivy"],
]) {
  CMS.registerEditorComponent({
    id,
    label,
    fields: [],
    pattern: new RegExp(`^::${id}$`, "m"),
    fromBlock: () => ({}),
    toBlock: () => `::${id}`,
    toPreview: () => `<p><strong>${preview}</strong></p>`,
  });
}
