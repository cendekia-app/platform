import { fireEvent, render, screen } from "@testing-library/react";
import { useState } from "react";
import { describe, expect, it } from "vitest";

import { Label } from "./label";
import { Select, type SelectOption } from "./select";

const classes: SelectOption[] = [
  { value: "4a", label: "Kelas 4A", hint: "28" },
  { value: "4b", label: "Kelas 4B", hint: "27" },
  { value: "4c", label: "Kelas 4C", disabled: true },
];

function ClassSelect({ invalid }: { invalid?: boolean }) {
  const [value, setValue] = useState<string>();
  return (
    <>
      <Label htmlFor="rombel">Rombel</Label>
      <Select
        id="rombel"
        value={value}
        onValueChange={setValue}
        options={classes}
        placeholder="Pilih rombel"
        invalid={invalid}
      />
    </>
  );
}

describe("Select", () => {
  it("is a combobox named by its label, showing the placeholder", () => {
    render(<ClassSelect />);
    const trigger = screen.getByRole("combobox", { name: "Rombel" });
    expect(trigger).toHaveTextContent("Pilih rombel");
    expect(trigger).not.toHaveAttribute("aria-invalid");
  });

  it("opens from the keyboard and picks an option", () => {
    render(<ClassSelect />);
    const trigger = screen.getByRole("combobox", { name: "Rombel" });
    trigger.focus();
    fireEvent.keyDown(trigger, { key: "Enter" });
    expect(screen.getByRole("listbox")).toBeInTheDocument();
    expect(screen.getByRole("option", { name: /Kelas 4C/ })).toHaveAttribute(
      "aria-disabled",
      "true",
    );
    fireEvent.click(screen.getByRole("option", { name: /Kelas 4B/ }));
    expect(screen.queryByRole("listbox")).not.toBeInTheDocument();
    expect(trigger).toHaveTextContent("Kelas 4B");
    expect(trigger).toHaveFocus();
  });

  it("keeps the popup within the width the viewport has left", () => {
    render(<ClassSelect />);
    fireEvent.keyDown(screen.getByRole("combobox", { name: "Rombel" }), { key: "Enter" });
    expect(screen.getByRole("listbox")).toHaveClass(
      "max-w-(--radix-select-content-available-width)",
    );
  });

  it("closes on Escape without changing the value", () => {
    render(<ClassSelect />);
    const trigger = screen.getByRole("combobox", { name: "Rombel" });
    fireEvent.keyDown(trigger, { key: "Enter" });
    fireEvent.keyDown(screen.getByRole("listbox"), { key: "Escape" });
    expect(screen.queryByRole("listbox")).not.toBeInTheDocument();
    expect(trigger).toHaveTextContent("Pilih rombel");
  });

  it("marks an invalid field for assistive technology", () => {
    render(<ClassSelect invalid />);
    expect(screen.getByRole("combobox", { name: "Rombel" })).toHaveAttribute(
      "aria-invalid",
      "true",
    );
  });
});
