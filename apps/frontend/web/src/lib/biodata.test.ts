import type { BiodataField } from "@cendekia/api-client/people";
import { describe, expect, it } from "vitest";

import { answered, formAnswers, progress } from "./biodata";

const shared = { choices: [], min: 0, max: 120 };
const fields: BiodataField[] = [
  { ...shared, key: "name", kind: "line", label: "Nama", labelEn: "Name" },
  {
    ...shared,
    key: "religion",
    kind: "choice",
    label: "Agama",
    labelEn: "Religion",
    choices: [{ key: "islam", label: "Islam", labelEn: "Islam" }],
  },
  { ...shared, key: "until", kind: "date", label: "Berlaku sampai", labelEn: "Valid until" },
];

it("reads answers in the order of the form, choices and dates in words", () => {
  const answers = [
    { key: "until", value: "2027-01-15" },
    { key: "religion", value: "islam" },
  ];
  expect(answered({ fields, answers })).toEqual([
    { key: "religion", label: "Agama", value: "Islam" },
    { key: "until", label: "Berlaku sampai", value: "15 Januari 2027" },
  ]);
});

const field = (key: string, kind: BiodataField["kind"], choices: BiodataField["choices"] = []) => ({
  key,
  kind,
  label: key.toUpperCase(),
  labelEn: key,
  choices,
  min: 0,
  max: 120,
});
const typed = [
  field("name", "line"),
  field("religion", "choice", [{ key: "islam", label: "Islam", labelEn: "Islam" }]),
  field("phone", "phone"),
  field("until", "date"),
];

describe("biodata", () => {
  it("sends only what was filled in, with the phone number as the school keeps it", () => {
    const form = new FormData();
    form.set("name", "  Ana ");
    form.set("religion", "-");
    form.set("phone", "0812-3456-7890");
    form.set("until", "");
    expect(formAnswers(typed, form)).toEqual([
      { key: "name", value: "Ana" },
      { key: "phone", value: "+6281234567890" },
    ]);
  });

  it("says how far a part is", () => {
    const all = typed.map(({ key }) => ({ key, value: "x" }));
    expect(progress({ fields: typed, answers: [] })).toBe("Belum diisi");
    expect(progress({ fields: typed, answers: all.slice(1) })).toBe("3 dari 4 terisi");
    expect(progress({ fields: typed, answers: all })).toBe("Lengkap");
  });
});
