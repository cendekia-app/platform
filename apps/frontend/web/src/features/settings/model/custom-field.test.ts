import { expect, it } from "vitest";

import { codeOf, draftOf, newField, optionsOf, question } from "./custom-field";
import type { CustomField } from "./settings-repository";

it("makes a code the server accepts out of any name, and never one that was used", () => {
  const code = /^[a-z][a-z0-9_]{1,39}$/;
  const names = ["Ukuran seragam", "2 huruf", "Ké-3 (baru)!", "الاسم", "X", "a".repeat(100)];
  for (const name of names) {
    expect(codeOf(name, [])).toMatch(code);
    expect(codeOf(name, [codeOf(name, [])])).toMatch(code);
  }
  expect(codeOf("Ukuran seragam", ["ukuran_seragam", "ukuran_seragam_2"])).toBe("ukuran_seragam_3");
});

it("keeps the value of a stored choice when its name changes, and tells two equal names apart", () => {
  const typed = ["Sedang", "38", "38", " "].map((label, index) => ({ id: String(index), label }));
  typed[0] = { ...typed[0]!, value: "m" } as (typeof typed)[number];
  expect(optionsOf(typed)).toEqual([
    { value: "m", label: "Sedang" },
    { value: "38", label: "38" },
    { value: "38_2", label: "38" },
  ]);
});

it("puts a new field after the last one and asks it the way the form will", () => {
  const last = { key: "nomor_loker", position: 4 } as CustomField;
  const draft = { ...draftOf(), label: " Seragam ", type: "boolean" as const, hint: "Dibeli?" };
  expect(newField("student", draft, [last])).toEqual({
    entity: "student",
    key: "seragam",
    label: "Seragam",
    description: "Dibeli?",
    type: "boolean",
    required: false,
    position: 5,
  });
  expect(question(draft)).toMatchObject({ kind: "choice", label: "Seragam", hint: "Dibeli?" });
  expect(question(draft).choices.map(({ key }) => key)).toEqual(["yes", "no"]);
});
