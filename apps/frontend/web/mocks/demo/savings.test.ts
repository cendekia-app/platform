import { ApiError } from "@cendekia/api-client";
import { describe, expect, it } from "vitest";

import { balanceOf, recordCollectiveDeposit, reverseEntry } from "./savings";
import { scenario } from "./scenario";
import { createDemoStore } from "./store";

let n = 0;
const newId = () => `id-${++n}`;
const store = () => createDemoStore(scenario.tenants[0]!);
const sumOfLines = (ledger: { accountId: string; amount: number }[], accountId: string) =>
  ledger.filter((e) => e.accountId === accountId).reduce((sum, e) => sum + e.amount, 0);

describe("demo savings", () => {
  it("shows a deposit and its correction as two lines, and reset restores the seed (AC-011)", () => {
    const demo = store();
    const seeded = demo.read();
    const account = seeded.savingsAccounts[0]!.id;

    const recorded = recordCollectiveDeposit(
      seeded,
      { lines: [{ accountId: account, amount: 25_000 }] },
      "k1",
      newId,
    );
    demo.write(recorded.data);
    const line = demo.read().ledger.at(-1)!;
    demo.write(reverseEntry(demo.read(), line.id, newId));

    const lines = demo.read().ledger.slice(-2);
    expect(lines).toEqual([
      { id: line.id, accountId: account, amount: 25_000, reverses: null },
      { id: expect.any(String), accountId: account, amount: -25_000, reverses: line.id },
    ]);
    expect(balanceOf(demo.read(), account)).toBe(balanceOf(seeded, account));
    expect(balanceOf(demo.read(), account)).toBe(sumOfLines(demo.read().ledger, account));

    demo.reset();
    expect(demo.read()).toEqual(seeded);
  });

  it("records a deposit once per idempotency key", () => {
    const seeded = store().read();
    const lines = [{ accountId: seeded.savingsAccounts[0]!.id, amount: 5_000 }];
    const first = recordCollectiveDeposit(seeded, { lines }, "same", newId);
    const retry = recordCollectiveDeposit(first.data, { lines }, "same", newId);
    expect(retry.deposit).toEqual(first.deposit);
    expect(retry.data.ledger).toHaveLength(first.data.ledger.length);
    expect(first.deposit).toMatchObject({ total: 5_000, count: 1 });
  });

  it("refuses an unknown account and records none of the lines", () => {
    const seeded = store().read();
    const lines = [
      { accountId: seeded.savingsAccounts[0]!.id, amount: 5_000 },
      { accountId: "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69", amount: 5_000 },
    ];
    expect(() => recordCollectiveDeposit(seeded, { lines }, "k2", newId)).toThrow(
      new ApiError(404, "Rekening tabungan tidak ditemukan"),
    );
  });

  it("refuses to correct a line twice or to correct a correction", () => {
    const seeded = store().read();
    const line = seeded.ledger[0]!;
    const corrected = reverseEntry(seeded, line.id, newId);
    expect(() => reverseEntry(corrected, line.id, newId)).toThrow(ApiError);
    expect(() => reverseEntry(corrected, corrected.ledger.at(-1)!.id, newId)).toThrow(ApiError);
  });
});
