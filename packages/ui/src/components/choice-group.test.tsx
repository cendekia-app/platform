import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { useState } from "react";
import { describe, expect, it } from "vitest";

import { ChoiceGroup, ChoiceItem } from "./choice-group";
import { Field } from "./field";

function PaymentMethod({ error }: { error?: string }) {
  const [value, setValue] = useState("tunai");
  return (
    <Field label="Cara bayar" error={error}>
      <ChoiceGroup value={value} onValueChange={setValue}>
        <ChoiceItem value="tunai">Tunai</ChoiceItem>
        <ChoiceItem value="transfer">Transfer bank</ChoiceItem>
        <ChoiceItem value="potong" disabled>
          Potong tabungan
        </ChoiceItem>
      </ChoiceGroup>
    </Field>
  );
}

describe("ChoiceGroup", () => {
  it("is a radio group named by its Field label", () => {
    render(<PaymentMethod />);
    expect(screen.getByRole("radiogroup", { name: "Cara bayar" })).toBeInTheDocument();
    expect(screen.getByRole("radio", { name: "Tunai" })).toBeChecked();
  });

  it("keeps one tab stop and moves the pick with the arrow keys, skipping disabled rows", async () => {
    render(<PaymentMethod />);
    const group = screen.getByRole("radiogroup", { name: "Cara bayar" });
    const cash = screen.getByRole("radio", { name: "Tunai" });
    const transfer = screen.getByRole("radio", { name: "Transfer bank" });
    group.focus();
    expect(cash).toHaveFocus();
    expect(transfer).toHaveAttribute("tabindex", "-1");

    // Radix moves roving focus on the next tick.
    fireEvent.keyDown(cash, { key: "ArrowDown" });
    await waitFor(() => expect(transfer).toHaveFocus());
    expect(transfer).toBeChecked();

    fireEvent.keyDown(transfer, { key: "ArrowDown" });
    await waitFor(() => expect(cash).toHaveFocus());
    expect(cash).toBeChecked();
  });

  it("describes the group with the Field error and marks it invalid", () => {
    render(<PaymentMethod error="Pilih cara bayar." />);
    const group = screen.getByRole("radiogroup", { name: "Cara bayar" });
    expect(group).toHaveAttribute("aria-invalid", "true");
    expect(group).toHaveAccessibleDescription("Pilih cara bayar.");
    expect(screen.getByRole("alert")).toHaveTextContent("Pilih cara bayar.");
  });
});
