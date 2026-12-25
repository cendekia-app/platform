import { expect, it } from "vitest";

import { leaveSpan, planOf } from "./boarding-leave";

it("names the day once for a pupil who is due back the same day", () => {
  const begins = "2027-02-12";
  expect(leaveSpan({ begins, dueAt: "2027-02-12T16:59:00Z" })).toBe("12 Feb 2027 – 23.59");
  expect(leaveSpan({ begins, dueAt: "2027-02-13T05:00:00Z" })).toBe(
    "12 Feb 2027 – 13 Feb 2027, 12.00",
  );
});

it("drops the companion of an earlier choice and begins today when nobody is asked", () => {
  const form = new FormData();
  for (const [name, value] of Object.entries({
    kind: "medical",
    reason: " Kontrol ",
    dueDay: "2027-02-12",
    dueTime: "15:30",
    companionName: "Paman Contoh",
    companionRelationship: "relative",
  }))
    form.set(name, value);
  expect(planOf(form, "staff", "2027-02-12")).toEqual({
    kind: "medical",
    reason: "Kontrol",
    begins: "2027-02-12",
    dueAt: "2027-02-12T15:30:00+07:00",
    company: "staff",
    companionName: "",
    companionRelationship: "",
  });
});
