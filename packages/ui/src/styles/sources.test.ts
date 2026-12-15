import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";

import { describe, expect, it } from "vitest";

// Tailwind generates only the classes it finds in the folders globals.css names. A folder of class lists that is
// left out ships its controls unstyled, and no type or lint check notices.
describe("globals.css sources", () => {
  it("names every source folder that can hold class names", () => {
    const css = readFileSync(join(import.meta.dirname, "globals.css"), "utf8");
    const named = [...css.matchAll(/@source "\.\.\/([^"]+)";/g)].map(([, dir]) => dir);
    const folders = readdirSync(join(import.meta.dirname, ".."), { withFileTypes: true })
      .filter((entry) => entry.isDirectory() && entry.name !== "styles")
      .map((entry) => entry.name);
    expect(new Set(named)).toEqual(new Set(folders));
  });
});
