import { fireEvent, render, screen } from "@testing-library/react";
import { expect, it } from "vitest";

import { ignoreHeldEnter } from "./held-enter";

it("stops only the repeats of a held Enter", () => {
  render(
    <form onKeyDownCapture={ignoreHeldEnter}>
      <input aria-label="Jumlah" />
      <button type="submit">Simpan</button>
    </form>,
  );
  for (const target of [screen.getByLabelText("Jumlah"), screen.getByRole("button")]) {
    // fireEvent answers false when the browser would do nothing.
    expect(fireEvent.keyDown(target, { key: "Enter" })).toBe(true);
    expect(fireEvent.keyDown(target, { key: "Enter", repeat: true })).toBe(false);
    for (const key of ["Backspace", "ArrowLeft", "Tab", "5", " "])
      expect(fireEvent.keyDown(target, { key, repeat: true })).toBe(true);
  }
});
