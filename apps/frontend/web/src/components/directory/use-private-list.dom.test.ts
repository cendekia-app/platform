import { act, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";

import { usePrivateList } from "./use-private-list";

beforeEach(() => vi.useFakeTimers());
afterEach(() => vi.useRealTimers());

it("searches once typing settles, and never from one character", () => {
  const { result } = renderHook(() => usePrivateList());
  const first = result.current.token;
  act(() => result.current.type("s"));
  act(() => vi.advanceTimersByTime(1000));
  expect(result.current).toMatchObject({ term: "", token: first, tooShort: true });

  act(() => result.current.type("si"));
  act(() => result.current.type("siti "));
  expect(result.current.term).toBe("");
  act(() => vi.advanceTimersByTime(300));
  expect(result.current).toMatchObject({ term: "siti", tooShort: false });
  expect(result.current.token).not.toBe(first);
  expect(result.current.token).not.toContain("siti");
});

it("starts over from the first page when the term or a filter changes", () => {
  const { result } = renderHook(() => usePrivateList());
  act(() => result.current.next("cursor-1"));
  act(() => result.current.next("cursor-2"));
  act(() => result.current.previous?.());
  expect(result.current.cursor).toBe("cursor-1");
  act(() => result.current.restart());
  expect(result.current).toMatchObject({ cursor: undefined, previous: undefined });

  act(() => result.current.next("cursor-1"));
  act(() => result.current.type("budi"));
  act(() => result.current.submit());
  expect(result.current).toMatchObject({ term: "budi", cursor: undefined });
  act(() => result.current.type(""));
  expect(result.current.term).toBe("");
});
