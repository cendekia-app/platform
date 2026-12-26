import { UsersIcon } from "@heroicons/react/20/solid";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { domAnimation, LazyMotion } from "motion/react";
import { Toaster } from "sonner";
import { describe, expect, it, vi } from "vitest";

import { CrudPage, RULES, type CrudConfig } from "./crud-page";

type SampleRow = {
  id: string;
  name: string;
  code: string;
  archived?: boolean;
};

const config: CrudConfig<SampleRow> = {
  title: "Kelas contoh",
  noun: "kelas",
  icon: <UsersIcon aria-hidden />,
  storageKey: "test-crud-kelas",
  consequence: "Data terkait akan dilepas.",
  blank: () => ({ name: "", code: "" }),
  name: (r) => r.name,
  fields: [
    {
      key: "name",
      label: "Nama kelas",
      group: "Umum",
      required: true,
      column: { main: true },
    },
    {
      key: "code",
      label: "Kode",
      group: "Umum",
      validate: RULES.digits(3, "Kode"),
      column: {},
    },
  ],
};

const initialRows: SampleRow[] = [
  { id: "1", name: "Kelas 4A", code: "401" },
  { id: "2", name: "Kelas 4B", code: "402", archived: true },
];

describe("CrudPage", () => {
  it("lists active rows, switches to archived tab, and creates a record", async () => {
    const onCreate = vi.fn<(patch: Omit<SampleRow, "id">) => Promise<SampleRow>>(async (patch) => ({
      id: "3",
      ...patch,
    }));
    render(
      <LazyMotion features={domAnimation} strict>
        <CrudPage config={config} rows={initialRows} onCreate={onCreate} />
        <Toaster />
      </LazyMotion>,
    );

    expect(screen.getByText("Kelas 4A")).toBeVisible();
    expect(screen.queryByText("Kelas 4B")).not.toBeInTheDocument();

    fireEvent.click(screen.getByRole("tab", { name: /Arsip/ }));
    expect(screen.getByText("Kelas 4B")).toBeVisible();

    fireEvent.click(screen.getByRole("button", { name: /Tambah kelas/i }));
    const dialog = screen.getByRole("dialog");
    expect(dialog).toBeVisible();

    const inputs = dialog.querySelectorAll("input");
    fireEvent.change(inputs[0]!, { target: { value: "Kelas 5A" } });
    fireEvent.change(inputs[1]!, { target: { value: "501" } });
    fireEvent.click(screen.getByRole("button", { name: "Simpan" }));

    await waitFor(() =>
      expect(onCreate).toHaveBeenCalledWith(
        expect.objectContaining({ name: "Kelas 5A", code: "501" }),
      ),
    );
  });
});
