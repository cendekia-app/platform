import type { AidRecord } from "@cendekia/api-client/affairs";
import {
  CreateAidRecordBody,
  UpdateAidRecordBody,
  UpdateAidRecordResponse,
} from "@cendekia/contracts/affairs";
import { describe, expect, it } from "vitest";

import { matchResult, outsideAge, readResult, stageOf } from "./aid";

const record: AidRecord = {
  id: "r1",
  studentId: "s1",
  name: "Siswa Satu",
  nisn: "0".repeat(10),
  version: 1,
  source: "kemendikdasmen",
  period: "2027",
  ground: "KIP",
  proposedOn: "2027-01-10",
  decision: "pending",
};
const batch = { source: record.source, period: "2027", decidedOn: "2027-02-01" };
const rows = (...nisn: string[]) => nisn.map((one) => ({ nisn: one, amount: 450000 }));

describe("aid register", () => {
  it("accepts null optional inputs without relaxing the response schema", () => {
    const progress = {
      ground: "KIP",
      proposedOn: "2027-01-10",
      decision: "pending",
      amount: null,
      decidedOn: null,
      activeOn: null,
      receivedOn: null,
    };
    const proposal = {
      ...progress,
      studentId: crypto.randomUUID(),
      source: record.source,
      period: record.period,
    };
    expect(CreateAidRecordBody.safeParse(proposal).success).toBe(true);
    expect(UpdateAidRecordBody.safeParse({ ...progress, expectedNisn: null }).success).toBe(true);
    expect(UpdateAidRecordBody.safeParse({ ...progress, expectedNisn: "bad" }).success).toBe(false);
    const response = { ...record, id: crypto.randomUUID(), studentId: proposal.studentId };
    expect(UpdateAidRecordResponse.safeParse(response).success).toBe(true);
    expect(UpdateAidRecordResponse.safeParse({ ...response, ...progress }).success).toBe(false);
  });
  it("reads whole rupiah inside quoted CSV cells without truncating fractions", () => {
    const result = readResult(
      `\uFEFFNISN,Nominal,Note\r\n${record.nisn},"450000,00","A; B"\r\n2,"450000,01",C\r\n3,450000,01,D`,
    );
    expect(result?.map((row) => row.amount)).toEqual([450000, undefined, undefined]);
    expect(result?.[0]?.nisn === record.nisn).toBe(true);
  });
  it("guesses no step from another (AC-009)", () => {
    expect(stageOf(record)).toBe("proposed");
    expect(stageOf({ ...record, activeOn: "2026-01-01" })).toBe("proposed");
    expect(stageOf({ ...record, decision: "awarded" })).toBe("awarded");
    expect(stageOf({ ...record, decision: "awarded", activeOn: "2027-02-02" })).toBe("active");
    expect(stageOf({ ...record, decision: "awarded", receivedOn: "2027-02-03" })).toBe("received");
    expect(stageOf({ ...record, decision: "declined" })).toBe("declined");
  });

  it("knows the age the regulation names (AC-010)", () => {
    expect(outsideAge("2022-01-10", "2027-01-09")).toBe(true);
    expect(outsideAge("2022-01-10", "2027-01-10")).toBe(false);
    expect(outsideAge("2005-01-10", "2027-01-09")).toBe(false);
    expect(outsideAge("2005-01-10", "2027-01-10")).toBe(true);
  });

  it("reads a pasted result and keeps leading zeroes (AC-012)", () => {
    expect(readResult(`NISN;Jumlah\n${record.nisn};1`)).toBeUndefined();
    expect(readResult(`\uFEFFNama\tNISN\tNominal\r\nA\t${record.nisn}\tRp450.000\r\n`)).toEqual([
      { nisn: "0".repeat(10), amount: 450000 },
    ]);
    expect(
      readResult("NISN;Nominal\n1;450000,00\n2;4.5\n3;-1\n4;0")?.map((row) => row.amount),
    ).toEqual([450000, undefined, undefined, undefined]);
  });

  it("says why a row cannot be saved (AC-012)", () => {
    const why = (nisn: string[], records = [record], on = batch) =>
      matchResult(rows(...nisn), records, on).map((found) => found.refusal);
    expect(why([record.nisn])).toEqual([undefined]);
    expect(why(["12345678"])).toEqual(["nisn"]);
    expect(why([record.nisn, record.nisn])).toEqual(["twice", "twice"]);
    expect(why(["9".repeat(10)])).toEqual(["unmatched"]);
    expect(why([record.nisn], [record], { ...batch, period: "2028" })).toEqual(["unmatched"]);
    expect(why([record.nisn], [record, { ...record, id: "r2" }])).toEqual(["several"]);
    expect(why([record.nisn], [{ ...record, decision: "declined" }])).toEqual(["decided"]);
    expect(why([record.nisn], [record], { ...batch, decidedOn: "2027-01-09" })).toEqual(["early"]);
    expect(
      matchResult([{ nisn: record.nisn, amount: undefined }], [record], batch)[0]?.refusal,
    ).toBe("amount");
  });
});
