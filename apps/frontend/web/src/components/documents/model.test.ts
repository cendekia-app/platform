import { describe, expect, it } from "vitest";

import {
  approveDocument,
  changedKeys,
  createDocument,
  createDocumentStore,
  DEFAULT_DOC_CONTEXT,
  formatNumber,
  nextSequence,
  returnDocument,
  reviseDocument,
  saveVersion,
  studentIdOf,
  submitDocument,
  tanggal,
  unitCode,
  verifyCode,
  type DocContextData,
} from "./index";

const ctx: DocContextData = {
  ...DEFAULT_DOC_CONTEXT,
  school: { ...DEFAULT_DOC_CONTEXT.school, short: "SD Bina Bangsa", name: "SD Bina Bangsa" },
  actorName: "Siti Aminah",
  todayIso: "2026-08-17",
  students: [
    { id: "s1", name: "Rafi Pratama", nis: "202601", className: "4A" },
    { id: "s2", name: "Rafi Pratama", nis: "202602", className: "5B" },
  ],
};

describe("document helpers", () => {
  it("builds unit codes and fills numbering templates", () => {
    expect(unitCode("SD Bina Bangsa")).toBe("SD-BB");
    expect(unitCode("MI Daru'l Hikam")).toBe("MI-DH");
    expect(
      formatNumber(
        "{urut:3}/{kode}/{unit}/{bulan}/{bulan:2}/{tahun}",
        7,
        "SK",
        "2026-11-09",
        "SD Bina Bangsa",
      ),
    ).toBe("007/SK/SD-BB/XI/11/2026");
  });

  it("formats Indonesian ISO dates with optional day names", () => {
    expect(tanggal("2026-08-17")).toBe("17 Agustus 2026");
    expect(tanggal("2026-08-17", true)).toBe("Senin, 17 Agustus 2026");
    expect(tanggal("Segera")).toBe("Segera");
    expect(tanggal(undefined)).toBe("");
  });

  it("finds changed keys and verifies codes deterministically", () => {
    expect(changedKeys({ a: "1", b: "2" }, { a: "1", b: "3", c: "4" })).toEqual(["b", "c"]);
    expect(verifyCode("doc-123")).toMatch(/^CDK-[0-9A-F]{4}-[0-9A-F]{4}$/);
    expect(verifyCode("doc-123")).toBe(verifyCode("doc-123"));
  });

  it("resolves student IDs by name and optional class name", () => {
    expect(studentIdOf(ctx.students, "Rafi Pratama", "5B")).toBe("s2");
    expect(studentIdOf(ctx.students, "Rafi Pratama")).toBe("s1");
    expect(studentIdOf(ctx.students, "Tidak Ada")).toBe("");
  });
});

describe("document store and workflow", () => {
  it("runs draft -> submit -> return -> revise -> approve lifecycle", () => {
    const store = createDocumentStore();
    const doc = createDocument("active-letter", { data: ctx, store });

    expect(doc.status).toBe("draft");
    expect(doc.owner).toBe("Siti Aminah");
    expect(store.logOf(doc.id)).toHaveLength(1);

    saveVersion(doc.id, "Perubahan jam", "Siti Aminah", store);
    expect(store.get(doc.id)?.versions).toHaveLength(1);

    submitDocument(doc.id, "Siti Aminah", store);
    expect(store.get(doc.id)?.status).toBe("review");

    returnDocument(doc.id, "Perlu tanggal surat", "Kepala Sekolah", store);
    const returned = store.get(doc.id);
    expect(returned?.status).toBe("returned");
    expect(returned?.reason).toBe("Perlu tanggal surat");

    const revision = reviseDocument(doc.id, "Siti Aminah", store);
    expect(revision?.status).toBe("draft");
    expect(revision?.reason).toBeUndefined();

    const seqBefore = nextSequence("active-letter", 1, store);
    approveDocument(doc.id, "Kepala Sekolah", ctx, store);
    const approved = store.get(doc.id);
    expect(approved?.status).toBe("approved");
    expect(approved?.number).toBeTruthy();
    expect(nextSequence("active-letter", 1, store)).toBe(seqBefore + 1);
  });

  it("archives, unarchives, and resets documents cleanly", () => {
    const store = createDocumentStore();
    const doc = createDocument("active-letter", { data: ctx, store });

    store.archive(doc.id, true, "Admin");
    expect(store.get(doc.id)?.archived).toBe(true);

    store.archive(doc.id, false, "Admin");
    expect(store.get(doc.id)?.archived).toBe(false);

    store.reset([]);
    expect(store.all()).toEqual([]);
  });

  it("throws on unknown templates", () => {
    const store = createDocumentStore();
    expect(() => createDocument("tidak-ada", { store })).toThrow("Unknown template");
  });
});
