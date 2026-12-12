import { useCallback, useEffect, useMemo, useState } from "react";

type Theme = "light" | "dark";

const storageKey = "cendekia-theme";

/** The theme the person chose last, else the device's. */
function initialTheme(): Theme {
  const saved = localStorage.getItem(storageKey);
  if (saved === "light" || saved === "dark") return saved;
  return window.matchMedia?.("(prefers-color-scheme: dark)").matches ? "dark" : "light";
}

/** The light or dark theme (spec 0031 UX-001), kept on this device and applied to the whole document. */
export function useTheme() {
  const [theme, setTheme] = useState<Theme>(initialTheme);
  useEffect(() => {
    document.documentElement.classList.toggle("dark", theme === "dark");
    localStorage.setItem(storageKey, theme);
  }, [theme]);
  const toggle = useCallback(() => setTheme((t) => (t === "dark" ? "light" : "dark")), []);
  return useMemo(() => ({ theme, toggle }), [theme, toggle]);
}
