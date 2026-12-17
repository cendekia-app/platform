import { readFileSync } from "node:fs";

import { describe, expect, it } from "vitest";

import { isLevel, LEVELS, levelInfo } from "./levels";

describe("levels", () => {
  const go = readFileSync(
    new URL("../../../../apps/backend/modules/org/internal/domain/level.go", import.meta.url),
    "utf-8",
  );

  it("are exactly the backend's levels, in the same order", () => {
    const list = /var Levels = \[\]string\{([^}]*)\}/.exec(go)?.[1];
    expect(list, "Levels slice not found in level.go").toBeDefined();
    expect([...(list ?? "").matchAll(/"([^"]+)"/g)].map((m) => m[1])).toEqual([...LEVELS]);
  });
  it("match the backend labels and ministries in display order", () => {
    const entries = /^var LevelInfos = \[\]LevelInfo\{\r?\n([\s\S]*?)^\}[ \t]*\r?$/m.exec(go)?.[1];
    if (!entries?.trim()) throw new Error("LevelInfos slice not found or empty in level.go");
    const backend = entries
      .trim()
      .split(/\r?\n/)
      .map((line) => {
        const row = /^\s*\{"([^"]+)",\s*"([^"]+)",\s*"([^"]+)"\},\s*$/.exec(line);
        if (!row) throw new Error(`Unexpected LevelInfos row in level.go: ${line.trim()}`);
        const [, code, label, ministry] = row;
        return { code, label, ministry };
      });
    expect(backend).toEqual(
      LEVELS.map((code) => {
        const { label, ministry } = levelInfo(code);
        return { code, label, ministry };
      }),
    );
  });

  it("know their ministry and grades", () => {
    expect(levelInfo("mts")).toEqual({
      label: "MTs",
      ministry: "kemenag",
      grades: ["7", "8", "9"],
    });
    expect(levelInfo("tk").grades).toEqual(["A", "B"]);
    expect(isLevel("mi")).toBe(true);
    expect(isLevel("kampus")).toBe(false);
  });
});
