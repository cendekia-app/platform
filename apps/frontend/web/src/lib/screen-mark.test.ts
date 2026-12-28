import { expect, it } from "vitest";

import { findMark, markPixels, markSize } from "./screen-mark";

const pupils = [11, 222, 3333, 44_444];
const width = 640;
const height = 520;

/** A white page with black lines of text, cut out at an odd place, as a screenshot of a pupil shows it. */
function screenshot(trace?: number) {
  const data = new Uint8ClampedArray(width * height * 4).fill(255);
  const { side, pixels } = markPixels(trace ?? 0);
  const square = markSize / side;
  for (let y = 0; y < height; y++)
    for (let x = 0; x < width; x++) {
      const at = (y * width + x) * 4;
      const column = Math.floor((x + 137) / square) % side;
      const cell = ((Math.floor((y + 61) / square) % side) * side + column) * 4;
      const alpha = trace === undefined ? 0 : (pixels[cell + 3] ?? 0) / 255;
      const page = y % 30 < 14 && x % 7 < 4 ? 20 : 250;
      data.fill(Math.round(page * (1 - alpha) + (pixels[cell] ?? 0) * alpha), at, at + 3);
    }
  return { width, height, data };
}

it("names the pupil whose screen it was", async () => {
  expect(await findMark(screenshot(3333), pupils)).toEqual({ how: "student", trace: 3333 });
});

it("names nobody for a screen of another class", async () => {
  expect(await findMark(screenshot(98_765), pupils)).toEqual({ how: "other" });
});

it("names nobody for a picture of something else", async () => {
  expect(await findMark(screenshot(), pupils)).toEqual({ how: "nothing" });
}, 60_000); // It looks at every size, which takes a busy CI machine more than the usual 15 seconds.
