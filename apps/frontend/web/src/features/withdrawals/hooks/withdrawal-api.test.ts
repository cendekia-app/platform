import * as finance from "@cendekia/api-client/finance";
import * as people from "@cendekia/api-client/people";
import * as roster from "@cendekia/api-client/roster";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { withdrawalApi } from "./withdrawal-api";

vi.mock("@cendekia/api-client/finance");
vi.mock("@cendekia/api-client/people");
vi.mock("@cendekia/api-client/roster");

const row = {
  id: "w1",
  accountId: "a1",
  studentId: "s1",
  paidFromAccountId: "safe",
  amount: 1000,
  status: "pending_approval",
  requestedAt: "2026-12-23T01:00:00Z",
  expiresAt: "2026-12-23T16:59:59Z",
  version: 1,
};
const headers = { "X-Unit-ID": "unit-1" };
const answer = (data: unknown) => ({ status: 200, data, headers: new Headers() }) as never;
const down = () => Promise.reject(new TypeError("network"));

beforeEach(() => {
  vi.mocked(finance.listSavingsAccounts).mockImplementation(down);
  vi.mocked(finance.listCustodyAccounts).mockImplementation(down);
  vi.mocked(roster.listClassGroups).mockImplementation(down);
  for (const write of [
    finance.createWithdrawal,
    finance.cancelWithdrawal,
    finance.approveWithdrawal,
    finance.getWithdrawal,
  ])
    vi.mocked(write).mockResolvedValue(answer(row));
});

describe("withdrawalApi after a recorded write", () => {
  it("does not fail when the display facts cannot be read", async () => {
    const results = await Promise.all([
      withdrawalApi.create({ accountId: "a1", amount: 1000, paidFromAccountId: "safe" }, headers),
      withdrawalApi.cancel("w1", "Salah memilih murid", headers),
      withdrawalApi.decide("w1", { approve: true, guardianId: "g1", pin: "000000" }, headers),
      withdrawalApi.get("unit-1", "w1"),
    ]);
    for (const request of results)
      expect(request).toMatchObject({ id: "w1", balance: null, sourceLabel: null });
  });

  it("knows the recorder of a new request, and leaves an unchecked one unknown", async () => {
    const created = await withdrawalApi.create(
      { accountId: "a1", amount: 1000, paidFromAccountId: "safe" },
      headers,
    );
    expect(created.requestedByViewer).toBe(true);
    expect((await withdrawalApi.get("unit-1", "w1")).requestedByViewer).toBeNull();
  });

  it("does not call a guardian verified when the status is hidden", async () => {
    vi.mocked(people.listStudentGuardians).mockResolvedValue(
      answer({
        items: [
          { guardianId: "g1", guardianName: "Wali Satu" },
          { guardianId: "g2", guardianName: "Wali Dua", authorityStatus: "verified" },
          { guardianId: "g3", guardianName: "Wali Tiga", authorityStatus: "revoked" },
        ],
      }),
    );
    expect(await withdrawalApi.guardians("unit-1", "s1")).toEqual([
      { id: "g1", name: "Wali Satu", authorityKnown: false },
      { id: "g2", name: "Wali Dua", authorityKnown: true },
    ]);
  });

  it("offers only active custody sources the caller may pay withdrawals from", async () => {
    vi.mocked(finance.listCustodyAccounts).mockResolvedValue(
      answer({
        items: [
          {
            id: "safe-1",
            label: "Brankas",
            kind: "safe",
            status: "active",
            canPayWithdrawal: true,
          },
          {
            id: "safe-closed",
            label: "Brankas lama",
            kind: "safe",
            status: "closed",
            canPayWithdrawal: true,
          },
          { id: "other-drawer", label: "Kas petugas", kind: "staff", status: "active" },
          {
            id: "own-drawer",
            label: "Kas petugas",
            kind: "staff",
            status: "active",
            canPayWithdrawal: true,
          },
          { id: "bank-1", label: "Bank", kind: "bank", status: "active" },
        ],
      }),
    );
    expect(await withdrawalApi.cashSources("unit-1")).toEqual([
      { id: "safe-1", label: "Brankas", kind: "safe" },
      { id: "own-drawer", label: "Kas petugas", kind: "staff" },
    ]);
  });
});
