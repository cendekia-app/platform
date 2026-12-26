import { describe, expect, it } from "vitest";

import { packBento, statGrid, type BentoItem } from "./bento";

const item = (key: string, size: "wide" | "narrow"): BentoItem => ({
  key,
  size,
  render: () => key,
});

describe("packBento", () => {
  it("packs wide and narrow cards into full 12-column rows first-fit", () => {
    const rows = packBento([
      item("a", "wide"),
      item("b", "wide"),
      item("c", "narrow"),
      item("d", "narrow"),
    ]);

    expect(rows.map((r) => r.map((c) => [c.item.key, c.span]))).toEqual([
      [
        ["a", 8],
        ["c", 4],
      ],
      [
        ["b", 8],
        ["d", 4],
      ],
    ]);
  });

  it("widens cards when a row ends short of 12 columns", () => {
    const soloWide = packBento([item("a", "wide")]);
    expect(soloWide.map((r) => r.map((c) => c.span))).toEqual([[12]]);

    const pairNarrow = packBento([item("a", "narrow"), item("b", "narrow")]);
    expect(pairNarrow.map((r) => r.map((c) => c.span))).toEqual([[6, 6]]);
  });

  it("handles empty inputs", () => {
    expect(packBento([])).toEqual([]);
  });
});

describe("statGrid", () => {
  it("clamps counts into valid responsive grid tracks", () => {
    expect(statGrid(0)).toContain("grid-cols-1");
    expect(statGrid(3)).toContain("@xl:grid-cols-3");
    expect(statGrid(4)).toContain("@5xl:grid-cols-4");
    expect(statGrid(99)).toContain("@5xl:grid-cols-4");
  });
});
