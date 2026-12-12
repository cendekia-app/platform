import { fireEvent, render, screen } from "@testing-library/react";
import { useState } from "react";
import { describe, expect, it } from "vitest";

import { Field } from "./field";
import { RupiahInput } from "./rupiah-input";

function Amount({ error }: { error?: string }) {
  const [value, setValue] = useState(0);
  return (
    <>
      <Field label="Jumlah setoran" error={error}>
        <RupiahInput value={value} onValueChange={setValue} />
      </Field>
      <output aria-label="Tersimpan">{value}</output>
    </>
  );
}

describe("RupiahInput", () => {
  it("is named by its Field and starts empty", () => {
    render(<Amount />);
    const input = screen.getByRole("textbox", { name: "Jumlah setoran" });
    expect(input).toHaveValue("");
    expect(input).toHaveAttribute("inputmode", "numeric");
  });

  it("holds whole rupiah only and shows them grouped", () => {
    render(<Amount />);
    const input = screen.getByRole("textbox", { name: "Jumlah setoran" });
    input.focus();
    fireEvent.change(input, { target: { value: "1250000" } });
    expect(input).toHaveValue("1.250.000");
    expect(screen.getByLabelText("Tersimpan")).toHaveTextContent("1250000");

    fireEvent.change(input, { target: { value: "1.250.000,50" } });
    expect(screen.getByLabelText("Tersimpan")).toHaveTextContent("125000050");
  });

  it("keeps the last amount when the typed one is too large to hold exactly", () => {
    render(<Amount />);
    const input = screen.getByRole("textbox", { name: "Jumlah setoran" });
    fireEvent.change(input, { target: { value: "75000" } });
    fireEvent.change(input, { target: { value: "99999999999999999" } });
    expect(input).toHaveValue("75.000");
  });

  it("announces the Field error and marks the amount invalid", () => {
    render(<Amount error="Kurang Rp 10.000." />);
    const input = screen.getByRole("textbox", { name: "Jumlah setoran" });
    expect(input).toHaveAttribute("aria-invalid", "true");
    expect(input).toHaveAccessibleDescription("Kurang Rp 10.000.");
    expect(screen.getByRole("alert")).toHaveTextContent("Kurang Rp 10.000.");
  });
});
