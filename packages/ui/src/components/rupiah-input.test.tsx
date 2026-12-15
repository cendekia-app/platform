import { fireEvent, render, screen } from "@testing-library/react";
import { useState } from "react";
import { describe, expect, it } from "vitest";

import { Field } from "./field";
import { RupiahInput } from "./rupiah-input";

// Sets the value the way typing does, without moving React's value tracker or the caret afterwards.
function setNativeValue(input: HTMLInputElement, value: string) {
  Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, "value")?.set?.call(input, value);
}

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

  it("keeps the caret after the same digit when the amount is regrouped", () => {
    render(<Amount />);
    const input = screen.getByRole<HTMLInputElement>("textbox", { name: "Jumlah setoran" });
    fireEvent.change(input, { target: { value: "1250000" } });
    // Insert "5" after "1.2": the browser shows 1.25|50.000 before the amount regroups.
    input.focus();
    setNativeValue(input, "1.2550.000");
    input.setSelectionRange(4, 4);
    fireEvent.input(input);
    expect(input).toHaveValue("12.550.000");
    expect(input.selectionStart).toBe(4);
  });

  it("removes the digit after a grouping dot on forward Delete, so the caret can pass the dot", () => {
    render(<Amount />);
    const input = screen.getByRole<HTMLInputElement>("textbox", { name: "Jumlah setoran" });
    fireEvent.change(input, { target: { value: "1250" } });
    input.focus();
    // Delete with the caret at 1|.250: the browser removes the dot and shows 1|250.
    setNativeValue(input, "1250");
    input.setSelectionRange(1, 1);
    fireEvent.input(input, { inputType: "deleteContentForward" });
    expect(input).toHaveValue("150");
    expect(input.selectionStart).toBe(1);
    expect(screen.getByLabelText("Tersimpan")).toHaveTextContent("150");
  });

  it("keeps the caret in place when a leading zero is dropped", () => {
    render(<Amount />);
    const input = screen.getByRole<HTMLInputElement>("textbox", { name: "Jumlah setoran" });
    fireEvent.change(input, { target: { value: "1250" } });
    input.focus();
    // Replace the first digit of 1.250 with 0: the browser shows 0|.250, and the zero is dropped.
    setNativeValue(input, "0.250");
    input.setSelectionRange(1, 1);
    fireEvent.input(input);
    expect(input).toHaveValue("250");
    expect(input.selectionStart).toBe(0);
    // Then type 5 where the 1 was.
    setNativeValue(input, "5250");
    input.setSelectionRange(1, 1);
    fireEvent.input(input);
    expect(input).toHaveValue("5.250");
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

  it("keeps its own digit handling when a prop bag carries an onChange", () => {
    const stray = { onChange: () => {} } as object;
    function Stray() {
      const [value, setValue] = useState(0);
      return (
        <>
          <Field label="Jumlah setoran">
            <RupiahInput value={value} onValueChange={setValue} {...stray} />
          </Field>
          <output aria-label="Tersimpan">{value}</output>
        </>
      );
    }
    render(<Stray />);
    const input = screen.getByRole("textbox", { name: "Jumlah setoran" });
    fireEvent.change(input, { target: { value: "5000" } });
    expect(input).toHaveValue("5.000");
    expect(screen.getByLabelText("Tersimpan")).toHaveTextContent("5000");
  });

  it("stays a numeric text field when a prop bag carries another type or input mode", () => {
    const stray = { type: "number", inputMode: "none" } as object;
    render(
      <Field label="Jumlah setoran">
        <RupiahInput value={0} onValueChange={() => {}} {...stray} />
      </Field>,
    );
    const input = screen.getByRole("textbox", { name: "Jumlah setoran" });
    expect(input).toHaveAttribute("type", "text");
    expect(input).toHaveAttribute("inputmode", "numeric");
  });
});
