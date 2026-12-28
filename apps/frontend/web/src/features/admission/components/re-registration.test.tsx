import type { Application, Intake, OwnApplication } from "@cendekia/api-client/admission";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import type { ReactElement } from "react";
import { beforeEach, expect, it, vi } from "vitest";

import { admissionApi } from "../hooks/admission-api";
import { ownApplicationApi } from "../hooks/own-application-api";
import { OwnReRegistration } from "./own-re-registration";
import { ReRegisterDialog, ReRegistration } from "./re-registration";

vi.mock("../hooks/own-application-api");
vi.mock("../hooks/admission-api");
beforeEach(() => vi.resetAllMocks());

const show = (page: ReactElement) =>
  render(<QueryClientProvider client={new QueryClient()}>{page}</QueryClientProvider>);
const rules = { title: "Tata tertib", text: "Kami mengikuti tata tertib sekolah." };
const truth = { title: "Data benar", text: "Data yang kami isi benar." };

it("lets a guardian read a statement, agree to it and read it again", async () => {
  const agreed = { number: 1, ...truth, agreedAt: "2027-03-01T03:00:00Z" };
  const later = { sections: [], missing: [], statements: [agreed, { number: 2, ...rules }] };
  const own = { wave: { laterDocuments: [] as string[] }, later } as unknown as OwnApplication;
  vi.mocked(ownApplicationApi.agree).mockResolvedValue(own);
  const changed = vi.fn<(next: OwnApplication) => void>();
  show(<OwnReRegistration code="AAAA" own={own} later={later} onChanged={changed} />);

  fireEvent.click(screen.getByRole("button", { name: "Baca Data benar" }));
  expect(await screen.findByText(truth.text)).toBeVisible();
  expect(screen.queryByRole("button", { name: "Saya setuju" })).toBeNull();
  fireEvent.keyDown(screen.getByRole("dialog"), { key: "Escape" });

  fireEvent.click(await screen.findByRole("button", { name: "Baca Tata tertib" }));
  expect(await screen.findByText(rules.text)).toBeVisible();
  fireEvent.click(screen.getByRole("button", { name: "Saya setuju" }));
  await waitFor(() => expect(changed).toHaveBeenCalledWith(own));
  expect(ownApplicationApi.agree).toHaveBeenCalledWith("AAAA", [2]);
});

it("notes at the counter only what the guardian agrees to now", async () => {
  const wave = {
    laterDocuments: ["photo", "own_a"],
    form: { ownPapers: ["Surat RT"], statements: [truth, rules] },
  } as unknown as Intake;
  const row = {
    name: "Bima",
    status: "accepted",
    seen: ["family_card"],
    unfinished: 3,
    guardian: { name: "Wali Bima" },
    agreements: [
      { statement: 1, name: "Ayah Bima", by: { at: "2027-03-01T03:00:00Z", you: false } },
    ],
  } as unknown as Application;
  vi.mocked(admissionApi.reRegister).mockResolvedValue(row);
  const { unmount } = show(<ReRegistration wave={wave} row={row} onNote={vi.fn<() => void>()} />);
  expect(screen.getByText("3 belum lengkap")).toBeVisible();
  expect(screen.getByText(/Disetujui Ayah Bima/)).toBeVisible();
  unmount();

  const saved = vi.fn<(row: Application) => void>();
  show(
    <ReRegisterDialog
      unit="u"
      wave={wave}
      row={row}
      onSaved={saved}
      onClose={vi.fn<() => void>()}
    />,
  );
  expect(screen.queryByText(truth.text)).toBeNull();
  expect(screen.queryByLabelText("Nama wali yang menyetujui")).toBeNull();
  fireEvent.click(screen.getByRole("checkbox", { name: "Surat RT" }));
  fireEvent.click(screen.getByRole("checkbox", { name: "Tata tertib" }));
  expect(screen.getByLabelText("Nama wali yang menyetujui")).toHaveValue("Wali Bima");
  fireEvent.click(screen.getByRole("button", { name: "Simpan" }));
  await waitFor(() => expect(saved).toHaveBeenCalled());
  expect(admissionApi.reRegister).toHaveBeenCalledWith("u", row, {
    documentsSeen: ["own_a"],
    statements: [2],
    agreedBy: "Wali Bima",
  });
});
