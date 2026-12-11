// Tests of src/lib/directives.mjs, which read the files of the repository:
// the examples, the gallery and the table of the formats. Run them with
// node --test "src/lib/*.test.mjs".
import assert from "node:assert/strict";
import { test } from "node:test";
import { compareHTML, escape, expand, gallery, programMarkdown } from "./directives.mjs";

test("expand replaces each directive with Markdown", () => {
  const md = expand(
    'Intro.\n\n::program{name="render-pages"}\n\n::compare{name="word-office-math"}\n\n::cards\n\n::formats\n',
    "test"
  );
  assert.doesNotMatch(md, /^::/m);
  assert.match(md, /````go title="main.go"/);
  assert.match(md, /````text title="Output"/);
  assert.match(md, /go run \. \.\.\/testdata\/math\.docx/);
  assert.match(md, /\/gallery\/word-office-math\/ivy\.png/);
  assert.match(md, /\| Package \| What it opens \| Extensions \|/);
});

test("every page of the gallery has its facts", () => {
  const g = gallery("test");
  assert.ok(g.pages.length > 0);
  for (const p of g.pages) {
    assert.ok(p.title && p.caption && p.url && p.license, p.slug);
    assert.ok(p.difference >= 0 && p.difference <= 255, p.slug);
  }
});

test("a page of the gallery escapes its text", () => {
  assert.equal(escape('a <b> & "c"'), "a &lt;b&gt; &amp; &quot;c&quot;");
  const html = compareHTML("word-office-math", "test");
  assert.match(html, /<figure class="ivy-compare not-content" id="word-office-math">/);
  assert.match(html, /out of 255/);
});

test("a wrong directive stops the build", () => {
  assert.throws(() => programMarkdown("no-such-example", "test"), /does not exist/);
  assert.throws(() => programMarkdown("Bad Name", "test"), /name=/);
  assert.throws(() => expand('::compare{name="missing"}', "test"), /has no page "missing"/);
});
