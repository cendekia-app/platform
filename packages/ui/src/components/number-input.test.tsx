import { m } from "@cendekia/i18n/messages";
import { fireEvent, render, screen } from "@testing-library/react";
import { type ComponentProps, useState } from "react";
import { describe, expect, expectTypeOf, it, vi } from "vitest";

import { Field } from "./field";
import { NumberInput } from "./number-input";

function Copies({
  initial = 1,
  min = 1,
  max,
  readOnly,
}: {
  initial?: number;
  min?: number;
  max?: number;
  readOnly?: boolean;
}) {
  const [value, setValue] = useState(initial);
  return (
    <Field label="Jumlah salinan" hint="Paling banyak 5">
      <NumberInput value={value} onValueChange={setValue} min={min} max={max} readOnly={readOnly} />
    </Field>
  );
}

function Booking({ onSubmit }: { onSubmit: () => void }) {
  const [value, setValue] = useState(2);
  return (
    <form
      aria-label="Pesan kursi"
      onSubmit={(e) => {
        e.preventDefault();
        onSubmit();
      }}
    >
      <Field label="Kursi">
        <NumberInput value={value} onValueChange={setValue} min={1} max={10} name="seats" />
      </Field>
    </form>
  );
}

function Resettable() {
  const [value, setValue] = useState(10);
  return (
    <>
      <Field label="Jumlah salinan">
        <NumberInput value={value} onValueChange={setValue} min={10} max={99} />
      </Field>
      <button type="button" onClick={() => setValue(12)}>
        Atur ulang
      </button>
    </>
  );
}

function Handled() {
  const [value, setValue] = useState(10);
  return (
    <Field label="Jumlah salinan">
      <NumberInput
        value={value}
        onValueChange={setValue}
        min={10}
        onKeyDown={(e) => {
          if (e.key === "Enter") e.preventDefault();
        }}
      />
    </Field>
  );
}

function Order() {
  const [value, setValue] = useState(10);
  return (
    <form aria-label="Pesanan">
      <Field label="Jumlah salinan">
        <NumberInput name="copies" value={value} onValueChange={setValue} min={10} max={99} />
      </Field>
    </form>
  );
}

function Superseded() {
  const [value, setValue] = useState(10);
  return (
    <>
      <Field label="Jumlah salinan">
        <NumberInput value={value} onValueChange={setValue} min={10} max={99} />
      </Field>
      <button type="button" onClick={() => setValue(12)}>
        Jadi 12
      </button>
      <button type="button" onClick={() => setValue(10)}>
        Jadi 10
      </button>
    </>
  );
}

function OutsideForm() {
  const [value, setValue] = useState(10);
  return (
    <>
      <form id="order" aria-label="Pesanan" />
      <Field label="Jumlah salinan">
        <NumberInput form="order" name="copies" value={value} onValueChange={setValue} />
      </Field>
    </>
  );
}

function Seats(rules: { min?: number; max?: number; readOnly?: boolean }) {
  const [value, setValue] = useState(10);
  return (
    <Field label="Jumlah kursi">
      <NumberInput
        name="seats"
        value={value}
        onValueChange={setValue}
        min={rules.min ?? 10}
        max={rules.max ?? 20}
        readOnly={rules.readOnly}
      />
    </Field>
  );
}

function Unfilled({ min }: { min: number }) {
  const [value, setValue] = useState(10);
  return (
    <Field label="Jumlah kursi">
      <NumberInput value={value} onValueChange={setValue} min={min} max={20} />
    </Field>
  );
}

describe("NumberInput", () => {
  it("is a spinbutton named and described by its Field", () => {
    render(<Copies max={5} />);
    const input = screen.getByRole("spinbutton", { name: "Jumlah salinan" });
    expect(input).toHaveAccessibleDescription("Paling banyak 5");
    expect(input).toHaveAttribute("aria-valuenow", "1");
    expect(input).toHaveAttribute("aria-valuemin", "1");
    expect(input).toHaveAttribute("aria-valuemax", "5");
  });

  it("steps with the arrow keys and jumps with Home and End, within its limits", () => {
    render(<Copies max={5} />);
    const input = screen.getByRole("spinbutton", { name: "Jumlah salinan" });
    input.focus();
    fireEvent.keyDown(input, { key: "ArrowUp" });
    expect(input).toHaveValue("2");
    fireEvent.keyDown(input, { key: "End" });
    expect(input).toHaveValue("5");
    fireEvent.keyDown(input, { key: "ArrowUp" });
    expect(input).toHaveValue("5");
    fireEvent.keyDown(input, { key: "Home" });
    expect(input).toHaveValue("1");
    fireEvent.keyDown(input, { key: "ArrowDown" });
    expect(input).toHaveValue("1");
  });

  it("keeps only the digits that are typed and clamps them when the field is left", () => {
    render(<Copies max={5} />);
    const input = screen.getByRole("spinbutton", { name: "Jumlah salinan" });
    fireEvent.change(input, { target: { value: "3a" } });
    expect(input).toHaveValue("3");
    expect(input).toHaveAttribute("aria-valuenow", "3");
    fireEvent.change(input, { target: { value: "40" } });
    expect(input).toHaveValue("40");
    fireEvent.blur(input);
    expect(input).toHaveValue("5");
  });

  it("lets a count below the lowest be typed on the way to a valid one", () => {
    render(<Copies initial={10} min={10} max={99} />);
    const input = screen.getByRole("spinbutton", { name: "Jumlah salinan" });
    fireEvent.change(input, { target: { value: "2" } });
    expect(input).toHaveValue("2");
    expect(input).toHaveAttribute("aria-valuenow", "10");
    fireEvent.change(input, { target: { value: "25" } });
    expect(input).toHaveAttribute("aria-valuenow", "25");
    fireEvent.blur(input);
    expect(input).toHaveValue("25");
  });

  it("commits a draft below the lowest as the lowest on Enter", () => {
    render(<Copies initial={10} min={10} max={99} />);
    const input = screen.getByRole("spinbutton", { name: "Jumlah salinan" });
    fireEvent.change(input, { target: { value: "2" } });
    fireEvent.keyDown(input, { key: "Enter" });
    expect(input).toHaveValue("10");
  });

  it("drops a draft when the caller sets another count, and does not send it on blur", () => {
    render(<Resettable />);
    const input = screen.getByRole("spinbutton", { name: "Jumlah salinan" });
    fireEvent.change(input, { target: { value: "2" } });
    fireEvent.click(screen.getByRole("button", { name: "Atur ulang" }));
    expect(input).toHaveValue("12");
    expect(input).toHaveAttribute("aria-valuenow", "12");
    fireEvent.blur(input);
    expect(input).toHaveValue("12");
  });

  it("does not commit on the Enter that confirms an input method's composition", () => {
    render(<Copies initial={10} min={10} max={99} />);
    const input = screen.getByRole("spinbutton", { name: "Jumlah salinan" });
    fireEvent.change(input, { target: { value: "2" } });
    fireEvent.keyDown(input, { key: "Enter", isComposing: true });
    expect(input).toHaveValue("2");
  });

  it("leaves Enter to a caller that handled it", () => {
    render(<Handled />);
    const input = screen.getByRole("spinbutton", { name: "Jumlah salinan" });
    fireEvent.change(input, { target: { value: "2" } });
    fireEvent.keyDown(input, { key: "Enter" });
    expect(input).toHaveValue("2");
  });

  it("sends the committed count with its form, never a draft", () => {
    render(<Order />);
    const input = screen.getByRole("spinbutton", { name: "Jumlah salinan" });
    fireEvent.change(input, { target: { value: "2" } });
    const form = screen.getByRole<HTMLFormElement>("form", { name: "Pesanan" });
    expect(new FormData(form).getAll("copies")).toEqual(["10"]);
    expect(input).not.toHaveAttribute("name");
  });

  it("forgets a draft for good once the caller set another count, even when the count comes back", () => {
    render(<Superseded />);
    const input = screen.getByRole("spinbutton", { name: "Jumlah salinan" });
    fireEvent.change(input, { target: { value: "125" } });
    fireEvent.click(screen.getByRole("button", { name: "Jadi 12" }));
    fireEvent.click(screen.getByRole("button", { name: "Jadi 10" }));
    expect(input).toHaveValue("10");
    fireEvent.blur(input);
    expect(input).toHaveValue("10");
  });

  it("belongs to the form it names, without sending the draft under its name", () => {
    render(<OutsideForm />);
    const input = screen.getByRole<HTMLInputElement>("spinbutton", { name: "Jumlah salinan" });
    expect(input.form).toBe(screen.getByRole("form", { name: "Pesanan" }));
    expect(input).not.toHaveAttribute("name");
  });

  it("keeps its hidden form field out of the control's read-only look", () => {
    render(<OutsideForm />);
    const control = screen
      .getByRole("spinbutton", { name: "Jumlah salinan" })
      .closest("[data-slot=number-input]")!;
    expect(control.querySelector("input:read-only")).toBeNull();
  });

  it("offers pointer buttons outside the tab order that stop at the limits", () => {
    render(<Copies initial={4} max={5} />);
    const increase = screen.getByRole("button", { name: "Tambah" });
    const decrease = screen.getByRole("button", { name: "Kurangi" });
    expect(increase).toHaveAttribute("tabindex", "-1");
    fireEvent.click(increase);
    expect(screen.getByRole("spinbutton")).toHaveValue("5");
    expect(increase).toBeDisabled();
    expect(decrease).toBeEnabled();
  });

  it("has no upper limit to announce or jump to when none is set", () => {
    render(<Copies initial={7} />);
    const input = screen.getByRole("spinbutton", { name: "Jumlah salinan" });
    expect(input).not.toHaveAttribute("aria-valuemax");
    fireEvent.keyDown(input, { key: "End" });
    expect(input).toHaveValue("7");
  });

  it("cannot be changed by keys or buttons while read-only", () => {
    render(<Copies initial={3} max={5} readOnly />);
    const input = screen.getByRole("spinbutton", { name: "Jumlah salinan" });
    for (const key of ["ArrowUp", "ArrowDown", "Home", "End"]) fireEvent.keyDown(input, { key });
    expect(input).toHaveValue("3");
    expect(screen.getByRole("button", { name: "Tambah" })).toBeDisabled();
    expect(screen.getByRole("button", { name: "Kurangi" })).toBeDisabled();
  });

  it("takes min and max as its only rules, without text constraints that would judge the draft", () => {
    expectTypeOf<ComponentProps<typeof NumberInput>>().not.toHaveProperty("pattern");
    expectTypeOf<ComponentProps<typeof NumberInput>>().not.toHaveProperty("minLength");
    expectTypeOf<ComponentProps<typeof NumberInput>>().not.toHaveProperty("maxLength");
  });

  it("blocks a validating submit while the shown draft is outside the limits, and clears once it is committed", () => {
    let submitted = 0;
    render(<Booking onSubmit={() => (submitted += 1)} />);
    const input = screen.getByRole("spinbutton", { name: "Kursi" });
    const form = screen.getByRole<HTMLFormElement>("form", { name: "Pesan kursi" });

    fireEvent.change(input, { target: { value: "25" } });
    expect(input).toBeInvalid();
    expect((input as HTMLInputElement).validationMessage).toBe(
      m.number_between({ min: 1, max: 10 }),
    );
    form.requestSubmit();
    expect(submitted).toBe(0);

    fireEvent.blur(input);
    expect(input).toHaveValue("10");
    expect(input).toBeValid();
    form.requestSubmit();
    expect(submitted).toBe(1);
  });

  it.each([
    ["the lowest count is lowered", "5", { min: 1 }, "5"],
    ["the highest count is lowered", "15", { max: 12 }, "12"],
    ["the field becomes read-only", "5", { readOnly: true }, "10"],
  ])(
    "settles a typed draft when %s, so the shown and sent counts match",
    (_, draft, change, settled) => {
      const { rerender, container } = render(<Seats />);
      const input = screen.getByRole("spinbutton", { name: "Jumlah kursi" });
      fireEvent.change(input, { target: { value: draft } });
      rerender(<Seats {...change} />);
      expect(input).toHaveValue(settled);
      expect(container.querySelector('input[name="seats"]')).toHaveValue(settled);
      expect(input).toBeValid();
    },
  );

  it("blocks a validating submit when new limits leave the committed count outside them", () => {
    const { rerender } = render(<Seats />);
    const input = screen.getByRole("spinbutton", { name: "Jumlah kursi" });
    fireEvent.change(input, { target: { value: "15" } });
    fireEvent.blur(input);
    expect(input).toBeValid();
    rerender(<Seats max={12} />);
    expect(input).toHaveValue("15");
    expect(input).toBeInvalid();
    expect((input as HTMLInputElement).validationMessage).toBe(
      m.number_between({ min: 10, max: 12 }),
    );
  });

  it("stays valid when it steps to a negative count inside negative limits", () => {
    render(<Copies initial={0} min={-10} max={0} />);
    const input = screen.getByRole("spinbutton", { name: "Jumlah salinan" });
    fireEvent.keyDown(input, { key: "ArrowDown" });
    expect(input).toHaveValue("-1");
    expect(input).toBeValid();
  });

  it("discards an empty draft when its limits change, and shows the count again", () => {
    const { rerender } = render(<Unfilled min={10} />);
    const input = screen.getByRole("spinbutton", { name: "Jumlah kursi" });
    fireEvent.change(input, { target: { value: "" } });
    expect(input).toHaveValue("");
    rerender(<Unfilled min={1} />);
    expect(input).toHaveValue("10");
    expect(input).toBeValid();
  });

  it("keeps its own edit handlers when the caller passes its own", () => {
    const onKeyDown = vi.fn<() => void>();
    function Counted() {
      const [value, setValue] = useState(3);
      return (
        <Field label="Salinan">
          <NumberInput value={value} onValueChange={setValue} onKeyDown={onKeyDown} />
        </Field>
      );
    }
    render(<Counted />);
    const input = screen.getByRole("spinbutton", { name: "Salinan" });
    fireEvent.keyDown(input, { key: "ArrowUp" });
    expect(onKeyDown).toHaveBeenCalled();
    expect(input).toHaveValue("4");
    fireEvent.change(input, { target: { value: "7" } });
    expect(input).toHaveValue("7");
  });

  it("keeps the number input and step buttons at least 44 px tall on coarse pointers", () => {
    render(<Copies initial={3} max={5} />);
    expect(screen.getByRole("spinbutton", { name: "Jumlah salinan" })).toHaveClass(
      "pointer-coarse:min-h-11",
    );
    expect(screen.getByRole("button", { name: "Tambah" })).toHaveClass("pointer-coarse:size-11");
    expect(screen.getByRole("button", { name: "Kurangi" })).toHaveClass("pointer-coarse:size-11");
  });
});
