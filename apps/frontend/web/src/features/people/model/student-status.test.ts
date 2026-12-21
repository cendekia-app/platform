import { ApiError } from "@cendekia/api-client";
import type { StatusEntry, Student } from "@cendekia/api-client/people";
import { expect, it } from "vitest";

import { departure, otherSchool, statusChange, studentProblem } from "./student-status";

const student: Student = {
  id: "student",
  fullName: "Contoh",
  gender: "female",
  birthDate: "2014-05-01",
  createdAt: "2026-01-01T00:00:00Z",
  status: "transferred_out",
  statusSince: "2027-01-12",
  version: 2,
};
const left: StatusEntry = {
  id: "entry",
  event: "transferred_out",
  toStatus: "transferred_out",
  effectiveOn: "2027-01-12",
  createdAt: "2027-01-12T00:00:00Z",
  destinationSchoolName: "MTs Contoh",
};
function form(values: Record<string, string>) {
  const data = new FormData();
  for (const [name, value] of Object.entries(values)) data.set(name, value);
  return data;
}

it("names the destination and the date of a departure", () => {
  expect(departure(student, [left])).toBe("Pindah ke MTs Contoh pada 12 Januari 2027.");
  expect(departure(student)).toBe("Pindah sekolah pada 12 Januari 2027.");
  expect(departure({ ...student, status: "graduated" })).toBe("Lulus pada 12 Januari 2027.");
});
it("sends a unit of the foundation or another school, never both", () => {
  const date = { date: "2027-01-15", note: " " };
  expect(statusChange("transfer", form({ ...date, destination: "unit" })).body).toEqual({
    effectiveOn: "2027-01-15",
    note: undefined,
    destination: { kind: "within_foundation", unitId: "unit" },
  });
  expect(
    statusChange(
      "transfer",
      form({ ...date, destination: otherSchool, school: " SDN 1 ", npsn: "" }),
    ).body,
  ).toEqual({
    effectiveOn: "2027-01-15",
    note: undefined,
    destination: { kind: "other_school", schoolName: "SDN 1", npsn: undefined },
  });
});
it.each([
  [409, "student-read-only", "tidak bisa diubah"],
  [412, "version-conflict", "Muat ulang"],
  [422, "destination-unit-invalid", "unit lain"],
  [409, "transfer-already-accepted", "sudah menerima"],
  [409, "transfer-not-pending", "sudah diputuskan"],
  [503, "audit-unavailable", "log aktivitas"],
  [403, "forbidden", "akses"],
] as const)("explains %i %s without repeating the server", (status, slug, copy) => {
  const text = studentProblem(
    new ApiError(status, "server title", undefined, "https://cendekia.app/problems/" + slug),
  );
  expect(text).toContain(copy);
  expect(text).not.toContain("server title");
});
it("points at the date when the server refuses it", () => {
  const refusal = new ApiError(
    422,
    "",
    undefined,
    "https://cendekia.app/problems/validation-failed",
    [{ location: "body.effectiveOn" }],
  );
  expect(studentProblem(refusal)).toContain("tanggal");
});
