import { afterEach, expect, it, vi } from "vitest";

import {
  clearDrafts,
  draftScope,
  expireDrafts,
  newDraft,
  readDraft,
  saveDraft,
} from "./deposit-draft";

afterEach(clearDrafts);
it("restricts a draft to the user, unit and class and erases it on sign-out", () => {
  const scope = draftScope("teacher", "unit", "group");
  const draft = newDraft([{ accountId: crypto.randomUUID(), amount: 5000 }]);
  expect(saveDraft(scope, draft)).toBe(true);
  expect(readDraft(scope)).toEqual(draft);
  expect(readDraft(draftScope("other", "unit", "group"))).toBeNull();
  expect(readDraft(draftScope("teacher", "other", "group"))).toBeNull();
  expect(readDraft(draftScope("teacher", "unit", "other"))).toBeNull();
  clearDrafts();
  expect(sessionStorage.getItem(scope)).toBeNull();
});

it("does not restore expired or malformed amounts or persist a name", () => {
  const scope = draftScope("teacher", "unit", "group");
  const draft = newDraft([{ accountId: crypto.randomUUID(), amount: 5000 }]);
  expect(saveDraft(scope, { ...draft, expires: Date.now() - 1 })).toBe(true);
  expireDrafts();
  expect(sessionStorage.getItem(scope)).toBeNull();
  expect(saveDraft(scope, { ...draft, lines: [{ accountId: "Murid", amount: 1 }] })).toBe(false);
  expect(
    saveDraft(scope, { ...draft, lines: [{ accountId: crypto.randomUUID(), amount: -1 }] }),
  ).toBe(false);
});

it("keeps 100 editable rows but queues at most 60 and removes abandoned drafts", () => {
  vi.useFakeTimers();
  try {
    const scope = draftScope("teacher", "unit", "group");
    const draft = newDraft(
      Array.from({ length: 100 }, () => ({ accountId: crypto.randomUUID(), amount: 0 })),
    );
    expect(saveDraft(scope, draft)).toBe(true);
    expect(saveDraft(scope, { ...draft, state: "queued" })).toBe(false);
    expect(readDraft(scope)?.lines).toHaveLength(100);
    vi.advanceTimersByTime(12 * 60 * 60 * 1000);
    expect(sessionStorage.getItem(scope)).toBeNull();
  } finally {
    vi.useRealTimers();
  }
});
