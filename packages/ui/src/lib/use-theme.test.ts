import { act, renderHook } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { useTheme } from "./use-theme";

const denied = () => {
  throw new DOMException("The operation is insecure.", "SecurityError");
};

describe("useTheme", () => {
  afterEach(() => vi.restoreAllMocks());

  it("starts from the device's theme when the browser refuses storage", () => {
    vi.spyOn(Storage.prototype, "getItem").mockImplementation(denied);
    vi.spyOn(Storage.prototype, "setItem").mockImplementation(denied);
    const { result } = renderHook(() => useTheme());
    expect(result.current.theme).toBe("light");
  });

  it("still switches the theme for this visit when it cannot be stored", () => {
    vi.spyOn(Storage.prototype, "setItem").mockImplementation(denied);
    const { result } = renderHook(() => useTheme());
    const before = result.current.theme;
    act(() => result.current.toggle());
    expect(result.current.theme).not.toBe(before);
    expect(document.documentElement.classList.contains("dark")).toBe(before === "light");
  });
});
