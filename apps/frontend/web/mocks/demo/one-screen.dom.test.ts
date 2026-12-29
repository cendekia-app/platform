import { describe, expect, it } from "vitest";

import { server } from "../server";
import { cashHandlers } from "./cash";
import { portalHandlers } from "./portal";
import { createDemoRepositories } from "./repositories";
import { balanceOf } from "./savings";
import { savingsHandlers } from "./savings-handlers";
import { scenario } from "./scenario";
import { createDemoStore } from "./store";

const base = "http://localhost/api/v1/finance/savings";
function fixture() {
  const store = createDemoStore(scenario.tenants[0]!);
  const repos = createDemoRepositories(store);
  const unit = store.read().units.find((u) => u.modules.finance?.includes("savings"))!.id;
  const headers = { "X-Unit-ID": unit };
  server.use(
    ...portalHandlers(store),
    ...cashHandlers(store, repos.settings),
    ...savingsHandlers(store),
  );
  return { store, repos, unit, headers };
}

describe("the same savings in the portal, class and teller desk", () => {
  it("replays a deposit once and keeps the receipt and statement in the unit", async () => {
    const { store, repos, unit, headers } = fixture();
    const child = (await (await fetch("http://localhost/api/v1/access/my-children")).json())
      .items[0];
    const account = store.read().savingsAccounts.find((a) => a.studentId === child.id)!;
    const before = balanceOf(store.read(), account.id);
    const input = { accountId: account.id, amount: 5000 };
    const first = await repos.tellerDeposits.deposit(input, "once", unit);
    expect(await repos.tellerDeposits.deposit(input, "once", unit)).toEqual(first);
    await expect(
      repos.tellerDeposits.deposit({ ...input, amount: 6000 }, "once", unit),
    ).rejects.toMatchObject({ status: 422, detail: expect.stringContaining("kunci idempotensi") });
    expect((await repos.tellerDeposits.mine(unit, {})).items).toHaveLength(1);
    expect((await repos.tellerDeposits.mine("other", {})).items).toEqual([]);
    const portal = await fetch("http://localhost/api/v1/finance/family/savings", {
      headers: { "X-Child-ID": child.id },
    });
    expect(await portal.json()).toMatchObject({ balance: before + 5000 });
    const denied = await fetch("http://localhost/api/v1/finance/family/savings", {
      headers: { "X-Child-ID": "other" },
    });
    expect(denied.status).toBe(403);
    const list = await fetch(base + "/deposits", { headers });
    expect(await list.json()).toMatchObject({ items: [{ id: first.id, total: 5000 }] });
    const report = await fetch(base + "/reports/accounts/" + account.id, { headers });
    expect(await report.json()).toMatchObject({ totals: { closingBalance: before + 5000 } });
    const rows = await repos.classBalances!.listLive!(unit, null);
    expect(rows?.find((a) => a.id === account.id)).toMatchObject({
      balance: before + 5000,
      classCode: child.className,
    });
    await repos.tellerDeposits.deposit(input, "twice", unit);
    expect((await repos.tellerDeposits.mine(unit, {})).items.map((r) => r.balanceAfter)).toEqual([
      before + 10000,
      before + 5000,
    ]);
  });
  it("refuses unknown accounts, fractional amounts and unsafe additions without recording cash", async () => {
    const { store, repos, unit } = fixture();
    const accountId = (await repos.tellerDeposits.students(unit)).find(
      (row) => row.balance > 0,
    )!.accountId;
    const before = store.read();
    for (const input of [
      { accountId, amount: -1 },
      { accountId, amount: 0.5 },
      { accountId, amount: Number.MAX_SAFE_INTEGER },
      { accountId: "unknown", amount: 5000 },
    ]) {
      await expect(repos.tellerDeposits.deposit(input, "invalid", unit)).rejects.toMatchObject({
        status: 422,
      });
    }
    expect(store.read()).toBe(before);
  });
  it("hides the expected handover, rejects a stale comparison and closes the drawer once", async () => {
    const { repos, unit, headers } = fixture();
    const { accountId } = (await repos.tellerDeposits.students(unit))[0]!;
    await repos.tellerDeposits.deposit({ accountId, amount: 5000 }, "cash", unit);
    async function drawer() {
      const response = await fetch(base + "/custody-accounts", { headers });
      return (await response.json()).items.find((a: { kind: string }) => a.kind === "staff");
    }
    const url = base + "/handovers";
    const create = await fetch(url, {
      method: "POST",
      headers: { ...headers, "Idempotency-Key": "open" },
      body: JSON.stringify({ custodyAccountId: (await drawer()).id }),
    });
    const open = await create.json();
    expect(open.status).toBe("open");
    expect(open).not.toHaveProperty("expectedAmount");
    const list = await (await fetch(url, { headers })).json();
    expect(list.items).toEqual([open]);
    const compare = (version: number, amount: number) =>
      fetch(url + "/" + open.id + "/count", {
        method: "POST",
        headers: { ...headers, "Idempotency-Key": "compare", "If-Match": `"${version}"` },
        body: JSON.stringify({ countedAmount: amount }),
      });
    expect((await compare(0, 5000)).status).toBe(409);
    expect((await compare(1, 0.5)).status).toBe(409);
    const closed = await (await compare(1, 5000)).json();
    expect(closed).toMatchObject({ status: "closed", differenceAmount: 0, version: 2 });
    expect(await (await compare(1, 5000)).json()).toEqual(closed);
    expect((await compare(1, 1000)).status).toBe(409);
    expect((await drawer()).balance).toBe(0);
  });
  it("keeps the count blind, refuses a stale lock and keeps a repeated count at one attempt", async () => {
    const { headers } = fixture();
    const date = (await (await fetch(base + "/business-day", { headers })).json()).today;
    const url = base + "/day-closes";
    expect(await (await fetch(url, { headers })).json()).toEqual({ items: [] });
    const count = () =>
      fetch(url, {
        method: "POST",
        headers: { ...headers, "Idempotency-Key": "one" },
        body: JSON.stringify({
          businessDate: date,
          denominations: [{ form: "note", value: 5000, quantity: 1 }],
        }),
      });
    const first = await (await count()).json();
    expect(first).toMatchObject({ countAttempts: 1, countedAmount: 5000 });
    expect(await (await count()).json()).toMatchObject({ id: first.id, countAttempts: 1 });
    const lock = await fetch(url + "/" + first.id + "/lock", {
      method: "POST",
      headers: { ...headers, "Idempotency-Key": "two", "If-Match": '"0"' },
      body: JSON.stringify({ note: "Catatan selisih" }),
    });
    expect(lock.status).toBe(409);
  });
});
