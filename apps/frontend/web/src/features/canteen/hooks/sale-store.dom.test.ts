import { beforeEach, expect, it } from "vitest";

import { clearExamDrafts, readExamDraft, saveExamDraft } from "~/lib/exam-drafts";
import { forgetKeys } from "~/lib/key-store";

import type { WaitingSale } from "../model/waiting-sale";
import { deskOf, dropSale, keepSale, readSales } from "./sale-store";

const uuid = (last: number) => `0198c5f0-0000-4000-8000-00000000000${last}`;
const sale = (last: number, soldAt: string): WaitingSale => ({
  key: uuid(last),
  soldAt,
  buyer: { id: uuid(9), name: "Aisyah Putri", className: "7A" },
  items: [{ itemId: uuid(8), quantity: 2 }],
  otherAmount: 0,
  total: 10_000,
  counted: 10_000,
});
const desk = deskOf("sari", "school", "stall");
const early = sale(1, "2027-01-11T03:00:00.000Z");
const late = sale(2, "2027-01-11T04:00:00.000Z");

beforeEach(() => localStorage.clear());

it("keeps purchases until they are dealt with, oldest first and unreadable in the storage", async () => {
  await keepSale(desk, late);
  await keepSale(desk, early);
  expect(await readSales(desk)).toEqual([early, late]);
  expect(JSON.stringify(localStorage)).not.toContain("Aisyah");
  await keepSale(desk, { ...early, refused: "Saldo tidak cukup" });
  dropSale(desk, late);
  expect(await readSales(desk)).toEqual([{ ...early, refused: "Saldo tidak cukup" }]);
});

it("shows them to nobody else, and still has them after signing out", async () => {
  await keepSale(desk, early);
  await saveExamDraft("child", "exam", {
    waiting: { [uuid(1)]: "B" },
    unsure: [],
    struck: {},
    marked: {},
  });
  clearExamDrafts();
  await forgetKeys();
  expect((await readExamDraft("child", "exam")).waiting).toEqual({});
  expect(await readSales(deskOf("budi", "school", "stall"))).toEqual([]);
  expect(await readSales(desk)).toEqual([early]);
});

it("passes over what is damaged", async () => {
  await keepSale(desk, early);
  localStorage.setItem(`sale:v1:${desk}:${late.key}`, "x");
  expect(await readSales(desk)).toEqual([early]);
});
