import { expect, it, vi } from "vitest";

import { getDemoDispatchRuntime } from "./offline-dispatch-runtime";

function fakeDocument(type: string, topLevel: boolean) {
  const host = new EventTarget();
  Object.assign(host, {
    top: topLevel ? host : new EventTarget(),
    performance: { getEntriesByType: () => [{ type }] },
  });
  return host as unknown as Window;
}

const pageshow = (persisted: boolean) => Object.assign(new Event("pageshow"), { persisted });

it("never assigns ownership to an embedded same-origin adapter", () => {
  const embedded = fakeDocument("reload", false);
  expect(getDemoDispatchRuntime(embedded)).toBeUndefined();
});

it("requires an observed fresh show after reload and revokes it on navigation or restore", () => {
  const host = fakeDocument("reload", true);
  const runtime = getDemoDispatchRuntime(host);
  expect(runtime?.mayRetire()).toBe(false);
  host.dispatchEvent(pageshow(false));
  expect(runtime?.mayRetire()).toBe(true);
  expect(getDemoDispatchRuntime(host)).toBe(runtime);
  host.dispatchEvent(new Event("pagehide"));
  expect(runtime?.mayRetire()).toBe(false);
  host.dispatchEvent(pageshow(true));
  expect(runtime?.mayRetire()).toBe(false);
  host.dispatchEvent(pageshow(false));
  expect(runtime?.mayRetire()).toBe(false);
});

it("notifies subscribers once for qualification and once for revocation", () => {
  const host = fakeDocument("reload", true);
  const runtime = getDemoDispatchRuntime(host)!;
  const listener = vi.fn<() => boolean>(() => runtime.mayRetire());
  const unsubscribe = runtime.subscribe!(listener);
  host.dispatchEvent(pageshow(false));
  host.dispatchEvent(pageshow(false));
  host.dispatchEvent(new Event("pagehide"));
  host.dispatchEvent(pageshow(true));
  expect(listener.mock.results.map(({ value }) => value)).toEqual([true, false]);
  unsubscribe();
});

it("does not mistake ordinary navigation for a fresh reload", () => {
  const host = fakeDocument("navigate", true);
  const runtime = getDemoDispatchRuntime(host);
  host.dispatchEvent(pageshow(false));
  expect(runtime?.mayRetire()).toBe(false);
});
