import { readFileSync } from "node:fs";
import { join } from "node:path";

import { describe, expect, it } from "vitest";

import { cssVariables } from "./css-variables";
import { radius } from "./tokens";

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
    if (level === path.length) tokens.set(key, value.replace(/^"|"$/g, "").toLowerCase());
  }
  return tokens;
}

const lines = frontMatter(designMd);
const themeVars = cssVariables(css, "@theme inline");

function cssPixels(token: string): string {
  const rem = themeVars.get(token);
  if (!rem || !/^\d+(?:\.\d+)?rem$/.test(rem)) throw new Error(`Expected --${token} in rem`);
  return `${Number.parseFloat(rem) * 16}px`;
}

describe("DESIGN.md", () => {
  it.each([
    ["light", ":root"],
    ["dark", ".dark"],
  ] as const)("names the %s colours exactly as globals.css declares them", (theme, selector) => {
    const documented = tokenGroup(lines, ["colors", theme]);
    const declared = cssVariables(css, selector);
    expect(documented.size).toBeGreaterThan(40);
    // CSS-only effects, gradients and decorative tones have no front matter entries.
    const cssOnly =
      /^(?:canvas-hover|overlay|pulse|chart-bar-top|primary-(?:top|bottom)|(?:tone|pocket|elev|brand-gradient)-.+)$/;
    const shared = [...declared.keys()].filter((name) => !cssOnly.test(name));
    for (const name of new Set([...shared, ...documented.keys()])) {
      expect(declared.get(name), `colors.${theme}.${name} / --${name}`).toBe(documented.get(name));
    }
  });

  it("keeps the top-level primary as the light brand blue", () => {
    const primary = tokenGroup(lines, ["colors"]).get("primary");
    expect(primary, "colors.primary / colors.light.primary").toBe(
      tokenGroup(lines, ["colors", "light"]).get("primary"),
    );
  });

  it("matches the documented radius scale", () => {
    const rounded = tokenGroup(lines, ["rounded"]);
    // Tailwind supplies rounded-full without a custom property.
    expect(rounded.get("full"), "rounded.full / radius.full").toBe(`${radius.full}px`);
    // lg is a CSS alias of md. If documented separately it must still match.
    expect(cssPixels("radius-lg"), "--radius-lg / --radius-md").toBe(cssPixels("radius-md"));
    const names = new Set(["xs", "sm", "md", "xl", "2xl", ...rounded.keys()]);
    for (const key of themeVars.keys()) {
      if (key.startsWith("radius-") && key !== "radius-lg") names.add(key.slice("radius-".length));
    }
    for (const name of names) {
      if (name === "full" && !themeVars.has("radius-full")) continue;
      expect(rounded.get(name), `rounded.${name} / --radius-${name}`).toBe(
        cssPixels(`radius-${name}`),
      );
    }
  });

  const typography = [
    ["label-sm", "xs"],
    ["label-md", "sm"],
    ["body-sm", "sm"],
    ["body-md", "base"],
    ["body-lg", "md"],
    ["title-sm", "md"],
    ["title-md", "lg"],
    ["title-lg", "xl"],
    ["headline-md", "2xl"],
    ["headline-lg", "3xl"],
    ["headline-display", "4xl"],
  ] as const;
  it("maps every documented typography role", () => {
    expect([...tokenGroup(lines, ["typography"]).keys()].toSorted(), "typography").toEqual(
      typography.map(([name]) => name).toSorted(),
    );
  });

  it.each(typography)("matches typography.%s.fontSize to --text-%s", (name, step) => {
    const size = tokenGroup(lines, ["typography", name]).get("fontSize");
    expect(size, `typography.${name}.fontSize / --text-${step}`).toBe(cssPixels(`text-${step}`));
  });

  const motion = [
    ["press", "instant"],
    ["surface-exit", "instant"],
    ["state-change", "fast"],
    ["surface-enter", "base"],
    ["confirm", "base"],
    ["page-transition", "slow"],
  ] as const;
  it("maps every documented motion role", () => {
    expect([...tokenGroup(lines, ["motion"]).keys()].toSorted(), "motion").toEqual(
      motion.map(([name]) => name).toSorted(),
    );
  });

  it.each(motion)("matches motion.%s.duration to --duration-%s", (name, step) => {
    const duration = tokenGroup(lines, ["motion", name]).get("duration");
    expect(duration, `motion.${name}.duration`).toMatch(/^\d+ms$/);
    expect(themeVars.get(`duration-${step}`), `motion.${name}.duration / --duration-${step}`).toBe(
      duration,
    );
  });
});
