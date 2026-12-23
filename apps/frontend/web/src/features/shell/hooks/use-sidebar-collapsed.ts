import { readChoice, saveChoice } from "@cendekia/ui/lib/stored-choice";
import { useHotkey } from "@tanstack/react-hotkeys";
import { useCallback, useEffect, useMemo, useState } from "react";

const storageKey = "cendekia-sidebar";

/**
 * Whether the wide-screen sidebar is folded to its rail, kept on this device (as in the prototype). ⌘B or Ctrl+B
 * folds and opens it from anywhere.
 */
export function useSidebarCollapsed() {
  const [collapsed, setCollapsed] = useState(
    () => readChoice(storageKey, ["collapsed", "open"]) === "collapsed",
  );
  useEffect(() => saveChoice(storageKey, collapsed ? "collapsed" : "open"), [collapsed]);
  const toggle = useCallback(() => setCollapsed((c) => !c), []);
  useHotkey("Mod+B", toggle);
  return useMemo(() => ({ collapsed, toggle }), [collapsed, toggle]);
}
