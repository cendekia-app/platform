import { expect, it } from "vitest";

import { creation, changes, validate } from "./student-form";

const fields = {
  fullName: "Contoh",
  gender: "female",
  birthDate: "2016-04-02",
  nis: "",
  nik: "",
  nisn: "",
  address: "",
  birthPlace: "",
  kind: "new",
  originSchoolName: "",
  originNpsn: "",
} as const;
it("omits automatic numbers and hidden transfer fields", () => {
  expect(creation({ ...fields, originSchoolName: "Asal" }, false)).toEqual({
    fullName: fields.fullName,
    gender: "female",
    birthDate: fields.birthDate,
    admission: { kind: "new" },
  });
});
it("only clears visible values and never repeats a masked identifier", () => {
  expect(
    changes(fields, {
      ...fields,
      address: "Jalan",
      nikMasked: "************1234",
      id: "1",
      status: "active",
      version: 1,
      statusSince: "2026-01-01",
      createdAt: "",
    }),
  ).toEqual({ address: null });
});
it("reports all invalid identifiers and future dates together", () => {
  expect(
    Object.keys(
      validate(
        {
          ...fields,
          nis: "A B",
          nisn: "123456789",
          nik: "12345",
          kind: "transfer_in",
          originSchoolName: "Asal",
          originNpsn: "1234567",
        },
        "2016-04-01",
      ),
    ).toSorted(),
  ).toEqual(["birthDate", "nik", "nis", "nisn", "originNpsn"]);
});
it("refuses a birth date that is half typed or does not exist", () => {
  for (const birthDate of ["", "20/0", "202", "31/02/2016", "2016-04"])
    expect(validate({ ...fields, birthDate }, "2026-07-01").birthDate).toBeTruthy();
  expect(validate(fields, "2026-07-01").birthDate).toBeUndefined();
});
