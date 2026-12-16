import { describe, expect, it, vi } from "vitest";

import { createDemoOfflineDepositQueue } from "./offline-deposit-queue";

const scope = { scenario: "fixture-2026", actor: "demo-staff-a", unit: "demo-unit-a" };
const key = "10000000-0000-4000-8000-000000000001";
const wrongId = "10000000-0000-4000-8000-000000000002";
const form = {
  lines: Array.from({ length: 30 }, (_, index) => ({
    accountId: `20000000-0000-4000-8000-${String(index + 1).padStart(12, "0")}`,
    amount: 10_000 + index,
  })),
};
const accounts = new Set(form.lines.map((line) => line.accountId));
const now = () => 1_800_000_000_000;
type StoragePort = Pick<Storage, "getItem" | "setItem" | "removeItem">;

function storageFixture() {
  const values = new Map<string, string>();
  const storage: StoragePort = {
    getItem: (name) => values.get(name) ?? null,
    setItem: (name, value) => void values.set(name, value),
    removeItem: (name) => void values.delete(name),
  };
  return { storage, values };
}

describe("synthetic offline deposit intent", () => {
  it("restores exactly 30 queued lines and the original key in the same scope, then claims it once", () => {
    const { storage } = storageFixture();
    const submit = vi.fn<(intent: { key: string; form: typeof form }) => void>();
    const tab = createDemoOfflineDepositQueue({ storage, scope, accounts, now });
    expect(tab.inspect()).toBe("empty");
    expect(tab.queue(key, form)).toBe(true);
    expect(tab.inspect()).toBe("queued");
    expect(submit).not.toHaveBeenCalled();

    const otherUnit = createDemoOfflineDepositQueue({
      storage,
      scope: { ...scope, unit: "demo-unit-b" },
      accounts,
      now,
    });
    const otherActor = createDemoOfflineDepositQueue({
      storage,
      scope: { ...scope, actor: "demo-staff-b" },
      accounts,
      now,
    });
    expect(otherUnit.queued()).toBeNull();
    expect(otherActor.queued()).toBeNull();
    expect(otherUnit.claim()).toBeNull();
    expect(otherActor.claim()).toBeNull();

    const reload = createDemoOfflineDepositQueue({ storage, scope, accounts, now });
    expect(reload.queued()).toEqual({ key, form });
    expect(reload.settle({ key, claimId: wrongId })).toBe(false);
    const claimed = reload.claim();
    expect(claimed).toMatchObject({ key, form, claimId: expect.any(String) });
    if (claimed) submit({ key: claimed.key, form: claimed.form });
    expect(tab.claim()).toBeNull();
    expect(reload.settle(claimed!)).toBe(true);
    expect(reload.queued()).toBeNull();
    expect(submit).toHaveBeenCalledExactlyOnceWith({ key, form });
  });

  it("does not let an old acknowledgment clear a later claim that reused the request key", () => {
    const { storage } = storageFixture();
    const tab = createDemoOfflineDepositQueue({ storage, scope, accounts, now });
    expect(tab.queue(key, form)).toBe(true);
    const first = tab.claim();
    expect(first).not.toBeNull();
    const acknowledgeFirst = () => tab.settle(first!);
    expect(acknowledgeFirst()).toBe(true);

    const nextForm = { lines: form.lines.map((line) => ({ ...line, amount: line.amount + 1 })) };
    expect(tab.queue(key, nextForm)).toBe(true);
    const second = tab.claim();
    expect(second).toMatchObject({ key, form: nextForm });

    expect(acknowledgeFirst()).toBe(false);
    expect(tab.inspect()).toBe("dispatching");
    expect(tab.settle(second!)).toBe(true);
    expect(tab.inspect()).toBe("empty");
  });

  it("reports storage that cannot be read without pretending the queue is empty", () => {
    const tab = createDemoOfflineDepositQueue({
      storage: {
        ...storageFixture().storage,
        getItem: () => {
          throw new Error("read denied");
        },
      },
      scope,
      accounts,
      now,
    });
    expect(tab.inspect()).toBe("unavailable");
    expect(tab.queue(key, form)).toBe(false);
    expect(tab.claim()).toBeNull();
  });

  it("does not auto-replay an intent once dispatch began, even after reloading", () => {
    const { storage } = storageFixture();
    const tab = createDemoOfflineDepositQueue({ storage, scope, accounts, now });
    expect(tab.queue(key, form)).toBe(true);
    expect(tab.claim()).toMatchObject({ key, form, claimId: expect.any(String) });
    const reload = createDemoOfflineDepositQueue({ storage, scope, accounts, now });
    expect(reload.inspect()).toBe("dispatching");
    expect(reload.queued()).toBeNull();
    expect(reload.claim()).toBeNull();
    expect(reload.queue(key, form)).toBe(false);
  });

  it("keeps queued and claimed v1 entries readable by a reverted adapter", () => {
    const { storage, values } = storageFixture();
    const tab = createDemoOfflineDepositQueue({
      storage,
      scope,
      accounts,
      now,
      runtime: { id: "30000000-0000-4000-8000-000000000001", mayRetire: () => false },
    });
    expect(tab.queue(key, form)).toBe(true);
    const marker = [...values.keys()].find((name) =>
      name.includes("cendekia:demo-queued-deposit:v1"),
    )!;
    const v1 = { scope, key, form, phase: "queued", savedAt: now() };
    expect(JSON.parse(values.get(marker)!)).toEqual(v1);

    const claim = tab.claim();
    expect(claim).not.toBeNull();
    expect(JSON.parse(values.get(marker)!)).toEqual({
      ...v1,
      phase: "dispatching",
      claimId: claim?.claimId,
    });
    expect(tab.claim()).toBeNull();
  });

  it("does not dispatch when writing either companion or v1 marker fails", () => {
    const fixture = storageFixture();
    let deny: "companion" | "entry" | null = "companion";
    const tab = createDemoOfflineDepositQueue({
      storage: {
        ...fixture.storage,
        setItem(name, value) {
          const part = name.includes("demo-queued-deposit-metadata") ? "companion" : "entry";
          if (part === deny) throw new Error("test write denied");
          fixture.storage.setItem(name, value);
        },
      },
      scope,
      accounts,
      now,
      runtime: { id: "30000000-0000-4000-8000-000000000001", mayRetire: () => false },
    });
    expect(tab.queue(key, form)).toBe(false);
    expect(tab.inspect()).toBe("empty");
    deny = null;
    expect(tab.queue(key, form)).toBe(true);

    deny = "entry";
    expect(tab.claim()).toBeNull();
    expect(tab.inspect()).toBe("queued");
    expect(tab.queued()).toEqual({ key, form });
    expect(tab.retireOrphaned()).toBeNull();

    deny = null;
    expect(tab.claim()).toMatchObject({ key, form });
    expect(tab.inspect()).toBe("dispatching");
    expect(tab.claim()).toBeNull();
  });

  it("retires only the shown expired generation, not a later draft that reused the same key", () => {
    const { storage } = storageFixture();
    const start = now();
    const hour = 60 * 60 * 1000;
    let current = start;
    const tab = createDemoOfflineDepositQueue({ storage, scope, accounts, now: () => current });
    expect(tab.queue(key, form)).toBe(true);
    current += hour;
    expect(tab.inspect()).toBe("queued");
    expect(tab.expiredDraft()).toBeNull();
    current += 1;
    expect(tab.inspect()).toBe("expired");
    expect(tab.claim()).toBeNull();
    const discard = tab.expiredDraft();
    expect(discard?.()).toEqual({ key, form });
    expect(tab.inspect()).toBe("empty");

    current = start;
    expect(tab.queue(key, form)).toBe(true);
    current += hour + 1;
    expect(discard?.()).toBeNull();
    expect(tab.inspect()).toBe("expired");
    expect(tab.expiredDraft()?.()).toEqual({ key, form });
  });

  it("keeps the marker intact when expired draft cleanup is denied", () => {
    const fixture = storageFixture();
    const storage = {
      ...fixture.storage,
      removeItem: () => {
        throw new Error("fixture denies cleanup");
      },
    };
    let current = now();
    const tab = createDemoOfflineDepositQueue({ storage, scope, accounts, now: () => current });
    expect(tab.queue(key, form)).toBe(true);
    current += 60 * 60 * 1000 + 1;
    expect(tab.expiredDraft()?.()).toBeNull();
    expect(tab.inspect()).toBe("expired");
    expect(tab.claim()).toBeNull();
    expect(tab.queue(key, form)).toBe(false);
  });

  it("only retires an owned unknown dispatch after a verified fresh reloaded document", () => {
    const { storage, values } = storageFixture();
    const oldRun = "30000000-0000-4000-8000-000000000001";
    const newRun = "30000000-0000-4000-8000-000000000002";
    let freshReload = false;
    const make = (id: string) =>
      createDemoOfflineDepositQueue({
        storage,
        scope,
        accounts,
        now,
        runtime: { id, mayRetire: () => freshReload },
      });
    const original = make(oldRun);
    expect(original.queue(key, form)).toBe(true);
    expect(original.claim()).toMatchObject({ key, form });
    expect(original.inspect()).toBe("dispatching");
    const reopened = make(newRun);
    expect(reopened.inspect()).toBe("dispatching");
    expect(reopened.claim()).toBeNull();

    freshReload = true;
    expect(original.inspect()).toBe("dispatching");
    expect(original.retireOrphaned()).toBeNull();
    expect(reopened.inspect()).toBe("orphaned");
    expect(reopened.queued()).toBeNull();
    expect(reopened.claim()).toBeNull();
    const retire = reopened.retireOrphaned();
    freshReload = false;
    expect(retire?.()).toBe(false);
    expect(reopened.inspect()).toBe("dispatching");

    freshReload = true;
    const oldAction = reopened.retireOrphaned();
    const markerKey = [...values.keys()].find((name) =>
      name.includes("cendekia:demo-queued-deposit:v1"),
    )!;
    const marker = JSON.parse(values.get(markerKey)!) as { claimId: string; ownerRun?: string };
    const sideKey = [...values.keys()].find((name) =>
      name.includes("cendekia:demo-queued-deposit-metadata:v1"),
    )!;
    const sidecar = values.get(sideKey)!;
    values.delete(sideKey);
    expect(reopened.inspect()).toBe("dispatching");
    expect(reopened.retireOrphaned()).toBeNull();
    expect(oldAction?.()).toBe(false);

    values.set(sideKey, sidecar);
    values.set(markerKey, JSON.stringify({ ...marker, claimId: wrongId }));
    expect(oldAction?.()).toBe(false);
    expect(reopened.retireOrphaned()).toBeNull();
    const restoredCompanion = JSON.parse(sidecar) as { claim: { id: string } };
    values.set(
      sideKey,
      JSON.stringify({ ...restoredCompanion, claim: { ...restoredCompanion.claim, id: wrongId } }),
    );
    expect(reopened.retireOrphaned()?.()).toBe(true);
    expect(reopened.inspect()).toBe("empty");
    expect(reopened.claim()).toBeNull();
  });

  it("never replays or removes a dispatch marker written before receipts existed", () => {
    const { storage, values } = storageFixture();
    const tab = createDemoOfflineDepositQueue({ storage, scope, accounts, now });
    expect(tab.queue(key, form)).toBe(true);
    const recordKey = [...values.keys()].find((name) =>
      name.includes("cendekia:demo-queued-deposit:v1"),
    )!;
    storage.setItem(
      recordKey,
      JSON.stringify({ scope, key, form, savedAt: now(), phase: "dispatching" }),
    );
    const reload = createDemoOfflineDepositQueue({ storage, scope, accounts, now });
    expect(reload.inspect()).toBe("dispatching");
    expect(reload.expiredDraft()).toBeNull();
    expect(reload.claim()).toBeNull();
    expect(reload.settle({ key, claimId: wrongId })).toBe(false);
    expect(reload.queue(key, form)).toBe(false);
  });

  it("clears only the exact known confirmation even after expiry or an account change", () => {
    const { storage } = storageFixture();
    const tab = createDemoOfflineDepositQueue({ storage, scope, accounts, now });
    expect(tab.queue(key, form)).toBe(true);
    const claim = tab.claim();
    expect(claim).toMatchObject({ key, form, claimId: expect.any(String) });

    const later = createDemoOfflineDepositQueue({
      storage,
      scope,
      accounts: new Set(),
      now: () => now() + 2 * 60 * 60 * 1000,
    });
    const unrelated = createDemoOfflineDepositQueue({
      storage,
      scope: { ...scope, actor: "actor-b" },
      accounts,
      now,
    });
    expect(later.claim()).toBeNull();
    expect(unrelated.settle(claim!)).toBe(false);
    expect(later.settle({ ...claim!, key: wrongId })).toBe(false);
    expect(later.settle(claim!)).toBe(true);
    expect(tab.queue(key, form)).toBe(true);
  });

  it("does not claim without writing its marker or requeue when confirming cannot clear it", () => {
    const { storage } = storageFixture();
    const tab = createDemoOfflineDepositQueue({ storage, scope, accounts, now });
    expect(tab.queue(key, form)).toBe(true);
    const blocked = createDemoOfflineDepositQueue({
      storage: {
        ...storage,
        setItem: () => {
          throw new Error("write denied");
        },
      },
      scope,
      accounts,
      now,
    });
    expect(blocked.claim()).toBeNull();
    expect(tab.queued()).toEqual({ key, form });
    const claim = tab.claim();
    expect(claim).toMatchObject({ key, form, claimId: expect.any(String) });
    const cannotRemove = createDemoOfflineDepositQueue({
      storage: {
        ...storage,
        removeItem: () => {
          throw new Error("remove denied");
        },
      },
      scope,
      accounts,
      now,
    });
    expect(cannotRemove.settle(claim!)).toBe(false);
    expect(tab.claim()).toBeNull();
    expect(tab.queue(key, form)).toBe(false);
  });

  it("requires a matching stored scope and drops eligibility if the account list changed", () => {
    const { storage, values } = storageFixture();
    const tab = createDemoOfflineDepositQueue({ storage, scope, accounts, now });
    expect(tab.queue(key, form)).toBe(true);
    const reducedAccounts = new Set(form.lines.slice(1).map((line) => line.accountId));
    const changed = createDemoOfflineDepositQueue({
      storage,
      scope,
      accounts: reducedAccounts,
      now,
    });
    expect(changed.queued()).toBeNull();
    expect(changed.claim()).toBeNull();
    expect(tab.queued()).toEqual({ key, form });

    const recordKey = [...values.keys()].find((name) =>
      name.includes("cendekia:demo-queued-deposit:v1"),
    )!;
    const record: unknown = JSON.parse(values.get(recordKey)!);
    expect(record).toMatchObject({ scope });
    const other = { ...scope, unit: "demo-unit-b" };
    const wrongKey = JSON.stringify([
      "cendekia:demo-queued-deposit:v1",
      other.scenario,
      other.actor,
      other.unit,
    ]);
    values.set(wrongKey, JSON.stringify(record));
    const foreign = createDemoOfflineDepositQueue({ storage, scope: other, accounts, now });
    expect(foreign.queued()).toBeNull();
    expect(foreign.claim()).toBeNull();
    expect(tab.queued()).toEqual({ key, form });
  });

  it("rejects unknown accounts, expired inputs, corrupt bytes and a denied write", () => {
    const { storage, values } = storageFixture();
    const tab = createDemoOfflineDepositQueue({ storage, scope, accounts, now });
    const foreignForm = {
      lines: [{ accountId: "20000000-0000-4000-8000-999999999999", amount: 10_000 }],
    };
    expect(tab.queue(key, foreignForm)).toBe(false);
    expect(tab.queue(key, { ...form, note: "Synthetic note must not persist" })).toBe(false);
    expect(tab.queue(key, form)).toBe(true);
    const stale = createDemoOfflineDepositQueue({
      storage,
      scope,
      accounts,
      now: () => now() + 2 * 60 * 60 * 1000,
    });
    expect(stale.inspect()).toBe("expired");
    expect(stale.claim()).toBeNull();
    for (const name of values.keys()) values.set(name, "{broken");
    expect(tab.inspect()).toBe("blocked");
    expect(tab.claim()).toBeNull();
    expect(tab.queue(key, form)).toBe(false);
    const denied = createDemoOfflineDepositQueue({
      storage: {
        ...storageFixture().storage,
        setItem() {
          throw new Error("denied");
        },
      },
      scope,
      accounts,
      now,
    });
    expect(denied.queue(key, form)).toBe(false);
    expect(denied.claim()).toBeNull();
  });
});
