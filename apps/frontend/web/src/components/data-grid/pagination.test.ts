import { describe, expect, it } from "vitest";

import { pageWindow } from "./pagination";

describe("pageWindow", () => {
  it("lists every page when there are five or fewer", () => {
    expect(pageWindow(2, 4)).toEqual([1, 2, 3, 4]);
  });

  it("keeps the current page in view, with gaps on either side", () => {
    expect(pageWindow(1, 7)).toEqual([1, 2, 3, -2, 7]);
    expect(pageWindow(4, 7)).toEqual([1, -1, 4, -2, 7]);
    expect(pageWindow(6, 7)).toEqual([1, -1, 5, 6, 7]);
  });
});
