import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import {
  StudentPicker,
  type PickerClassGroup,
  type PickerStudent,
  type PickerUnit,
} from "./student-picker";

const units: PickerUnit[] = [{ id: "sd", label: "SD Bina Bangsa" }];
const classGroups: PickerClassGroup[] = [
  { unitId: "sd", grade: "4", name: "4A" },
  { unitId: "sd", grade: "5", name: "5B" },
];
const students: PickerStudent[] = [
  { id: "s1", name: "Rafi Pratama", nis: "202601", className: "4A", unitId: "sd" },
  { id: "s2", name: "Alya Putri", nis: "202602", className: "4A", unitId: "sd" },
  { id: "s3", name: "Bima Sakti", nis: "202603", className: "5B", unitId: "sd" },
];

describe("StudentPicker", () => {
  it("hydrates from selected value and narrows selectable pupils by rombel", () => {
    const onChange = vi.fn<(id: string, student: PickerStudent) => void>();
    render(
      <StudentPicker
        units={units}
        classGroups={classGroups}
        students={students}
        value="s1"
        onChange={onChange}
      />,
    );

    const trigger = screen.getByRole("button", { name: /Murid/i });
    expect(trigger).toHaveTextContent("Rafi Pratama");

    fireEvent.click(trigger);
    const alyaOption = screen.getByRole("option", { name: /Alya Putri/ });
    expect(alyaOption).toBeVisible();
    expect(screen.queryByRole("option", { name: /Bima Sakti/ })).not.toBeInTheDocument();

    fireEvent.click(alyaOption);
    expect(onChange).toHaveBeenCalledWith("s2", students[1]);
  });
});
