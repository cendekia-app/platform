import { expect, it } from "vitest";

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

it("does not mistake ordinary navigation for a fresh reload", () => {
  const host = fakeDocument("navigate", true);
  const runtime = getDemoDispatchRuntime(host);
  host.dispatchEvent(pageshow(false));
  expect(runtime?.mayRetire()).toBe(false);
});
