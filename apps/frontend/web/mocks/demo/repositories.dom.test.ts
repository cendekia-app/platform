import { configureApi } from "@cendekia/api-client";
import { afterEach, describe, expect, it, vi } from "vitest";

import { createDemoRepositories } from "./repositories";
import { accountsOf, balanceOf } from "./savings";
import { scenario } from "./scenario";
import { createDemoStore } from "./store";

afterEach(() => configureApi({ getUnitId: () => null }));

describe("demo repositories", () => {
  it("records a deposit in the unit it was made for, whatever unit is active when it runs", async () => {
    const store = createDemoStore(scenario.tenants[0]!);
    const [tk, sd] = store.read().units;
    const account = accountsOf(store.read(), tk!.id)[0]!.id;
    const before = balanceOf(store.read(), account);
    configureApi({ getUnitId: () => sd!.id });

    await createDemoRepositories(store).savings.recordCollectiveDeposit(
      { lines: [{ accountId: account, amount: 5_000 }] },
      "key-1",
      tk!.id,
    );

    expect(balanceOf(store.read(), account)).toBe(before + 5_000);
  });

  it("replays only the original deposit without writing the store again (0001 AC-016)", async () => {
    const store = createDemoStore(scenario.tenants[0]!);
    const unit = store.read().units[0]!.id;
    const [a, b, c] = accountsOf(store.read(), unit);
    const lines = [
      { accountId: a!.id, amount: 5_000 },
      { accountId: b!.id, amount: 7_000 },
    ];
    let ids = 0;
    const { savings } = createDemoRepositories(store, () => `id-${++ids}`);
    const send = (body: typeof lines, note = "") =>
      savings.recordCollectiveDeposit({ lines: body, note }, "same", unit);
    const first = await savings.recordCollectiveDeposit({ lines }, "same", unit);
    const recorded = store.read();
    const allocated = ids;
    const changed = vi.fn<() => void>();
    store.subscribe(changed);

    // Editing the caller's copy must not change the deposit bound to the key.
    const original = lines.map((line) => ({ ...line }));
    lines[0]!.amount = 7_000;
    const conflict = {
      name: "ApiError",
      status: 422,
      type: "about:blank",
      title: "Setoran belum bisa dicatat",
      detail: "record deposit: kunci idempotensi sudah dipakai untuk setoran lain",
    };
    await expect(send(lines)).rejects.toMatchObject(conflict);
    await expect(send(original, "Senin")).rejects.toMatchObject(conflict);
    await expect(send([original[0]!, { accountId: c!.id, amount: 7_000 }])).rejects.toMatchObject(
      conflict,
    );
    // Same count and total, but the amounts went to different accounts.
    lines[1]!.amount = 5_000;
    await expect(send(lines)).rejects.toMatchObject(conflict);
    await expect(send(original.toReversed())).resolves.toEqual(first);
    expect(ids).toBe(allocated);
    expect(store.read()).toBe(recorded);
    expect(changed).not.toHaveBeenCalled();
  });
});

it("retains a separate purpose catalog and deduction desk for each unit", () => {
  const repositories = createDemoRepositories(createDemoStore(scenario.tenants[0]!));
  const first = repositories.savingsDesk!("unit-a");
  first.purposes.propose({ name: "Alat tulis", proposer: "Staff" });
  const id = first.deductions.list()[0]!.id;
  first.deductions.cancel(id, "Duplicate");
  expect(repositories.savingsDesk!("unit-a").purposes.list()[0]?.name).toBe("Alat tulis");
  expect(repositories.savingsDesk!("unit-a").deductions.list()[0]?.status).toBe("cancelled");
  expect(repositories.savingsDesk!("unit-b").deductions.list()[0]?.status).toBe("pending");
  expect(repositories.savingsDesk!("unit-b").purposes.list()[0]?.name).toBe("Buku paket semester");
});
