import { render } from "@testing-library/react";
import { createRef, type Ref, useRef } from "react";
import { describe, expect, it, vi } from "vitest";

import { mergeRefs, useMergedRefs } from "./merged-refs";

describe("mergeRefs", () => {
  it("hands the node to object refs and clears them on detach", () => {
    const a = createRef<HTMLDivElement>();
    const b = createRef<HTMLDivElement>();
    const node = document.createElement("div");
    const cleanup = mergeRefs(a, b)(node);
    expect(a.current).toBe(node);
    expect(b.current).toBe(node);
    if (typeof cleanup === "function") cleanup();
    expect(a.current).toBeNull();
    expect(b.current).toBeNull();
  });

  it("runs the cleanup a callback ref returns, instead of calling it with null", () => {
    const disconnect = vi.fn<() => void>();
    const callback = vi.fn<(node: HTMLDivElement | null) => () => void>(() => disconnect);
    const node = document.createElement("div");
    const cleanup = mergeRefs(callback, undefined)(node);
    if (typeof cleanup === "function") cleanup();
    expect(disconnect).toHaveBeenCalledOnce();
    expect(callback).toHaveBeenCalledExactlyOnceWith(node);
  });

  it("calls a callback ref without a cleanup with null on detach", () => {
    const callback = vi.fn<(node: HTMLDivElement | null) => void>();
    const node = document.createElement("div");
    const cleanup = mergeRefs(callback)(node);
    if (typeof cleanup === "function") cleanup();
    expect(callback.mock.calls).toEqual([[node], [null]]);
  });
});

function Box({ outer, label }: { outer: Ref<HTMLDivElement>; label: string }) {
  const inner = useRef<HTMLDivElement>(null);
  return <div ref={useMergedRefs(outer, inner)}>{label}</div>;
}

describe("useMergedRefs", () => {
  it("does not attach again when the component renders again with the same refs", () => {
    const disconnect = vi.fn<() => void>();
    const callback = vi.fn<(node: HTMLDivElement | null) => () => void>(() => disconnect);
    const { rerender, unmount } = render(<Box outer={callback} label="a" />);
    rerender(<Box outer={callback} label="b" />);
    expect(callback).toHaveBeenCalledOnce();
    unmount();
    expect(disconnect).toHaveBeenCalledOnce();
  });
});
