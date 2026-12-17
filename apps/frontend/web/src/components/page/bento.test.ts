import { describe, expect, it } from "vitest";

import { type BentoItem, packBento } from "./bento";

const card = (key: string, size: BentoItem["size"]): BentoItem => ({
  key,
  size,
  render: () => null,
});

const layout = (items: BentoItem[], columns: 2 | 12 = 12) =>
  packBento(items, columns).map((row) => row.map((c) => `${c.item.key}${c.span}`).join(" "));

describe("packBento", () => {
  it("keeps the order: wide, wide, narrow puts A alone and B with C (AC-022)", () => {
    expect(layout([card("A", "wide"), card("B", "wide"), card("C", "narrow")])).toEqual([
      "A12",
      "B8 C4",
    ]);
  });

  it("closes the gap when A or B drops out", () => {
    expect(layout([card("B", "wide"), card("C", "narrow")])).toEqual(["B8 C4"]);
    expect(layout([card("A", "wide"), card("C", "narrow")])).toEqual(["A8 C4"]);
  });

  it("widens a short row", () => {
    expect(layout([card("A", "narrow")])).toEqual(["A12"]);
    expect(layout([card("A", "narrow"), card("B", "narrow")])).toEqual(["A6 B6"]);
    expect(
      layout([card("A", "narrow"), card("B", "narrow"), card("C", "narrow"), card("D", "wide")]),
    ).toEqual(["A4 B4 C4", "D12"]);
  });

  it("pairs adjacent narrow cards at tablet width without changing desktop rows", () => {
    const narrow = ["B", "C", "D", "E"].map((label) => card(label, "narrow"));
    const items = [card("A", "wide"), ...narrow, card("F", "wide")];

    expect(layout(narrow, 2)).toEqual(["B1 C1", "D1 E1"]);
    expect(layout(items, 2)).toEqual(["A2", "B1 C1", "D1 E1", "F2"]);
    expect(layout(items)).toEqual(["A8 B4", "C4 D4 E4", "F12"]);
  });

  it("lays out nothing when no card is left", () => {
    expect(packBento([])).toEqual([]);
  });
});
