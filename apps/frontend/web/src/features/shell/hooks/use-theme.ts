import { useCallback, useEffect, useMemo, useState } from "react";

type Theme = "light" | "dark";

const storageKey = "cendekia-theme";

/** The theme the person chose last, else the device's; storage the browser refuses counts as no choice. */
function initialTheme(): Theme {
  try {
    const saved = localStorage.getItem(storageKey);
    if (saved === "light" || saved === "dark") return saved;
  } catch {
    // Storage is blocked by the browser's policy: fall back to the device's theme.
  }
  return window.matchMedia?.("(prefers-color-scheme: dark)").matches ? "dark" : "light";
}

/** Keeps the choice for the next visit; when storage is blocked or full it holds only for this visit. */
function saveTheme(theme: Theme) {
  try {
    localStorage.setItem(storageKey, theme);
  } catch {
    // The theme still applies; it is just not remembered.
  }
}

/** The light or dark theme (spec 0031 UX-001), kept on this device and applied to the whole document. */
export function useTheme() {
  const [theme, setTheme] = useState<Theme>(initialTheme);
  useEffect(() => {
    document.documentElement.classList.toggle("dark", theme === "dark");
    saveTheme(theme);
  }, [theme]);
  const toggle = useCallback(() => setTheme((t) => (t === "dark" ? "light" : "dark")), []);
  return useMemo(() => ({ theme, toggle }), [theme, toggle]);
}
