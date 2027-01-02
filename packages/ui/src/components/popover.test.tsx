import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { Button } from "./button";
import { Popover, PopoverContent, PopoverTrigger } from "./popover";

function FilterPopover() {
  return (
    <>
      <Popover>
        <PopoverTrigger asChild>
          <Button>Filter</Button>
        </PopoverTrigger>
        <PopoverContent aria-label="Filter setoran">
          <Button>Terapkan</Button>
        </PopoverContent>
      </Popover>
      <p>Daftar setoran</p>
    </>
  );
}

describe("Popover", () => {
  it("opens on press and marks the trigger as expanded", () => {
    render(<FilterPopover />);
    const trigger = screen.getByRole("button", { name: "Filter" });
    expect(trigger).toHaveAttribute("aria-expanded", "false");
    fireEvent.click(trigger);
    expect(trigger).toHaveAttribute("aria-expanded", "true");
    expect(screen.getByRole("dialog", { name: "Filter setoran" })).toBeInTheDocument();
  });

  it("closes on Escape and returns focus to the trigger", async () => {
    render(<FilterPopover />);
    const trigger = screen.getByRole("button", { name: "Filter" });
    fireEvent.click(trigger);
    fireEvent.keyDown(screen.getByRole("dialog"), { key: "Escape" });
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    await waitFor(() => expect(trigger).toHaveFocus());
  });

  it("closes on a press outside", async () => {
    render(<FilterPopover />);
    fireEvent.click(screen.getByRole("button", { name: "Filter" }));
    // Radix starts listening for outside presses one tick after opening.
    await new Promise((resolve) => setTimeout(resolve, 0));
    const outside = screen.getByText("Daftar setoran");
    fireEvent.pointerDown(outside, { button: 0 });
    fireEvent.click(outside);
    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
  });
});
