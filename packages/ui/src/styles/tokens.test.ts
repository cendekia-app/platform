import { readFileSync } from "node:fs";
import { join } from "node:path";

import { describe, expect, it } from "vitest";

import { cssVariables } from "./css-variables";
import { chart, color, duration, fontSize, radius } from "./tokens";

const css = readFileSync(join(import.meta.dirname, "globals.css"), "utf8");
const themeVars = cssVariables(css, "@theme inline");

const remToPx = (value: string | undefined): number => Number.parseFloat(value ?? "") * 16;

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
    const vars = cssVariables(css, selector);
    // JS exposes only the named subset needed by mobile and charts.
    expect(Object.keys(color[theme]).toSorted(), `color.${theme}`).toEqual(
      Object.keys(cssName).toSorted(),
    );
    for (const [key, name] of Object.entries(cssName)) {
      expect(vars.get(name), `color.${theme}.${key} / --${name}`).toBe(
        color[theme][key as keyof typeof color.light].toLowerCase(),
      );
    }
  });

  it.each([
    ["light", ":root"],
    ["dark", ".dark"],
  ] as const)("matches the chart colours of globals.css in the %s theme", (mode, selector) => {
    const vars = cssVariables(css, selector);
    const { series, prior, grid } = chart[mode];
    // Bar surfaces are CSS-only. Check numbered series from both sides.
    const seriesNames = [...vars.keys()].filter((name) => /^chart-\d+$/.test(name));
    for (const name of seriesNames) {
      const index = Number(name.slice("chart-".length)) - 1;
      expect(series[index], `chart.${mode}.series[${index}] / --${name}`).toBeDefined();
    }
    for (const [index, value] of series.entries()) {
      const name = `chart-${index + 1}`;
      expect(vars.get(name), `chart.${mode}.series[${index}] / --${name}`).toBe(
        value?.toLowerCase(),
      );
    }
    expect(vars.get("accent-warm"), `chart.${mode}.prior / --accent-warm`).toBe(
      prior?.toLowerCase(),
    );
    expect(vars.get("chart-grid"), `chart.${mode}.grid / --chart-grid`).toBe(grid?.toLowerCase());
    expect(Object.keys(chart[mode]).toSorted(), `chart.${mode}`).toEqual([
      "grid",
      "prior",
      "series",
    ]);
  });

  it("matches the radius scale of globals.css", () => {
    // xs has no JS role, lg aliases md, and full is paired with DESIGN.md.
    expect(Object.keys(radius).toSorted(), "radius").toEqual([
      "card",
      "control",
      "full",
      "menu",
      "panel",
    ]);
    expect(remToPx(themeVars.get("radius-sm")), "radius.control / --radius-sm").toBe(
      radius.control,
    );
    expect(remToPx(themeVars.get("radius-md")), "radius.menu / --radius-md").toBe(radius.menu);
    expect(remToPx(themeVars.get("radius-xl")), "radius.card / --radius-xl").toBe(radius.card);
    expect(remToPx(themeVars.get("radius-2xl")), "radius.panel / --radius-2xl").toBe(radius.panel);
  });

  it("matches the type scale of globals.css", () => {
    const steps = ["xs", "sm", "base", "md", "lg", "xl", "2xl", "3xl", "4xl"];
    const sizes = [...themeVars.keys()].filter(
      (key) => /^text-[a-z0-9-]+$/.test(key) && !key.includes("--"),
    );
    expect(sizes.toSorted(), "CSS fontSize").toEqual(
      steps.map((step) => `text-${step}`).toSorted(),
    );
    expect(fontSize, `fontSize[${Math.min(fontSize.length, steps.length)}]`).toHaveLength(
      steps.length,
    );
    for (const [index, step] of steps.entries()) {
      expect(remToPx(themeVars.get(`text-${step}`)), `fontSize[${index}] / --text-${step}`).toBe(
        fontSize[index],
      );
    }
  });

  it("matches the motion durations of globals.css", () => {
    const durations = new Map(Object.entries(duration));
    for (const key of themeVars.keys()) {
      if (!key.startsWith("duration-")) continue;
      const name = key.slice("duration-".length);
      expect(durations.has(name), `duration.${name} / --${key}`).toBe(true);
    }
    for (const [name, ms] of durations) {
      expect(themeVars.get(`duration-${name}`), `duration.${name} / --duration-${name}`).toBe(
        `${ms}ms`,
      );
    }
  });

  it("keeps the brand blue as the light primary", () => {
    expect(color.brand).toBe(color.light.primary);
  });
});
