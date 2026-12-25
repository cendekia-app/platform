import type { OwnApplication } from "@cendekia/api-client/admission";
import { expect, test } from "vitest";

import { missingPhotos, ownMoves, standingOf } from "./admission-standing";

test("the page says what the family has to do", () => {
  expect(standingOf({ state: "returned", reason: "Foto buram" })).toMatchObject({
    title: "Perlu diperbaiki",
    text: "Foto buram",
  });
  expect(standingOf({ state: "offered", offerUntil: "2027-02-20" }).text).toContain(
    "paling lambat 20 Feb",
  );
  expect(standingOf({ state: "reserve", reservePlace: 3 }).title).toBe("Cadangan nomor 3");
});

test("each state allows its own steps", () => {
  const names = (state: OwnApplication["state"]) =>
    Object.entries(ownMoves({ state }))
      .filter(([, allowed]) => allowed)
      .map(([name]) => name);
  expect(names("draft")).toEqual(["fill"]);
  expect(names("waiting")).toEqual(["correct", "withdraw"]);
  expect(names("returned")).toEqual(["fill", "withdraw"]);
  expect(names("registered")).toEqual(["withdraw"]);
  expect(names("offered")).toEqual(["accept", "withdraw"]);
  expect(names("accepted")).toEqual(["withdraw"]);
  for (const over of ["refused", "enrolled", "declined", "withdrawn", "expired"] as const)
    expect(names(over)).toEqual([]);
});

test("missing photos are counted against what the wave asks for", () => {
  const wave: OwnApplication["wave"] = {
    id: "w",
    name: "Gelombang 1",
    gradeLevel: "Kelas 1",
    schoolYear: "2027/2028",
    endsOn: "2027-02-28",
    documents: ["family_card", "birth_certificate"],
    steps: [],
    ownPapers: [],
    language: "id",
  };
  expect(missingPhotos({ wave, photos: ["family_card"] })).toBe(1);
  expect(missingPhotos({ wave, photos: ["family_card", "birth_certificate"] })).toBe(0);
});
