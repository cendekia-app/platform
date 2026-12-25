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

test("a family with a seat reads what is still asked", () => {
  const later = (agreedAt?: string) => ({
    sections: [],
    missing: [],
    statements: [
      { number: 1, title: "Tata tertib", text: "Isi", ...(agreedAt ? { agreedAt } : {}) },
    ],
  });
  const text = (own: Pick<OwnApplication, "later">) =>
    standingOf({ state: "accepted", ...own }).text;
  expect(text({ later: later() })).toContain("Lengkapi daftar ulang di bawah");
  expect(
    text({ later: { ...later("2027-03-01T03:00:00Z"), missing: ["child.nickname"] } }),
  ).toContain("Lengkapi daftar ulang di bawah");
  expect(text({ later: later("2027-03-01T03:00:00Z") })).toContain("Tunjukkan dokumen asli");
  expect(text({})).toContain("kode pendaftaran");
});

test("missing photos are counted against what is asked", () => {
  expect(missingPhotos(["family_card", "birth_certificate"], ["family_card"])).toBe(1);
  expect(missingPhotos(["family_card"], ["family_card", "birth_certificate"])).toBe(0);
});
