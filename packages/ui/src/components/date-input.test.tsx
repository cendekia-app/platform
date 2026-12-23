import { fireEvent, render, screen } from "@testing-library/react";
import { useState } from "react";
import { expect, it } from "vitest";

import { DateInput } from "./date-input";
import { DatePicker } from "./date-picker";
import { Field } from "./field";

function Birth() {
  const [value, setValue] = useState("");
  return (
    <Field label="Tanggal lahir" hint={value}>
      <DateInput value={value} onChange={setValue} />
    </Field>
  );
}

it("reads a typed date day first and gives back ISO", () => {
  render(<Birth />);
  const input = screen.getByLabelText("Tanggal lahir");
  fireEvent.change(input, { target: { value: "0204" } });
  expect(input).toHaveValue("02/04");
  fireEvent.change(input, { target: { value: "02/042016" } });
  expect(input).toHaveValue("02/04/2016");
  expect(input).toHaveAccessibleDescription("2016-04-02");
  fireEvent.change(input, { target: { value: "02/04/201" } });
  expect(input).toHaveValue("02/04/201");
});

it("takes part in its form: required, sent and reset", () => {
  render(
    <form aria-label="Form">
      <Field label="Tanggal mulai" error="Wajib diisi.">
        <DatePicker name="startsOn" required today="2026-07-15" />
      </Field>
    </form>,
  );
  const form = screen.getByRole<HTMLFormElement>("form");
  const field = screen.getByRole("button", { name: "Tanggal mulai" });
  expect(form.checkValidity()).toBe(false);
  expect(field).toBeInvalid();
  fireEvent.click(field);
  fireEvent.click(screen.getByRole("button", { name: /Pilih bulan$/ }));
  fireEvent.click(screen.getByRole("button", { name: /Pilih tahun$/ }));
  fireEvent.click(screen.getByRole("button", { name: "2019" }));
  expect(screen.getByRole("button", { name: "Juli 2019" })).toHaveFocus();
  fireEvent.click(screen.getByRole("button", { name: "Januari 2019" }));
  fireEvent.click(screen.getByRole("button", { name: "7 Januari 2019" }));
  expect(new FormData(form).get("startsOn")).toBe("2019-01-07");
  expect(field).toHaveTextContent("7 Januari 2019");
  expect(form.checkValidity()).toBe(true);
  fireEvent.reset(form);
  expect(new FormData(form).get("startsOn")).toBe("");
});
