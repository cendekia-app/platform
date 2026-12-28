import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { useState } from "react";
import { describe, expect, it, vi } from "vitest";

import { Button } from "./button";
import {
  Menu,
  MenuCheckboxItem,
  MenuContent,
  MenuGroup,
  MenuItem,
  MenuLabel,
  MenuRadioGroup,
  MenuRadioItem,
  MenuSeparator,
  MenuTrigger,
} from "./menu";

function ExportMenu({ onExport }: { onExport: (format: string) => void }) {
  const [paid, setPaid] = useState(true);
  const [order, setOrder] = useState("terbaru");
  return (
    <Menu>
      <MenuTrigger asChild>
        <Button variant="secondary">Ekspor</Button>
      </MenuTrigger>
      <MenuContent>
        <MenuGroup>
          <MenuLabel>Format</MenuLabel>
          <MenuItem onSelect={() => onExport("csv")}>CSV</MenuItem>
          <MenuItem onSelect={() => onExport("pdf")}>PDF</MenuItem>
        </MenuGroup>
        <MenuSeparator />
        <MenuCheckboxItem checked={paid} onCheckedChange={setPaid}>
          Hanya yang lunas
        </MenuCheckboxItem>
        <MenuRadioGroup value={order} onValueChange={setOrder}>
          <MenuRadioItem value="terbaru">Terbaru</MenuRadioItem>
          <MenuRadioItem value="terlama">Terlama</MenuRadioItem>
        </MenuRadioGroup>
        <MenuSeparator />
        <MenuItem tone="danger">Hapus semua</MenuItem>
      </MenuContent>
    </Menu>
  );
}

function trigger() {
  return screen.getByRole("button", { name: "Ekspor" });
}

describe("Menu", () => {
  it("opens from the keyboard with focus on the first item", () => {
    render(<ExportMenu onExport={vi.fn<(format: string) => void>()} />);
    trigger().focus();
    fireEvent.keyDown(trigger(), { key: "ArrowDown" });
    expect(screen.getByRole("menu")).toBeInTheDocument();
    expect(screen.getByRole("menuitem", { name: "CSV" })).toHaveFocus();
  });

  it("gives each row a 44 px touch target and the compact height for a fine pointer", () => {
    render(<ExportMenu onExport={vi.fn<(format: string) => void>()} />);
    fireEvent.keyDown(trigger(), { key: "ArrowDown" });
    expect(screen.getByRole("menuitem", { name: "CSV" })).toHaveClass(
      "min-h-11",
      "pointer-fine:min-h-9",
    );
  });

  it("opens on pointer press", () => {
    render(<ExportMenu onExport={vi.fn<(format: string) => void>()} />);
    const button = trigger();
    fireEvent.pointerDown(button, { button: 0, ctrlKey: false });
    expect(screen.getByRole("menu")).toBeInTheDocument();
    expect(button).toHaveAttribute("aria-expanded", "true");
  });

  it("runs an item, closes and returns focus to the trigger", async () => {
    const onExport = vi.fn<(format: string) => void>();
    render(<ExportMenu onExport={onExport} />);
    trigger().focus();
    fireEvent.keyDown(trigger(), { key: "Enter" });
    fireEvent.click(screen.getByRole("menuitem", { name: "PDF" }));
    expect(onExport).toHaveBeenCalledWith("pdf");
    expect(screen.queryByRole("menu")).not.toBeInTheDocument();
    await waitFor(() => expect(trigger()).toHaveFocus());
  });

  it("closes on Escape and returns focus to the trigger", async () => {
    render(<ExportMenu onExport={vi.fn<(format: string) => void>()} />);
    trigger().focus();
    fireEvent.keyDown(trigger(), { key: "Enter" });
    fireEvent.keyDown(screen.getByRole("menu"), { key: "Escape" });
    expect(screen.queryByRole("menu")).not.toBeInTheDocument();
    await waitFor(() => expect(trigger()).toHaveFocus());
  });

  it("toggles a checkbox item and keeps the menu open", () => {
    render(<ExportMenu onExport={vi.fn<(format: string) => void>()} />);
    fireEvent.keyDown(trigger(), { key: "Enter" });
    const paid = screen.getByRole("menuitemcheckbox", { name: "Hanya yang lunas" });
    expect(paid).toHaveAttribute("aria-checked", "true");
    fireEvent.click(paid);
    expect(screen.getByRole("menu")).toBeInTheDocument();
    expect(paid).toHaveAttribute("aria-checked", "false");
  });

  it("shows a mixed state as a filled box with a dash, not a check", () => {
    render(
      <Menu open>
        <MenuContent>
          <MenuCheckboxItem checked="indeterminate">Semua kelas</MenuCheckboxItem>
        </MenuContent>
      </Menu>,
    );
    const item = screen.getByRole("menuitemcheckbox", { name: "Semua kelas" });
    expect(item).toHaveAttribute("aria-checked", "mixed");
    expect(item).toHaveAttribute("data-state", "indeterminate");
    const [check, dash] = item.querySelectorAll("svg");
    expect(check).toHaveClass("group-data-[state=indeterminate]:hidden");
    expect(dash).toHaveClass("hidden", "group-data-[state=indeterminate]:block");
  });

  it("marks the chosen radio item", () => {
    render(<ExportMenu onExport={vi.fn<(format: string) => void>()} />);
    fireEvent.keyDown(trigger(), { key: "Enter" });
    expect(screen.getByRole("menuitemradio", { name: "Terbaru" })).toHaveAttribute(
      "aria-checked",
      "true",
    );
    fireEvent.click(screen.getByRole("menuitemradio", { name: "Terlama" }));
    fireEvent.keyDown(trigger(), { key: "Enter" });
    expect(screen.getByRole("menuitemradio", { name: "Terlama" })).toHaveAttribute(
      "aria-checked",
      "true",
    );
  });
});
