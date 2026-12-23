import { expect, it } from "vitest";

import { paymentProblem, waitingFor, type PurposePayment } from "./purpose-payment-repository";

const ready = {
  purpose: { id: "p", name: "Seragam", held: 100_000 },
  amount: 100_000,
  sourceId: "safe",
  recipient: "Konveksi",
  reference: "INV-1",
};

it.each([
  [{}, null],
  [{ purpose: undefined }, "purpose"],
  [{ amount: 0 }, "amount"],
  [{ amount: 100_001 }, "amount"],
  [{ sourceId: "" }, "source"],
  [{ recipient: " A " }, "recipient"],
  [{ reference: " " }, "reference"],
])("a payment with %j stops at %s", (patch, field) =>
  expect(paymentProblem({ ...ready, ...patch })?.field ?? null).toBe(field),
);

it("adds up only what still waits for the same purpose", () => {
  const row = (purposeId: string, amount: number, status: PurposePayment["status"]) =>
    ({ purposeId, amount, status }) as PurposePayment;
  const rows = [row("p", 5_000, "pending"), row("p", 7_000, "paid"), row("q", 9_000, "pending")];
  expect(waitingFor(rows, "p")).toBe(5_000);
});
