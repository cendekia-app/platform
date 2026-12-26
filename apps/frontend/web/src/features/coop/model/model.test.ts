import type { CoopOrder, CoopProduct } from "@cendekia/api-client/coop";
import { m } from "@cendekia/i18n/messages";
import { describe, expect, it } from "vitest";

import { firstLines, linesFrom, newFund, partsOf, percentText, permilleOf } from "./division";
import { basketOf, countOf, emptyBasket, goodsOf, linesOf, totalOf, withPieces } from "./order";

const batik: CoopProduct = {
  id: "batik",
  name: "Batik",
  kind: "uniform",
  about: "",
  version: 1,
  variants: [
    { id: "s", label: "S", price: 80_000, quantity: 2, worth: 100_000 },
    { id: "l", label: "L", price: 90_000, quantity: 0, worth: 0 },
  ],
};
const goods = goodsOf([batik]);
const small = goods[0]!;

describe("a sale", () => {
  it("never holds more than lies on the shelf", () => {
    const basket = withPieces(emptyBasket, small, 5);
    expect(basket.pieces).toEqual({ s: 2 });
    expect(withPieces(emptyBasket, goods[1]!, 1).pieces).toEqual({});
    expect(withPieces(basket, small, 0).pieces).toEqual({});
    expect(countOf(basket)).toBe(2);
    expect(totalOf(goods, basket)).toBe(160_000);
  });
  it("keeps the price an order was placed at", () => {
    const order = {
      id: "o1",
      lines: [{ variantId: "s", name: "Batik S", price: 75_000, quantity: 1 }],
    } as CoopOrder;
    const basket = basketOf(order);
    expect(basket.order).toBe("o1");
    expect(linesOf(goods, basket)[0]).toMatchObject({ price: 75_000, quantity: 1 });
    expect(totalOf(goods, withPieces(basket, small, 2))).toBe(150_000);
  });
});

describe("the division of the profit", () => {
  it("reads percentages as they are written in Indonesia", () => {
    expect([permilleOf("7,5"), permilleOf("25"), permilleOf("0.5"), permilleOf("100")]).toEqual([
      75, 250, 5, 1000,
    ]);
    expect([permilleOf("7,55"), permilleOf("a"), permilleOf("")]).toEqual([
      undefined,
      undefined,
      undefined,
    ]);
    expect([percentText(75), percentText(250)]).toEqual(["7,5", "25"]);
  });
  it("sends the lines that have a percentage, and only when they add up to 100", () => {
    const [reserve, savings, ...rest] = firstLines();
    const lines = [{ ...reserve!, percent: "62,5" }, { ...savings!, percent: "37,5" }, ...rest];
    expect(partsOf(lines)).toEqual([
      { kind: "fund", name: m.cps_part_reserve(), permille: 625 },
      { kind: "savings", name: m.cps_part_savings(), permille: 375 },
    ]);
    expect(() => partsOf([{ ...reserve!, percent: "99,5" }])).toThrow(
      m.cps_part_sum({ sum: "99,5" }),
    );
    expect(() => partsOf([...lines, { ...newFund(), percent: "1" }])).toThrow(m.cps_part_no_name());
    expect(() => partsOf([{ ...reserve!, percent: "1,25" }])).toThrow(
      m.cps_part_bad({ name: m.cps_part_reserve() }),
    );
  });
  it("shows what was prepared before", () => {
    const [part] = linesFrom([{ kind: "fund", name: "Dana sosial", permille: 25, amount: 100 }]);
    expect(part).toMatchObject({ kind: "fund", name: "Dana sosial", percent: "2,5" });
  });
});
