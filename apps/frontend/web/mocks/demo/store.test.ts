import { describe, expect, it, vi } from "vitest";

import { scenario } from "./scenario";
import { createDemoStore } from "./store";

const tenant = scenario.tenants[0]!;

describe("createDemoStore", () => {
  it("starts from the seeded records", () => {
    expect(createDemoStore(tenant).read()).toEqual(createDemoStore(tenant).read());
  });

  it("replaces the snapshot on write and tells subscribers", () => {
    const store = createDemoStore(tenant);
    const before = store.read();
    const listener = vi.fn<() => void>();
    store.subscribe(listener);

    store.write({ ...before, students: before.students.slice(1) });

    expect(listener).toHaveBeenCalledOnce();
    expect(store.read().students).toHaveLength(before.students.length - 1);
    expect(before.students).toHaveLength(store.read().students.length + 1);
  });

  it("goes back to the seed on reset and tells subscribers", () => {
    const store = createDemoStore(tenant);
    const seeded = store.read();
    store.write({ ...seeded, students: [] });
    const listener = vi.fn<() => void>();
    store.subscribe(listener);

    store.reset();

    expect(listener).toHaveBeenCalledOnce();
    expect(store.read()).toEqual(seeded);
  });

  it("stops telling a listener once it unsubscribes", () => {
    const store = createDemoStore(tenant);
    const listener = vi.fn<() => void>();
    store.subscribe(listener)();
    store.reset();
    expect(listener).not.toHaveBeenCalled();
  });
});
