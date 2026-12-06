import { readdirSync, readFileSync } from "node:fs";

import { describe, expect, it } from "vitest";

// Paraglide merges a locale's files into one set of messages, and a key in two files silently keeps the last one.
const dir = new URL("./locales/", import.meta.url);
const locales = readdirSync(dir);
const keysOf = (locale: string, file: string): string[] =>
  Object.keys(JSON.parse(readFileSync(new URL(`${locale}/${file}`, dir), "utf-8"))).filter(
    (k) => k !== "$schema",
  );

describe("locales", () => {
  it("never repeat a key across files", () => {
    const repeats: string[] = [];
    for (const locale of locales) {
      const seen = new Map<string, string>();
      for (const file of readdirSync(new URL(`${locale}/`, dir))) {
        for (const key of keysOf(locale, file)) {
          if (seen.has(key)) repeats.push(`${locale}: ${key} is in ${seen.get(key)} and ${file}`);
          seen.set(key, file);
        }
      }
    }
    expect(repeats).toEqual([]);
  });
  it("only translate keys the Indonesian base has; a missing one falls back to Indonesian", () => {
    const files = readdirSync(new URL("id/", dir));
    const problems: string[] = [];
    for (const locale of locales) {
      const own = readdirSync(new URL(`${locale}/`, dir));
      if (own.join() !== files.join()) problems.push(`${locale} has files ${own.join(", ")}`);
      for (const file of files) {
        const base = new Set(keysOf("id", file));
        for (const key of keysOf(locale, file))
          if (!base.has(key)) problems.push(`${locale}/${file}: ${key} is not in id`);
      }
    }
    expect(problems).toEqual([]);
  });
});
