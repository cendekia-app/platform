import { type ResolvedTheme, useResolvedTheme } from "../lib/use-resolved-theme";

/**
 * Chart colours: five categorical steps chosen so each one sits at a different lightness and the chart still reads
 * in black and white (ink, blue, teal, amber, pale), plus the warm accent for the comparison period.
 */
export type ChartTone = "ink" | "blue" | "teal" | "amber" | "pale" | "warm";

const VARS: Record<ChartTone, string> = {
  ink: "--chart-1",
  blue: "--chart-2",
  teal: "--chart-3",
  amber: "--chart-4",
  pale: "--chart-5",
  warm: "--accent-warm",
};

/** Static class names so Tailwind sees each chart tone. */
export const TONE_BG: Record<ChartTone | "track", string> = {
  ink: "bg-chart-1",
  blue: "bg-chart-2",
  teal: "bg-chart-3",
  amber: "bg-chart-4",
  pale: "bg-chart-5",
  warm: "bg-accent-warm",
  track: "bg-chart-bar",
};

export type ChartColors = Record<ChartTone, string> & {
  scale: string[];
  grid: string;
  muted: string;
  faint: string;
  text: string;
  card: string;
  track: string;
  font: string;
  dark: boolean;
};

function readColors(theme: ResolvedTheme): ChartColors {
  const css = getComputedStyle(document.documentElement);
  const read = (name: string) => css.getPropertyValue(name).trim();
  const tones = Object.fromEntries(
    Object.entries(VARS).map(([tone, name]) => [tone, read(name)]),
  ) as Record<ChartTone, string>;
  return {
    ...tones,
    scale: [1, 2, 3, 4, 5, 6].map((n) => read(`--scale-${n}`)),
    grid: read("--chart-grid"),
    muted: read("--muted-foreground"),
    faint: read("--faint-foreground"),
    text: read("--foreground"),
    card: read("--card"),
    track: read("--chart-bar"),
    font: getComputedStyle(document.body).fontFamily,
    dark: theme === "dark",
  };
}

// The tokens only change with the theme, so each theme's colours are read once.
const byTheme = new Map<ResolvedTheme, ChartColors>();

/** Resolved colours for chart libraries, which need concrete values; re-read when the theme changes. */
export function useChartColors(): ChartColors {
  const theme = useResolvedTheme();
  let colors = byTheme.get(theme);
  if (!colors) {
    colors = readColors(theme);
    byTheme.set(theme, colors);
  }
  return colors;
}
