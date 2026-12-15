import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from "./command";

function Palette({ onSelect }: { onSelect: (page: string) => void }) {
  return (
    <Command label="Cari halaman">
      <CommandInput />
      <CommandList>
        <CommandEmpty>Tidak ada yang cocok.</CommandEmpty>
        <CommandGroup heading="Halaman">
          <CommandItem onSelect={() => onSelect("setoran")}>Setoran Kelas</CommandItem>
          <CommandItem onSelect={() => onSelect("rekening")}>Rekening</CommandItem>
        </CommandGroup>
      </CommandList>
    </Command>
  );
}

describe("Command", () => {
  it("narrows the list as the person types and says when nothing matches", () => {
    render(<Palette onSelect={() => {}} />);
    const input = screen.getByRole("combobox", { name: "Cari halaman" });

    fireEvent.change(input, { target: { value: "reken" } });
    expect(screen.getByRole("option", { name: "Rekening" })).toBeInTheDocument();
    expect(screen.queryByRole("option", { name: "Setoran Kelas" })).not.toBeInTheDocument();

    fireEvent.change(input, { target: { value: "gaji" } });
    expect(screen.getByText("Tidak ada yang cocok.")).toBeInTheDocument();
  });

  it("runs the highlighted item with the keyboard", () => {
    const onSelect = vi.fn<(page: string) => void>();
    render(<Palette onSelect={onSelect} />);
    const input = screen.getByRole("combobox", { name: "Cari halaman" });

    expect(screen.getByRole("option", { name: "Setoran Kelas" })).toHaveAttribute(
      "aria-selected",
      "true",
    );
    fireEvent.keyDown(input, { key: "ArrowDown" });
    expect(screen.getByRole("option", { name: "Rekening" })).toHaveAttribute(
      "aria-selected",
      "true",
    );
    fireEvent.keyDown(input, { key: "Enter" });
    expect(onSelect).toHaveBeenCalledWith("rekening");
  });

  it("shows what follows the search field at the end of its row", () => {
    render(
      <Command label="Cari halaman">
        <CommandInput>
          <kbd>Esc</kbd>
        </CommandInput>
      </Command>,
    );
    const row = screen.getByRole("combobox").parentElement;
    expect(row).toHaveTextContent("Esc");
  });
});
