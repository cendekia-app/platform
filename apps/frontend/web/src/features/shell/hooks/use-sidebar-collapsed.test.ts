import { act, fireEvent, renderHook } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";

import { useSidebarCollapsed } from "./use-sidebar-collapsed";

describe("useSidebarCollapsed", () => {
  afterEach(() => localStorage.clear());

  it("starts open, folds with the toggle and remembers it for the next visit", () => {
    const { result, unmount } = renderHook(() => useSidebarCollapsed());
    expect(result.current.collapsed).toBe(false);
    act(() => result.current.toggle());
    expect(result.current.collapsed).toBe(true);
    unmount();
    expect(renderHook(() => useSidebarCollapsed()).result.current.collapsed).toBe(true);
  });

  it("folds and opens with Ctrl+B", () => {
    const { result } = renderHook(() => useSidebarCollapsed());
    act(() => {
      fireEvent.keyDown(document.body, { key: "b", code: "KeyB", ctrlKey: true });
    });
    expect(result.current.collapsed).toBe(true);
    act(() => {
      fireEvent.keyDown(document.body, { key: "b", code: "KeyB", ctrlKey: true });
    });
    expect(result.current.collapsed).toBe(false);
  });
});
