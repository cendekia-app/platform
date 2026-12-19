import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import { PinInput } from "./pin-input";

describe("PinInput", () => {
  it("keeps entered digits out of the visible slots and exposes a labeled password field", () => {
    const onChange = vi.fn<(digits: string) => void>();
    const { container } = render(
      <PinInput label="PIN wali" pin="123" invalid={false} hint={null} onChange={onChange} />,
    );
    const input = screen.getByLabelText("PIN wali");
    expect(input).toHaveAttribute("type", "password");
    expect(input).toHaveAttribute("inputmode", "numeric");
    expect(input).toHaveAttribute("maxlength", "6");
    expect(input).not.toHaveAttribute("aria-invalid");
    expect(container).not.toHaveTextContent("123");
    expect(screen.getAllByText("•")).toHaveLength(3);
    input.focus();
    expect(input).toHaveFocus();
    fireEvent.change(input, { target: { value: "01a234567" } });
    expect(onChange).toHaveBeenCalledWith("012345");
    fireEvent.change(input, { target: { value: "" } });
    expect(onChange).toHaveBeenLastCalledWith("");
  });

  it("associates the retry message with the invalid input and announces changes", () => {
    render(
      <PinInput
        label="PIN wali"
        pin=""
        invalid
        hint="Sisa 2 percobaan"
        onChange={vi.fn<(digits: string) => void>()}
      />,
    );
    const input = screen.getByLabelText("PIN wali");
    expect(input).toHaveAttribute("aria-invalid", "true");
    expect(input).toHaveAccessibleDescription("Sisa 2 percobaan");
    expect(screen.getByText("Sisa 2 percobaan")).toHaveAttribute("aria-live", "polite");
  });
});
