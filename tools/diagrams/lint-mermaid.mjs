// Parses every ```mermaid block in Markdown with Mermaid's own parser, so a diagram that GitHub would fail to render
// fails here first. Pass Markdown files to check them; with none, every tracked Markdown file is checked.
//   node tools/diagrams/lint-mermaid.mjs [file.md ...]
import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";

import { JSDOM } from "jsdom";

// Mermaid sanitizes labels with DOMPurify, which needs a DOM; parsing needs nothing else from a browser.
const { window } = new JSDOM("");
Object.assign(globalThis, {
  window,
  document: window.document,
  DOMParser: window.DOMParser,
  Element: window.Element,
});
const { default: mermaid } = await import("mermaid");

const args = process.argv.slice(2).filter((file) => /\.mdx?$/.test(file));
const files = process.argv.length > 2 ? args : trackedMarkdown();

const diagrams = [];
for (const file of files) {
  const lines = readFileSync(file, "utf8").split("\n");
  for (let i = 0; i < lines.length; i++) {
    const open = lines[i].match(/^\s*(`{3,}|~{3,})mermaid\s*$/);
    if (!open) continue;
    const fence = open[1];
    const line = i + 2;
    const body = [];
    for (i++; i < lines.length && lines[i].trim() !== fence; i++) body.push(lines[i]);
    diagrams.push({ file, line, text: body.join("\n") });
  }
}

const results = await Promise.allSettled(diagrams.map(({ text }) => mermaid.parse(text)));
let broken = 0;
results.forEach((result, n) => {
  if (result.status === "fulfilled") return;
  broken++;
  const { file, line } = diagrams[n];
  const detail = String(result.reason?.message ?? result.reason)
    .split("\n")
    .slice(0, 3)
    .join("\n  ");
  console.error(`${file}:${line}: broken Mermaid diagram\n  ${detail}`);
});

console.log(`Mermaid: ${diagrams.length} diagrams checked, ${broken} broken`);
process.exitCode = broken ? 1 : 0;

function trackedMarkdown() {
  return execFileSync("git", ["ls-files", "-z", "*.md", "*.mdx"], { encoding: "utf8" })
    .split("\0")
    .filter(Boolean);
}
