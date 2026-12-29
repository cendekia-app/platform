import { readdirSync } from "node:fs";
import { readFile } from "node:fs/promises";
import { join } from "node:path";

import { expect, it } from "vitest";

const roots = ["src/app/routes", "src/features"];
const entries = roots.flatMap((root) =>
  readdirSync(root, { withFileTypes: true })
    .filter((entry) => entry.isDirectory() || /\.tsx?$/.test(entry.name))
    .map((entry) => join(root, entry.name)),
);

it.each(entries)("keeps the choice of demo data outside %s", async (entry) => {
  const files = /\.tsx?$/.test(entry)
    ? [entry]
    : readdirSync(entry, { recursive: true, encoding: "utf8" })
        .filter((file) => /\.tsx?$/.test(file))
        .map((file) => join(entry, file));
  const offenders = await Promise.all(
    files.map(async (file) =>
      /VITE_API_MOCK|===\s*apiRepositories/.test(await readFile(file, "utf8")) ? file : null,
    ),
  );
  expect(offenders.filter(Boolean)).toEqual([]);
});
