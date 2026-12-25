import type { Grant, GrantItem, GrantLimit, GrantRecord } from "@cendekia/api-client/quality";
import { describe, expect, it } from "vitest";

import {
  bookTable,
  itemSum,
  itemTotal,
  limitText,
  moved,
  nextStage,
  openingGrant,
  planTable,
  planWith,
  planWithout,
  recordDays,
  reportState,
  spendingRoom,
} from "./grant";

const today = "2027-02-12";
const item = (id: string, rest: Partial<GrantItem> = {}): GrantItem => ({
  id,
  component: "library",
  name: `Kebutuhan ${id}`,
  books: true,
  quantity: 2,
  unit: "rim",
  price: 50_000,
  firstMonth: 1,
  lastMonth: 1,
  total: 100_000,
  spent: 0,
  used: false,
  ...rest,
});
const record = (id: string, rest: Partial<GrantRecord> = {}): GrantRecord => ({
  id,
  day: today,
  amount: 1_000_000,
  stage: 1,
  cash: false,
  party: "",
  proof: "",
  reason: "",
  balance: 1_000_000,
  ...rest,
});
const grant: Grant = {
  id: "g1",
  title: "BOS Reguler",
  programme: "regular",
  year: 2027,
  stateSchool: false,
  granted: 2_000_000,
  carried: 0,
  approved: true,
  reason: "",
  source: "",
  components: [
    { code: "library", name: "Perpustakaan dan buku", example: "" },
    { code: "honor", name: "Pembayaran honor", example: "" },
  ],
  items: [item("b", { component: "honor" }), item("a")],
  limits: [],
  records: [
    record("r1"),
    record("r2", {
      stage: 0,
      itemId: "a",
      amount: 40_000,
      cash: true,
      party: "Toko",
      proof: "7",
      balance: 960_000,
    }),
  ],
  reports: [],
  totals: { planned: 200_000, received: 1_000_000, spent: 40_000, left: 960_000 },
  today,
  version: 1,
};
/** Rupiah is written with a space that does not break. */
const plain = (text?: string) => text?.replaceAll(/\s/gu, " ");

describe("grant plan", () => {
  it("opens the grant asked for, else the newest that has begun", () => {
    const heads = [2028, 2027, 2026].map((year) =>
      Object.assign({}, grant, { id: String(year), year }),
    );
    expect(openingGrant(heads, "2026", today)?.id).toBe("2026");
    expect(openingGrant(heads, "gone", today)?.id).toBe("2027");
    expect(openingGrant(heads.slice(0, 1), null, today)?.id).toBe("2028");
    expect(openingGrant([], null, today)).toBeUndefined();
  });

  it("counts an item for each of its months", () => {
    const yearly = item("a", { lastMonth: 12 });
    expect(itemTotal(yearly)).toBe(1_200_000);
    expect(plain(itemSum(yearly))).toBe("2 rim × Rp 50.000 × 12 bulan, Jan–Des");
    expect(plain(itemSum(item("a")))).toBe("2 rim × Rp 50.000, Januari");
  });

  it("changes one item, sends the others back and leaves out what the server counts", () => {
    const { total: _t, spent: _s, used: _u, ...form } = item("a", { name: "Buku" });
    const changed = planWith(grant.items, form);
    expect(changed.map(({ id, name }) => [id, name])).toEqual([
      ["b", "Kebutuhan b"],
      ["a", "Buku"],
    ]);
    expect(changed.some((one) => "total" in one || "spent" in one || "used" in one)).toBe(false);
    const { id: _id, ...fresh } = form;
    expect(planWith(grant.items, fresh)).toHaveLength(3);
    expect(planWithout(grant.items, "b").map(({ id }) => id)).toEqual(["a"]);
  });

  it("says what is missing, too much or still free of a limit", () => {
    const books: GrantLimit = {
      use: "books",
      atLeast: true,
      percent: 10,
      bound: 200_000,
      planned: 150_000,
      spent: 200_000,
      broken: true,
    };
    const honor: GrantLimit = { ...books, use: "honor", atLeast: false, percent: 40 };
    expect(plain(limitText(books, "planned").text)).toBe(
      "Kurang Rp 50.000 dari paling sedikit Rp 200.000 (10%)",
    );
    expect(limitText(books, "spent").broken).toBe(false);
    expect(plain(limitText(honor, "planned").text)).toBe(
      "Masih boleh Rp 50.000 dari paling banyak Rp 200.000 (40%)",
    );
    expect(limitText({ ...honor, planned: 200_001 }, "planned")).toMatchObject({
      broken: true,
      share: 100,
    });
    expect(limitText({ ...honor, bound: 0, planned: 0 }, "planned").share).toBe(0);
  });

  it("exports the plan in the order of the regulation", () => {
    const { header, rows } = planTable(grant);
    expect(rows.map(([component]) => component)).toEqual([
      "Perpustakaan dan buku",
      "Pembayaran honor",
    ]);
    expect(rows.every((row) => row.length === header.length)).toBe(true);
  });
});

describe("cash book", () => {
  it("turns the sign of spending and of what cancels it", () => {
    expect(grant.records.map(moved)).toEqual([1_000_000, -40_000]);
    expect(moved(record("r3", { itemId: "a", amount: -40_000, reverses: "r2" }))).toBe(40_000);
    const { header, rows } = bookTable(grant);
    expect(rows.every((row) => row.length === header.length)).toBe(true);
    expect(rows[1]?.slice(3)).toEqual([
      "Perpustakaan dan buku",
      "Toko",
      "Tunai",
      0,
      40_000,
      960_000,
    ]);
  });

  it("keeps spending inside the item and the balance", () => {
    const one = item("a", { spent: 40_000 });
    expect(spendingRoom(grant, one, 60_000).fits).toBe(true);
    expect(plain(spendingRoom(grant, one, 60_001).text)).toBe("Melebihi sisa rencana Rp 60.000");
    const poor = { totals: { ...grant.totals, left: 10_000 } };
    expect(plain(spendingRoom(poor, one, 20_000).text)).toBe("Melebihi saldo Rp 10.000");
  });

  it("offers the days of the year of the grant that have come", () => {
    expect(recordDays(grant)).toEqual({ min: "2027-01-01", max: today, start: today });
    expect(recordDays({ year: 2026, today }).max).toBe("2026-12-31");
  });

  it("proposes the payment that comes next", () => {
    expect(nextStage({ programme: "regular", records: [] })).toBe("1");
    expect(nextStage(grant)).toBe("2");
    // A cancelled first payment is still to come.
    expect(
      nextStage({
        programme: "regular",
        records: [record("r1", { reversedBy: "r2" }), record("r2", { reverses: "r1" })],
      }),
    ).toBe("1");
    expect(nextStage({ programme: "performance", records: [] })).toBe("0");
  });

  it("says what a report costs or asks", () => {
    const report = { stage: "half", dueOn: "2027-07-31", cut: 0, lost: false, toSpend: 0 } as const;
    expect(reportState(report)).toMatchObject({ done: false, warning: undefined });
    expect(plain(reportState({ ...report, toSpend: 500_000 }).warning)).toContain("Rp 500.000");
    expect(reportState({ ...report, cut: 2 }).warning).toContain("dipotong 2%");
    expect(reportState({ ...report, cut: 2, sentOn: "2027-08-02" })).toMatchObject({
      done: true,
      warning: "Dana tahap berikutnya dipotong 2%",
    });
    expect(reportState({ ...report, lost: true }).warning).toBe("Dana tahap berikutnya tidak cair");
  });
});
