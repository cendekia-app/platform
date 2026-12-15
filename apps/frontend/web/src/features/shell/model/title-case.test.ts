import { describe, expect, it } from "vitest";

import { titleCase } from "./title-case";

describe("titleCase", () => {
  it.each([
    ["Setoran kelas", "Setoran Kelas"],
    ["Data induk", "Data Induk"],
    ["Surat masuk dan keluar", "Surat Masuk dan Keluar"],
    ["dan seterusnya", "Dan Seterusnya"],
    ["Rekap SDM", "Rekap SDM"],
    ["Nilai e-rapor", "Nilai e-Rapor"],
    ["Buku e-Rapor", "Buku e-Rapor"],
    ["Ringkasan  bulanan", "Ringkasan  Bulanan"],
    ["", ""],
  ])("%s reads %s", (label, title) => {
    expect(titleCase(label)).toBe(title);
  });
});
