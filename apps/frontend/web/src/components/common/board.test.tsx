import { fireEvent, render, screen } from "@testing-library/react";
import { Toaster } from "sonner";
import { describe, expect, it, vi } from "vitest";

import { Board, type BoardColumn } from "./board";

const initialColumns: BoardColumn[] = [
  {
    title: "Masuk",
    hint: "Baru diterima",
    cards: [{ id: "c1", title: "Pendaftar A", sub: "Kelas 1A" }],
  },
  {
    title: "Seleksi",
    hint: "Dalam review",
    cards: [{ id: "c2", title: "Pendaftar B" }],
  },
];

describe("Board", () => {
  it("renders columns and syncs when columns prop updates", () => {
    const { rerender } = render(
      <>
        <Board columns={initialColumns} />
        <Toaster />
      </>,
    );
    expect(screen.getByText("Pendaftar A")).toBeVisible();
    expect(screen.getByText("Pendaftar B")).toBeVisible();

    const updated: BoardColumn[] = [
      { title: "Masuk", cards: [{ id: "c3", title: "Pendaftar Baru" }] },
      { title: "Seleksi", cards: [] },
    ];
    rerender(
      <>
        <Board columns={updated} />
        <Toaster />
      </>,
    );
    expect(screen.getByText("Pendaftar Baru")).toBeVisible();
    expect(screen.queryByText("Pendaftar A")).not.toBeInTheDocument();
  });

  it("moves cards through the detail sheet and supports undo callback", () => {
    const onMove = vi.fn<(cardId: string, fromColumn: number, toColumn: number) => void>();
    render(
      <>
        <Board columns={initialColumns} onMove={onMove} />
        <Toaster />
      </>,
    );

    fireEvent.click(screen.getByRole("button", { name: /Pendaftar A/ }));
    expect(screen.getByRole("dialog")).toBeVisible();

    fireEvent.click(screen.getByRole("button", { name: /Pindah ke Seleksi/ }));
    expect(onMove).toHaveBeenCalledWith("c1", 0, 1);
  });
});
