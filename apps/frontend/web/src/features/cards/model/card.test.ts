import { expect, test } from "vitest";

import { batches, cardState, sheetsOf } from "./card";

test("large groups are asked and printed in parts", () => {
  const many = Array.from({ length: 101 }, (_, i) => i);
  expect(batches(many).map((part) => part.length)).toEqual([100, 1]);
  expect(sheetsOf(many)).toHaveLength(11);
  expect(sheetsOf([])).toEqual([]);
});

test("a card says why it no longer works", () => {
  const card = {
    id: "c",
    holderKind: "student",
    holderId: "h",
    issuedAt: "2027-01-05T01:00:00Z",
    version: 1,
  } as const;
  expect(cardState().label).toBe("Belum ada kartu");
  expect(cardState(card)).toMatchObject({ tone: "success", label: "Aktif" });
  expect(cardState({ ...card, blockedReason: "lost" }).label).toBe("Diblokir: hilang");
});
