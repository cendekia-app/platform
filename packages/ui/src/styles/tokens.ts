/**
 * Design tokens as JS for places that cannot read CSS: the mobile app (React Native) and chart libraries that take
 * colours as props. Values match globals.css; a test keeps the two in step.
 */
export const color = {
  brand: "#2453E6",
  light: {
    canvas: "#F3F5FA",
    page: "#F8F9FC",
    card: "#FFFFFF",
    muted: "#F1F1F4",
    foreground: "#18181B",
    mutedForeground: "#5F5F68",
    border: "#E8E8EC",
    primary: "#2453E6",
    primarySoft: "#EEF2FE",
    success: "#13A35B",
    warning: "#F29A0E",
    destructive: "#E5484D",
    accentWarm: "#EF6A1F",
  },
  dark: {
    canvas: "#0E0E10",
    page: "#131316",
    card: "#1A1A1E",
    muted: "#1F1F23",
    foreground: "#F4F4F5",
    mutedForeground: "#A1A1AA",
    border: "#26262B",
    primary: "#5B82F5",
    primarySoft: "#18223F",
    success: "#2FBF71",
    warning: "#F5A524",
    destructive: "#F2555A",
    accentWarm: "#FF8A45",
  },
} as const;

/** Chart series: current value blue, history down the blue scale, prior period warm. */
export const chart = {
  light: {
    series: ["#17255C", "#2453E6", "#13A39E", "#F2B33D", "#D3DCF6"],
    prior: "#EF6A1F",
    grid: "#E4E4E7",
  },
  dark: {
    series: ["#C9D5FF", "#6D90F7", "#2CC2BC", "#F5C25C", "#2B3A66"],
    prior: "#FF8A45",
    grid: "#2A2A2F",
  },
} as const;

/** Radius in px: controls, menus and rows, cards, dialogs and the page panel. */
export const radius = { control: 8, menu: 12, card: 16, panel: 20, full: 9999 } as const;

/** Type scale in px. 12 is for captions only. */
export const fontSize = [12, 14, 15, 16, 18, 20, 24, 32, 48] as const;

/** 4 px base; structure snaps to 8, 12, 16, 20, 24, 32, 48. */
export const space = (n: number): number => n * 4;

/** Motion in ms. */
export const duration = { instant: 100, fast: 150, base: 200, slow: 300 } as const;

export const fontFamily = "Plus Jakarta Sans";
