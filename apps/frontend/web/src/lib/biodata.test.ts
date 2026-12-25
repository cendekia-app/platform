import type { BiodataField } from "@cendekia/api-client/people";
import { expect, it } from "vitest";

import { answered } from "./biodata";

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
