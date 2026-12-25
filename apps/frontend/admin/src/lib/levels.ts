import type { UnitSummaryLevel } from "@cendekia/api-client/org";

/** The kinds of school, by the short names Indonesian schools use. */
export const levels: Record<UnitSummaryLevel, string> = {
  tk: "TK",
  ra: "RA",
  sd: "SD",
  mi: "MI",
  smp: "SMP",
  mts: "MTs",
  sma: "SMA",
  ma: "MA",
  smk: "SMK",
  pesantren: "Pesantren",
  mdt_ula: "MDT Ula",
  mdt_wustha: "MDT Wustha",
  mdt_ulya: "MDT Ulya",
  pkbm: "PKBM",
  lkp: "LKP",
  office: "Kantor yayasan",
};
