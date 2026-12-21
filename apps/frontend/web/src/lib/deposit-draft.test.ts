import { afterEach, expect, it } from "vitest";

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
