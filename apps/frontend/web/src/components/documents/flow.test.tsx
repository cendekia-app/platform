import { fireEvent, render, screen } from "@testing-library/react";
import { domAnimation, LazyMotion } from "motion/react";
import { Toaster } from "sonner";
import { describe, expect, it } from "vitest";

import {
  createDocument,
  createDocumentStore,
  DEFAULT_DOC_CONTEXT,
  DocumentDataContext,
  DocumentLibrary,
  DocumentList,
  documentFlow,
  type DocContextData,
} from "./index";

const testCtx: DocContextData = {
  ...DEFAULT_DOC_CONTEXT,
  school: { ...DEFAULT_DOC_CONTEXT.school, short: "SD Bina Bangsa", name: "SD Bina Bangsa" },
  actorName: "Siti Aminah",
  todayIso: "2026-08-17",
  students: [{ id: "s1", name: "Rafi Pratama", nis: "202601", className: "4A" }],
  staff: [{ id: "g1", name: "Budi Santoso", position: "Wali Kelas 4A" }],
  rombels: [{ id: "r1", name: "4A", grade: "4", homeroom: "Budi Santoso" }],
};

function wrap(node: React.ReactNode) {
  return (
    <LazyMotion features={domAnimation} strict>
      <DocumentDataContext.Provider value={testCtx}>
        {node}
        <Toaster />
      </DocumentDataContext.Provider>
    </LazyMotion>
  );
}

describe("DocumentLibrary & DocumentWorkspace", () => {
  it("filters templates by category/search, starts a draft, and submits in workspace", () => {
    const store = createDocumentStore();
    render(wrap(<DocumentLibrary store={store} />));

    expect(screen.getByText("Surat keterangan aktif")).toBeVisible();
    expect(screen.getByText("Kuitansi pembayaran")).toBeVisible();

    const search = screen.getByLabelText("Cari templat");
    fireEvent.change(search, { target: { value: "zzzz-tidak-ada" } });
    expect(screen.getByText("Tidak ada templat yang cocok.")).toBeVisible();
    fireEvent.click(screen.getByRole("button", { name: "Tampilkan semua" }));
    expect(screen.getByText("Kuitansi pembayaran")).toBeVisible();

    fireEvent.click(screen.getByRole("button", { name: /Kuitansi pembayaran/ }));
    expect(screen.getByRole("dialog")).toBeVisible();
    expect(store.all()).toHaveLength(1);

    fireEvent.click(screen.getByRole("button", { name: "Terbitkan" }));
    expect(store.all()[0]?.status).toBe("approved");
    expect(store.all()[0]?.number).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: /Tutup/ }));
  });

  it("filters documents in DocumentList by status tab", () => {
    const store = createDocumentStore();
    const draft = createDocument("active-letter", { data: testCtx, store });
    const issued = createDocument("receipt", {
      data: testCtx,
      store,
      number: "001/KWT/2026",
    });

    render(wrap(<DocumentList store={store} onOpen={() => {}} />));
    expect(screen.getAllByText(draft.title).length).toBeGreaterThan(0);
    expect(screen.getByText("001/KWT/2026")).toBeVisible();

    fireEvent.click(screen.getByRole("tab", { name: /Disetujui/ }));
    expect(screen.queryByText(draft.title)).not.toBeInTheDocument();
    expect(screen.getByText("001/KWT/2026")).toBeVisible();
    expect(screen.getAllByText(issued.title).length).toBeGreaterThan(0);
  });

  it("opens single-template documentFlow directly in workspace", () => {
    const store = createDocumentStore();
    const SingleFlow = documentFlow({ templates: ["active-letter"], store });
    render(wrap(<SingleFlow open onOpenChange={() => {}} />));

    expect(store.all()).toHaveLength(1);
    expect(store.all()[0]?.template).toBe("active-letter");
    expect(screen.getByRole("button", { name: "Ajukan persetujuan" })).toBeVisible();
  });
});
