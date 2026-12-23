import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { fireEvent, render, screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";

import { useFormCheck } from "./use-form-check";

function Form({ send }: { send: () => void }) {
  const { errors, check } = useFormCheck();
  return (
    <form
      noValidate
      onSubmit={(event) => {
        event.preventDefault();
        if (check(event.currentTarget)) send();
      }}
    >
      <Field label="Jabatan" error={errors.position}>
        <Select name="position" required options={[{ value: "teacher", label: "Guru" }]} />
      </Field>
      <Field label="Jenis kelamin" error={errors.gender}>
        <ChoiceGroup name="gender" required>
          <ChoiceItem value="female">Perempuan</ChoiceItem>
        </ChoiceGroup>
      </Field>
      <Field label="Kode" error={errors.code}>
        <Input name="code" pattern="[0-9]{5}" title="Isi 5 angka" defaultValue="12" />
      </Field>
      <button type="submit">Simpan</button>
    </form>
  );
}

it("names every wrong field in the app's words and goes to the first", () => {
  const send = vi.fn<() => void>();
  render(<Form send={send} />);
  fireEvent.click(screen.getByRole("button", { name: "Simpan" }));
  expect(send).not.toHaveBeenCalled();
  const select = screen.getByRole("combobox", { name: "Jabatan" });
  expect(select).toHaveFocus();
  expect(select).toHaveAccessibleDescription("Wajib diisi.");
  expect(screen.getByRole("radiogroup")).toHaveAccessibleDescription("Wajib diisi.");
  expect(screen.getByRole("textbox", { name: "Kode" })).toHaveAccessibleDescription("Isi 5 angka");
});
