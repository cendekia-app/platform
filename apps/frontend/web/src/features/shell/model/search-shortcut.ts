import type { HotkeyPlatform } from "@tanstack/react-hotkeys";

/**
 * The search shortcut the header shows (Fariz, prototype): "/" on Windows, Linux and Android, where most schools work
 * and "/" is the familiar jump to search, and ⌘K on Apple devices. Ctrl+K and ⌘K open search everywhere.
 */
export function searchHint(platform: HotkeyPlatform): { hotkey: "Mod+K" | "/"; aria: string } {
  return platform === "mac"
    ? { hotkey: "Mod+K", aria: "Meta+K" }
    : { hotkey: "/", aria: "/ Control+K" };
}
