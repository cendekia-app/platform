import { readFileSync } from "node:fs";

import { describe, expect, it } from "vitest";

import { isLevel, LEVELS, levelInfo } from "./levels";

describe("levels", () => {
  it("are exactly the backend's levels, in the same order", () => {
    const go = readFileSync(
      new URL("../../../../apps/backend/modules/org/internal/domain/level.go", import.meta.url),
      "utf-8",
    );
    const list = /var Levels = \[\]string\{([^}]*)\}/.exec(go)?.[1];
    expect(list, "Levels slice not found in level.go").toBeDefined();
    expect([...(list ?? "").matchAll(/"([^"]+)"/g)].map((m) => m[1])).toEqual([...LEVELS]);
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
