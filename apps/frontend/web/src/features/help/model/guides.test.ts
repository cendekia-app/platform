import { readFileSync } from "node:fs";

import { expect, it } from "vitest";

import { docsPaths, guideFor, pageGuides } from "./guides";

const routes = readFileSync(new URL("../../../app/route-tree.gen.ts", import.meta.url), "utf8");

// AC-002 (spec 0030). No test calls the docs site: the list is checked against its sitemap by hand.
it("maps only pages the app has to guides on the checked list", () => {
  const opened = routes.slice(routes.indexOf("export interface FileRoutesByTo"));
  for (const [route, path] of Object.entries(pageGuides)) {
    expect(opened).toContain(`"${route}": typeof`);
    expect(docsPaths).toContain(path);
  }
  expect(new Set(docsPaths).size).toBe(docsPaths.length);
});

it("falls back to the guide of the role, then to the start of the docs site", () => {
  expect(guideFor("/finance/savings", ["homeroom_teacher"])).toEqual({
    about: "page",
    url: "https://docs.cendekia.app/tabungan/setoran/kelas",
  });
  expect(guideFor("/attendance/daily", ["teacher", "homeroom_teacher"])).toEqual({
    about: "role",
    role: "homeroom_teacher",
    url: "https://docs.cendekia.app/peran/wali-kelas",
  });
  expect(guideFor(undefined, ["teacher"])).toEqual({
    about: "all",
    url: "https://docs.cendekia.app/",
  });
  // A name every object has is not a role.
  expect(guideFor("constructor", ["constructor"]).about).toBe("all");
});
