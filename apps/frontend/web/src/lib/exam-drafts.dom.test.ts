import { afterEach, beforeEach, expect, it, vi } from "vitest";

import { clearExamDrafts, readExamDraft, saveExamDraft } from "./exam-drafts";

const question = "0198c5f0-0000-7000-8000-000000000001";
const draft = {
  waiting: { [question]: "B" },
  unsure: [question],
  struck: { [question]: "AC" },
  marked: { [question]: [0, 2] },
};
const place = 'exam:v2:["child","exam"]';
const nothing = { waiting: {}, unsure: [], struck: {}, marked: {} };

beforeEach(() => localStorage.clear());
afterEach(() => vi.useRealTimers());

it("keeps what one student has not sent, apart from everybody else, and unreadable in the storage", async () => {
  void saveExamDraft("child", "exam", { ...draft, waiting: { [question]: "A" } });
  void saveExamDraft("child", "exam", draft);
  expect(await readExamDraft("child", "exam")).toMatchObject(draft);
  expect(await readExamDraft("other", "exam")).toEqual(nothing);
  expect(localStorage.getItem(place)).not.toContain(question);
  // Moved to another student it does not open.
  localStorage.setItem(place.replace("child", "other"), localStorage.getItem(place) ?? "");
  expect(await readExamDraft("other", "exam")).toEqual(nothing);
});

it("leaves nothing on the device once everything is sent, after signing out, or the next day", async () => {
  await saveExamDraft("child", "exam", draft);
  await saveExamDraft("child", "exam");
  expect(localStorage).toHaveLength(0);
  await saveExamDraft("child", "exam", draft);
  localStorage.setItem("other", "stays");
  const late = saveExamDraft("child", "exam", draft);
  clearExamDrafts();
  await late;
  expect(Object.keys(localStorage)).toEqual(["other"]);
  await saveExamDraft("child", "exam", draft);
  vi.setSystemTime(Date.now() + 24 * 60 * 60 * 1000);
  expect(await readExamDraft("child", "exam")).toEqual(nothing);
});

it("reads nothing from damaged storage", async () => {
  localStorage.setItem(place, "{");
  expect(await readExamDraft("child", "exam")).toEqual(nothing);
});
