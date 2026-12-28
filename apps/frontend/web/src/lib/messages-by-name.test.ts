import { expect, it } from "vitest";

const sources = import.meta.glob<string>(["~/**/*.{ts,tsx}", "!~/**/*.test.*"], {
  eager: true,
  import: "default",
  query: "?raw",
});

it("names every message in full, because m[key] puts all texts of all languages in the first load", () => {
  expect(Object.keys(sources).length).toBeGreaterThan(500);
  expect(Object.keys(sources).filter((file) => /\bm\[/.test(sources[file] ?? ""))).toEqual([]);
});
