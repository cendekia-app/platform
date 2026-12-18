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

  it("announces today separately from the selected date", () => {
    const { container, rerender } = render(
      <Calendar value="2026-12-14" today="2026-12-15" onSelect={() => {}} />,
    );
    const yesterday = day(container, "2026-12-14");
    const today = day(container, "2026-12-15");
    expect(yesterday).toHaveAttribute("aria-pressed", "true");
    expect(yesterday).not.toHaveAttribute("aria-current");
    expect(today).toHaveAttribute("aria-current", "date");
    expect(today).toHaveAttribute("aria-pressed", "false");

    rerender(<Calendar value="2026-12-15" today="2026-12-15" onSelect={() => {}} />);
    expect(today).toHaveAttribute("aria-current", "date");
    expect(today).toHaveAttribute("aria-pressed", "true");
    expect(container.querySelectorAll("[aria-current='date']")).toHaveLength(1);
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

  it("opens a bounded range on its first enabled day, and keeps it after a month click", () => {
    const { container, getByRole } = render(
      <Calendar today="2026-12-14" min="2026-12-20" max="2026-12-25" onSelect={() => {}} />,
    );
    expect(day(container, "2026-12-20")).toHaveAttribute("tabindex", "0");
    fireEvent.click(getByRole("button", { name: /bulan berikutnya|next month/i }));
    expect(day(container, "2026-12-25")).toHaveAttribute("tabindex", "0");
  });
});
