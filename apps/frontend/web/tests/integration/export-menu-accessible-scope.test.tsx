import { m } from "@cendekia/i18n/messages";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import { ExportMenu } from "~/components/data-transfer/export-menu";
import type { ExportTable } from "~/lib/spreadsheet";

async function openMenu() {
  const trigger = screen.getByRole("button", { name: "Ekspor" });
  trigger.focus();
  fireEvent.keyDown(trigger, { key: "Enter" });
  const container = await screen.findByRole("menu");
  return { trigger, container, menu: within(container) };
}

describe("export menu names", () => {
  it("distinguishes filtered and whole-list actions without changing typeahead or dismissal", async () => {
    const table = vi.fn<() => ExportTable>(() => ({ header: [], rows: [] }));
    render(<ExportMenu subject="contoh" filtered table={table} />);
    const { trigger, container, menu } = await openMenu();
    const shown = menu.getByRole("menuitem", { name: "CSV, Tampilan ini" });
    const all = menu.getByRole("menuitem", { name: "CSV, Semua data" });
    expect(shown).toHaveTextContent(".csv");
    expect(all.textContent).toBe(shown.textContent);

    fireEvent.keyDown(container, { key: "Home" });
    await waitFor(() => expect(shown).toHaveFocus());
    fireEvent.keyDown(shown, { key: "e" });
    const excel = menu.getByRole("menuitem", { name: "Excel, Tampilan ini" });
    await waitFor(() => expect(excel).toHaveFocus());
    fireEvent.keyDown(excel, { key: "ArrowDown" });
    const pdf = menu.getByRole("menuitem", { name: "PDF, Tampilan ini" });
    await waitFor(() => expect(pdf).toHaveFocus());
    fireEvent.keyDown(pdf, { key: "ArrowDown" });
    await waitFor(() => expect(all).toHaveFocus());
    fireEvent.keyDown(all, { key: "Escape" });
    await waitFor(() => expect(trigger).toHaveFocus());
    expect(table).not.toHaveBeenCalled();
  });

  it.each([
    {
      kind: "data",
      filtered: false,
      formats: [/^CSV\s*\.csv$/, /^Excel\s*\.xlsx$/, /^PDF\s*\.pdf$/],
    },
    { kind: "document", filtered: true, formats: [/^Word\s*\.doc$/, /^PDF\s*\.pdf$/] },
  ] as const)(
    "keeps the original names for $kind without two scopes",
    async ({ kind, filtered, formats }) => {
      render(<ExportMenu subject="contoh" kind={kind} filtered={filtered} />);
      const { menu } = await openMenu();
      expect(menu.getAllByRole("menuitem")).toHaveLength(formats.length);
      for (const name of formats) {
        expect(menu.getByRole("menuitem", { name })).not.toHaveAttribute("aria-label");
      }
    },
  );

  it.each([
    ["id", "CSV, Tampilan ini", "CSV, Semua data"],
    ["en", "CSV, This view", "CSV, All data"],
    ["ar", "CSV، هذا العرض", "CSV، جميع البيانات"],
  ] as const)("uses localized scope names in %s", (locale, shown, all) => {
    expect(
      m.kit_export_scoped_format(
        { format: "CSV", scope: m.kit_export_view({}, { locale }) },
        { locale },
      ),
    ).toBe(shown);
    expect(
      m.kit_export_scoped_format(
        { format: "CSV", scope: m.kit_export_all({}, { locale }) },
        { locale },
      ),
    ).toBe(all);
  });
});
