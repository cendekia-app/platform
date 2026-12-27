import { expect, test } from "vitest";

import { cssText } from "./use-page-footer";

test("a name can't end the CSS string it stands in", () => {
  expect(cssText("4B | Sitti Nur'aini")).toBe(String.raw`"4B \7c  Sitti Nur\27 aini"`);
  const inside = cssText('"} body { display: none } \\').slice(1, -1);
  expect(inside).not.toMatch(/["{}]/);
  expect(inside.endsWith("\\")).toBe(false);
});
