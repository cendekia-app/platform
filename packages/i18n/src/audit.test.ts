import { describe, expect, it } from "vitest";

import { actionName, fieldName, valueText } from "./audit";

describe("audit words", () => {
  it("names an audited action", () => {
    expect(actionName("org.unit.move")).toBe("Memindahkan sekolah");
    expect(actionName("finance.deposit.create")).toBe("Membuat setoran");
    expect(actionName("people.student.create")).toBe("Menambah murid");
    expect(actionName("finance.fee_bill_run.issue")).toBe("Menerbitkan tagihan");
    expect(actionName("org.fee_authority.decide")).toBe("Memutuskan izin memungut biaya");
    expect(actionName("people.biodata.update")).toBe("Mengubah biodata murid");
  });

  it("says what was done and where for an action without words, never its code", () => {
    expect(actionName("canteen.correction.approve")).toBe("Menyetujui data di Kantin");
    expect(actionName("transport.trip.start")).toBe("Mengubah data di Antar jemput");
    expect(actionName("brand_new.thing.create")).toBe("Mengubah data");
  });

  it("names a field and keeps the code of one without words", () => {
    expect(fieldName("classGroupId")).toBe("Rombel");
    expect(fieldName("assignment.position")).toBe("Jabatan");
    expect(fieldName("counts.students.create")).toBe("Murid, Baru");
    expect(fieldName("other")).toBe("other");
  });

  it("writes a recorded value for a reader", () => {
    expect(valueText("status", "disputed")).toBe("Ada selisih");
    expect(valueText("name", "active")).toBe("active");
    expect(valueText("receivedAmount", 300_000)).toMatch(/^Rp\s300\.000$/);
    expect(valueText("version", 3)).toBe("3");
    expect(valueText("startsOn", "2027-01-12")).toBe("12 Januari 2027");
    expect(valueText("effectiveAt", "2027-01-12T02:14:00Z")).toBe("12 Jan 2027, 09.14");
    expect(valueText("enabled", false)).toBe("Tidak");
    expect(valueText("archived", "false")).toBe("Tidak");
    expect(valueText("part", "arrival")).toBe("Murid dari luar negeri");
    expect(valueText("note", null)).toBe("–");
    expect(valueText("classGroupId", "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69")).toBe("Data terkait");
    expect(valueText("tags", ["a"])).toBe('["a"]');
    expect(valueText("data", ["classes", "students"])).toBe("Kelas, Siswa");
  });
});
