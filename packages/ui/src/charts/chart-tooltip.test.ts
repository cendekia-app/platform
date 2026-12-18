import { describe, expect, it } from "vitest";

import { markColor } from "./chart-tooltip";

describe("markColor", () => {
  it("keeps a stacked bar's series colour rather than its card-coloured outline", () => {
    expect(markColor({ color: "#2563eb", stroke: "#ffffff" })).toBe("#2563eb");
  });

  it("falls back to the stroke when the entry reports a gradient", () => {
    expect(markColor({ color: "url(#fade-paid)", stroke: "#0d9488" })).toBe("#0d9488");
  });
});
