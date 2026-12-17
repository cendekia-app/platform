import { readFileSync } from "node:fs";
import { join } from "node:path";

import { describe, expect, it } from "vitest";

import { cssVariables } from "./css-variables";

const css = readFileSync(join(import.meta.dirname, "globals.css"), "utf8");
const NORMAL_TEXT_AA = 4.5;

type SolidPair = readonly [foreground: string, surface: string, use: string];

// Literal aliases use their underlying custom-property names (e.g. popover-foreground is foreground).
// List ordinary-text examples with solid surfaces, not every possible combination of palette colors.
const pairs = [
  ["foreground", "canvas", "shell and workspace switcher"],
  ["foreground", "page", "page headings and status screen"],
  ["foreground", "card", "card titles, form values, secondary button"],
  ["foreground", "popover", "menu and select options"],
  ["foreground", "muted", "highlighted menu options and hovered ghost button"],
  ["foreground", "subtle", "read-only input and hovered secondary button"],
  ["muted-foreground", "canvas", "sidebar links"],
  ["muted-foreground", "page", "page metadata and status descriptions"],
  ["muted-foreground", "card", "card and dialog descriptions, badge and chart labels"],
  ["muted-foreground", "popover", "menu section labels and toast copy"],
  ["muted-foreground", "muted", "hovered toast cancel action"],
  ["muted-foreground", "subtle", "assistant context label and custom date heading"],
  ["faint-foreground", "canvas", "sidebar group labels"],
  ["faint-foreground", "card", "field hints and placeholders, chart tick labels"],
  ["faint-foreground", "popover", "select option hint and export formats"],
  ["faint-foreground", "muted", "highlighted select option hint"],
  ["faint-foreground", "subtle", "hovered calendar date outside the current month"],
  ["prose", "page", "assistant response on desktop"],
  ["prose", "canvas", "assistant response in the mobile sheet"],
  ["primary-foreground", "primary", "selected calendar date"],
  ["primary-ink", "primary-soft", "selected period and choice"],
  ["primary-ink", "card", "timeline action tag"],
  ["primary-ink", "popover", "today in the period picker calendar"],
  ["primary-ink", "subtle", "hovered unselected today in the calendar"],
  ["success-ink", "card", "positive chart delta"],
  ["success-ink", "success-soft", "positive trend badge"],
  ["warning-ink", "warning-soft", "warning badge and page metadata"],
  ["danger-ink", "card", "danger button and field validation message"],
  ["danger-ink", "popover", "danger menu action"],
  ["danger-ink", "danger-soft", "danger badge and hovered danger button"],
  ["ink-foreground", "ink", "tooltip label and overflowing table cell label"],
  ["ink", "tone-orange", "urgent sidebar count"],
] as const satisfies readonly SolidPair[];

function luminance(hex: string): number {
  const channels = [1, 3, 5].map((start) => {
    const srgb = Number.parseInt(hex.slice(start, start + 2), 16) / 255;
    return srgb <= 0.04045 ? srgb / 12.92 : ((srgb + 0.055) / 1.055) ** 2.4;
  });
  const [red = 0, green = 0, blue = 0] = channels;
  return 0.2126 * red + 0.7152 * green + 0.0722 * blue;
}

function assertSolidContrast(
  vars: ReadonlyMap<string, string>,
  theme: string,
  [foreground, surface, use]: SolidPair,
): void {
  const name = `${theme}: --${foreground} on --${surface} (${use})`;
  const solid = (token: string) => {
    const value = vars.get(token);
    if (!value || !/^#[0-9a-f]{6}$/i.test(value)) {
      throw new Error(`${name}: --${token} must be a solid hex color; got ${value ?? "missing"}`);
    }
    return value;
  };
  const text = solid(foreground);
  const fill = solid(surface);
  const a = luminance(text);
  const b = luminance(fill);
  const ratio = (Math.max(a, b) + 0.05) / (Math.min(a, b) + 0.05);
  if (ratio < NORMAL_TEXT_AA) {
    throw new Error(`${name}: ${text} on ${fill} is ${ratio}:1; need ${NORMAL_TEXT_AA}:1`);
  }
}

describe.each([
  ["light", ":root"],
  ["dark", ".dark"],
] as const)("%s contrast for solid semantic text pairs", (theme, selector) => {
  const vars = cssVariables(css, selector);
  it.each(pairs)("--%s on --%s (%s)", (...pair) => {
    expect(() => assertSolidContrast(vars, theme, pair)).not.toThrow();
  });
});

it("rejects a near miss rather than rounding it up to AA", () => {
  const vars = cssVariables(
    `
:root {
  --muted-foreground: #777777;
  --card: #ffffff;
}`,
    ":root",
  );
  expect(() =>
    assertSolidContrast(vars, "light", ["muted-foreground", "card", "negative fixture"]),
  ).toThrow(
    /light: --muted-foreground on --card \(negative fixture\): #777777 on #ffffff is 4\.478\d*:1; need 4\.5:1/,
  );
});
