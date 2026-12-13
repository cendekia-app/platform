import { useCallback, useEffect, useMemo, useState } from "react";

import { readChoice, saveChoice } from "../model/stored-choice";

type Theme = "light" | "dark";

const storageKey = "cendekia-theme";

/** The theme the person chose last, else the device's. */
function initialTheme(): Theme {
  return (
    readChoice<Theme>(storageKey, ["light", "dark"]) ??
    (window.matchMedia?.("(prefers-color-scheme: dark)").matches ? "dark" : "light")
  );
}

/** The light or dark theme (spec 0031 UX-001), kept on this device and applied to the whole document. */
export function useTheme() {
  const [theme, setTheme] = useState<Theme>(initialTheme);
  useEffect(() => {
    document.documentElement.classList.toggle("dark", theme === "dark");
    saveChoice(storageKey, theme);
  }, [theme]);
  const toggle = useCallback(() => setTheme((t) => (t === "dark" ? "light" : "dark")), []);
  return useMemo(() => ({ theme, toggle }), [theme, toggle]);
}
