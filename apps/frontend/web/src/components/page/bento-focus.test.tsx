import { render, screen } from "@testing-library/react";
import { expect, it } from "vitest";

import { Bento, type BentoItem } from "./bento";

function tile(label: string, size: BentoItem["size"], disabled = false): BentoItem {
  return {
    key: label,
    size,
    render: (className) => (
      <article className={className}>
        <button type="button" disabled={disabled}>
          {label}
        </button>
      </article>
    ),
  };
}

const a = tile("A", "wide");
const b = tile("B", "wide");
const c = tile("C", "narrow");

function page(items: BentoItem[]) {
  return (
    <main tabIndex={-1}>
      <button type="button">Page Action</button>
      <section>
        <h2>Page Tiles</h2>
        <Bento items={items} />
      </section>
    </main>
  );
}

it("keeps the focused surviving tile and source order when the grid repacks", () => {
  const view = render(page([a, b, c]));
  const focused = screen.getByRole("button", { name: "C" });
  focused.focus();
  view.rerender(page([a, c]));

  expect(screen.getAllByRole("button").map((button) => button.textContent)).toEqual([
    "Page Action",
    "A",
    "C",
  ]);
  expect(screen.getByRole("button", { name: "C" })).toBe(focused);
  expect(focused).toHaveFocus();
});

it("focuses the next actionable control in source order when the focused tile disappears", () => {
  const unavailable = tile("Unavailable", "narrow", true);
  const view = render(page([a, b, unavailable, c]));
  const remaining = screen.getByRole("button", { name: "C" });
  screen.getByRole("button", { name: "B" }).focus();
  view.rerender(page([a, unavailable, c]));
  expect(remaining).toHaveFocus();
});

it("focuses the section heading when no actionable control follows", () => {
  const unavailable = tile("Unavailable", "narrow", true);
  const view = render(page([a, b, unavailable]));
  const heading = screen.getByRole("heading", { name: "Page Tiles" });
  screen.getByRole("button", { name: "B" }).focus();
  view.rerender(page([a, unavailable]));
  expect(heading).toHaveFocus();
  expect(heading).toHaveAttribute("tabindex", "-1");

  screen.getByRole("button", { name: "A" }).focus();
  view.rerender(page([]));
  expect(heading).toHaveFocus();
});

it("does not move focus when a tile is removed while focus is outside the grid", () => {
  const view = render(page([a, b, c]));
  const outside = screen.getByRole("button", { name: "Page Action" });
  outside.focus();
  view.rerender(page([a, c]));
  expect(outside).toHaveFocus();
});
