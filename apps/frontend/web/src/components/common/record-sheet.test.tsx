import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import { RecordSheet, type RecordField } from "./record-sheet";

const fields: RecordField[] = [
  {
    id: "name",
    label: "Nama lengkap",
    value: "Rafi Pratama",
    group: "Identitas",
    edit: { kind: "text", required: true },
  },
];

describe("RecordSheet", () => {
  it("opens in view mode, validates required edit fields, saves, and resets state across records", async () => {
    const onSave = vi.fn<(values: Record<string, string>) => void>();
    const { rerender } = render(
      <RecordSheet
        open
        onOpenChange={() => {}}
        recordKey="rec-1"
        title="Rafi Pratama"
        fields={fields}
        onSave={onSave}
      />,
    );

    expect(screen.getByText("Rafi Pratama", { selector: "dd" })).toBeVisible();
    fireEvent.click(screen.getByRole("button", { name: "Ubah" }));

    const input = screen.getByDisplayValue("Rafi Pratama");
    fireEvent.change(input, { target: { value: "" } });
    fireEvent.click(screen.getByRole("button", { name: "Simpan perubahan" }));
    expect(screen.getByText("Nama lengkap wajib diisi.")).toBeVisible();
    expect(onSave).not.toHaveBeenCalled();

    fireEvent.change(input, { target: { value: "Rafi Nugraha" } });
    fireEvent.click(screen.getByRole("button", { name: "Simpan perubahan" }));
    await waitFor(() => expect(onSave).toHaveBeenCalledWith({ name: "Rafi Nugraha" }));

    // Switching recordKey resets editing mode cleanly back to detail view.
    fireEvent.click(screen.getByRole("button", { name: "Ubah" }));
    expect(screen.getByRole("button", { name: "Simpan perubahan" })).toBeVisible();
    rerender(
      <RecordSheet
        open
        onOpenChange={() => {}}
        recordKey="rec-2"
        title="Siti Nurhaliza"
        fields={[{ ...fields[0]!, value: "Siti Nurhaliza" }]}
        onSave={onSave}
      />,
    );
    expect(screen.queryByRole("button", { name: "Simpan perubahan" })).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Ubah" })).toBeVisible();
  });
});
