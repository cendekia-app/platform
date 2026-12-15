import { MagnifyingGlassIcon } from "@phosphor-icons/react";
import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import { Button } from "./button";
import { EmptyState } from "./empty-state";

const onAdd = vi.fn<() => void>();
const addDeposit = <Button onClick={onAdd}>Catat setoran</Button>;
const searchIcon = <MagnifyingGlassIcon />;

describe("EmptyState", () => {
  it("says what is missing and offers one action", () => {
    render(
      <EmptyState
        title="Belum ada setoran bulan ini"
        description="Setoran yang dicatat muncul di sini."
        action={addDeposit}
      />,
    );
    expect(screen.getByText("Belum ada setoran bulan ini")).toBeVisible();
    expect(screen.getByText("Setoran yang dicatat muncul di sini.")).toBeVisible();
    const actions = screen.getAllByRole("button");
    expect(actions).toHaveLength(1);
    fireEvent.click(screen.getByRole("button", { name: "Catat setoran" }));
    expect(onAdd).toHaveBeenCalledOnce();
  });

  it("keeps its glyph away from screen readers", () => {
    const { container } = render(
      <EmptyState title="Tidak ada hasil untuk “Budi”" icon={searchIcon} />,
    );
    const glyph = container.querySelector("svg");
    expect(glyph).toBeInTheDocument();
    expect(glyph?.closest('[aria-hidden="true"]')).toBeInTheDocument();
  });

  it("leaves out the description when there is none", () => {
    render(<EmptyState title="Belum ada dokumen" />);
    expect(screen.getByText("Belum ada dokumen").parentElement?.children).toHaveLength(1);
  });
});
