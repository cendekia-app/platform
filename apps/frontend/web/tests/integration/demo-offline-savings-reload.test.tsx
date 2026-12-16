import { m } from "@cendekia/i18n/messages";
import { onlineManager, type QueryClient } from "@tanstack/react-query";
import { act, fireEvent, screen, waitFor } from "@testing-library/react";
import { expect, it, vi } from "vitest";

import type { Repositories } from "~/api/repositories";

import { createDemoRepositories } from "../../mocks/demo/repositories";
import { accountsOf, balanceOf } from "../../mocks/demo/savings";
import { scenario } from "../../mocks/demo/scenario";
import { createDemoStore } from "../../mocks/demo/store";
import { renderApp } from "../render-app";

// Only the fake in-memory repository can read while the application's connectivity signal is offline.
const demoReads = (client: QueryClient) =>
  client.setDefaultOptions({
    queries: { retry: false, networkMode: "always" },
  });

const mount = (unitId: string, repositories: Repositories) =>
  renderApp(`/finance/savings?unit=${unitId}`, repositories, demoReads);

it("recovers a never-dispatched demo deposit after remount and sends once only in its original unit", async () => {
  const tenant = scenario.tenants[0]!;
  const sample = createDemoStore(tenant).read();
  const [primary, secondary] = sample.units.filter((unit) =>
    unit.modules.finance?.includes("savings"),
  );
  const account = accountsOf(sample, primary!.id)[0]!.id;
  const form = { lines: [{ accountId: account, amount: 10_000 }] };
  const values = new Map<string, string>();
  const setup = {
    storage: {
      getItem: (key: string) => values.get(key) ?? null,
      setItem: (key: string, value: string) => void values.set(key, value),
      removeItem: (key: string) => void values.delete(key),
    },
    namespace: { scenario: "reloaded-demo", actor: "demo-staff-a" },
  };
  const spy = vi.fn<Repositories["savings"]["recordCollectiveDeposit"]>();
  const fixture = () => {
    const store = createDemoStore(tenant);
    const demo = createDemoRepositories(store, undefined, undefined, setup);
    const repositories = {
      ...demo,
      savings: {
        ...demo.savings,
        recordCollectiveDeposit: (...args: Parameters<typeof spy>) => {
          void spy(...args);
          return demo.savings.recordCollectiveDeposit(...args);
        },
      },
    };
    return { store, repositories };
  };
  const originalOnline = onlineManager.isOnline();

  try {
    const first = fixture();
    const original = mount(primary!.id, first.repositories);
    const amount = await screen.findByLabelText(m.deposit_amount());
    act(() => onlineManager.setOnline(false));
    fireEvent.change(screen.getByLabelText(m.deposit_account()), { target: { value: account } });
    fireEvent.change(amount, { target: { value: "10000" } });
    fireEvent.click(screen.getByRole("button", { name: m.deposit_submit() }));

    expect(await screen.findByText(m.deposit_demo_offline_saved())).toHaveRole("status");
    const queued = first.repositories.savings.offlineIntentsFor?.(primary!.id)?.queued();
    expect(queued).toEqual({ key: expect.stringMatching(/^[0-9a-f-]{36}$/), form });
    expect(spy).not.toHaveBeenCalled();
    original.unmount();
    original.client.clear();

    const other = fixture();
    const elsewhere = mount(secondary!.id, other.repositories);
    expect(await screen.findByLabelText(m.deposit_amount())).toHaveValue("");
    act(() => onlineManager.setOnline(true));
    expect(spy).not.toHaveBeenCalled();
    elsewhere.unmount();
    elsewhere.client.clear();

    act(() => onlineManager.setOnline(false));
    const recovered = fixture();
    mount(primary!.id, recovered.repositories);
    const restored = await screen.findByLabelText(m.deposit_amount());
    await waitFor(() => expect(restored).toHaveValue("10000"));
    expect(restored).toHaveAttribute("readonly");
    act(() => onlineManager.setOnline(true));
    act(() => {
      onlineManager.setOnline(false);
      onlineManager.setOnline(true);
    });
    await waitFor(() =>
      expect(spy).toHaveBeenCalledExactlyOnceWith(form, queued!.key, primary!.id),
    );
    await waitFor(() => expect(restored).toHaveValue(""));
    expect(balanceOf(recovered.store.read(), account)).toBe(balanceOf(sample, account) + 10_000);
    expect(recovered.repositories.savings.offlineIntentsFor?.(primary!.id)?.inspect()).toBe(
      "empty",
    );
  } finally {
    act(() => onlineManager.setOnline(originalOnline));
  }
});

it("unlocks only the original unit after a confirmation that completes during a scope switch", async () => {
  const tenant = scenario.tenants[0]!;
  const store = createDemoStore(tenant);
  const [primary, secondary] = store
    .read()
    .units.filter((unit) => unit.modules.finance?.includes("savings"));
  const account = accountsOf(store.read(), primary!.id)[0]!.id;
  const form = { lines: [{ accountId: account, amount: 10_000 }] };
  const key = "10000000-0000-4000-8000-000000000001";
  const entries = new Map<string, string>();
  const demo = createDemoRepositories(store, undefined, undefined, {
    storage: {
      getItem: (name) => entries.get(name) ?? null,
      setItem: (name, bytes) => void entries.set(name, bytes),
      removeItem: (name) => void entries.delete(name),
    },
    namespace: { scenario: "scope-switch", actor: "demo-staff-a" },
  });
  expect(demo.savings.offlineIntentsFor?.(primary!.id)?.queue(key, form)).toBe(true);
  const gate = Promise.withResolvers<void>();
  const record = vi.fn<Repositories["savings"]["recordCollectiveDeposit"]>(async (...args) => {
    await gate.promise;
    return demo.savings.recordCollectiveDeposit(...args);
  });
  const access = { ...demo, savings: { ...demo.savings, recordCollectiveDeposit: record } };
  const originalOnline = onlineManager.isOnline();
  act(() => onlineManager.setOnline(true));
  try {
    const { router } = renderApp(`/finance/savings?unit=${primary!.id}`, access, demoReads);
    await waitFor(() => expect(record).toHaveBeenCalledExactlyOnceWith(form, key, primary!.id));

    await act(() => router.navigate({ to: "/finance/savings", search: { unit: secondary!.id } }));
    expect(await screen.findByLabelText(m.deposit_amount())).not.toHaveAttribute("readonly");
    await act(() => router.navigate({ to: "/finance/savings", search: { unit: primary!.id } }));
    const amount = await screen.findByLabelText(m.deposit_amount());
    expect(amount).toHaveAttribute("readonly");
    expect(record).toHaveBeenCalledTimes(1);

    await act(async () => gate.resolve());
    await waitFor(() => expect(amount).not.toHaveAttribute("readonly"));
    expect(amount).toHaveValue("");
    expect(record).toHaveBeenCalledExactlyOnceWith(form, key, primary!.id);
  } finally {
    gate.resolve();
    act(() => onlineManager.setOnline(originalOnline));
  }
});

it("reports a confirmed demo deposit even when clearing its tab marker fails", async () => {
  const store = createDemoStore(scenario.tenants[0]!);
  const initial = store.read();
  const unit = initial.units.find((candidate) => candidate.modules.finance?.includes("savings"))!;
  const account = accountsOf(initial, unit.id)[0]!.id;
  const queued = { lines: [{ accountId: account, amount: 10_000 }] };
  const key = "10000000-0000-4000-8000-000000000003";
  const entries = new Map<string, string>();
  const repositories = createDemoRepositories(store, undefined, undefined, {
    storage: {
      getItem: (name) => entries.get(name) ?? null,
      setItem: (name, bytes) => void entries.set(name, bytes),
      removeItem: () => {
        throw new Error("Synthetic cleanup denied");
      },
    },
    namespace: { scenario: "cleanup-denied", actor: "demo-staff-a" },
  });
  const intents = repositories.savings.offlineIntentsFor?.(unit.id);
  expect(intents?.queue(key, queued)).toBe(true);
  const record = vi.spyOn(repositories.savings, "recordCollectiveDeposit");
  const originalOnline = onlineManager.isOnline();
  try {
    act(() => onlineManager.setOnline(false));
    mount(unit.id, repositories);
    const amount = await screen.findByLabelText(m.deposit_amount());
    await waitFor(() => expect(amount).toHaveValue("10000"));

    act(() => onlineManager.setOnline(true));
    await waitFor(() =>
      expect(balanceOf(store.read(), account)).toBe(balanceOf(initial, account) + 10_000),
    );
    await waitFor(() => expect(amount).toHaveValue(""));
    expect(await screen.findByText(m.deposit_demo_offline_confirmed_cleanup())).toHaveRole(
      "status",
    );
    expect(intents?.inspect()).toBe("dispatching");
    expect(screen.getByRole("button", { name: m.deposit_submit() })).toBeDisabled();

    act(() => {
      onlineManager.setOnline(false);
      onlineManager.setOnline(true);
    });
    expect(record).toHaveBeenCalledExactlyOnceWith(queued, key, unit.id);
  } finally {
    act(() => onlineManager.setOnline(originalOnline));
  }
});

it("retires an expired unsent demo draft without dispatching it or touching another unit", async () => {
  const store = createDemoStore(scenario.tenants[0]!);
  const [primary, secondary] = store
    .read()
    .units.filter((unit) => unit.modules.finance?.includes("savings"));
  const account = accountsOf(store.read(), primary!.id)[0]!.id;
  const another = accountsOf(store.read(), secondary!.id)[0]!.id;
  const staleForm = { lines: [{ accountId: account, amount: 10_000 }] };
  const freshForm = { lines: [{ accountId: another, amount: 12_000 }] };
  const key = "10000000-0000-4000-8000-000000000004";
  const otherKey = "10000000-0000-4000-8000-000000000005";
  let now = 1_800_000_000_000;
  const entries = new Map<string, string>();
  const repositories = createDemoRepositories(store, undefined, () => new Date(now), {
    storage: {
      getItem: (name) => entries.get(name) ?? null,
      setItem: (name, bytes) => void entries.set(name, bytes),
      removeItem: (name) => void entries.delete(name),
    },
    namespace: { scenario: "expiry", actor: "demo-staff-a" },
  });
  const expired = repositories.savings.offlineIntentsFor?.(primary!.id);
  const unaffected = repositories.savings.offlineIntentsFor?.(secondary!.id);
  expect(expired?.queue(key, staleForm)).toBe(true);
  now += 60 * 60 * 1000 + 1;
  expect(unaffected?.queue(otherKey, freshForm)).toBe(true);
  const record = vi.spyOn(repositories.savings, "recordCollectiveDeposit");
  const originalOnline = onlineManager.isOnline();
  try {
    act(() => onlineManager.setOnline(true));
    mount(primary!.id, repositories);
    const amount = await screen.findByLabelText(m.deposit_amount());
    expect(await screen.findByText("Draf demo belum terkirim dan sudah kedaluwarsa.")).toHaveRole(
      "status",
    );
    expect(amount).toHaveValue("");
    expect(record).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole("button", { name: "Hapus draf demo" }));
    await waitFor(() => expect(amount).not.toHaveAttribute("readonly"));
    expect(record).not.toHaveBeenCalled();
    expect(expired?.inspect()).toBe("empty");
    expect(unaffected?.queued()).toEqual({ key: otherKey, form: freshForm });
    act(() => onlineManager.setOnline(false));
    fireEvent.change(screen.getByLabelText(m.deposit_account()), { target: { value: account } });
    fireEvent.change(amount, { target: { value: "11000" } });
    fireEvent.click(screen.getByRole("button", { name: m.deposit_submit() }));
    await screen.findByText(m.deposit_demo_offline_saved());
    expect(expired?.queued()?.key).not.toBe(key);
    expect(record).not.toHaveBeenCalled();
  } finally {
    act(() => onlineManager.setOnline(originalOnline));
  }
});

it("offers marker retirement when the fresh reload qualifies while offline", async () => {
  const tenant = scenario.tenants[0]!;
  const original = createDemoStore(tenant);
  const unit = original.read().units.find((result) => result.modules.finance?.includes("savings"))!;
  const account = accountsOf(original.read(), unit.id)[0]!.id;
  const key = "10000000-0000-4000-8000-000000000007";
  const entries = new Map<string, string>();
  const storage = {
    getItem: (name: string) => entries.get(name) ?? null,
    setItem: (name: string, value: string) => void entries.set(name, value),
    removeItem: (name: string) => void entries.delete(name),
  };
  const namespace = { scenario: "early-reload", actor: "demo-staff-a" };
  const old = createDemoRepositories(original, undefined, undefined, {
    storage,
    namespace,
    runtime: { id: "30000000-0000-4000-8000-000000000031", mayRetire: () => false },
  });
  const oldPort = old.savings.offlineIntentsFor?.(unit.id);
  expect(oldPort?.queue(key, { lines: [{ accountId: account, amount: 10000 }] })).toBe(true);
  expect(oldPort?.claim()).not.toBeNull();
  let qualified = false;
  const listeners = new Set<() => void>();
  const runtime = {
    id: "30000000-0000-4000-8000-000000000032",
    mayRetire: () => qualified,
    subscribe(listener: () => void) {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
  };
  const fresh = createDemoRepositories(createDemoStore(tenant), undefined, undefined, {
    storage,
    namespace,
    runtime,
  });
  const record = vi.spyOn(fresh.savings, "recordCollectiveDeposit");
  const wasOnline = onlineManager.isOnline();
  try {
    act(() => onlineManager.setOnline(false));
    const { client } = mount(unit.id, fresh);
    const amount = await screen.findByLabelText(m.deposit_amount());
    expect(amount).toHaveAttribute("readonly");
    await waitFor(() => expect(client.isFetching()).toBe(0));
    const name = m.deposit_demo_offline_retire();
    expect(screen.queryByRole("button", { name })).not.toBeInTheDocument();

    act(() => {
      qualified = true;
      for (const listener of listeners) listener();
    });
    const retire = await screen.findByRole("button", { name });
    expect(amount).toHaveValue("");
    expect(record).not.toHaveBeenCalled();

    act(() => {
      qualified = false;
      for (const listener of listeners) listener();
    });
    await waitFor(() => expect(retire).not.toBeInTheDocument());
    expect(amount).toHaveAttribute("readonly");
    expect(record).not.toHaveBeenCalled();
  } finally {
    act(() => onlineManager.setOnline(wasOnline));
  }
});
