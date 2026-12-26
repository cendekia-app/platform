import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";
import { describe, expect, it } from "vitest";

import { FormError } from "~/api/errors";

import { amountOf, entriesOf, totalOf, withPerson } from "./batch-amounts";

describe("one amount for several people", () => {
  const people = [
    { key: "aisyah", name: "Aisyah" },
    { key: "budi", name: "Budi" },
  ];
  it("can be changed for one of them", () => {
    const amounts = { each: 10_000, own: { budi: 25_000 } };
    expect(people.map((one) => amountOf(amounts, one))).toEqual([10_000, 25_000]);
    expect(totalOf(people, amounts)).toBe(35_000);
    expect(entriesOf(people, amounts)).toEqual([
      { key: "aisyah", amount: 10_000 },
      { key: "budi", amount: 25_000 },
    ]);
  });
  it("names who is still without an amount", () => {
    expect(() => entriesOf(people, { each: 10_000, own: { budi: 0 } })).toThrow(
      m.cnt_amount_missing({ name: "Budi" }),
    );
  });
  it("names the person who stopped the list", () => {
    const refusal = (location?: string) =>
      new ApiError(422, "Saldo tidak cukup", undefined, undefined, [{ location }]);
    expect(withPerson(refusal("body.entries[1]"), people)).toEqual(
      new FormError(m.cnt_stopped_by({ name: "Budi", why: "Saldo tidak cukup" })),
    );
    expect(withPerson(refusal("body.note"), people)).toBeInstanceOf(ApiError);
  });
});
