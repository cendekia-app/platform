import { expect, it } from "vitest";

import { cssVariables } from "./css-variables";

it("skips commented blocks before selecting the active theme", () => {
  const css = `
/*
.dark {
  --ring: #ffffff;
}
*/
.dark {
  --ring: #7B9CFF;
}`;
  expect(cssVariables(css, ".dark").get("ring")).toBe("#7b9cff");
});

it("ignores disabled declarations and examples inside the active theme", () => {
  const css = `
.dark {
  /* --ring: #7b9cff; */
  /* Reserved example: --info: #7b9cff; */
  --canvas: #0e0e10;
}`;
  expect(cssVariables(css, ".dark")).toEqual(new Map([["canvas", "#0e0e10"]]));
});
