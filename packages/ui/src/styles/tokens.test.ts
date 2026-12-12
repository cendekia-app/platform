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
    for (const [key, name] of Object.entries(cssName)) {
      expect(vars.get(name), `--${name}`).toBe(
        color[theme][key as keyof typeof color.light].toLowerCase(),
      );
    }
  });

  it.each([
    ["light", ":root"],
    ["dark", ".dark"],
  ] as const)("matches the chart colours of globals.css in the %s theme", (mode, selector) => {
    const vars = cssVariables(css, selector);
    expect(chart[mode].series.map((_, i) => vars.get(`chart-${i + 1}`))).toEqual(
      chart[mode].series.map((hex) => hex.toLowerCase()),
    );
    expect(vars.get("accent-warm")).toBe(chart[mode].prior.toLowerCase());
    expect(vars.get("chart-grid")).toBe(chart[mode].grid.toLowerCase());
  });

  it("matches the radius scale of globals.css", () => {
    expect(remToPx(themeVars.get("radius-sm"))).toBe(radius.control);
    expect(remToPx(themeVars.get("radius-md"))).toBe(radius.menu);
    expect(remToPx(themeVars.get("radius-xl"))).toBe(radius.card);
    expect(remToPx(themeVars.get("radius-2xl"))).toBe(radius.panel);
  });

  it("matches the type scale of globals.css", () => {
    const steps = ["xs", "sm", "base", "md", "lg", "xl", "2xl", "3xl", "4xl"];
    expect(steps.map((step) => remToPx(themeVars.get(`text-${step}`)))).toEqual([...fontSize]);
  });

  it("matches the motion durations of globals.css", () => {
    for (const [name, ms] of Object.entries(duration)) {
      expect(themeVars.get(`duration-${name}`), `--duration-${name}`).toBe(`${ms}ms`);
    }
  });

  it("keeps the brand blue as the light primary", () => {
    expect(color.brand).toBe(color.light.primary);
  });
});
