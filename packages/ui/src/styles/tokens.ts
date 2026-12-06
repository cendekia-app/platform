/**
 * Design tokens as JS for places that cannot read CSS: the mobile app
 * (React Native) and charts. Values match globals.css.
 */
export const color = {
  brand: "#2453E6",
  light: {
    background: "#F7F6F5",
    foreground: "#18181B",
    card: "#FFFFFF",
    muted: "#71717A",
    border: "rgba(24, 24, 27, 0.1)",
    success: "#16A34A",
    warning: "#D97706",
    destructive: "#DC2626",
  },
  dark: {
    background: "#111113",
    foreground: "#F4F4F5",
    card: "#1A1A1D",
    muted: "#A1A1AA",
    border: "rgba(255, 255, 255, 0.1)",
    success: "#22C55E",
    warning: "#F59E0B",
    destructive: "#EF4444",
  },
} as const;

export const radius = { control: 8, card: 12, panel: 16, full: 9999 } as const;

export const fontSize = [12, 14, 16, 20, 24, 32, 48, 64] as const;

export const space = (n: number): number => n * 4;

export const duration = { hover: 150, toggle: 200, page: 300 } as const;

export const fontFamily = "Plus Jakarta Sans";
