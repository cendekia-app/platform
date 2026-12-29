import { ApiError } from "@cendekia/api-client";
import type { Guardian } from "@cendekia/api-client/people";
import { phoneNumber } from "@cendekia/core/identity";
import { m } from "@cendekia/i18n/messages";
import { describe, expect, it } from "vitest";

import { pinLockedText } from "~/lib/pin-lock";

import {
  checkContact,
  contact,
  contactChanges,
  easyPin,
  guardianProblem,
  identifierProblem,
  newGuardian,
} from "./guardian";

const saved: Guardian = {
  id: "g1",
  fullName: "Wali Contoh",
  phone: "+6281234567890",
  email: "wali@contoh.id",
  nikMasked: "************0001",
  linkedStudentCount: 1,
  pinStatus: "not_set",
  links: [],
  version: 3,
};
const link = { studentId: "s1", relationship: "mother", isPrimary: true } as const;

describe("guardian contact", () => {
  it.each(["0812-3456-7890", "62 812 3456 7890", "+62 (812) 3456.7890"])(
    "reads %s as one international number",
    (typed) => expect(phoneNumber(typed)).toBe("+6281234567890"),
  );

  it("refuses an incomplete identifier before it is sent", () => {
    expect(identifierProblem("nik", "320123")).toBe(m.pupil_bad_nik());
    expect(identifierProblem("phone", "0812")).toBe(m.family_bad_phone());
    expect(identifierProblem("nik", "3201234567890001")).toBeUndefined();
    expect(identifierProblem("phone", "081234567890")).toBeUndefined();
  });

  it("asks only for a name, and checks what else was typed", () => {
    expect(checkContact({ ...contact(), fullName: "Wati" })).toEqual({});
    expect(Object.keys(checkContact({ fullName: " ", nik: "1", phone: "1", email: "a@" }))).toEqual(
      ["fullName", "nik", "phone", "email"],
    );
  });

  it("creates with the number searched for and leaves empty fields out", () => {
    const typed = { ...contact(undefined, { phone: "081234567890" }), fullName: " Wati " };
    expect(newGuardian(typed, link, false)).toEqual({
      fullName: "Wati",
      phone: "+6281234567890",
      link,
    });
    expect(newGuardian(typed, link, true).acknowledgePossibleDuplicate).toBe(true);
  });

  it("sends only changes, clears an emptied phone and keeps the hidden NIK", () => {
    expect(contactChanges(contact(saved), saved)).toEqual({});
    expect(contactChanges({ ...contact(saved), phone: "0812 3456 7890" }, saved)).toEqual({});
    expect(
      contactChanges({ ...contact(saved), phone: "", nik: "3201234567890002" }, saved),
    ).toEqual({ phone: null, nik: "3201234567890002" });
  });
});

const refusal = (code: string, status = 409) =>
  new ApiError(status, "Wati", undefined, "https://cendekia.app/problems/" + code);

describe("guardian PIN", () => {
  it.each(["000000", "123456", "012345", "987654", "654321"])("finds %s easy to guess", (pin) =>
    expect(easyPin(pin)).toBe(true),
  );
  it.each(["530219", "112233", "901234"])("accepts %s", (pin) => expect(easyPin(pin)).toBe(false));

  it.each([
    ["Asia/Jakarta", "10.45 WIB"],
    ["Asia/Makassar", "11.45 WITA"],
    ["Asia/Jayapura", "12.45 WIT"],
  ])("says when a lock ends in %s", (zone, time) =>
    expect(pinLockedText("2027-01-12T03:45:00Z", zone)).toBe(
      "PIN terkunci sampai " + time + ". Wali murid dapat meminta reset PIN ke operator.",
    ),
  );
});

describe("guardianProblem", () => {
  it("explains refusals without repeating the server", () => {
    expect(guardianProblem(refusal("guardian-exists"))).toBe(m.family_exists());
    expect(guardianProblem(refusal("match-token-invalid", 422))).toBe(m.family_expired());
    expect(guardianProblem(refusal("student-read-only"))).toBe(m.pupil_readonly());
    expect(guardianProblem(refusal("forbidden", 403))).toBe(m.family_denied());
    expect(guardianProblem(new Error("offline"))).toBe(m.family_error());
  });
});
