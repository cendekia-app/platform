import { ApiError } from "@cendekia/api-client";
import type { PublishedPlan, Signup } from "@cendekia/api-client/billing";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, within } from "@testing-library/react";
import type { ReactNode } from "react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";

import { signUpApi } from "../hooks/sign-up-api";
import { SignUpPage } from "./sign-up-page";

vi.mock("../hooks/sign-up-api", () => ({
  signUpApi: {
    plans: vi.fn<typeof signUpApi.plans>(),
    mine: vi.fn<typeof signUpApi.mine>(),
    send: vi.fn<typeof signUpApi.send>(),
    cancel: vi.fn<typeof signUpApi.cancel>(),
  },
}));

const plan: PublishedPlan = {
  code: "satu_tahun",
  name: "Lengkap",
  term: "one_year",
  ratePerStudentMonth: 2500,
  termMultiplierBp: 13_000,
  unitFloorMonth: 150_000,
  onboardingFee: 1_500_000,
};
const sent: Signup = {
  id: "00000000-0000-4000-8000-000000000001",
  state: "submitted",
  foundationName: "Yayasan Uji",
  planCode: "satu_tahun",
  modules: ["finance"],
  units: [{ name: "SD Uji", level: "sd", npsn: "20100001", students: 60 }],
  contact: { name: "Orang Uji", role: "Kepala", phone: "+6281234567890", email: "a@example.test" },
  submittedAt: "2026-12-25T01:00:00Z",
  version: 1,
};

beforeEach(() => {
  vi.mocked(signUpApi.plans).mockResolvedValue({ items: [plan] });
  vi.mocked(signUpApi.mine).mockResolvedValue(null);
});
afterEach(() => {
  vi.clearAllMocks();
  sessionStorage.clear();
  window.history.replaceState(null, "", "/sign-up");
});

const open = (entry: { signIn?: ReactNode } = {}) =>
  render(
    <QueryClientProvider client={new QueryClient()}>
      <SignUpPage {...entry} />
    </QueryClientProvider>,
  );
const type = (label: string | RegExp, value: string) =>
  fireEvent.change(screen.getByLabelText(label), { target: { value } });
const press = (name: string) => fireEvent.click(screen.getByRole("button", { name }));

it("estimates with the invoice's rule before anybody signs in, and keeps the numbers through it", async () => {
  const page = open({ signIn: <p>Formulir masuk</p> });
  await screen.findByRole("heading", { name: "Hitung biaya Cendekia untuk sekolah Anda" });
  press("Ajukan sekolah");
  expect(screen.queryByText("Formulir masuk")).toBeNull();
  type("Jumlah murid", "20");
  expect(screen.getAllByText("Rp 150.000")).not.toHaveLength(0);
  type("Jumlah murid", "60");
  expect(screen.getAllByText("Rp 195.000")).toHaveLength(2);
  expect(signUpApi.mine).not.toHaveBeenCalled();
  press("Ajukan sekolah");
  expect(screen.getByText("Formulir masuk")).toBeVisible();
  page.unmount();

  open();
  expect(await screen.findByLabelText("Jumlah murid")).toHaveValue("60");
  expect(screen.getByRole("heading", { name: "Ajukan sekolah Anda" })).toBeVisible();
});

it("sends the request and shows what happens next", async () => {
  vi.mocked(signUpApi.send).mockResolvedValue(sent);
  open();
  await screen.findByLabelText("Jumlah murid");
  type("Jumlah murid", "60");
  press("Ajukan sekolah");
  press("Kirim permohonan");
  expect(signUpApi.send).not.toHaveBeenCalled();
  expect(screen.getByText("Pilih paling sedikit satu.")).toBeVisible();
  type(/^Nama yayasan/, "Yayasan Uji");
  type("Nama sekolah", "SD Uji");
  type("NPSN", "20100001");
  type("Nama Anda", "Orang Uji");
  type("Jabatan", "Kepala");
  type("Nomor ponsel", "0812 3456 7890");
  fireEvent.click(screen.getByRole("checkbox", { name: "Tabungan dan SPP" }));
  press("Kirim permohonan");
  await screen.findByRole("heading", { name: "Permohonan Anda sudah kami terima" });
  expect(vi.mocked(signUpApi.send).mock.lastCall?.[0]).toMatchObject({
    signupId: undefined,
    version: undefined,
    planCode: "satu_tahun",
    modules: ["finance"],
  });
  const now = screen.getAllByRole("listitem").find((item) => item.ariaCurrent === "step");
  expect(within(now ?? document.body).getByText("Data sekolah diperiksa")).toBeVisible();
  expect(sessionStorage).toHaveLength(0);
});

it("lets the sender withdraw an open request and start over", async () => {
  vi.mocked(signUpApi.mine).mockResolvedValue(sent);
  vi.mocked(signUpApi.cancel).mockResolvedValue({ ...sent, state: "cancelled" });
  open();
  await screen.findByRole("heading", { name: "Permohonan Anda sudah kami terima" });
  press("Tarik permohonan");
  const dialog = within(await screen.findByRole("alertdialog"));
  fireEvent.click(dialog.getByRole("button", { name: "Tarik permohonan" }));
  expect(
    await screen.findByRole("heading", { name: "Hitung biaya Cendekia untuk sekolah Anda" }),
  ).toBeVisible();
});

it("says why a request was declined", async () => {
  vi.mocked(signUpApi.mine).mockResolvedValue({
    ...sent,
    state: "declined",
    contact: undefined,
    declineReason: "NPSN tidak terdaftar",
  });
  open();
  expect(await screen.findByText("NPSN tidak terdaftar")).toBeVisible();
  expect(screen.getByRole("button", { name: "Ajukan lagi" })).toBeVisible();
});

it("sends customers to the sign-in while sign-up is closed", async () => {
  vi.mocked(signUpApi.plans).mockRejectedValue(
    new ApiError(404, "Pendaftaran sekolah belum dibuka"),
  );
  open({ signIn: <p>Formulir masuk</p> });
  await screen.findByRole("heading", { name: "Pendaftaran sekolah belum dibuka" });
  expect(screen.queryByText("Ajukan sekolah")).toBeNull();
});

it("keeps an edit on screen when a new request replaces the one read", async () => {
  vi.mocked(signUpApi.mine)
    .mockResolvedValueOnce(sent)
    .mockResolvedValue({ ...sent, id: "00000000-0000-4000-8000-000000000002" });
  vi.mocked(signUpApi.send).mockRejectedValueOnce(
    new ApiError(409, "", undefined, "https://cendekia.app/problems/signup-decided"),
  );
  open();
  await screen.findByRole("heading", { name: "Permohonan Anda sudah kami terima" });
  press("Ubah permohonan");
  type(/^Nama yayasan/, "Yayasan Lama");
  press("Simpan perubahan");
  expect(
    await screen.findByText("Permohonan sudah berubah. Buka lagi dan baca versi terbaru."),
  ).toBeVisible();
  expect(await screen.findByRole("button", { name: "Baca permohonan terbaru" })).toBeVisible();
  expect(screen.getByLabelText(/^Nama yayasan/)).toHaveValue("Yayasan Lama");
  expect(signUpApi.send).toHaveBeenCalledWith(
    expect.objectContaining({ signupId: sent.id, version: sent.version }),
  );
});
