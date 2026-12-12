import { readFileSync } from "node:fs";
import { join } from "node:path";

import { describe, expect, it } from "vitest";

import { color } from "./tokens";

const css = readFileSync(join(import.meta.dirname, "globals.css"), "utf8");

/** The custom properties declared in one top-level block, such as `:root` or `.dark`. */
function block(selector: string): Map<string, string> {
  const start = css.indexOf(`\n${selector} {`);
  const body = css.slice(start, css.indexOf("\n}", start));
  const vars = new Map<string, string>();
  for (const [, name = "", value = ""] of body.matchAll(/--([a-z0-9-]+):\s*([^;]+);/g)) {
    vars.set(name, value.trim().toLowerCase());
  }
  return vars;
}

const cssName: Record<keyof typeof color.light, string> = {
  canvas: "canvas",
  page: "page",
  card: "card",
  muted: "muted",
  foreground: "foreground",
  mutedForeground: "muted-foreground",
  border: "border",
  primary: "primary",
  primarySoft: "primary-soft",
  success: "success",
  warning: "warning",
  destructive: "danger",
  accentWarm: "accent-warm",
};

describe("tokens.ts", () => {
  it.each([
    ["light", ":root"],
    ["dark", ".dark"],
  ] as const)("matches globals.css in the %s theme", (theme, selector) => {
    const vars = block(selector);
    for (const [key, name] of Object.entries(cssName)) {
      expect(vars.get(name), `--${name}`).toBe(
        color[theme][key as keyof typeof color.light].toLowerCase(),
      );
    }
  });

  it("keeps the brand blue as the light primary", () => {
    expect(color.brand).toBe(color.light.primary);
  });
});
