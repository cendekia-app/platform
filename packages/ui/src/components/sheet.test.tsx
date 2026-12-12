import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { Button } from "./button";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
  SheetTrigger,
} from "./sheet";

function DetailSheet() {
  return (
    <Sheet>
      <SheetTrigger asChild>
        <Button>Lihat detail</Button>
      </SheetTrigger>
      <SheetContent>
        <SheetHeader closeLabel="Tutup">
          <SheetTitle>Siti Aminah</SheetTitle>
          <SheetDescription>Kelas 4A</SheetDescription>
        </SheetHeader>
        <SheetBody>
          <Button>Catat setoran</Button>
        </SheetBody>
      </SheetContent>
    </Sheet>
  );
}

describe("Sheet", () => {
  it("opens as a named modal dialog with focus inside", () => {
    render(<DetailSheet />);
    fireEvent.click(screen.getByRole("button", { name: "Lihat detail" }));
    const sheet = screen.getByRole("dialog", { name: "Siti Aminah" });
    expect(sheet).toHaveAccessibleDescription("Kelas 4A");
    expect(sheet).toContainElement(document.activeElement as HTMLElement);
  });

  it("closes on Escape and returns focus to the trigger", async () => {
    render(<DetailSheet />);
    const trigger = screen.getByRole("button", { name: "Lihat detail" });
    trigger.focus();
    fireEvent.click(trigger);
    fireEvent.keyDown(screen.getByRole("dialog"), { key: "Escape" });
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    await waitFor(() => expect(trigger).toHaveFocus());
  });

  it("traps focus inside the panel", () => {
    render(<DetailSheet />);
    fireEvent.click(screen.getByRole("button", { name: "Lihat detail" }));
    screen.getByRole("button", { name: "Catat setoran" }).focus();
    fireEvent.keyDown(screen.getByRole("dialog"), { key: "Tab" });
    expect(screen.getByRole("button", { name: "Tutup" })).toHaveFocus();
  });
});
