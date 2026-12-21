import { expect, it } from "vitest";

import { parsePeriod } from "./period-form";

it("accepts consecutive years and rejects overlapping semesters", () => {
  const form = new FormData();
  const dates = [
    "2026-07-01",
    "2027-06-30",
    "2026-07-01",
    "2026-12-31",
    "2027-01-01",
    "2027-06-30",
  ];
  dates.forEach((date, i) => form.set("date" + i, date));
  const submit = () => parsePeriod({ kind: "year" }, form, "key");
  form.set("name", "2026/2028");
  expect(submit()).toBe("year");
  form.set("name", "2026/2027");
  expect(submit()).toMatchObject({
    kind: "year",
    key: "key",
    body: { semesters: [{ number: 1 }, { number: 2 }] },
  });
  form.set("date4", "2026-12-15");
  expect(submit()).toBe("terms");
});
