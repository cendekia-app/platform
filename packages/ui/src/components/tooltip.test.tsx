import { act, fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { Button } from "./button";
import { Tooltip } from "./tooltip";

function SearchButton() {
  return (
    <Tooltip content="Cari siswa" shortcut="/">
      <Button size="icon" aria-label="Cari">
        Q
      </Button>
    </Tooltip>
  );
}

describe("Tooltip", () => {
  it("shows on keyboard focus and describes the trigger", () => {
    render(<SearchButton />);
    const trigger = screen.getByRole("button", { name: "Cari" });
    act(() => trigger.focus());
    expect(screen.getByRole("tooltip")).toHaveTextContent("Cari siswa");
    expect(trigger).toHaveAccessibleDescription(/Cari siswa/);
  });

  it("hides on Escape and keeps focus on the trigger", () => {
    render(<SearchButton />);
    const trigger = screen.getByRole("button", { name: "Cari" });
    act(() => trigger.focus());
    fireEvent.keyDown(document.activeElement as HTMLElement, { key: "Escape" });
    expect(screen.queryByRole("tooltip")).not.toBeInTheDocument();
    expect(trigger).toHaveFocus();
  });
});
