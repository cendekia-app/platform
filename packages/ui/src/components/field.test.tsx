import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { Field } from "./field";
import { Input } from "./input";
import { Select } from "./select";

describe("Field", () => {
  it("names its control by the label", () => {
    render(
      <Field label="Nama siswa">
        <Input />
      </Field>,
    );
    expect(screen.getByRole("textbox", { name: "Nama siswa" })).not.toHaveAttribute("aria-invalid");
  });

  it("describes the control with its hint", () => {
    render(
      <Field label="NISN" hint="10 digit angka">
        <Input />
      </Field>,
    );
    expect(screen.getByRole("textbox", { name: "NISN" })).toHaveAccessibleDescription(
      "10 digit angka",
    );
  });

  it("announces an error, describes the control with it and marks it invalid", () => {
    render(
      <Field label="NISN" hint="10 digit angka" error="NISN harus 10 digit.">
        <Input aria-describedby="extra" />
        <span id="extra">Dari Dapodik</span>
      </Field>,
    );
    const input = screen.getByRole("textbox", { name: "NISN" });
    expect(screen.getByRole("alert")).toHaveTextContent("NISN harus 10 digit.");
    expect(input).toHaveAttribute("aria-invalid", "true");
    expect(input).toHaveAccessibleDescription("Dari Dapodik 10 digit angka NISN harus 10 digit.");
  });

  it("keeps the control invalid while it shows an error, even if the control says otherwise", () => {
    render(
      <Field label="NISN" error="NISN harus 10 digit.">
        <Input aria-invalid={false} />
      </Field>,
    );
    expect(screen.getByRole("textbox", { name: "NISN" })).toHaveAttribute("aria-invalid", "true");
  });

  it("adds the optional marker to the accessible name", () => {
    render(
      <Field label="Catatan" optional>
        <Input />
      </Field>,
    );
    expect(screen.getByRole("textbox", { name: "Catatan Opsional" })).toBeInTheDocument();
  });

  it("uses the control id a form gives it", () => {
    render(
      <Field label="Nomor rekening" htmlFor="lines[0].accountId">
        <Input />
      </Field>,
    );
    expect(screen.getByRole("textbox", { name: "Nomor rekening" })).toHaveAttribute(
      "id",
      "lines[0].accountId",
    );
  });

  it("wires the existing Select the same way", () => {
    render(
      <Field label="Rombel" error="Pilih rombel dulu.">
        <Select options={[{ value: "4a", label: "Kelas 4A" }]} placeholder="Pilih rombel" />
      </Field>,
    );
    const trigger = screen.getByRole("combobox", { name: "Rombel" });
    expect(trigger).toHaveAttribute("aria-invalid", "true");
    expect(trigger).toHaveAccessibleDescription("Pilih rombel dulu.");
  });

  it("points its label at an id the control brings", () => {
    render(
      <Field label="Nama rombel" hint="Contoh: 4A">
        <Input id="class-name" />
      </Field>,
    );
    const input = screen.getByLabelText("Nama rombel");
    expect(input).toHaveAttribute("id", "class-name");
    expect(input).toHaveAccessibleDescription("Contoh: 4A");
  });

  it("lets an id the control brings win over the Field's own htmlFor", () => {
    render(
      <Field label="Nama rombel" htmlFor="field-id">
        <Input id="control-id" />
      </Field>,
    );
    expect(screen.getByLabelText("Nama rombel")).toHaveAttribute("id", "control-id");
  });
});
