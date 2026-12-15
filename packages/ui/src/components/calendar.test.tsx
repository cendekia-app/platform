import { fireEvent, render } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { Calendar } from "./calendar";

const day = (container: HTMLElement, date: string) =>
  container.querySelector<HTMLButtonElement>(`[data-date="${date}"]`);

describe("Calendar", () => {
  it("keeps the keyboard focus on a day that can be picked", () => {
    const { container } = render(
      <Calendar value="2026-12-14" today="2026-12-14" max="2026-12-15" onSelect={() => {}} />,
    );
    day(container, "2026-12-14")?.focus();
    fireEvent.keyDown(document.activeElement!, { key: "ArrowRight" });
    expect(day(container, "2026-12-15")).toHaveFocus();
    fireEvent.keyDown(document.activeElement!, { key: "ArrowDown" });
    expect(day(container, "2026-12-15")).toHaveFocus();
    expect(day(container, "2026-12-15")).toHaveAttribute("tabindex", "0");
  });

  it("leaves focus on the month button after a key move, not on the day", () => {
    const { container, getByRole } = render(
      <Calendar value="2026-12-14" today="2026-12-14" onSelect={() => {}} />,
    );
    day(container, "2026-12-14")?.focus();
    fireEvent.keyDown(document.activeElement!, { key: "ArrowRight" });
    const next = getByRole("button", { name: /berikut|next/i });
    next.focus();
    fireEvent.click(next);
    expect(next).toHaveFocus();
  });
});
