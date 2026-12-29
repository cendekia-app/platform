import { afterEach, expect, it, vi } from "vitest";

import { clearTextDrafts, readTextDraft, saveTextDraft } from "./text-draft";

afterEach(() => {
  vi.useRealTimers();
  sessionStorage.clear();
});
const draft = { key: crypto.randomUUID(), unsure: true, fields: { text: "Halo" } };

it("gives back a draft with its key for twelve hours", () => {
  vi.useFakeTimers();
  saveTextDraft("a", draft);
  expect(readTextDraft("a", { text: "" })).toEqual(draft);
  expect(readTextDraft("b", { text: "" }).fields).toEqual({ text: "" });
  vi.advanceTimersByTime(12 * 60 * 60 * 1000);
  expect(readTextDraft("a", { text: "" })).toMatchObject({ unsure: false, fields: { text: "" } });
  expect(sessionStorage).toHaveLength(0);
});

it("starts empty on a damaged draft and forgets only its own", () => {
  sessionStorage.setItem("text:v1:a", "{");
  sessionStorage.setItem("other", "kept");
  expect(readTextDraft("a", { text: "" }).fields).toEqual({ text: "" });
  saveTextDraft("a", draft);
  clearTextDrafts();
  expect(Object.keys(sessionStorage)).toEqual(["other"]);
});
