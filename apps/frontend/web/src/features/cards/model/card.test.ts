import decodeQR from "qr/decode.js";
import { expect, test } from "vitest";

import { batches, cardState, qrPath, sheetsOf } from "./card";

const code = "ABCDEFGHIJKLMNOPQRSTUVWXYZ";

test("a printed QR reads back as the card's code", () => {
  const { size, path } = qrPath(code);
  const scale = 8;
  const edge = (size + 8) * scale;
  const data = new Uint8ClampedArray(edge * edge * 4).fill(255);
  for (const [, x, y] of path.matchAll(/M(\d+) (\d+)/g))
    for (let dy = 0; dy < scale; dy += 1)
      for (let dx = 0; dx < scale; dx += 1) {
        const at = (((Number(y) + 4) * scale + dy) * edge + (Number(x) + 4) * scale + dx) * 4;
        data.fill(0, at, at + 3);
      }
  expect(decodeQR({ width: edge, height: edge, data })).toBe(`CDK1:${code}`);
});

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
