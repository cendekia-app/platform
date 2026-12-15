import { fireEvent, render, screen } from "@testing-library/react";
import type { ChangeEvent } from "react";
import { describe, expect, it, vi } from "vitest";

import { Field } from "./field";
import { Textarea } from "./textarea";

describe("Textarea", () => {
  it("is named by its Field, takes text and reports an error", () => {
    const onChange = vi.fn<(e: ChangeEvent) => void>();
    render(
      <Field label="Keperluan" error="Tulis keperluannya.">
        <Textarea placeholder="Contoh: beli seragam olahraga" onChange={onChange} />
      </Field>,
    );
    const textarea = screen.getByRole("textbox", { name: "Keperluan" });
    expect(textarea).toHaveAttribute("aria-invalid", "true");
    expect(textarea).toHaveAccessibleDescription("Tulis keperluannya.");
    textarea.focus();
    fireEvent.change(textarea, { target: { value: "Beli buku" } });
    expect(onChange).toHaveBeenCalledOnce();
  });
});
