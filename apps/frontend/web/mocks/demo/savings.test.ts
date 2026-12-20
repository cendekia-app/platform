import { ApiError } from "@cendekia/api-client";
import { describe, expect, it } from "vitest";

import { accountsOf, balanceOf, recordCollectiveDeposit, reverseEntry } from "./savings";
import { scenario } from "./scenario";
import { createDemoStore } from "./store";

let n = 0;
const newId = () => `id-${++n}`;
const store = () => createDemoStore(scenario.tenants[0]!);
const seeded = store().read();
// Bina Bangsa: Tabungan is on in its TK and its SD.
const [tk, sd] = seeded.units;
const tkAccount = accountsOf(seeded, tk!.id)[0]!.id;
const sdAccount = accountsOf(seeded, sd!.id)[0]!.id;
const deposit = (lines: { accountId: string; amount: number }[], key = `k-${++n}`) =>
  recordCollectiveDeposit(seeded, tk!.id, { lines }, key, newId);
const afterMidnightInJakarta = () => new Date("2026-12-20T17:30:00Z");
const refusal = (reason: string) => new ApiError(422, "Setoran belum bisa dicatat", reason);

describe("demo savings", () => {
  it("shows a deposit and its correction as two lines, and reset restores the seed (AC-011)", () => {
    const demo = store();
    demo.write(deposit([{ accountId: tkAccount, amount: 25_000 }]).data);
    const line = demo.read().ledger.at(-1)!;
    demo.write(reverseEntry(demo.read(), line.id, newId));

    expect(demo.read().ledger.slice(-2)).toEqual([
      { id: line.id, accountId: tkAccount, amount: 25_000, reverses: null },
      { id: expect.any(String), accountId: tkAccount, amount: -25_000, reverses: line.id },
    ]);
    const lines = demo.read().ledger.filter((e) => e.accountId === tkAccount);
    expect(balanceOf(demo.read(), tkAccount)).toBe(lines.reduce((sum, e) => sum + e.amount, 0));
    expect(balanceOf(demo.read(), tkAccount)).toBe(balanceOf(seeded, tkAccount));

    demo.reset();
    expect(demo.read()).toEqual(seeded);
  });

  it("refuses to edit or delete a recorded line, leaving the line and the balance as they were (AC-017)", () => {
    const { data } = deposit([{ accountId: tkAccount, amount: 25_000 }]);
    const line = data.ledger.at(-1)!;
    const balance = balanceOf(data, tkAccount);

    expect(() => Object.assign(line, { amount: 1 })).toThrow(TypeError);
    expect(() => (data.ledger as unknown[]).pop()).toThrow(TypeError);
    expect(() => (data.ledger as unknown[]).splice(0, 1)).toThrow(TypeError);
    expect(data.ledger.at(-1)).toEqual({ ...line, amount: 25_000 });
    expect(balanceOf(data, tkAccount)).toBe(balance);
  });

  it("records a deposit once per idempotency key", () => {
    const lines = [{ accountId: tkAccount, amount: 5_000 }];
    const first = deposit(lines, "same");
    const retry = recordCollectiveDeposit(first.data, tk!.id, { lines }, "same", newId);
    expect(retry.deposit).toEqual(first.deposit);
    expect(retry.data.ledger).toHaveLength(first.data.ledger.length);
    expect(first.deposit).toMatchObject({ total: 5_000, count: 1 });
  });

  it("scopes the same deposit key independently to each unit", () => {
    const first = deposit([{ accountId: tkAccount, amount: 5_000 }], "same");
    const second = recordCollectiveDeposit(
      first.data,
      sd!.id,
      { lines: [{ accountId: sdAccount, amount: 7_000 }] },
      "same",
      newId,
    );
    expect(second.deposit.id).not.toBe(first.deposit.id);
    expect(balanceOf(second.data, sdAccount)).toBe(balanceOf(seeded, sdAccount) + 7_000);
  });

  it.each([
    {
      name: "the same account twice",
      lines: [tkAccount, tkAccount],
      reason: "satu murid muncul dua kali dalam setoran",
    },
    {
      name: "an account of another unit",
      lines: [tkAccount, sdAccount],
      reason: "rekening tabungan tidak ditemukan",
    },
    {
      name: "an unknown account",
      lines: [tkAccount, "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69"],
      reason: "rekening tabungan tidak ditemukan",
    },
  ])("refuses $name and records none of the lines", ({ lines, reason }) => {
    expect(() => deposit(lines.map((accountId) => ({ accountId, amount: 5_000 })))).toThrow(
      refusal(reason),
    );
  });

  it("refuses to correct a line twice or to correct a correction", () => {
    const line = seeded.ledger[0]!;
    const corrected = reverseEntry(seeded, line.id, newId);
    expect(() => reverseEntry(corrected, line.id, newId)).toThrow(ApiError);
    expect(() => reverseEntry(corrected, corrected.ledger.at(-1)!.id, newId)).toThrow(ApiError);
  });

  it("lists only the unit's accounts, with student, NIS and class group", () => {
    const accounts = accountsOf(seeded, tk!.id);
    const tkStudents = seeded.students.filter((s) => s.unitId === tk!.id);
    expect(accounts).toHaveLength(tkStudents.length);
    expect(accounts[0]).toEqual({
      id: tkAccount,
      studentName: tkStudents[0]!.fullName,
      nis: tkStudents[0]!.nis,
      classGroup: "TK A1",
    });
  });

  it("dates a deposit by the Jakarta day of the clock, also just after midnight there", () => {
    // 17:30 UTC on the 20th is 00:30 on the 21st in Jakarta.
    const lines = [{ accountId: tkAccount, amount: 5_000 }];
    const { deposit: recorded } = recordCollectiveDeposit(
      seeded,
      tk!.id,
      { lines },
      "late",
      newId,
      afterMidnightInJakarta,
    );
    expect(recorded.postedOn).toBe("2026-12-21");
  });
});
