import { describe, expect, it } from "vitest";

import { searchHint } from "./search-shortcut";

describe("searchHint", () => {
  it.each([
    ["mac", { hotkey: "Mod+K", aria: "Meta+K" }],
    ["windows", { hotkey: "/", aria: "/ Control+K" }],
    ["linux", { hotkey: "/", aria: "/ Control+K" }],
  ] as const)("on %s", (platform, hint) => {
    expect(searchHint(platform)).toEqual(hint);
  });
});
