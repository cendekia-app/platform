import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";

import { gradingApi } from "../hooks/grading-api";
import { RubricForm } from "./rubric-form";

vi.mock("../hooks/grading-api", () => ({
  gradingApi: {
    addRubric: vi.fn<typeof gradingApi.addRubric>(),
    saveRubric: vi.fn<typeof gradingApi.saveRubric>(),
  },
}));

it("refuses a level without points instead of saving zero", async () => {
  const levels = [
    { name: "Cukup", description: "", points: 0 },
    { name: "Baik", description: "", points: 100 },
  ];
  vi.mocked(gradingApi.addRubric).mockResolvedValue({} as never);
  const saved = vi.fn<() => void>();
  render(
    <QueryClientProvider client={new QueryClient()}>
      <RubricForm
        unit="u1"
        from={{ title: "Proyek", criteria: [{ name: "Isi", levels }] } as never}
        onSaved={saved}
        onClose={() => {}}
      />
    </QueryClientProvider>,
  );
  const [first] = screen.getAllByLabelText(/^Skor/);
  const save = screen.getByRole("button", { name: "Simpan rubrik" });
  for (const value of ["", "abc", "101"]) {
    fireEvent.change(first!, { target: { value } });
    fireEvent.click(save);
    expect(first).toHaveAttribute("aria-invalid", "true");
  }
  expect(gradingApi.addRubric).not.toHaveBeenCalled();
  fireEvent.change(first!, { target: { value: "0" } });
  fireEvent.click(save);
  await vi.waitFor(() => expect(saved).toHaveBeenCalledOnce());
});
