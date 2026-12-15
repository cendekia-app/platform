import { fireEvent, render, screen } from "@testing-library/react";
import { type ChangeEvent, createRef } from "react";
import { describe, expect, it, vi } from "vitest";

import { Input } from "./input";
import { Label } from "./label";

describe("Input", () => {
  it("is named by a label outside a Field and takes typed text", () => {
    const onChange = vi.fn<(e: ChangeEvent) => void>();
    render(
      <>
        <Label htmlFor="nama">Nama</Label>
        <Input id="nama" onChange={onChange} />
      </>,
    );
    const input = screen.getByRole("textbox", { name: "Nama" });
    input.focus();
    expect(input).toHaveFocus();
    fireEvent.change(input, { target: { value: "Bu Sri" } });
    expect(onChange).toHaveBeenCalledOnce();
  });

  it("forwards native props and the ref", () => {
    const ref = createRef<HTMLInputElement>();
    render(<Input ref={ref} type="email" aria-label="Surel" disabled aria-invalid />);
    const input = screen.getByRole("textbox", { name: "Surel" });
    expect(ref.current).toBe(input);
    expect(input).toHaveAttribute("type", "email");
    expect(input).toBeDisabled();
    expect(input).toHaveAttribute("aria-invalid", "true");
  });
});
