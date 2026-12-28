import { readFileSync } from "node:fs";
import { join } from "node:path";

import { expect, it } from "vitest";

const read = (path: string) =>
  readFileSync(join(import.meta.dirname, "../../../../../../..", path), "utf8");

/** The custom properties of one block, with line breaks inside a value closed up. */
function tokens(css: string, selector: string): Map<string, string> {
  const start = css.search(new RegExp(`^ *\\${selector} \\{`, "m"));
  const body = css.slice(start, css.indexOf("}", start)).replaceAll(/\/\*[\s\S]*?\*\//g, "");
  return new Map(
    [...body.matchAll(/--([a-z0-9-]+):\s*([^;]+);/g)].map(([, name = "", value = ""]) => [
      name,
      value.trim().replaceAll(/\s+/g, " "),
    ]),
  );
}

// The page stands alone (spec 0036 FR-016), so nothing else keeps it in step with the design system.
it.each([":root", ".dark"])("the offline page uses the design system's %s tokens", (theme) => {
  const page = tokens(read("apps/frontend/web/public/portal-offline.html"), theme);
  const system = tokens(read("packages/ui/src/styles/globals.css"), theme);
  expect(page.size).toBeGreaterThan(5);
  for (const [name, value] of page) expect([name, value]).toEqual([name, system.get(name)]);
});
