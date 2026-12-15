import { m } from "@cendekia/i18n/messages";
import { act, fireEvent, render, renderHook, screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { DataGrid, useGrid, type GridColumn } from "./data-grid";

type Row = { id: string; name: string; score: number };
const rows: Row[] = Array.from({ length: 5000 }, (_, i) => ({
  id: String(i),
  name: `Murid ${String(i).padStart(4, "0")}`,
  score: i % 100,
}));
const columns: GridColumn<Row>[] = [
  { id: "name", label: "Nama", value: (r) => r.name, main: true, sortable: true },
  { id: "score", label: "Nilai", value: (r) => r.score, align: "right", sortable: true },
];

function Grid({ search = "" }: { search?: string }) {
  const grid = useGrid({ rows, columns, search });
  return <DataGrid grid={grid} caption="Daftar murid" rowKey={(r) => r.id} />;
}

describe("DataGrid", () => {
  // AC-010: 5.000 rows keep fewer than 100 row elements in the DOM while sorting and filtering.
  it("keeps a 5,000-row list under 100 rows in the DOM as it sorts and filters", () => {
    const { rerender } = render(<Grid />);
    const table = screen.getByRole("table", { name: "Daftar murid" });
    expect(within(table).getAllByRole("row").length).toBeLessThan(100);

    fireEvent.click(screen.getByRole("button", { name: /Nilai/ }));
    expect(screen.getByRole("columnheader", { name: /Nilai/ })).toHaveAttribute(
      "aria-sort",
      "ascending",
    );
    expect(within(table).getAllByRole("row").length).toBeLessThan(100);

    rerender(<Grid search="Murid 49" />);
    expect(within(table).getAllByRole("row").length).toBeLessThan(100);
    expect(
      screen.getByRole("button", { name: m.kit_page_number({ page: 2 }) }),
    ).toBeInTheDocument();
  });

  it("goes back to the first page when the search changes", () => {
    const { result, rerender } = renderHook(({ search }) => useGrid({ rows, columns, search }), {
      initialProps: { search: "" },
    });
    act(() => result.current.setPage(3));
    expect(result.current.page).toBe(3);
    rerender({ search: "Murid 1" });
    expect(result.current.page).toBe(1);
  });
});
