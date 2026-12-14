import type { HotkeyPlatform } from "@tanstack/react-hotkeys";

/**
 * The header shows "/" on Windows, Linux, and Android, and ⌘K on Apple devices.
 * Ctrl+K and ⌘K open search on every platform.
 */
export function searchHint(platform: HotkeyPlatform): { hotkey: "Mod+K" | "/"; aria: string } {
  return platform === "mac"
    ? { hotkey: "Mod+K", aria: "Meta+K" }
    : { hotkey: "/", aria: "/ Control+K" };
}
