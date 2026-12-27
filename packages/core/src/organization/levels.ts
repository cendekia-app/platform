/**
 * Unit levels (jenjang). The codes are the backend's: modules/org/internal/domain/level.go and the unit table's
 * CHECK constraint. A new level is added there and here in the same change; levels.test.ts fails if they differ.
 */

export const LEVELS = [
  "tk",
  "ra",
  "sd",
  "mi",
  "smp",
  "mts",
  "sma",
  "ma",
  "smk",
  "pesantren",
  "mdt_ula",
  "mdt_wustha",
  "mdt_ulya",
  "pkbm",
  "lkp",
  "office",
] as const;

/** A unit level code, as stored by the backend. */
export type Level = (typeof LEVELS)[number];

/** Which ministry oversees the level: it decides the government system (Dapodik or EMIS). An office has none. */
export type Ministry = "kemendikdasmen" | "kemenag" | "none";

/** What the app needs to know about a level. */
export interface LevelInfo {
  /** Short name schools use: "MTs". */
  label: string;
  ministry: Ministry;
  /** Grade (kelas) names in order; TK and RA use groups A and B. Empty when the unit sets its own. */
  grades: readonly string[];
}

const range = (from: number, to: number) =>
  Array.from({ length: to - from + 1 }, (_, i) => String(from + i));

const INFO: Record<Level, LevelInfo> = {
  tk: { label: "TK", ministry: "kemendikdasmen", grades: ["A", "B"] },
  ra: { label: "RA", ministry: "kemenag", grades: ["A", "B"] },
  sd: { label: "SD", ministry: "kemendikdasmen", grades: range(1, 6) },
  mi: { label: "MI", ministry: "kemenag", grades: range(1, 6) },
  smp: { label: "SMP", ministry: "kemendikdasmen", grades: range(7, 9) },
  mts: { label: "MTs", ministry: "kemenag", grades: range(7, 9) },
  sma: { label: "SMA", ministry: "kemendikdasmen", grades: range(10, 12) },
  ma: { label: "MA", ministry: "kemenag", grades: range(10, 12) },
  smk: { label: "SMK", ministry: "kemendikdasmen", grades: range(10, 13) },
  pesantren: { label: "Pesantren", ministry: "kemenag", grades: [] },
  mdt_ula: { label: "MDT Ula", ministry: "kemenag", grades: range(1, 4) },
  mdt_wustha: { label: "MDT Wustha", ministry: "kemenag", grades: range(1, 2) },
  mdt_ulya: { label: "MDT Ulya", ministry: "kemenag", grades: range(1, 2) },
  pkbm: { label: "PKBM", ministry: "kemendikdasmen", grades: range(1, 12) },
  lkp: { label: "LKP", ministry: "kemendikdasmen", grades: [] },
  office: { label: "Kantor yayasan", ministry: "none", grades: [] },
};

/** Whether s is a level code the backend accepts. */
export function isLevel(s: string): s is Level {
  return (LEVELS as readonly string[]).includes(s);
}

/** Label, ministry and grades of a level. */
export function levelInfo(level: Level): LevelInfo {
  return INFO[level];
}
