import { readdirSync, readFileSync, statSync } from "node:fs";

import { describe, expect, it } from "vitest";

// The package's rules, checked so they hold as it grows (README.md).
const src = new URL("./", import.meta.url);
const pkg = JSON.parse(readFileSync(new URL("../package.json", import.meta.url), "utf-8"));
const folders = readdirSync(src).filter((f) => statSync(new URL(f, src)).isDirectory());
const files = (dir: URL): URL[] =>
  readdirSync(dir).flatMap((f) => {
    const u = new URL(f, dir);
    return statSync(u).isDirectory() ? files(new URL(`${f}/`, dir)) : [u];
  });

describe("@cendekia/core", () => {
  it("exports exactly its domain folders, each through its index.ts", () => {
    const domains = folders.filter((f) => readdirSync(new URL(`${f}/`, src)).includes("index.ts"));
    expect(Object.keys(pkg.exports).toSorted()).toEqual(domains.map((d) => `./${d}`).toSorted());
    for (const d of domains) expect(pkg.exports[`./${d}`]).toBe(`./src/${d}/index.ts`);
  });
  it("imports only zod and its own files: no React, no I/O", () => {
    for (const f of files(src).filter((u) => /(?<!\.test)\.ts$/.test(u.pathname))) {
      const imports = [...readFileSync(f, "utf-8").matchAll(/from\s+"([^"]+)"/g)].map(
        (m) => m[1] ?? "",
      );
      for (const i of imports)
        expect(i === "zod" || i.startsWith("."), `${f.pathname}: ${i}`).toBe(true);
    }
  });
});
