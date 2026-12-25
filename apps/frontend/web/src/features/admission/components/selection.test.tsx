import type { OwnApplication, SelectionSession } from "@cendekia/api-client/admission";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import type { ReactElement } from "react";
import { beforeEach, expect, it, vi } from "vitest";

import { stepsApi } from "../hooks/steps-api";
import { OwnSelection } from "./own-selection";
import { SessionSheet } from "./session-sheet";
import { StepsField } from "./steps-field";

vi.mock("../hooks/steps-api");
beforeEach(() => vi.resetAllMocks());

const show = (page: ReactElement) =>
  render(<QueryClientProvider client={new QueryClient()}>{page}</QueryClientProvider>);
const time = { day: "2027-02-15", startsAt: "08:00", endsAt: "09:30", place: "Ruang 1" };

it("keeps the test away from the youngest and asks a weight only where a score decides", () => {
  const change = vi.fn<(steps: unknown) => void>();
  const steps = [{ kind: "observation" as const }, { kind: "written_test" as const }];
  const { rerender } = render(
    <StepsField steps={steps} scored={false} untested onChange={change} />,
  );
  const test = screen.getByRole("checkbox", { name: /Tes tertulis/ });
  expect(test).toBeDisabled();
  expect(test).not.toBeChecked();
  expect(screen.queryByRole("textbox")).toBeNull();
  rerender(<StepsField steps={steps} scored untested={false} onChange={change} />);
  fireEvent.change(screen.getByRole("textbox", { name: "Bobot Tes tertulis" }), {
    target: { value: "250" },
  });
  expect(change).toHaveBeenLastCalledWith([
    { kind: "observation" },
    { kind: "written_test", weight: 100 },
  ]);
});

it("takes an examiner from one child to the next", async () => {
  const child = (id: string, number: number) => ({ applicationId: id, number, name: `Anak ${id}` });
  const session: SelectionSession = {
    ...time,
    id: "s",
    intakeId: "w",
    intakeName: "Gelombang 1",
    step: "written_test",
    marked: true,
    room: 5,
    version: 1,
    children: [child("a", 1), child("b", 2)],
  };
  vi.mocked(stepsApi.record).mockResolvedValue({
    id: "r",
    outcome: "done",
    by: { at: "2027-02-15T03:00:00Z", you: true },
  });
  const changed = vi.fn<() => void>();
  show(
    <SessionSheet
      unit="u"
      session={session}
      record
      onChanged={changed}
      onClose={() => undefined}
    />,
  );
  expect(screen.queryByRole("button", { name: "Ubah jadwal" })).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: /Anak a/ }));
  fireEvent.change(await screen.findByRole("textbox", { name: "Nilai" }), {
    target: { value: "101" },
  });
  fireEvent.click(screen.getByRole("button", { name: "Simpan dan lanjut" }));
  expect(await screen.findByText(/Isi angka 0 sampai 100/)).toBeVisible();
  expect(stepsApi.record).not.toHaveBeenCalled();
  fireEvent.change(screen.getByRole("textbox", { name: "Nilai" }), { target: { value: "87,5" } });
  fireEvent.click(screen.getByRole("button", { name: "Simpan dan lanjut" }));
  expect(await screen.findByRole("heading", { name: "Tes tertulis: Anak b" })).toBeVisible();
  expect(stepsApi.record).toHaveBeenCalledWith("u", "a", "written_test", {
    outcome: "done",
    mark: 87.5,
  });
  expect(screen.getByRole("textbox", { name: "Nilai" })).toHaveValue("");
  expect(changed).toHaveBeenCalled();
});

it("lets a family choose a day and shows no result", async () => {
  const own: OwnApplication = {
    schoolName: "SMP Contoh",
    state: "registered",
    number: 7,
    sentAt: "2027-02-12T03:00:00Z",
    child: { name: "Bima", gender: "male", birthDate: "2014-02-02" },
    guardian: { name: "Wali Bima", relationship: "mother", phone: "+6281234567890" },
    photos: [],
    sections: [],
    missing: [],
    wave: {
      id: "w",
      name: "Gelombang 1",
      gradeLevel: "Kelas 7",
      schoolYear: "2027/2028",
      endsOn: "2027-02-28",
      documents: [],
      laterDocuments: [],
      ownPapers: [],
      steps: ["written_test", "quran"],
      language: "id",
    },
    steps: [
      { kind: "written_test", settled: false, choices: [{ id: "s1", ...time }] },
      { kind: "quran", settled: true, choices: [] },
    ],
  };
  vi.mocked(stepsApi.choose).mockResolvedValue(own);
  const changed = vi.fn<(next: OwnApplication) => void>();
  show(<OwnSelection code="AAAA" own={own} onChanged={changed} />);
  expect(screen.getByText("Nomor pendaftaran 7")).toBeVisible();
  expect(screen.getByText("Selesai")).toBeVisible();
  fireEvent.click(screen.getByRole("button", { name: "Pilih jadwal: Tes tertulis" }));
  fireEvent.click(await screen.findByRole("button", { name: "Pilih jadwal" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("Pilih jadwal yang cocok.");
  fireEvent.click(screen.getByRole("radio", { name: /08.00–09.30/ }));
  fireEvent.click(screen.getByRole("button", { name: "Pilih jadwal" }));
  await waitFor(() => expect(changed).toHaveBeenCalledWith(own));
  expect(stepsApi.choose).toHaveBeenCalledWith("AAAA", "written_test", "s1");
});
