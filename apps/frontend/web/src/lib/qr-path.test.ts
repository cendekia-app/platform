import decodeQR from "qr/decode.js";
import { expect, test } from "vitest";

import { printedCode } from "./card-code";
import { qrPath } from "./qr-path";

const code = "ABCDEFGHIJKLMNOPQRSTUVWXYZ";

test("a printed QR reads back as the card's code", () => {
  const { size, path } = qrPath(printedCode(code));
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
