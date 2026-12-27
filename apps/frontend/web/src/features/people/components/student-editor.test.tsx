import { ApiError } from "@cendekia/api-client";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";

import { save } from "../hooks/student-api";
import type { Access } from "../model/student-form";
import { StudentEditor } from "./student-editor";

vi.mock("../hooks/student-api", () => ({ save: vi.fn<typeof save>() }));

const can = { read: true, create: true, classes: true } as Access;

it("says the student quota is full and keeps what was typed (spec 0006 UX-004)", async () => {
  vi.mocked(save).mockRejectedValue(
    new ApiError(422, "", undefined, "https://cendekia.app/problems/student-quota-exceeded", [
      { location: "quota.limit", message: "1000" },
    ]),
  );
  const close = vi.fn<(saved: boolean) => void>();
  render(
    <QueryClientProvider client={new QueryClient()}>
      <StudentEditor unit="unit" can={can} close={close} />
    </QueryClientProvider>,
  );
  fireEvent.change(screen.getByLabelText("Nama lengkap"), { target: { value: "Murid Contoh" } });
  fireEvent.click(screen.getByRole("radio", { name: "Perempuan" }));
  fireEvent.change(screen.getByLabelText("Tanggal lahir"), { target: { value: "2016-04-02" } });
  fireEvent.click(screen.getByRole("button", { name: "Simpan" }));
  await screen.findByText(
    "Kuota murid yayasan sudah penuh (1.000 murid). Hubungi tim Cendekia untuk menambah kuota.",
  );
  expect(screen.getByLabelText("Nama lengkap")).toHaveValue("Murid Contoh");
  expect(screen.getByLabelText("Tanggal lahir")).toHaveValue("02/04/2016");
  expect(close).not.toHaveBeenCalled();
});
