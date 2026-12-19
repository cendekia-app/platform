import { expect, it } from "vitest";

import { demoDesk } from "../hooks/demo-desk";
import { counted, totals } from "./teller-repository";
it("limits history to the teller and excludes charges from cash", () => {
  expect(demoDesk().mine().due).toBe("13.00");
  expect(demoDesk("desk-b").mine().rows).toEqual([]);
  expect(totals(demoDesk().mine().rows)).toEqual({
    deposit: 355000,
    charge: 95000,
    qr: 5,
    count: 6,
  });
});
it("rejects invalid rupiah, unknown accounts and unsafe balance additions", () => {
  const repo = demoDesk();
  const initial = repo.mine();
  for (const amount of [0, -1, 0.5, NaN, Infinity, Number.MAX_SAFE_INTEGER]) {
    expect(repo.deposit({ nis: "4101", amount, qr: false })).toBe(initial);
  }
  expect(repo.deposit({ nis: "missing", amount: 1000, qr: true })).toBe(initial);
});
it("requires exact cash including opening change and closes the shift once", () => {
  const repo = demoDesk();
  const input = { nis: "4101", amount: 10200, qr: false };
  const updated = repo.deposit(input);
  expect(updated.students[0]?.balance).toBe(480200);
  expect(updated.rows[0]).toMatchObject({ qr: false, amount: 10200 });
  expect(repo.handover({ 100000: 5 })).toBe(updated);
  expect(repo.handover({ 100000: 6 })).toBe(updated);
  expect(repo.handover({ 100000: 6, 1: -34800 })).toBe(updated);
  const counts = { 100000: 5, 50000: 1, 5000: 3, 1: 200 };
  expect(counted(counts)).toBe(565200);
  const sent = repo.handover(counts);
  expect(sent.sent).toBe(true);
  expect(repo.handover(counts)).toBe(sent);
  expect(repo.deposit(input)).toBe(sent);
});
