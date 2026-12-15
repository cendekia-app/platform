import { fireEvent, render, screen } from "@testing-library/react";
import { useState } from "react";
import { describe, expect, it } from "vitest";

import { Checkbox } from "./checkbox";
import { Field } from "./field";
import { Label } from "./label";

function Consent() {
  const [checked, setChecked] = useState(false);
  return (
    <div>
      <Checkbox id="setuju" checked={checked} onCheckedChange={(v) => setChecked(v === true)} />
      <Label htmlFor="setuju">Data sudah dicek</Label>
    </div>
  );
}

describe("Checkbox", () => {
  it("is a focusable checkbox named by its label, toggled by the label too", () => {
    render(<Consent />);
    const box = screen.getByRole("checkbox", { name: "Data sudah dicek" });
    box.focus();
    expect(box).toHaveFocus();
    expect(box).not.toBeChecked();
    fireEvent.click(screen.getByText("Data sudah dicek"));
    expect(box).toBeChecked();
  });

  it("ignores Enter, as the checkbox pattern asks; Space is the native button press", () => {
    render(<Consent />);
    const box = screen.getByRole("checkbox", { name: "Data sudah dicek" });
    fireEvent.keyDown(box, { key: "Enter" });
    expect(box).not.toBeChecked();
  });

  it("gives the 16 px box a 44 px hit area", () => {
    render(<Checkbox aria-label="Setuju" />);
    expect(screen.getByRole("checkbox", { name: "Setuju" })).toHaveClass(
      "size-4",
      "after:-inset-3.5",
    );
  });

  it("reports a partly picked group as mixed", () => {
    render(<Checkbox aria-label="Pilih semua" checked="indeterminate" />);
    expect(screen.getByRole("checkbox", { name: "Pilih semua" })).toHaveAttribute(
      "aria-checked",
      "mixed",
    );
  });

  it("takes the error of its Field", () => {
    render(
      <Field label="Persetujuan wali" error="Centang dulu persetujuannya.">
        <Checkbox />
      </Field>,
    );
    const box = screen.getByRole("checkbox", { name: "Persetujuan wali" });
    expect(box).toHaveAttribute("aria-invalid", "true");
    expect(box).toHaveAccessibleDescription("Centang dulu persetujuannya.");
  });
});
