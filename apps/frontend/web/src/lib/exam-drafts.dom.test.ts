import { afterEach, beforeEach, expect, it, vi } from "vitest";

import { clearExamDrafts, readExamDraft, saveExamDraft } from "./exam-drafts";

const question = "0198c5f0-0000-7000-8000-000000000001";
const draft = {
  waiting: { [question]: "B" },
  unsure: [question],
  struck: { [question]: "AC" },
  marked: { [question]: [0, 2] },
};
const nothing = { waiting: {}, unsure: [], struck: {}, marked: {} };

beforeEach(() => localStorage.clear());
afterEach(() => vi.useRealTimers());

it("keeps what one student has not sent, apart from everybody else", () => {
  saveExamDraft("child", "exam", draft);
  expect(readExamDraft("child", "exam")).toMatchObject(draft);
  expect(readExamDraft("other", "exam")).toEqual(nothing);
});

it("leaves nothing on the device once everything is sent, after signing out, or the next day", () => {
  saveExamDraft("child", "exam", draft);
  saveExamDraft("child", "exam");
  expect(localStorage).toHaveLength(0);
  saveExamDraft("child", "exam", draft);
  localStorage.setItem("other", "stays");
  clearExamDrafts();
  expect(Object.keys(localStorage)).toEqual(["other"]);
  vi.useFakeTimers();
  saveExamDraft("child", "exam", draft);
  vi.advanceTimersByTime(24 * 60 * 60 * 1000);
  expect(readExamDraft("child", "exam").waiting).toEqual({});
});

it("reads nothing from damaged storage", () => {
  localStorage.setItem('exam:v1:["child","exam"]', "{");
  expect(readExamDraft("child", "exam").waiting).toEqual({});
});
