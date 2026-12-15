import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import { Field } from "./field";
import { Label } from "./label";
import { Switch } from "./switch";

describe("Switch", () => {
  it("is a focusable switch named by its label, toggled by the label too", () => {
    const onCheckedChange = vi.fn<(checked: boolean) => void>();
    render(
      <>
        <Switch id="notif" onCheckedChange={onCheckedChange} />
        <Label htmlFor="notif">Kirim notifikasi ke wali</Label>
      </>,
    );
    const toggle = screen.getByRole("switch", { name: "Kirim notifikasi ke wali" });
    toggle.focus();
    expect(toggle).toHaveFocus();
    expect(toggle).not.toBeChecked();
    fireEvent.click(screen.getByText("Kirim notifikasi ke wali"));
    expect(onCheckedChange).toHaveBeenCalledWith(true);
    expect(toggle).toBeChecked();
  });

  it("moves the thumb toward the start edge when on in a right-to-left page", () => {
    const { container } = render(<Switch aria-label="Notifikasi" dir="rtl" defaultChecked />);
    const thumb = container.querySelector("[data-slot=switch] > span");
    expect(thumb).toHaveAttribute("data-state", "checked");
    expect(thumb).toHaveClass("rtl:data-[state=checked]:-translate-x-4");
  });

  it("cannot be toggled while disabled", () => {
    const onCheckedChange = vi.fn<(checked: boolean) => void>();
    render(<Switch aria-label="Mode ujian" disabled onCheckedChange={onCheckedChange} />);
    fireEvent.click(screen.getByRole("switch", { name: "Mode ujian" }));
    expect(onCheckedChange).not.toHaveBeenCalled();
  });

  it("takes the label, hint and error of its Field", () => {
    render(
      <Field label="Tagihan otomatis" hint="Terbit tiap tanggal 1" error="Atur jenis tagihan dulu.">
        <Switch />
      </Field>,
    );
    const toggle = screen.getByRole("switch", { name: "Tagihan otomatis" });
    expect(toggle).toHaveAttribute("aria-invalid", "true");
    expect(toggle).toHaveAccessibleDescription("Terbit tiap tanggal 1 Atur jenis tagihan dulu.");
  });
});
