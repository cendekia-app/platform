import { ApiError } from "@cendekia/api-client";
import type { PocketPupil, StallMenuItem } from "@cendekia/api-client/canteen";
import { m } from "@cendekia/i18n/messages";
import { describe, expect, it } from "vitest";

import { FormError } from "~/api/errors";

import { amountOf, entriesOf, totalOf, withPupil } from "./batch";
import { emptyCart, linesOf, sumsOf, withQuantity } from "./cart";
import { linesFrom, menuOf, newLine } from "./menu";
import { classesOf, filterPupils, whoLeft } from "./pupils";
import { formOf, leftFor, newSale } from "./waiting-sale";

const bread: StallMenuItem = { id: "bread", name: "Roti isi", price: 5000, learning: false };
const book: StallMenuItem = { id: "book", name: "Buku tulis", price: 8000, learning: true };
const menu = [bread, book];
const buyer = { studentId: "aisyah", name: "Aisyah", className: "7A", spendable: 20_000 };
const pupil = (name: string, more: Partial<PocketPupil> = {}): PocketPupil => ({
  studentId: name.toLowerCase(),
  name,
  className: "7A",
  leftSchool: false,
  balance: 50_000,
  spentToday: 0,
  spendable: 20_000,
  ...more,
});

describe("the cart", () => {
  it("adds up the whole amount, and apart from it what counts for the limit", () => {
    let cart = withQuantity(emptyCart, "bread", 2);
    cart = { ...withQuantity(cart, "book", 1), other: 1500 };
    expect(sumsOf(menu, cart)).toEqual({ total: 19_500, counted: 11_500 });
    expect(linesOf(menu, cart).map(({ item }) => item.name)).toEqual(["Roti isi", "Buku tulis"]);
    expect(withQuantity(cart, "bread", 0).picks).toEqual({ book: 1 });
    expect(withQuantity(cart, "bread", 500).picks.bread).toBe(100);
    // An item that left the menu is not sold.
    expect(sumsOf([book], cart).total).toBe(9500);
  });
});

describe("a purchase that waits", () => {
  const cart = withQuantity(withQuantity(emptyCart, "bread", 2), "book", 1);
  const sale = newSale(menu, cart, buyer, new Date("2027-01-11T03:00:00Z"));
  it("says when it was made only once it waited", () => {
    expect(formOf(sale, false)).toEqual({
      studentId: "aisyah",
      items: [
        { itemId: "bread", quantity: 2 },
        { itemId: "book", quantity: 1 },
      ],
      otherAmount: 0,
      total: 18_000,
    });
    expect(formOf(sale, true).soldAt).toBe("2027-01-11T03:00:00.000Z");
  });
  it("takes from what the pupil can spend, unless it was refused", () => {
    expect(leftFor(buyer, [sale])).toBe(10_000);
    expect(leftFor(buyer, [sale, sale, sale])).toBe(0);
    expect(leftFor(buyer, [{ ...sale, refused: "Saldo tidak cukup" }])).toBe(20_000);
    expect(leftFor({ ...buyer, studentId: "budi" }, [sale])).toBe(20_000);
  });
});

describe("one amount for several pupils", () => {
  const pupils = [pupil("Aisyah"), pupil("Budi")];
  it("can be changed for one of them", () => {
    const amounts = { each: 10_000, own: { budi: 25_000 } };
    expect(pupils.map((one) => amountOf(amounts, one))).toEqual([10_000, 25_000]);
    expect(totalOf(pupils, amounts)).toBe(35_000);
    expect(entriesOf(pupils, amounts)).toEqual([
      { studentId: "aisyah", amount: 10_000 },
      { studentId: "budi", amount: 25_000 },
    ]);
  });
  it("names who is still without an amount", () => {
    expect(() => entriesOf(pupils, { each: 10_000, own: { budi: 0 } })).toThrow(
      m.cnt_amount_missing({ name: "Budi" }),
    );
  });
  it("names the pupil who stopped the list", () => {
    const refusal = (location?: string) =>
      new ApiError(422, "Saldo tidak cukup", undefined, undefined, [{ location }]);
    expect(withPupil(refusal("body.entries[1]"), pupils)).toEqual(
      new FormError(m.cnt_stopped_by({ name: "Budi", why: "Saldo tidak cukup" })),
    );
    expect(withPupil(refusal("body.note"), pupils)).toBeInstanceOf(ApiError);
  });
});

describe("the menu", () => {
  it("leaves out empty lines and refuses what a cashier cannot use", () => {
    const line = { ...newLine(), name: " Teh ", price: 3000 };
    expect(menuOf([...linesFrom(menu), newLine(), line]).items).toEqual([
      bread,
      book,
      { name: "Teh", price: 3000, learning: false },
    ]);
    expect(() => menuOf([{ ...line, price: 0 }])).toThrow(m.cnt_menu_no_price({ name: "Teh" }));
    expect(() => menuOf([{ ...line, name: " " }])).toThrow(m.cnt_menu_no_name());
    expect(() => menuOf([line, line])).toThrow(m.cnt_menu_twice({ name: "Teh" }));
    expect(linesFrom([])).toHaveLength(1);
  });
});

it("finds pupils by name and class, and those who left with money", () => {
  const pupils = [
    pupil("Aisyah", { className: "10A" }),
    pupil("Budi", { className: "7B" }),
    pupil("Citra", { className: "", leftSchool: true }),
  ];
  const names = (search: string, group: string) =>
    filterPupils(pupils, search, group).map(({ name }) => name);
  expect(classesOf(pupils)).toEqual(["7B", "10A"]);
  expect(names(" bud", "")).toEqual(["Budi"]);
  expect(names("", "10A")).toEqual(["Aisyah"]);
  expect(names("", whoLeft)).toEqual(["Citra"]);
});
