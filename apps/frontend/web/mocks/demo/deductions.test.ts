import { describe, it, expect } from "vitest";

import { previewDeductionBatch } from "~/features/deductions/model/deduction-repository";

import { demoDeductions } from "./deductions";

describe("demo deduction decisions", () => {
  it("refreshes pending balances and refuses overdrafts without changing either account or request", () => {
    const repo = demoDeductions();
    const create = () =>
      repo.createBatch({
        purposeId: "kp-02",
        target: "student",
        nis: "2404112",
        amount: 250_000,
        requester: "Staff",
      }).created[0]!;
    const first = create(),
      second = create();
    expect(repo.verifyPin(first.id, repo.demoPinHint!, "approve").ok).toBe(true);
    expect(repo.list().find((row) => row.id === second.id)?.balance).toBe(160_000);
    expect(repo.verifyPin(second.id, repo.demoPinHint!, "approve")).toMatchObject({
      ok: false,
      reason: "insufficient",
    });
    expect(repo.list().find((row) => row.id === second.id)?.status).toBe("pending");
    expect(repo.students().find((row) => row.nis === "2404112")?.balance).toBe(160_000);
    const last = repo.list().find((row) => row.amount === 125_000 && row.balance === 160_000)!;
    expect(repo.verifyPin(last.id, repo.demoPinHint!, "approve").ok).toBe(true);
    expect(repo.list().find((row) => row.id === last.id)?.balance).toBe(160_000);
  });
  it("requires a valid PIN to decline and never debits a decline", () => {
    const repo = demoDeductions(),
      id = repo.list()[0]!.id,
      before = repo.students();
    expect(repo.verifyPin(id, "000000", "decline").ok).toBe(false);
    expect(repo.list()[0]?.status).toBe("pending");
    expect(repo.verifyPin(id, repo.demoPinHint!, "decline").ok).toBe(true);
    expect(repo.list()[0]?.status).toBe("declined");
    expect(repo.students()).toEqual(before);
  });
  it("shares attempts between decisions and preserves the lock on reopen", () => {
    const repo = demoDeductions(),
      id = repo.list()[0]!.id;
    for (let i = 0; i < repo.maxPinAttempts; i++) repo.verifyPin(id, "000000", "decline");
    expect(repo.attemptsLeft(id)).toBe(0);
    expect(repo.verifyPin(id, repo.demoPinHint!, "approve").ok).toBe(false);
  });
  it("requires a cancellation reason and supports undo", () => {
    const repo = demoDeductions(),
      id = repo.list()[0]!.id;
    expect(repo.cancel(id, "  ")[0]?.status).toBe("pending");
    expect(repo.cancel(id, " Duplicate ")[0]?.cancelReason).toBe("Duplicate");
    expect(repo.restore(id)[0]?.status).toBe("pending");
  });
  it("rejects unsafe totals and includes all active purposes in usage order", () => {
    const repo = demoDeductions();
    expect(
      previewDeductionBatch(repo.students(), "class", undefined, 4_000_000_000_000_000).total,
    ).toBeNull();
    expect(repo.activePurposes().map((row) => row.id)).toEqual([
      "kp-01",
      "kp-02",
      "kp-03",
      "kp-04",
    ]);
  });
});
