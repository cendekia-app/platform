import {
  AcademicCapIcon,
  BanknotesIcon,
  ChartBarIcon,
  FingerPrintIcon,
  KeyIcon,
} from "@heroicons/react/24/outline";
import { describe, expect, it } from "vitest";

import { figureGlyph } from "./glyph-for";

describe("figureGlyph", () => {
  it("maps Indonesian domain labels to matching glyphs", () => {
    expect(figureGlyph("Saldo tabungan Rp")).toBe(BanknotesIcon);
    expect(figureGlyph("Tingkat hadir hari ini")).toBe(FingerPrintIcon);
    expect(figureGlyph("Rata-rata nilai rapor")).toBe(AcademicCapIcon);
    expect(figureGlyph("Akses sedang berlaku")).toBe(KeyIcon);
    expect(figureGlyph("Hitung uang fisik")).toBe(BanknotesIcon);
  });

  it("falls back to ChartBarIcon for generic labels", () => {
    expect(figureGlyph("Indikator kinerja")).toBe(ChartBarIcon);
  });
});
