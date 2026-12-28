import { m } from "@cendekia/i18n/messages";
import { fireEvent, render, screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";

import { PupilSearch } from "./pupil-finder";

it("lets a teller choose a class by keyboard without assuming the first matching name", () => {
  const onPick = vi.fn<(key: string) => void>();
  const pupils = ["4A", "4B", "4C"].map((group) => ({
    key: group,
    className: group,
    name: "Ayu Contoh",
    closed: group === "4B",
    aside: null,
  }));
  render(<PupilSearch pupils={pupils} onPick={onPick} />);
  const field = screen.getByLabelText(m.teller_find());
  field.focus();
  fireEvent.change(field, { target: { value: "Ayu" } });
  fireEvent.submit(field.closest("form")!);
  expect(onPick).not.toHaveBeenCalled();
  const first = screen.getByRole("button", { name: /4A/ });
  const last = screen.getByRole("button", { name: /4C/ });
  fireEvent.keyDown(field, { key: "ArrowDown" });
  expect(first).toHaveFocus();
  fireEvent.keyDown(first, { key: "ArrowDown" });
  expect(last).toHaveFocus();
  fireEvent.keyDown(last, { key: "ArrowUp" });
  expect(first).toHaveFocus();
  fireEvent.keyDown(first, { key: "ArrowUp" });
  expect(field).toHaveFocus();
  expect(onPick).not.toHaveBeenCalled();
  fireEvent.click(last);
  expect(onPick).toHaveBeenCalledWith("4C");
});
