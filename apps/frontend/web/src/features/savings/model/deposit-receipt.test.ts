import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";
import { describe, expect, it } from "vitest";

import { captureIdentity, depositCode, receiptProblemOf, studentName } from "./deposit-receipt";

const accounts = [
  { id: "a1", studentName: "Aisyah Putri", nis: "", classGroup: "4A" },
  { id: "a2", studentName: "Budi Santoso", nis: "", classGroup: "4A" },
];
const problem = (status: number) => new ApiError(status, "t", "", "", []);

describe("deposit receipt identity", () => {
  it("keeps the class and only the students that were sent", () => {
    const identity = captureIdentity("Kelas 4A", accounts, ["a2"]);
    expect(identity.className).toBe("Kelas 4A");
    expect(studentName(identity, "a2")).toBe("Budi Santoso");
    expect(studentName(identity, "a1")).toBe(m.deposit_receipt_student_unknown());
  });

  it("does not follow later changes to the list it was read from", () => {
    const list = [...accounts];
    const identity = captureIdentity("Kelas 4A", list, ["a1"]);
    list[0] = { ...list[0]!, studentName: "Lain" };
    expect(studentName(identity, "a1")).toBe("Aisyah Putri");
  });

  it("codes a deposit by the first group of its id", () => {
    expect(depositCode({ id: "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69" })).toBe("0193F1C2");
  });
});

describe("receiptProblemOf", () => {
  it.each([
    [403, m.deposit_receipt_forbidden()],
    [404, m.deposit_receipt_missing()],
    [501, m.deposit_receipt_unavailable()],
    [500, m.deposit_receipt_failed()],
  ])("says what a %i means", (status, text) => {
    expect(receiptProblemOf(problem(status))).toBe(text);
  });

  it("falls back for a network failure", () => {
    expect(receiptProblemOf(new TypeError("offline"))).toBe(m.deposit_receipt_failed());
  });
});

describe("receipt copy", () => {
  it("never tells the teacher to reload, which would drop the receipt on screen", () => {
    for (const text of [
      m.deposit_receipt_missing(),
      m.deposit_receipt_failed(),
      m.deposit_receipt_unavailable(),
      m.deposit_receipt_forbidden(),
    ])
      expect(text).not.toMatch(/muat ulang/i);
    expect(m.deposit_receipt_missing()).toMatch(/kode setoran/i);
  });
});
