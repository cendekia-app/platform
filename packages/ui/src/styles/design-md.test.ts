import { readFileSync } from "node:fs";
import { join } from "node:path";

import { describe, expect, it } from "vitest";

import { cssVariables } from "./css-variables";

const root = join(import.meta.dirname, "../../../..");
const designMd = readFileSync(join(root, "DESIGN.md"), "utf8");
const css = readFileSync(join(import.meta.dirname, "globals.css"), "utf8");

/** The YAML front matter of DESIGN.md, between the opening and closing `---` lines. */
function frontMatter(md: string): string[] {
  const lines = md.split("\n");
  const end = lines.indexOf("---", 1);
  if (lines[0] !== "---" || end === -1) throw new Error("DESIGN.md has no front matter");
  return lines.slice(1, end);
}

/**
 * The `key: "value"` pairs of one group, such as `colors.light` or `rounded`, read from the indented YAML subset that
 * DESIGN.md uses: two spaces per level, one token per line.
 */
function tokenGroup(lines: string[], path: string[]): Map<string, string> {
  const tokens = new Map<string, string>();
  let depth = 0;
  for (const line of lines) {
    const indent = line.length - line.trimStart().length;
    const level = indent / 2;
    const [, key = "", value = ""] = /^\s*([\w-]+):\s*(.*)$/.exec(line) ?? [];
    if (!key) continue;
    if (level < depth) depth = level;
    if (depth < path.length) {
      if (level === depth && key === path[depth] && value === "") depth += 1;
      continue;
    }
    if (level === path.length && value !== "")
      tokens.set(key, value.replace(/^"|"$/g, "").toLowerCase());
  }
  return tokens;
}

const lines = frontMatter(designMd);

describe("DESIGN.md", () => {
  it.each([
    ["light", ":root"],
    ["dark", ".dark"],
  ] as const)("names the %s colours exactly as globals.css declares them", (theme, selector) => {
    const documented = tokenGroup(lines, ["colors", theme]);
    const declared = cssVariables(css, selector);
    expect(documented.size).toBeGreaterThan(40);
    for (const [name, value] of documented) {
      expect(declared.get(name), `--${name} in ${selector}`).toBe(value);
    }
  });

  it("keeps the top-level primary as the light brand blue", () => {
    const [primary] = tokenGroup(lines, ["colors"]).values();
    expect(primary).toBe(tokenGroup(lines, ["colors", "light"]).get("primary"));
  });

  it("documents the radius scale of globals.css", () => {
    const theme = cssVariables(css, "@theme inline");
    for (const [name, value] of tokenGroup(lines, ["rounded"])) {
      if (name === "full") continue;
      const rem = theme.get(`radius-${name}`);
      expect(rem, `--radius-${name}`).toBeDefined();
      expect(`${Number.parseFloat(rem ?? "") * 16}px`, `--radius-${name}`).toBe(value);
    }
  });
});
