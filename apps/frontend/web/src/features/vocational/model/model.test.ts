import type { Enrolment } from "@cendekia/api-client/roster";
import type {
  CompetencySitter,
  VocationalPartner,
  VocationalPlacement,
} from "@cendekia/api-client/vocational";
import { describe, expect, test } from "vitest";

import { lengthHint, lengthText } from "./length";
import { pickedFrom, pickMore, refusedPupil } from "./picked";
import { changesIn, draftOf, resultsOf, withOutcome } from "./results";
import {
  openPartners,
  partnerStanding,
  placementsIn,
  placementStanding,
  testStanding,
  unreadOf,
  vacancyStanding,
} from "./standing";

const today = "2027-02-10";
const nothing = { assessment: false, reading: false, visit: false };
const placement = (change: Partial<VocationalPlacement> = {}): VocationalPlacement => ({
  id: "p1",
  studentId: "s1",
  name: "Raka Contoh",
  partnerId: "m1",
  partner: "Bengkel Contoh",
  supervisorId: "g1",
  supervisor: "Guru Contoh",
  mentor: "Joko",
  mode: "onsite",
  consent: false,
  starts: "2027-02-01",
  ends: "2027-03-31",
  entries: 0,
  unread: 0,
  visits: 0,
  assessed: false,
  needs: nothing,
  version: 1,
  ...change,
});

const stateOf = (change: Partial<VocationalPlacement>) =>
  placementStanding(placement(change), today).name();

describe("a placement", () => {
  test("shows the most pressing need, and nothing once it is closed", () => {
    expect(stateOf({})).toBe("Sedang PKL");
    expect(stateOf({ starts: "2027-02-11" })).toBe("Belum mulai");
    expect(stateOf({ needs: { assessment: false, reading: true, visit: true } })).toBe(
      "Belum dipantau",
    );
    expect(stateOf({ needs: { assessment: true, reading: true, visit: true } })).toBe(
      "Perlu penilaian",
    );
    expect(stateOf({ assessed: true })).toBe("Sudah dinilai");
    expect(stateOf({ assessed: true, cancelReason: "Mitra tutup" })).toBe("Dibatalkan");
  });

  test("is found by every word, in its view only", () => {
    const items = [
      placement({ needs: { ...nothing, visit: true } }),
      placement({ id: "p2", name: "Sinta Contoh", assessed: true }),
      placement({ id: "p3", name: "Rian Contoh", cancelReason: "Pindah" }),
    ];
    const ids = (...args: [Parameters<typeof placementsIn>[1], string]) =>
      placementsIn(items, ...args).map(({ id }) => id);
    expect(ids("perlu", "")).toEqual(["p1"]);
    expect(ids("berjalan", "")).toEqual(["p1"]);
    expect(ids("semua", " bengkel  SINTA ")).toEqual(["p2"]);
    expect(ids("semua", "bengkel lain")).toEqual([]);
  });

  test("marks only the entries on the page, with their versions", () => {
    const entry = { status: "present" as const, text: "Servis" };
    expect(
      unreadOf({
        journal: [
          { ...entry, day: "2027-02-09", read: false, version: 2 },
          { ...entry, day: "2027-02-08", read: true, version: 1 },
        ],
      }),
    ).toEqual([{ day: "2027-02-09", version: 2 }]);
  });
});

test("a partner takes pupils until the last day of its agreement", () => {
  const partner = (change: Partial<VocationalPartner>) =>
    ({ id: "m1", archived: false, agreementUntil: today, ...change }) as VocationalPartner;
  const all = [
    partner({}),
    partner({ id: "m2", agreementUntil: "2027-02-09" }),
    partner({ id: "m3", archived: true }),
    partner({ id: "m4", agreementUntil: undefined }),
    partner({ id: "m5", agreementUntil: undefined, kind: "school" }),
  ];
  expect(openPartners(all, today).map(({ id }) => id)).toEqual(["m1", "m5"]);
  expect(all.map((one) => partnerStanding(one, today).name())).toEqual([
    "Berlaku",
    "Tanpa perjanjian",
    "Diarsipkan",
    "Tanpa perjanjian",
    "Milik sekolah",
  ]);
});

test("the length of an internship counts its last day, and says when class XII needs more", () => {
  const starts = "2027-01-04";
  expect(lengthText({ starts, ends: starts })).toBe("1 hari");
  expect(lengthText({ starts, ends: "2027-01-10" })).toBe("1 minggu");
  expect(lengthHint({ starts, ends: "" })).toBeUndefined();
  expect(lengthHint({ starts, ends: "2027-04-24" })).toContain("15 minggu. Kelas XII");
  expect(lengthHint({ starts, ends: "2027-04-25" })).toBe("16 minggu");
});

test("a vacancy is open through its last day", () => {
  const name = (until: string, closed = false) =>
    vacancyStanding({ until, closed } as Parameters<typeof vacancyStanding>[0], today).name();
  expect([name(today), name("2027-02-09"), name(today, true)]).toEqual([
    "Dibuka",
    "Ditutup",
    "Ditutup",
  ]);
});

test("a test asks for results from its day on", () => {
  const name = (on: string, judged = false) => testStanding({ on, judged }, today).name();
  expect([name("2027-02-11"), name(today), name(today, true)]).toEqual([
    "Direncanakan",
    "Perlu hasil",
    "Ada hasil",
  ]);
});

describe("results", () => {
  const sitters: CompetencySitter[] = [
    { studentId: "s1", name: "Raka", result: { outcome: "competent", score: 85, certificate: "" } },
    { studentId: "s2", name: "Sinta" },
  ];

  test("wait until everybody has one", () => {
    expect(changesIn(sitters, {})).toBe(0);
    expect(resultsOf(sitters, {}).invalid).toBe("Pilih hasil untuk semua peserta.");
    const drafts = { s2: { outcome: "absent" as const, score: "", certificate: "" } };
    expect(changesIn(sitters, drafts)).toBe(1);
    expect(resultsOf(sitters, drafts)).toEqual({
      items: [
        { studentId: "s1", outcome: "competent", score: 85, certificate: "" },
        { studentId: "s2", outcome: "absent", certificate: "" },
      ],
    });
  });

  const wrong = (outcome: "competent" | "not_yet", score: string) =>
    resultsOf(sitters.slice(1), { s2: { outcome, score, certificate: "" } }).invalid;

  test("agree with the score at the limit of 80", () => {
    expect(wrong("competent", "80")).toBeUndefined();
    expect(wrong("competent", "79")).toContain("Sinta");
    expect(wrong("not_yet", "79")).toBeUndefined();
    expect(wrong("not_yet", "80")).toContain("Sinta");
    expect(wrong("competent", "101")).toContain("0 sampai 100");
    expect(wrong("competent", "8a")).toContain("0 sampai 100");
  });

  test("lose what the new outcome cannot have", () => {
    const draft = { ...draftOf(sitters[0]!), certificate: "LSP-1" };
    expect(withOutcome(draft, "not_yet")).toEqual({
      outcome: "not_yet",
      score: "85",
      certificate: "",
    });
    expect(withOutcome(draft, "absent")).toEqual({
      outcome: "absent",
      score: "",
      certificate: "",
    });
  });
});

const shown = (studentId: string, studentName: string) => [{ studentId, studentName } as Enrolment];

test("a refused pupil is named, also after another class was opened", () => {
  const one = pickMore(pickedFrom(), ["s1"], shown("s1", "Raka"));
  const both = pickMore(one, ["s1", "s2"], shown("s2", "Sinta"));
  const refusal = (location: string) =>
    refusedPupil({ title: "Murid ini tidak aktif", errors: [{ location }] }, both);
  expect(refusal("body.studentIds[0]")).toBe("Raka: Murid ini tidak aktif");
  expect(refusal("body.studentIds[1]")).toBe("Sinta: Murid ini tidak aktif");
  expect(refusal("body.ends")).toBeUndefined();
});
